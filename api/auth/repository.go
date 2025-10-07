package auth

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

func (r *Repository) GetAPIKey(token string) (*models.APIKey, error) {
	var apiKey models.APIKey
	q := &models.APIKey{
		APIKey: token,
	}
	err := r.DB.Debug().First(&apiKey, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return &apiKey, nil
		}
	}
	return &apiKey, err
}

func (r *Repository) CreateAPIKey(apiKey *models.APIKey) error {
	err := r.DB.Debug().Create(apiKey).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return nil
}
