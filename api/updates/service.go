package updates

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/interfaces/api/organization"
	"azure.com/novek/nu_device_manager/interfaces/api/updates"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/spawn"
	"azure.com/novek/nu_device_manager/utils"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"github.com/hashicorp/go-version"
	log "github.com/sirupsen/logrus"
)

type service struct {
	repository updates.IRepository
	devRepo    devices.IRepository
	orgRepo    organization.IRepository
	fwrRepo    firmwarerelease.IRepository
	fwdRepo    firmwaredownload.IRepository
}

func NewService(updatesRepository updates.IRepository,
	devRepo devices.IRepository,
	orgRepo organization.IRepository,
	fwrRepo firmwarerelease.IRepository,
	fwdRepo firmwaredownload.IRepository,
) updates.IService {
	return service{
		repository: updatesRepository,
		devRepo:    devRepo,
		orgRepo:    orgRepo,
		fwrRepo:    fwrRepo,
		fwdRepo:    fwdRepo,
	}
}

func (s service) SignUpdateSession(release *models.FirmwareRelease, update *models.UpdateSession, commit bool) (err error) {
	dev, err := s.devRepo.FindByID(&update.DeviceID)
	if err != nil {
		return
	}

	releaseVersion, err := version.NewVersion(release.Version)
	if err != nil {
		err = &app.ValidationError{Message: "Invalid version string"}
		return
	}

	versionS := fmt.Sprintf("%d.%d.%d", releaseVersion.Segments()[0],
		releaseVersion.Segments()[1],
		releaseVersion.Segments()[2],
	)

	rS, err := utils.GenerateRandomString(16)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "RAND_GEN"}
		return
	}

	path := dev.FilesPath + "/firmwarerelease-" + rS + "-" + versionS + ".bin"
	update.ImagePath = path
	if commit {
		err = s.fwdRepo.CreateUpdateSession(update)
		if err != nil {
			return
		}
	}

	rollback := false

	rollBackFunc := func() {
		if rollback {
			if commit {
				_ = s.fwdRepo.DeleteUpdateSession(update)
				// TODO: handle error
			}
			os.Remove(path)
		}
	}

	defer rollBackFunc()

	_, err = os.Stat(release.FilePath)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "RELEASE_FILE_READ_ERR"}
		rollback = true
		return
	}

	privKeyPath := dev.FilesPath + "/private.pem"
	_, err = os.Stat(privKeyPath)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "PRIVKEY_READ_ERR"}
		rollback = true
		return
	}

	// ./nu_signer <version> <app> <key> <out>
	signArgs := []string{
		versionS,
		release.FilePath,
		privKeyPath,
		path,
	}

	spawnOpt := spawn.Opt{
		MaxBufferSize: 1024 * 8,
		Timeout:       1000,
	}

	var stdin io.Reader

	stdout, stderr, err := spawn.Run(&spawnOpt, "utils/nu_signer", signArgs, stdin)
	if err != nil {
		log.Error(err)
		return err
	}
	err = spawn.WriteToStd(stdout, stderr)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "IMAGE_SIGN_ERR"}
		rollback = true
	}

	return
}

// CreateUpdate method
func (s service) CreateUpdate(updateReq *updates.CreateUpdateReq, commit bool) (update *models.UpdateSession, err error) {
	err = updateReq.OK()
	if err != nil {
		return
	}
	uid := strings.ToUpper(updateReq.DeviceUID)
	dev, err := s.devRepo.FindByUID(uid)
	if err != nil {
		return
	}
	release, err := s.fwrRepo.FindByID(&updateReq.ReleaseID)
	if err != nil {
		return
	}

	if !release.Active || !release.Valid {
		err = &app.ValidationError{Message: "release invalid or inactive"}
		return
	}

	update = &models.UpdateSession{
		DeviceID:          dev.ID,
		ScheduledAt:       updateReq.ScheduledAt,
		ExpiresAt:         updateReq.ExpiresAt,
		TargetReleaseID:   release.ID,
		Valid:             true,
		Cancelled:         false,
		Active:            updateReq.Active,
		Complete:          false,
		FlashCompleted:    false,
		DownloadCompleted: false,
		DownloadStarted:   false,
		Acknowledged:      false,
		DeviceUID:         &dev.UID,
	}

	if dev.CurrentReleaseID != nil {
		update.CurrentReleaseID = dev.CurrentReleaseID
	}

	err = s.SignUpdateSession(release, update, commit)
	if err != nil {
		log.Error(err)
		return
	}

	return
}

