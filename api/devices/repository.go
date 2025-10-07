package devices

import (
	"fmt"
	"strings"
	"time"

	"azure.com/novek/nu_device_manager/app"
	_db "azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

type Repository struct {
	DB db.DBInterface
}

func NewRepository(db db.DBInterface) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) FindByUID(uid string) (*models.Device, error) {
	dev := models.Device{}
	q := models.Device{
		UID: uid,
	}
	err := r.DB.Debug().Preload("CurrentRelease").First(&dev, q).Error()
	if err != nil {
		log.Error(err)
		if _db.IsRecordNotFoundError(err) {
			return &dev, &app.NotFoundError{Message: "device with that uid not found"}
		}
		return &dev, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return &dev, nil
}

func (r *Repository) UidExists(uid string) error {
	uid = strings.ToUpper(uid)
	dev := models.Device{}
	q := models.Device{UID: uid}
	err := r.DB.Debug().First(&dev, q).Error()
	if err != nil {
		if !_db.IsRecordNotFoundError(err) {
			return &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	} else {
		return &app.ValidationError{Message: "UID already exists"}
	}
	return nil
}

func (r *Repository) Find(orgID *uint) ([]models.Device, error) {
	//@todo order by `created_at` after qc testing ends
	var devs []models.Device
	filter := models.Device{}
	q := r.DB.Debug().Order("active desc, updated_at desc").Preload("CurrentRelease").Preload("Organization").Preload("SIM")
	if orgID != nil {
		filter.OrganizationID = *orgID
	}

	err := q.Find(&devs, filter).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return devs, nil
		}
		err = &app.ServerError{Message: "DB_QUERY_ERR"}
		return devs, err
	}
	return devs, nil
}

func (r *Repository) FindByID(ID *uint) (*models.Device, error) {
	var dev models.Device
	q := models.Device{
		Model: models.Model{
			ID: *ID,
		},
	}
	err := r.DB.Debug().Preload("SIM").First(&dev, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return &dev, &app.NotFoundError{
				Message: "device with that id not found",
			}
		}
		return &dev, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return &dev, nil
}

