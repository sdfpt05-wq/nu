package devices

import (
	"encoding/pem"
	"io"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/interfaces/api/organization"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/spawn"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/unix"
)

type service struct {
	devicesRepository devices.IRepository
	orgRepo           organization.IRepository
	devicesVolume     string
}

func NewService(deviceRepo devices.IRepository, orgRepo organization.IRepository) devices.IService {
	devicesVolume, err := config.Get(DevicesVolume)
	if err != nil {
		log.Fatal("Can't find default location in env vars.")
	}
	// check if path exists
	_, err = os.Stat(devicesVolume)
	if os.IsNotExist(err) {
		log.Fatal(err)
	}

	err = unix.Access(devicesVolume, unix.W_OK)
	if err != nil {
		log.Fatal(err)
	}

	return &service{
		devicesRepository: deviceRepo,
		orgRepo:           orgRepo,
		devicesVolume:     devicesVolume,
	}
}

// Create creates device
func (s *service) Create(devReq *devices.CreateDeviceReq, commit bool) (*models.Device, error) {
	dev := &models.Device{
		UID:            strings.ToUpper(devReq.UID),
		Active:         devReq.Active,
		AllowUpdates:   devReq.AllowUpdates,
		OrganizationID: devReq.OrganizationID,
	}

	dev.Serial = new(string)
	*dev.Serial = devReq.Serial
	if devReq.ReleaseID != nil {
		*dev.CurrentReleaseID = *devReq.ReleaseID
	}

	err := s.devicesRepository.UidExists(dev.UID)
	if err != nil {
		return dev, err
	}
	err = s.devicesRepository.SerialExist(dev.Serial)
	if err != nil {
		return dev, err
	}
	if dev.CurrentReleaseID != nil {
		_, err := s.devicesRepository.FindFirmWareReleaseByID(dev.CurrentReleaseID)
		if err != nil {
			return dev, err
		}
	}
	_, err = s.orgRepo.FindByID(&dev.OrganizationID)
	if err != nil {
		return dev, err
	}
	path := s.devicesVolume + "/" + dev.UID

	dev.FilesPath = path
	if commit {
		err = s.devicesRepository.Create(dev)
		if err != nil {
			return dev, err
		}
	}
	rollback := false

	rollBackFunc := func() {
		if rollback {
			if commit {
				err := s.devicesRepository.Delete(dev)
				if err != nil {
					return
				}
			}
			err := os.RemoveAll(path)
			if err != nil {
				return
			}
		}
	}
	defer rollBackFunc()
	err = os.Mkdir(path, 0o755)
	if err != nil {
		rollback = true
		log.Error(err)
		return dev, &app.ServerError{Message: "DEVICE_DIR_CREATE"}
	}

	if devReq.PublicKey != nil && devReq.PrivateKey != nil {

		pbBlk, _ := pem.Decode([]byte(*devReq.PublicKey))
		if pbBlk == nil {
			rollback = true
			err = &app.ServerError{Message: "PUBKEY_PEM_DECODE"}
			return dev, err
		}

		err = ioutil.WriteFile(path+"/public.pem", []byte(*devReq.PublicKey), 0o644)
		if err != nil {
			rollback = true
			log.Error(err)
			err = &app.ServerError{Message: "PUBKEY_WRITE"}
			return dev, err
		}
		pvBlk, _ := pem.Decode([]byte(*devReq.PrivateKey))
		if pvBlk == nil {
			rollback = true
			err = &app.ServerError{Message: "PRIVKEY_PEM_DECODE"}
			return dev, err
		}

		err = ioutil.WriteFile(path+"/private.pem", []byte(*devReq.PrivateKey), 0o644)
		if err != nil {
			rollback = true
			log.Error(err)
			err = &app.ServerError{Message: "PRIVKEY_WRITE"}
			return dev, err
		}
	} else {

		// generate release ecdsa keys
		// openssl ecparam -name secp256r1 -genkey -noout -out private.pem
		// openssl ec -in private.pem -pubout -out public.pem

		privKeyPath := path + "/private.pem"
		pubKeyPath := path + "/public.pem"

		privPemArgs := []string{
			"ecparam",
			"-name",
			"secp256r1",
			"-genkey",
			"-noout",
			"-out",
			privKeyPath,
		}

		pubPemArgs := []string{
			"ec",
			"-in",
			privKeyPath,
			"-pubout",
			"-out",
			pubKeyPath,
		}

		spawnOpt := spawn.Opt{
			MaxBufferSize: 1024 * 8,
			Timeout:       1000,
		}

		var stdin io.Reader

		stdout, stderr, err := spawn.Run(&spawnOpt, "openssl", privPemArgs, stdin)
		if err != nil {
			return dev, err
		}
		err = spawn.WriteToStd(stdout, stderr)
		if err != nil {
			return nil, err
		}
		if err != nil {
			log.Error(err)
			err = &app.ServerError{Message: "PRIVKEY_GEN"}
			rollback = true
			return dev, err
		}

		stdout, stderr, err = spawn.Run(&spawnOpt, "openssl", pubPemArgs, stdin)
		if err != nil {
			return nil, err
		}
		err = spawn.WriteToStd(stdout, stderr)
		if err != nil {
			return nil, err
		}
		if err != nil {
			log.Error(err)
			err = &app.ServerError{Message: "PUBKEY_GEN"}
			rollback = true
			return dev, err
		}

	}

	return dev, nil
}