// CreateBatchUpdate method
func (s service) CreateBatchUpdate(updatesReq *updates.CreateBatchUpdateReq) (*models.BatchUpdateSession, error) {
	var batchUpdate *models.BatchUpdateSession
	err := updatesReq.OK()
	if err != nil {
		return batchUpdate, err
	}

	updateSessions := []*models.UpdateSession{}

	batchUpdate = &models.BatchUpdateSession{
		ScheduledAt: updatesReq.ScheduledAt,
		ExpiresAt:   updatesReq.ExpiresAt,
		Active:      updatesReq.Active,
		Cancelled:   false,
		Valid:       true,
	}

	release, err := s.fwrRepo.FindByID(&updatesReq.ReleaseID)
	if err != nil {
		log.Error(err)
		return batchUpdate, err
	}

	if !release.Active || !release.Valid {
		return batchUpdate, &app.ValidationError{Message: "release invalid, inactive, is a test or is untested"}
	}

	if release.IsTest {
		return batchUpdate, &app.ValidationError{Message: "cannot create batch update with test release"}
	}

	if !release.TestPassed {
		return batchUpdate, &app.ValidationError{Message: "release is untested"}
	}

	batchUpdate.TargetReleaseID = release.ID

	var targetedSession *models.TargetedBatchUpdateSession

	if updatesReq.Target != nil {
		targetedSession = &models.TargetedBatchUpdateSession{
			Product:     updatesReq.Target.Product,
			Title:       updatesReq.Target.Title,
			Description: updatesReq.Target.Description,
		}

		var organizations []models.Organization

		for _, organizationId := range updatesReq.Target.OrganizationIds {
			orgID := utils.StringToUint(organizationId)
			organisation, err := s.orgRepo.FindByID(&orgID)
			if err != nil {
				log.Error(err)
				return batchUpdate, err
			}
			organizations = append(organizations, *organisation)
		}

		err = s.repository.CreateTargetSession(targetedSession)
		if err != nil {
			log.Error(err)
			return batchUpdate, err
		}

		err = s.repository.TargetSessionOrganizationAssociation(targetedSession, organizations)
		if err != nil {
			log.Error(err)
			return batchUpdate, err
		}
	}

	if targetedSession != nil {
		batchUpdate.TargetedSession = targetedSession
	}

	err = s.repository.CreateBatchUpdateSession(batchUpdate)
	if err != nil {
		log.Error(err)
		if targetedSession != nil {
			errSession := s.repository.DeleteTargetSession(targetedSession)
			if errSession != nil {
				log.Error(errSession)
			}
		}
		return batchUpdate, &app.ServerError{Message: "DB_CREATE_ERR"}
	}

	rollback := false

	defer func() {
		if rollback {
			errx := s.repository.DeleteBatchUpdateSession(batchUpdate)
			if errx != nil {
				log.Error(errx)
			}
		}
	}()

	for _, uid := range updatesReq.DeviceUIDs {
		updateReq := &updates.CreateUpdateReq{
			DeviceUID:   uid,
			ScheduledAt: updatesReq.ScheduledAt,
			ExpiresAt:   updatesReq.ExpiresAt,
			Active:      updatesReq.Active,
			ReleaseID:   updatesReq.ReleaseID,
		}

		err = updateReq.OK()
		if err != nil {
			rollback = true
			return batchUpdate, err
		}

		update, err := s.CreateUpdate(updateReq, false)
		if err != nil {
			rollback = true
			return batchUpdate, err
		}
		update.BatchUpdateSessionID = &batchUpdate.ID
		updateSessions = append(updateSessions, update)
	}

	err = s.repository.CreateUpdateSessions(updateSessions)
	if err != nil {
		rollback = true
		log.Error(err)
	}

	return batchUpdate, nil
}

