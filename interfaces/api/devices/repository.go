package devices

import (
	"time"

	"azure.com/novek/nu_device_manager/models"
	"github.com/google/uuid"
)

type IRepository interface {
	FindByUID(uid string) (dev *models.Device, err error)
	Find(ID *uint) (devs []models.Device, err error)
	FindByID(id *uint) (dev *models.Device, err error)
	SerialExist(serial *string) (err error)
	UidExists(uid string) (err error)
	FindFirmWareReleaseByID(releaseID *uint) (release *models.FirmwareRelease, err error)
	Create(device *models.Device) (err error)
	CreateMany(devs []models.Device) (err error)
	Delete(dev *models.Device) (err error)
	FindWithUIDs(uids []string) ([]models.Device, error)
	FindDeviceMessages(start, eventExpire time.Time) (messages []models.DeviceMessage, err error)
	FindDeviceMessagesByMessageIDs(messageIDs []uuid.UUID) (messages []models.DeviceMessage, err error)
	CreateDeviceMessages(message *models.DeviceMessage) error
	CreateOutboxMessage(message *models.OutboxMessage) error
	GetDeviceUploadedFiles(start, eventExpire time.Time) ([]models.DeviceFileUpload, error)
	CreateDeviceFileUpload(message *models.DeviceFileUpload) error
	GetDeviceUploadByUid(fileUID string) (*models.DeviceFileUpload, error)
	FindAll() ([]models.Device, error)
	Update(device *models.Device) error
	UpdateDeviceMessage(message *models.DeviceMessage) error
	UpdateOutboxMessage(message *models.OutboxMessage) error
	FindUnpublishedOutboxMessages() ([]models.OutboxMessage, error)
	DeletePublishedOutboxMessages() error
	// FindDeviceDispenseMessagesForRepublishing(start time.Time, stop time.Time) ([]models.DeviceMessage, error)
	FindDispenseMessagesForRepublishing(startTime, endTime time.Time) (messages []models.DeviceMessage, err error)
	// GetDeviceMessageCounts returns message counts grouped by device for the specified time range
	GetDeviceMessageCounts(from, to time.Time) ([]models.DeviceMessageCount, error)

	// GetDeviceName retrieves the name (serial) of a specific device
	GetDeviceName(deviceID int64) (string, error)
}