// CreateMany creates multiple devices
func (s *service) CreateMany(devReq *devices.CreateManyDeviceReq) ([]models.Device, error) {
	var devs []models.Device
	if devReq == nil {
		return devs, &app.ValidationError{Message: "*CreateManyDeviceReq cannot be null"}
	}

	err := devReq.OK()
	if err != nil {
		return devs, err
	}

	for _, uid := range devReq.UIDs {
		dReq := &devices.CreateDeviceReq{
			UID:            uid,
			ReleaseID:      devReq.ReleaseID,
			Active:         devReq.Active,
			AllowUpdates:   devReq.AllowUpdates,
			OrganizationID: devReq.OrganizationID,
		}
		dev, err := s.Create(dReq, false)
		if err != nil {
			return devs, err
		}
		devs = append(devs, *dev)
	}

	err = s.devicesRepository.CreateMany(devs)
	if err != nil {
		log.Error(err)
		return devs, &app.ServerError{Message: "DB_CREATE_ERR"}
	}
	return devs, nil
}

// Update updates device
func (s *service) Update(devOpt *devices.UpdateDeviceOpt) (dev *models.Device, err error) {
	dev, err = s.devicesRepository.FindByID(devOpt.ID)
	if err != nil {
		return
	}
	if devOpt.ReleaseID != nil {

		_, err = s.devicesRepository.FindFirmWareReleaseByID(devOpt.ReleaseID)
		if err != nil {
			return
		}
		dev.CurrentReleaseID = devOpt.ReleaseID
	}

	if devOpt.OrganizationID != nil {
		_, err = s.orgRepo.FindByID(devOpt.OrganizationID)
		if err != nil {
			return
		}
		dev.OrganizationID = *devOpt.OrganizationID
	}

	if devOpt.Active != nil {
		dev.Active = *devOpt.Active
	}

	if devOpt.AllowUpdates != nil {
		dev.AllowUpdates = *devOpt.AllowUpdates
	}

	err = s.devicesRepository.Update(dev)
	if err != nil {
		log.Error(err)
		return
	}
	return
}

// Get gets devices
func (s *service) Get(orgID *uint) (devs []models.Device, err error) {
	return s.devicesRepository.Find(orgID)
}

// GetByID get single device
func (s *service) GetByID(ID uint) (dev *models.Device, err error) {
	return s.devicesRepository.FindByID(&ID)
}

func (s *service) GetByUID(uid string) (dev *models.Device, err error) {
	uid = strings.ToUpper(uid)
	return s.devicesRepository.FindByUID(uid)
}

func (s *service) FindDeviceMessages(start, stop time.Time) (messages []models.DeviceMessage, err error) {
	return s.devicesRepository.FindDeviceMessages(start, stop)
}

func (s *service) FindDeviceMessagesByMessageIDs(messageIDs []uuid.UUID) (messages []models.DeviceMessage, err error) {
	return s.devicesRepository.FindDeviceMessagesByMessageIDs(messageIDs)
}

func (s *service) CreateDeviceMessages(message *models.DeviceMessage) error {
	return s.devicesRepository.CreateDeviceMessages(message)
}

func (s *service) CreateOutboxMessage(message *models.OutboxMessage) error {
	return s.devicesRepository.CreateOutboxMessage(message)
}

func (s *service) UpdateDeviceMessages(message *models.DeviceMessage) error {
	return s.devicesRepository.UpdateDeviceMessage(message)
}

func (s *service) FindUnpublishedOutboxMessages() ([]models.OutboxMessage, error) {
	return s.devicesRepository.FindUnpublishedOutboxMessages()
}

func (s *service) DeletePublishedOutboxMessages() error {
	return s.devicesRepository.DeletePublishedOutboxMessages()
}

func (s *service) UpdateOutboxMessage(message *models.OutboxMessage) error {
	return s.devicesRepository.CreateOutboxMessage(message)
}

// Todo: modify  to work for files
func (s *service) GetDeviceUploadedFiles(nowMin, eventExpire time.Time) ([]models.DeviceFileUpload, error) {
	return s.devicesRepository.GetDeviceUploadedFiles(eventExpire, nowMin)
}

func (s *service) CreateDeviceFileUpload(file *models.DeviceFileUpload) error {
	return s.devicesRepository.CreateDeviceFileUpload(file)
}

func (s *service) FindAll() ([]models.Device, error) {
	return s.devicesRepository.FindAll()
}

func (s *service) FindDispenseMessagesForRepublishing(start, stop time.Time) (messages []models.DeviceMessage, err error) {
	return nil, nil
}

func (s *service) ActivateDevice(device *models.Device) error {
	if device.Active {
		return nil
	}
	device.Active = true
	err := s.devicesRepository.Update(device)
	if err != nil {
		return err
	}
	return nil
}
