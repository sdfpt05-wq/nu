package firmwarerelease

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/interfaces/api/updates"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/unix"
)

type service struct {
	fwRepository firmwarerelease.IRepository
	deviceRepo   devices.IRepository
	updateSvc    updates.IService
	imagesVolume string
	log          log.FieldLogger
}

func NewService(fwRepo firmwarerelease.IRepository, dRepo devices.IRepository, updateSvc updates.IService, logrus log.FieldLogger) firmwarerelease.IService {
	imagesVolume, err := config.Get(ImagesVolume)
	if err != nil {
		log.Fatal("Can't find default location in env vars.")
	}
	// check if path exists
	_, err = os.Stat(imagesVolume)
	if os.IsNotExist(err) {
		log.Fatal(err)
	}

	err = unix.Access(imagesVolume, unix.W_OK)
	if err != nil {
		log.Fatal(err)
	}
	return &service{
		fwRepository: fwRepo,
		deviceRepo:   dRepo,
		updateSvc:    updateSvc,
		imagesVolume: imagesVolume,
		log:          logrus,
	}
}

// CreateRelease creates *models.FirmwareRelease
func (s service) CreateRelease(req *firmwarerelease.CreateReleaseReq) (release *models.FirmwareRelease, err error) {
	err = req.OK()
	if err != nil {
		return
	}
	if req.ReleaseType != models.MajorRelease &&
		req.ReleaseType != models.MinorRelease &&
		req.ReleaseType != models.PatchRelease {
		err = &app.ValidationError{Message: "Invalid release_type"}
		return
	}
	_, err = os.Stat(req.Path)
	if err != nil {
		s.log.WithError(err).Errorf("Unable to access %s", req.Path)
		err = &app.ServerError{Message: "INVALID_FILE_OR_PATH"}
		return
	}

	_, err = os.Stat(req.TestPath)
	if err != nil {
		s.log.WithError(err).Errorf("Unable to access %s", req.TestPath)
		err = &app.ServerError{Message: "INVALID_FILE_OR_PATH"}
		return
	}

	getFWReq := firmwarerelease.FindRelease{
		Version: req.TestVersion,
		Path:    req.TestPath,
	}

	err = s.fwRepository.ReleaseExists(getFWReq)
	if err != nil {
		s.log.Error(err)
		return
	}

	getFWReq = firmwarerelease.FindRelease{
		Version: req.Version,
		Path:    req.Path,
	}

	err = s.fwRepository.ReleaseExists(getFWReq)
	if err != nil {
		s.log.Error(err)
		return
	}

	fi, err := os.Stat(req.Path)
	if err != nil {
		s.log.Error(err)
		err = &app.ServerError{Message: "GET_FILE_SIZE"}
		return
	}

	testRelease := &models.FirmwareRelease{
		Version:      req.TestVersion,
		FilePath:     req.TestPath,
		ReleaseType:  req.ReleaseType,
		TestDeviceID: req.TestDeviceID,
		Active:       true,
		Valid:        true,
		IsTest:       true,
		Size:         uint(fi.Size()),
	}

	err = s.fwRepository.CreateRelease(testRelease)
	if err != nil {
		return
	}

	release = &models.FirmwareRelease{
		Version:       req.Version,
		FilePath:      req.Path,
		ReleaseType:   req.ReleaseType,
		TestDeviceID:  req.TestDeviceID,
		Active:        true,
		Valid:         true,
		TestReleaseID: &testRelease.ID,
		Size:          uint(fi.Size()),
	}

	err = s.fwRepository.CreateRelease(release)
	if err != nil {
		return
	}
	return
}

