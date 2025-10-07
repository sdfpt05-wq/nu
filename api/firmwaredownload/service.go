package firmwaredownload

import (
	"crypto/sha1"
	"fmt"
	"io/ioutil"
	"strings"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/interfaces/api/updates"
	"azure.com/novek/nu_device_manager/models"
)

type service struct {
	fwRepository firmwaredownload.IRepository
	deviceRepo   devices.IRepository
	fwrRepo      firmwarerelease.IRepository
	updateSvc    updates.IService
}

func NewService(fwRepo firmwaredownload.IRepository, dRepo devices.IRepository, fwrRepo firmwarerelease.IRepository, updateSvc updates.IService) firmwaredownload.IService {
	return &service{
		fwRepository: fwRepo,
		deviceRepo:   dRepo,
		fwrRepo:      fwrRepo,
		updateSvc:    updateSvc,
	}
}

func (s service) GetInSessionUpdate(updateID uint) (update *models.UpdateSession, err error) {
	return s.fwRepository.GetInSessionUpdate(updateID)
}

// Check checks for available updates
func (s service) Check(devUID string) (*models.UpdateSession, error) {
	devUID = strings.ToUpper(devUID)
	device, err := s.deviceRepo.FindByUID(devUID)
	if err != nil {
		return nil, err
	}
	return s.fwRepository.GetUpdateSession(device)
}

// GetBytes down
func (s service) GetBytes(updateID uint, hash *string) (data []byte, err error) {
	update, err := s.GetInSessionUpdate(updateID)
	if err != nil {
		return
	}

	data, err = ioutil.ReadFile(update.ImagePath)
	if err != nil {
		// s.Ctx.Logger.Error(err)
		err = &app.ServerError{Message: "FILE_READ_ERR"}
		return
	}

	*hash = fmt.Sprintf("%x", sha1.Sum(data))

	download := &models.DownloadEvent{
		SessionID:  update.ID,
		ChunkStart: 0,
		ChunkEnd:   uint(len(data)),
		ChunkSize:  uint(len(data)),
		Valid:      true,
		Complete:   true,
	}

	err = s.fwRepository.CreateDownloadEvent(download)
	if err != nil {
		err = &app.ServerError{Message: "DB_CREATE_ERR"}
		return
	}

	now := time.Now().UTC()

	if !update.DownloadStarted {
		update.DownloadStarted = true
		update.DownloadStartedAt = &now

		err = s.fwRepository.UpdateSession(update)
		if err != nil {
			err = &app.ServerError{Message: "DB_SAVE_ERR"}
			return
		}
	}

	return
}

func (s service) GetChunkBytes(updateID uint, chunkData *firmwaredownload.ChunkData) ([]byte, error) {
	update, err := s.GetInSessionUpdate(updateID)
	if err != nil {
		return nil, err
	}

	totalData, err := ioutil.ReadFile(update.ImagePath)
	if err != nil {
		return nil, &app.ServerError{Message: "FILE_READ_ERR"}
	}
	if *chunkData.TotalRead < 0 || *chunkData.ChunkSizeH < 0 {
		return nil, &app.ValidationError{Message: "totalRead < 0 || chunkSize < 0"}
	}

	if len(totalData)-int(*chunkData.TotalRead) <= 0 {
		return nil, &app.ValidationError{Message: "total_read > file_size"}
	}

	fileSize := uint(len(totalData))

	var chunkToRead int64
	if int64(len(totalData))-*chunkData.TotalRead >= *chunkData.ChunkSizeH {
		chunkToRead = *chunkData.ChunkSizeH
	} else {
		chunkToRead = int64(len(totalData)) - *chunkData.TotalRead
	}

	data := totalData[*chunkData.TotalRead : *chunkData.TotalRead+chunkToRead]

	download := &models.DownloadEvent{
		SessionID:  update.ID,
		ChunkStart: uint(*chunkData.TotalRead),
		ChunkEnd:   uint(*chunkData.TotalRead + chunkToRead),
		ChunkSize:  uint(chunkToRead),
		Valid:      true,
		Complete:   true,
	}

	err = s.fwRepository.CreateDownloadEvent(download)
	if err != nil {
		return nil, &app.ServerError{Message: "DB_CREATE_ERR"}
	}

	now := time.Now().UTC()
	if !update.DownloadStarted {
		update.DownloadStarted = true
		update.DownloadStartedAt = &now
		err = s.fwRepository.UpdateSession(update)
		if err != nil {
			return nil, &app.ServerError{Message: "DB_SAVE_ERR"}
		}
	}
	if download.ChunkEnd == fileSize && !update.DownloadCompleted {
		update.DownloadCompleted = true
		update.DownloadCompletedAt = &now
		err = s.fwRepository.UpdateSession(update)
		if err != nil {
			return nil, &app.ServerError{Message: "DB_SAVE_ERR"}
		}
	}

	*chunkData.Hash = fmt.Sprintf("%x", sha1.Sum(totalData))
	*chunkData.ChunkHash = fmt.Sprintf("%x", sha1.Sum(data))
	*chunkData.ChunkSizeH = chunkToRead
	*chunkData.TotalRead = *chunkData.TotalRead + chunkToRead
	*chunkData.FileSize = fileSize

	return data, nil
}