// UpdateSession method
func (s service) UpdateSession(id uint, updateReq *updates.UpdateSessionReq, commit bool) (*models.UpdateSession, error) {
	var update *models.UpdateSession
	err := updateReq.OK()
	if err != nil {
		return update, err
	}

	update, err = s.fwdRepo.GetUpdateSessionByID(id)
	if err != nil {
		log.Error(err)
		return update, err
	}

	if update.Complete {
		return update, &app.ValidationError{Message: "update already complete"}
	}

	now := time.Now().UTC()
	updateStarted := update.ScheduledAt.UTC().Before(now)

	if updateStarted && updateReq.ScheduledAt != nil {
		return update, &app.ValidationError{Message: "update already started, cant update scheduled_at"}
	}

	if updateStarted && updateReq.ReleaseID != nil {
		return update, &app.ValidationError{Message: "update already started, cant update release_id"}
	}

	if updateReq.ReleaseID != nil {
		release, err := s.fwrRepo.FindByID(updateReq.ReleaseID)
		if err != nil {
			log.Error(err)
			return update, err
		}
		if !release.Active || !release.Valid {
			return update, &app.ValidationError{Message: "release invalid or inactive"}
		}
		update.TargetReleaseID = release.ID
	}

	if updateReq.ExpiresAt != nil {
		if (*updateReq.ExpiresAt).UTC().Before(update.ScheduledAt) &&
			updateReq.ScheduledAt == nil {
			return update, &app.ValidationError{Message: "expires_at < current scheduled_at"}
		}
		update.ExpiresAt = *updateReq.ExpiresAt
	}

	if updateReq.ScheduledAt != nil {
		if !(*updateReq.ScheduledAt).UTC().Before(update.ExpiresAt) {
			return update, &app.ValidationError{Message: "scheduled_at > expires_at"}
		}

		update.ScheduledAt = *updateReq.ScheduledAt
	}

	if updateReq.Active != nil {
		update.Active = *updateReq.Active
	}

	if updateReq.Cancel != nil {
		update.Cancelled = *updateReq.Cancel
	}

	if commit {
		err = s.fwdRepo.UpdateSession(update)
		if err != nil {
			log.Error(err)
			return update, err
		}
	}
	return update, nil
}