// createReleasePath creates a versioned firmware file from multipart file and returns the path
func (s service) createReleasePath(version string, file multipart.File) (path string, err error) {
	path = s.imagesVolume + "/" + "firmwarerelease-" + version + ".bin"

	// check if file already exists
	_, err = os.Stat(path)

	if err == nil || !os.IsNotExist(err) {
		if err != nil {
			err = &app.ServerError{Message: fmt.Sprintf("FILE_STAT_ERR: %s", err.Error())}
		} else {
			err = &app.ServerError{Message: "FILE_ALREADY_EXISTS"}
		}
		return
	}

	// Create file
	dst, err := os.Create(path)
	defer dst.Close()

	if err != nil {
		err = &app.ServerError{Message: fmt.Sprintf("FILE_CREATE_ERR: %s", err.Error())}
		return
	}

	if _, err = io.Copy(dst, file); err != nil {
		os.Remove(path)
		err = &app.ServerError{Message: fmt.Sprintf("FILE_STORE_ERR: %s", err.Error())}
		return
	}
	return
}

// CreateReleaseFromForm creates a release from a form
func (s service) CreateReleaseFromForm(req firmwarerelease.HandleFormRequest) (release *models.FirmwareRelease, err error) {
	const placeHolderPath = "place-holder"
	req.CreateRelease.Path = placeHolderPath
	req.CreateRelease.TestPath = placeHolderPath

	err = req.CreateRelease.OK()
	if err != nil {
		return
	}

	dev, err := s.deviceRepo.FindByUID(req.CreateRelease.TestDeviceUID)
	if err != nil {
		err = &app.ServerError{Message: "Test device not found"}
		return
	}
	// pass this along so we don't query devices again
	req.CreateRelease.TestDeviceID = &dev.ID

	// s.log.Printf("Uploaded File: %+v\n", req.Handler.Filename)
	// s.log.Printf("File Size: %+v\n", req.Handler.Size)
	// s.log.Printf("MIME Header: %+v\n", req.Handler.Header)

	// RAII
	cleanupFirmwareFilesFlag := true
	cleanupReleaseFlag := true

	cleanupFirmwareRelease := func() {
		var removeErr error
		if cleanupFirmwareFilesFlag {
			if req.CreateRelease.Path != placeHolderPath {
				removeErr = os.Remove(req.CreateRelease.Path)
				if removeErr != nil {
					s.log.Error(removeErr)
				}
			}

			if req.CreateRelease.TestPath != placeHolderPath {
				removeErr = os.Remove(req.CreateRelease.TestPath)
				if removeErr != nil {
					s.log.Error(removeErr)
				}
			}
		}

		if cleanupReleaseFlag && release != nil {
			//@todo delete release
		}
	}

	defer cleanupFirmwareRelease()

	// Create file
	path, err := s.createReleasePath(req.CreateRelease.Version, req.File)
	if err != nil {
		return
	}
	req.CreateRelease.Path = path

	// seek multipart file to beginning so we can create to test path as well
	_, err = req.File.Seek(0, 0)
	if err != nil {
		err = &app.ServerError{Message: fmt.Sprintf("FILE_SEEK_ERR: %s", err.Error())}
		return
	}

	path, err = s.createReleasePath(req.CreateRelease.TestVersion, req.File)
	if err != nil {
		return
	}
	req.CreateRelease.TestPath = path

	release, err = s.CreateRelease(&req.CreateRelease)
	if err != nil {
		if verr, ok := err.(*app.ValidationError); ok && verr.Error() == releaseExistErrMsg {
			// we should not reach here since we check if files already exist
			cleanupFirmwareFilesFlag = false
		}
		return
	}

	// schedule test update sessions
	// test update start after 2 min to allow cancelling if anything goes wrong
	// it expires 24 hrs later

	updateReq := &updates.CreateUpdateReq{
		DeviceUID:   req.CreateRelease.TestDeviceUID,
		ScheduledAt: time.Now().UTC().Add(time.Minute * 2),
		ExpiresAt:   time.Now().UTC().Add(time.Hour * 24),
		ReleaseID:   release.ID,
		Active:      true,
	}
	_, err = s.updateSvc.CreateUpdate(updateReq, true)
	if err != nil {
		return
	}

	cleanupReleaseFlag = false
	cleanupFirmwareFilesFlag = false
	return
}

// GetFirmwareReleases fetches all releases
// @todo add support for filtering
func (s service) GetFirmwareReleases() (releases []models.FirmwareRelease, err error) {
	return s.fwRepository.FindList()
}
