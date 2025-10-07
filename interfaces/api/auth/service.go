package auth

import "azure.com/novek/nu_device_manager/models"

type IService interface {
	GetAPIKey(token string, authLevel models.AuthLevel) (*models.APIKey, error)
}
