package auth

import "azure.com/novek/nu_device_manager/models"

type IRepository interface {
	GetAPIKey(token string) (*models.APIKey, error)
	CreateAPIKey(apiKey *models.APIKey) error
}