// UpdateBatchSession method
func (s service) UpdateBatchSession(id uint, updateReq *updates.UpdateSessionReq) (*models.BatchUpdateSession, error) {
	var batchUpdate *models.BatchUpdateSession
	batchUpdate, err := s.repository.GetBatchUpdateByID(id)
	if err != nil {
		log.Error(err)
		return batchUpdate, err
	}

	if !(updateReq.Active == nil &&
		updateReq.Cancel == nil &&
		updateReq.ExpiresAt == nil &&
		updateReq.ScheduledAt == nil &&
		updateReq.DeviceUIDs == nil &&
		updateReq.ReleaseID == nil) {

		err = updateReq.OK()
		if err != nil {
			return batchUpdate, err
		}

		var deviceIds []uint
		var updateDevices []models.Device

		if updateReq.DeviceUIDs != nil {
			updateDevices, err = s.devRepo.FindWithUIDs(*updateReq.DeviceUIDs)
			if err != nil {
				log.Error(err)
				return batchUpdate, err
			}
			for _, device := range updateDevices {
				deviceIds = append(deviceIds, device.ID)
			}
		}

		updts, err := s.repository.GetUpdateBySessionID(batchUpdate.ID)
		if err != nil {
			return batchUpdate, err
		}

		if len(updts) <= 0 {
			return batchUpdate, &app.ValidationError{Message: "batch has no update sessions"}
		}

		// not sure if changing the pointer changes the list
		updateSessions := []*models.UpdateSession{}
		for _, update := range updts {
			updateN, err := s.UpdateSession(update.ID, updateReq, false)
			if err != nil {
				return batchUpdate, err
			}
			updateSessions = append(updateSessions, updateN)
		}

		batchUpdate.ScheduledAt = updateSessions[0].ScheduledAt
		batchUpdate.ExpiresAt = updateSessions[0].ExpiresAt
		batchUpdate.Active = updateSessions[0].Active
		batchUpdate.Cancelled = updateSessions[0].Cancelled
		batchUpdate.TargetReleaseID = updateSessions[0].TargetReleaseID

		if updateReq.DeviceUIDs != nil {
			// Add missing devices
			for _, device := range updateDevices {
				create := true
				// double loop @todo fix
				for _, session := range updateSessions {
					if session.DeviceID == device.ID {
						create = false
					}
				}
				if create {
					updateReq := &updates.CreateUpdateReq{
						DeviceUID:   device.UID,
						ScheduledAt: updateSessions[0].ScheduledAt,
						ExpiresAt:   updateSessions[0].ExpiresAt,
						Active:      updateSessions[0].Active,
						ReleaseID:   updateSessions[0].TargetReleaseID,
					}

					err = updateReq.OK()
					if err != nil {
						log.Error(err)
						return batchUpdate, err
					}

					update, _err := s.CreateUpdate(updateReq, false)

					if _err != nil {
						log.Error(_err)
						return batchUpdate, _err
					}

					update.BatchUpdateSessionID = &batchUpdate.ID
					updateSessions = append(updateSessions, update)
				}
			}
		}

		err = s.repository.UpdateSessions(updateSessions)
		if err != nil {
			log.Error(err)
			return batchUpdate, err
		}

		// remove updates to dissociated devices
		if updateReq.DeviceUIDs != nil {
			err := s.repository.DeleteUpdateDissociatedDevices(batchUpdate.ID, deviceIds)
			if err != nil {
				log.Error(err)
				return batchUpdate, err
			}
		}

	}
	var targetedSession *models.TargetedBatchUpdateSession

	if batchUpdate.TargetedSession != nil {
		targetedSession = batchUpdate.TargetedSession
	}

	if updateReq.Target != nil {
		sessionisNew := false
		if targetedSession == nil {
			sessionisNew = true
			targetedSession = &models.TargetedBatchUpdateSession{}
		}
		targetedSession.Product = updateReq.Target.Product
		targetedSession.Title = updateReq.Target.Title
		targetedSession.Description = updateReq.Target.Description

		var organizations []models.Organization

		for _, organizationId := range updateReq.Target.OrganizationIds {
			orgID := utils.StringToUint(organizationId)
			organisation, err := s.orgRepo.FindByID(&orgID)
			if err != nil {
				log.Error(err)
				return batchUpdate, err
			}
			organizations = append(organizations, *organisation)
		}

		if sessionisNew {
			err = s.repository.CreateTargetSession(targetedSession)
		} else {
			err = s.repository.UpdateTargetSession(targetedSession)
		}
		if err != nil {
			log.Error(err)
			return batchUpdate, err
		}

		err = s.repository.TargetSessionOrganizationAssociation(targetedSession, organizations)
		if err != nil {
			log.Error(err)
			return batchUpdate, err
		}
	}

	if targetedSession != nil {

		err = s.repository.CleanTargetSession(batchUpdate)
		if err != nil {
			log.Error(err)
			return batchUpdate, err
		}
		batchUpdate.TargetedSession = targetedSession
	}

	err = s.repository.UpdateBatchUpdateSession(batchUpdate)
	if err != nil {
		log.Error(err)
		return batchUpdate, err
	}
	return batchUpdate, nil
}

