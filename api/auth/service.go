package auth

import (
	"strings"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/auth"
	"azure.com/novek/nu_device_manager/models"
)

type service struct {
	authRepository auth.IRepository
}

func NewService(authRepo auth.IRepository) auth.IService {
	return &service{
		authRepository: authRepo,
	}
}

func (s service) GetAPIKey(authToken string, authLevel models.AuthLevel) (*models.APIKey, error) {
	if authToken == "" && authLevel != models.NoAuthLevel {
		return nil, &app.AuthorizationError{Message: "Authorization credentials not provided"}
	} else if authToken == "" && authLevel == models.NoAuthLevel {
		apiKey := &models.APIKey{
			AuthLevel: models.NoAuthLevel,
			Valid:     true,
			Active:    true,
		}
		return apiKey, nil
	}

	tokenSplit := strings.Split(authToken, " ")
	if len(tokenSplit) != 2 {
		return nil, &app.ValidationError{Message: "Malformed Token"}
	}
	tokenString := tokenSplit[1]
	return s.authRepository.GetAPIKey(tokenString)
}