func (s service) GetEvents(updateID *uint) (events []models.DownloadEvent, err error) {
	return s.fwRepository.GetEvents(updateID)
}

func (s service) ACKUpdate(updateID uint) (err error) {
	update, err := s.fwRepository.GetInSessionUpdate(updateID)
	if update != nil && !update.Acknowledged {
		update.Acknowledged = true
		now := time.Now().UTC()
		update.AcknowledgedAt = &now
		err = s.fwRepository.UpdateSession(update)
	}
	if update == nil && err != nil {
		return &app.NotFoundError{Message: "update session not found"}
	}
	return
}

func (s service) CompleteDownload(updateID uint) (err error) {
	update, err := s.fwRepository.GetInSessionUpdate(updateID)
	if update == nil {
		return &app.NotFoundError{Message: "update session not found"}
	}
	if !update.DownloadCompleted {
		update.DownloadCompleted = true
		now := time.Now().UTC()
		update.DownloadCompletedAt = &now
		err = s.fwRepository.UpdateSession(update)
	}
	return
}

func (s service) UpdateTests(release *models.FirmwareRelease) (err error) {
	// check for test release and schedule final test if needed
	if release.TestReleaseID != nil {
		testRelease, err := s.fwrRepo.FindByID(release.TestReleaseID)
		if err != nil {
			return err
		}
		if testRelease.TestPassed {
			if !release.TestPassed {
				// mark release as passed
				release.TestPassed = true
				_, err = s.fwrRepo.Update(release)
			}
			return err
		}

		dev, err := s.deviceRepo.FindByID(release.TestDeviceID)
		if err != nil {
			return err
		}

		filters := &updates.GetUpdateSessionFilters{
			DeviceID:  &dev.ID,
			ReleaseID: &testRelease.ID,
		}

		existingSessions, err := s.updateSvc.GetUpdateSessions(filters)
		if err != nil {
			return err
		}

		if len(existingSessions) > 0 {
			// test update is already scheduled
			return err
		}

		// schedule second test update
		updateReq := &updates.CreateUpdateReq{
			DeviceUID:   dev.UID,
			ScheduledAt: time.Now().UTC().Add(time.Minute * 2),
			ExpiresAt:   time.Now().UTC().Add(time.Hour * 24),
			ReleaseID:   testRelease.ID,
			Active:      true,
		}
		_, err = s.updateSvc.CreateUpdate(updateReq, true)
		return err
	}

	if !release.IsTest {
		// probably just a legacy release that sneaked in
		return
	}

	parentRelease, err := s.fwrRepo.FindByTestReleaseID(release.ID)
	if err != nil {
		return
	}

	// test update has passed so mark parent and test as passed
	parentRelease.TestPassed = true
	release.TestPassed = true

	_, err = s.fwrRepo.Update(parentRelease)
	if err != nil {
		return
	}
	_, err = s.fwrRepo.Update(release)
	return
}

func (s service) CompleteFlash(updateID uint) (err error) {
	// @todo check if i should just get by id
	update, err := s.fwRepository.GetInSessionUpdate(updateID)
	if update == nil {
		return &app.NotFoundError{Message: "update session not found"}
	}
	if !update.FlashCompleted {
		update.FlashCompleted = true
		now := time.Now().UTC()
		update.FlashCompletedAt = &now
		update.Complete = true
		err = s.fwRepository.UpdateSession(update)
	}

	release, err := s.fwrRepo.FindByID(&update.TargetReleaseID)
	if err != nil {
		return
	}

	err = s.UpdateTests(release)

	return
}

func (s service) GetEventByID(updateID *uint) (*models.DownloadEvent, error) {
	return s.fwRepository.GetEventByID(updateID)
}