// RevertSession method
func (s service) RevertSession(id uint, revertReq *updates.RevertUpdateReq, commit bool) (*models.UpdateSession, error) {
	var update *models.UpdateSession
	err := revertReq.OK()
	if err != nil {
		return update, err
	}

	revertUpdate, err := s.repository.GetUpdateSessionByID(id)
	if err != nil {
		return update, err
	}

	if !revertUpdate.Complete {
		return update, app.ValidationError{Message: "Update is still in progress"}
	}

	if revertUpdate.IsReverted {
		return update, &app.ValidationError{Message: "This update has already been reverted."}
	}

	release, err := s.fwrRepo.FindByID(&revertReq.ReleaseID)
	if err != nil {
		log.Error(err)
		return update, err
	}
	if !release.Active || !release.Valid {
		return update, &app.ValidationError{Message: "selected release invalid or inactive"}
	}

	update = &models.UpdateSession{
		DeviceID:          revertUpdate.DeviceID,
		ScheduledAt:       revertReq.ScheduledAt,
		ExpiresAt:         revertReq.ExpiresAt,
		TargetReleaseID:   release.ID,
		Valid:             true,
		Cancelled:         false,
		Active:            true,
		Complete:          false,
		FlashCompleted:    false,
		DownloadCompleted: false,
		DownloadStarted:   false,
		Acknowledged:      false,
		DeviceUID:         revertUpdate.DeviceUID,
		IsRevert:          true,
		RevertSession:     revertUpdate,
	}

	if revertUpdate.Device.CurrentReleaseID != nil {
		update.CurrentReleaseID = revertUpdate.Device.CurrentReleaseID
	}

	err = s.SignUpdateSession(release, update, commit)
	if err != nil {
		log.Error(err)
		return update, err

	}

	revertUpdate.IsReverted = true
	revertUpdate.Active = false
	err = s.repository.UpdateSession(revertUpdate)
	if err != nil {
		log.Error(err)
		return update, err
	}
	return update, nil
}

const (
	RevertBatchUpdateBeforeExpiry     = 72 // do not revert if update expired more than 3 days ago
	RevertBatchUpdateScheduledAtDelay = 5  // minutes
	RevertBatchUpdateExpiry           = 48 // expires after 48 hrs
)