func (r *Repository) SerialExist(serial *string) error {
	var dev models.Device
	q := models.Device{Serial: serial}
	err := r.DB.Debug().First(&dev, q).Error()
	if err != nil {
		if !_db.IsRecordNotFoundError(err) {
			return &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	} else {
		return &app.ValidationError{Message: "Serial already exists"}
	}
	return nil
}

func (r *Repository) FindFirmWareReleaseByID(releaseID *uint) (*models.FirmwareRelease, error) {
	q := models.FirmwareRelease{
		Model: models.Model{
			ID: *releaseID,
		},
	}
	var release models.FirmwareRelease
	err := r.DB.Debug().First(&release, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			err = &app.NotFoundError{Message: "release with that id not found"}
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	return &release, err
}

func (r *Repository) Create(dev *models.Device) error {
	err := r.DB.Debug().Create(dev).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return nil
}

func (r *Repository) CreateMany(devs []models.Device) (err error) {
	err = r.DB.Debug().Create(&devs).Error()
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return
}

func (r *Repository) Delete(dev *models.Device) (err error) {
	err = r.DB.Debug().Delete(dev).Error()
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return
}

func (r *Repository) FindWithUIDs(uids []string) ([]models.Device, error) {
	var devices []models.Device
	err := r.DB.Where("uuid in ?", uids).Find(&devices).Error()
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return devices, err
}

func (r *Repository) FindDeviceMessages(startTime, endTime time.Time) (messages []models.DeviceMessage, err error) {
	err = r.DB.Where("created_at >= ? AND created_at <= ?", startTime, endTime).Find(&messages).Error()
	if err != nil {
		return nil, err
	}
	return messages, nil
}

// FindDeviceMessagesByDeviceID returns a device messages by device id
func (r *Repository) FindDeviceMessagesByDeviceID(deviceID int64, startTime, endTime time.Time) (messages []models.DeviceMessage, err error) {
	err = r.DB.Where("device_id = ? AND created_at >= ? AND created_at <= ?", deviceID, startTime, endTime).Find(&messages).Error()
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *Repository) FindDispenseMessagesForRepublishing(startTime, endTime time.Time) (messages []models.DeviceMessage, err error) {
	err = r.DB.Debug().Where("created_at >= ? AND created_at <= ? AND message_type = ?", startTime, endTime, "dispense").Find(&messages).Error()
	if err != nil {
		return nil, err
	}
	return messages, nil
}

// FindMessagesByMessageIDs Added  to support  self-healing of devices messages
// FindMessagesByMessageIDs returns a device messages by message id
func (r *Repository) FindDeviceMessagesByMessageIDs(messageIDs []uuid.UUID) (messages []models.DeviceMessage, err error) {
	err = r.DB.Where("uuid in ?", messageIDs).Find(&messages).Error()
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *Repository) CreateDeviceMessages(message *models.DeviceMessage) error {
	err := r.DB.Debug().Create(message).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return nil
}

// UpdateDeviceMessage UpdateDeviceMessages updates a device message
func (r *Repository) UpdateDeviceMessage(message *models.DeviceMessage) error {
	err := r.DB.Save(message).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return nil
}

func (r *Repository) CreateOutboxMessage(message *models.OutboxMessage) error {
	err := r.DB.Debug().Create(message).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return nil
}

// UpdateOutboxTable
func (r *Repository) UpdateOutboxMessage(message *models.OutboxMessage) error {
	err := r.DB.Save(message).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return nil
}

// FindUnpublishedOutboxMessages retrieves all unpublished outbox messages.
func (r *Repository) FindUnpublishedOutboxMessages() ([]models.OutboxMessage, error) {
	var messages []models.OutboxMessage
	err := r.DB.Debug().Where("published = ?", false).Find(&messages).Error()
	if err != nil {
		return nil, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return messages, nil
}

// DeletePublishedOutboxMessages deletes outbox messages that have been published.
func (r *Repository) DeletePublishedOutboxMessages() error {
	err := r.DB.Debug().Where("published = ?", true).Delete(&models.OutboxMessage{}).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_DELETE_ERR"}
	}
	return nil
}

// GetDeviceUploadedFiles todo - this is a duplicate of the function in the device repo
func (r *Repository) GetDeviceUploadedFiles(min, eventExpire time.Time) ([]models.DeviceFileUpload, error) {
	files := []models.DeviceFileUpload{}
	filter := models.DeviceFileUpload{
		Model: models.Model{
			CreatedAt: eventExpire,
		},
		DeviceUploadComplete: true,
		CloudUploadComplete:  false,
		Error:                false,
	}

	err := r.DB.Find(&files, filter).Error()
	if err != nil {
		return files, err
	}
	return files, nil
}

func (r *Repository) CreateDeviceFileUpload(file *models.DeviceFileUpload) error {
	err := r.DB.Debug().Create(file).Error()
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) GetDeviceUploadByUid(fileUID string) (*models.DeviceFileUpload, error) {
	var upload models.DeviceFileUpload
	q := models.DeviceFileUpload{
		DeviceUploadUID: fileUID,
	}
	err := r.DB.Debug().First(&upload, q).Error()
	if err != nil {
		log.Error(err)
		if _db.IsRecordNotFoundError(err) {
			err = &app.NotFoundError{Message: "upload uid not found"}
			return &upload, err
		}
		err = &app.ServerError{Message: "DB_QUERY_ERR"}
		return &upload, err
	}
	return &upload, nil
}

func (r *Repository) FindAll() ([]models.Device, error) {
	var devices []models.Device
	if err := r.DB.Debug().Find(&devices).Error(); err != nil {
		return devices, err
	}
	return devices, nil
}

func (r *Repository) Update(device *models.Device) error {
	// prevent updating the release
	rs := device.CurrentRelease
	device.CurrentRelease = nil
	err := r.DB.Debug().Model(device).Updates(*device).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_UPDATE_ERR"}
	}
	device.CurrentRelease = rs
	return nil
}

// GetDeviceMessageCounts returns message counts grouped by device for the specified time range
func (r *Repository) GetDeviceMessageCounts(from, to time.Time) ([]models.DeviceMessageCount, error) {
	query := `
		SELECT 
			d.id as device_id,
			COALESCE(d.serial, CONCAT('Device-', d.id)) as device_name,
			COUNT(dm.uuid) as message_count
		FROM devices d
		LEFT JOIN device_messages dm ON d.id = dm.device_id 
			AND dm.created_at >= ? 
			AND dm.created_at <= ?
		GROUP BY d.id, d.serial
		HAVING COUNT(dm.uuid) > 0
		ORDER BY message_count DESC, d.id ASC
	`

	rows, err := r.DB.Raw(query, from, to).Rows()
	if err != nil {
		log.WithError(err).Error("Failed to query device message counts")
		return nil, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	defer rows.Close()

	var counts []models.DeviceMessageCount
	for rows.Next() {
		var count models.DeviceMessageCount
		err := rows.Scan(&count.DeviceID, &count.DeviceName, &count.MessageCount)
		if err != nil {
			log.WithError(err).Error("Failed to scan device message count")
			return nil, &app.ServerError{Message: "DB_SCAN_ERR"}
		}
		counts = append(counts, count)
	}

	if err = rows.Err(); err != nil {
		log.WithError(err).Error("Error iterating device message counts")
		return nil, &app.ServerError{Message: "DB_QUERY_ERR"}
	}

	return counts, nil
}

// GetDeviceName retrieves the name (serial) of a specific device
func (r *Repository) GetDeviceName(deviceID int64) (string, error) {
	var device models.Device
	err := r.DB.Select("id, serial").First(&device, deviceID).Error()
	if err != nil {
		log.WithError(err).Error("Failed to get device name")
		if _db.IsRecordNotFoundError(err) {
			return "", &app.NotFoundError{Message: "device with that id not found"}
		}
		return "", &app.ServerError{Message: "DB_QUERY_ERR"}
	}

	// Return serial if available, otherwise fallback to Device-ID format
	if device.Serial != nil && *device.Serial != "" {
		return *device.Serial, nil
	}
	return fmt.Sprintf("Device-%d", device.ID), nil
}
