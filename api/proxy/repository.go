package proxy

import (
	"azure.com/novek/nu_device_manager/app"
	_db "azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
)

type Repository struct {
	DB db.DBInterface
}

func NewRepository(db db.DBInterface) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) GetRFIDTagByDeviceID(ID uint, tag string) (*models.RFIDTag, error) {
	var rfidTag models.RFIDTag
	err := r.DB.Debug().Where("tag = ? AND device_id = ?",
		tag, ID).First(&rfidTag).Error()
	if err != nil {
		// ctx.Logger.Error(err)
		if _db.IsRecordNotFoundError(err) {
			err = &app.NotFoundError{Message: "Tag not found"}
		} else {
			err = &app.ServerError{Message: "DB_Query"}
		}
		return &rfidTag, err
	}
	return &rfidTag, nil
}

func (r *Repository) CreateRFIDTag(rfidTag *models.RFIDTag) error {
	err := r.DB.Debug().Create(rfidTag).Error()
	if err != nil {
		return err
	}
	return nil
}