// RevertBatchSession method
func (s service) RevertBatchSession(id uint, revertReq *updates.RevertUpdateReq) (*models.BatchUpdateSession, error) {
	//check if batch update is past 48hrs, if so dont revert
	//first mark active batch update as inactive to prevent further downloads
	//------loop through the batch update sessions marking them inactive

	//create Revert Release
	//------check if parent revert release passed OTA
	//------mark isRevert
	//------ check that RevertReleaseVersion > TargetReleaseVersion

	//create a revert batch update
	//------Append "Revert" to name of previous batch update
	//------mark as revert
	//------loop through batch update sessions if download completed, create rollback update session for it

	// get the update
	batchUpdate, err := s.repository.GetBatchUpdateByID(id)
	if err != nil {
		log.Error(err)
		return nil, err
	}

	//@todo check batch update has not started, yet, in that situation just cancel it

	if batchUpdate.ScheduledAt.After(time.Now()) {
		err = &app.ValidationError{Message: "Batch updated scheduled_at greater than now, prefer cancelling"}
		return nil, err
	}

	if batchUpdate.ExpiresAt.Before(time.Now().Add(-RevertBatchUpdateBeforeExpiry * time.Hour)) {
		err = &app.ValidationError{Message: fmt.Sprintf("Batch update expired more than %d hrs ago", RevertBatchUpdateExpiry)}
		return nil, err
	}

	targetRelease := batchUpdate.TargetRelease

	targetRevertRelease, err := s.fwrRepo.FindByID(&revertReq.ReleaseID)
	if err != nil {
		return nil, err
	}

	if !targetRevertRelease.TestPassed {
		err = &app.ValidationError{Message: "Target Revert release has not passed OTA SOP"}
		return nil, err
	}

	// check if revert release already exists
	revertRelease, err := s.fwrRepo.FindByVersion(revertReq.RevertReleaseVersion)
	if revertRelease != nil {
		err = &app.ValidationError{Message: fmt.Sprintf("Release %s already exists", revertReq.RevertReleaseVersion)}
		return nil, err
	}

	targetReleaseVersion, err := version.NewVersion(targetRelease.Version)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "Error parsing target release version"}
		return nil, err
	}
	revertReleaseVersion, err := version.NewVersion(revertReq.RevertReleaseVersion)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "Error parsing revert release version"}
		return nil, err
	}
	if !revertReleaseVersion.GreaterThan(targetReleaseVersion) {
		err = &app.ValidationError{Message: fmt.Sprintf("revert release version %s not greater than target release version %s",
			revertReq.RevertReleaseVersion, targetRelease.Version,
		)}
		return nil, err
	}

	// copy revert target release and update version
	inputFile, err := ioutil.ReadFile(targetRevertRelease.FilePath)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "unable to read target revert release file"}
		return nil, err
	}

	// clone the targetRevertRelease
	revertRelease = targetRevertRelease
	revertRelease.Version = revertReleaseVersion.String()
	revertRelease.CreatedAt = time.Time{}
	revertRelease.UpdatedAt = time.Time{}
	revertRelease.ID = 0

	imagesVolume, err := config.Get("IMAGES_VOLUME")
	if err != nil {
		return nil, err
	}
	destinationFile := fmt.Sprintf("%s/firmwarerelease-%s.bin", imagesVolume, revertReleaseVersion.String())
	err = ioutil.WriteFile(destinationFile, inputFile, 0o644)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "unable to write revert release file"}
		return nil, err
	}
	revertRelease.FilePath = destinationFile

	// device to revert (those that completed downloading OTA)
	targetDevices := []string{}

	// active update sessions to be deactivated
	updateSessions := []*models.UpdateSession{}

	for _, updateSession := range batchUpdate.UpdateSessions {
		// deactivate OTA if still active
		if updateSession.Active {
			updateSession.Active = false
			//@todo batch saving
			err = s.repository.UpdateSession(&updateSession)
			if err != nil {
				return nil, err
			}
			updateSessions = append(updateSessions, &updateSession)
		}

		//revert devices that have completed OTA
		//@todo maybe revert at 90% download?
		if updateSession.DownloadCompleted {
			dev, err := s.devRepo.FindByID(&updateSession.DeviceID)
			if err != nil {
				return nil, err
			}
			targetDevices = append(targetDevices, dev.UID)
		}
	}
	if len(targetDevices) == 0 {
		err = &app.ValidationError{Message: "No device has completed the update, update cancelled"}
		return nil, err
	}
	//@todo investigate why s.repository.UpdateSessions(updateSessions) does not work
	////deactivate ongoing updates sessions
	//err = s.repository.UpdateSessions(updateSessions)
	//if err != nil {
	//	log.Error(err)
	//	return nil, err
	//}

	// deactivate the batch update
	batchUpdate.Active = false
	batchUpdate.Cancelled = true
	batchUpdate.IsReverted = true
	err = s.repository.UpdateBatchUpdateSession(batchUpdate)
	if err != nil {
		return nil, err
	}

	// create the release
	err = s.fwrRepo.CreateRelease(revertRelease)
	if err != nil {
		return nil, err
	}

	organizationIDs := []string{}
	for _, org := range batchUpdate.TargetedSession.Organizations {
		organizationIDs = append(organizationIDs, fmt.Sprintf("%d", org.ID))
	}

	createBatchUpdateReq := updates.CreateBatchUpdateReq{
		DeviceUIDs:  targetDevices,
		ScheduledAt: revertReq.ScheduledAt,
		ExpiresAt:   revertReq.ExpiresAt,
		ReleaseID:   revertRelease.ID,
		Active:      true,
		Target: &updates.TargetedBatchUpdateReq{
			Title:           fmt.Sprintf("Revert of %s", batchUpdate.TargetedSession.Title),
			Description:     batchUpdate.TargetedSession.Description,
			Product:         batchUpdate.TargetedSession.Product,
			OrganizationIds: organizationIDs,
		},
	}

	revertBatchUpdate, err := s.CreateBatchUpdate(&createBatchUpdateReq)
	return revertBatchUpdate, err
}

