package devices

import (
	"time"

	"azure.com/novek/nu_device_manager/models"
	"github.com/google/uuid"
)

type IService interface {
	Create(rdevReq *CreateDeviceReq, commit bool) (dev *models.Device, err error)
	CreateMany(devReq *CreateManyDeviceReq) (devs []models.Device, err error)
	Update(devOpt *UpdateDeviceOpt) (dev *models.Device, err error)
	Get(orgID *uint) (devs []models.Device, err error)
	GetByID(ID uint) (dev *models.Device, err error)
	GetByUID(uid string) (dev *models.Device, err error)
	FindDeviceMessages(start, stop time.Time) (messages []models.DeviceMessage, err error)
	FindDeviceMessagesByMessageIDs(messageIDs []uuid.UUID) (messages []models.DeviceMessage, err error)
	FindDispenseMessagesForRepublishing(start, stop time.Time) (messages []models.DeviceMessage, err error)
	CreateDeviceMessages(message *models.DeviceMessage) error
	UpdateDeviceMessages(message *models.DeviceMessage) error
	CreateOutboxMessage(message *models.OutboxMessage) error
	UpdateOutboxMessage(message *models.OutboxMessage) error
	FindUnpublishedOutboxMessages() ([]models.OutboxMessage, error)
	DeletePublishedOutboxMessages() error
	GetDeviceUploadedFiles(min, eventExpire time.Time) ([]models.DeviceFileUpload, error)
	CreateDeviceFileUpload(message *models.DeviceFileUpload) error
	FindAll() ([]models.Device, error)
	ActivateDevice(device *models.Device) error
}