// GetUpdateSessionByID get by id
func (s service) GetUpdateSessionByID(id uint) (*models.UpdateSession, error) {
	return s.repository.GetUpdateSessionByID(id)
}

// GetBatchUpdateSessionByID get by id
func (s service) GetBatchUpdateSessionByID(id uint) (*models.BatchUpdateSession, error) {
	bu, err := s.repository.GetBatchUpdateByID(id)
	if err != nil {
		return nil, err
	}
	return s.repository.GetBatchUpdateSessionStats(bu)
}

// GetUpdateSessions get UpdateSessions
func (s service) GetUpdateSessions(filters *updates.GetUpdateSessionFilters) ([]*models.UpdateSession, error) {
	if filters == nil {
		filters = &updates.GetUpdateSessionFilters{}
	}

	var updates []*models.UpdateSession

	if filters.BatchID != nil {
		_, err := s.repository.GetBatchUpdateByID(*filters.BatchID)
		if err != nil {
			return updates, err
		}
	}

	if filters.ReleaseID != nil {
		_, err := s.fwrRepo.FindByID(filters.ReleaseID)
		if err != nil {
			return updates, err
		}
	}

	filtersList := []string{
		"device_id=?", "batch_update_id=?", "target_release_id=?", "active=?", "error=?",
		"complete=?", "cancelled=?", "acknowledged=?",
		"download_started=?", "download_completed=?", "flash_completed=?", "tests_query",
	}

	updates, err := s.repository.GetUpdateSessionsByFilters(filters, filtersList)
	if err != nil {
		log.Error(err)
		return updates, err
	}
	return updates, nil
}

func (s service) GetUpdateSessionsStats(updts []*models.UpdateSession) (updateStats []updates.UpdateSessionStats, err error) {
	updateStats = []updates.UpdateSessionStats{}

	ids := make([]uint, 0)
	for _, update := range updts {
		ids = append(ids, update.ID)
	}

	lastEvents, err := s.fwdRepo.GetLatestEventsByIDs(ids)
	if err != nil {
		return updateStats, err
	}

	lastEventsByID := make(map[uint]*models.DownloadEvent)
	for _, event := range lastEvents {
		lastEventsByID[event.SessionID] = event
	}

	for _, update := range updts {
		stat := updates.UpdateSessionStats{
			UpdateSession: *update,
		}
		fileInfo, fileError := os.Stat(update.ImagePath)
		if fileError == nil {
			size := fileInfo.Size()
			stat.TotalSize = &size
		}

		if event, ok := lastEventsByID[update.ID]; ok {
			stat.LastEvent = event
		}

		updateStats = append(updateStats, stat)
	}
	return updateStats, err
}

// GetBatchUpdateSessions get BatchUpdateSessions
func (s service) GetBatchUpdateSessions(filters *updates.GetBatchUpdateSessionFilters) ([]models.BatchUpdateSession, error) {
	if filters == nil {
		filters = &updates.GetBatchUpdateSessionFilters{}
	}

	var updates []models.BatchUpdateSession

	if filters.ReleaseID != nil {
		_, err := s.fwrRepo.FindByID(filters.ReleaseID)
		if err != nil {
			log.Error(err)
			return updates, err
		}
	}
	filtersList := []string{
		"target_release_id=?", "active=?",
		"complete=?", "cancelled=?",
	}
	updates, err := s.repository.GetBatchUpdateSessionsByFilters(filters, filtersList)
	if err != nil {
		log.Error(err)
		return updates, err
	}

	updates, err = s.repository.GetBatchUpdateSessionStatsBulk(updates)
	if err != nil {
		log.Error(err)
		return updates, err
	}

	return updates, err
}

func (s service) GetUpdateSessionsByDeviceID(ID uint) ([]models.UpdateSession, error) {
	return s.repository.GetUpdateSessionsByDeviceID(ID)
}

func (s service) CreateUpdateSession(session *models.UpdateSession) error {
	return s.fwdRepo.CreateUpdateSession(session)
}
