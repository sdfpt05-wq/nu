package auth

import (
	"encoding/json"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/auth"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/models"
	"github.com/pkg/errors"
)

type Controller struct {
	handler Handler
	service auth.IService
	devSvc  devices.IService
}

func NewController(handler Handler, authService auth.IService, devSvc devices.IService) *Controller {
	return &Controller{
		handler: handler,
		service: authService,
		devSvc:  devSvc,
	}
}

// Authenticate api authentication
func (c *Controller) Authenticate(ctx *app.Context, w http.ResponseWriter,
	r *http.Request, authLevel models.AuthLevel,
) (apiKey *models.APIKey, err error) {
	authToken := c.handler.GetAuthToken(r)
	apiKey, err = c.service.GetAPIKey(authToken, authLevel)
	if err != nil {
		return
	}
	return
}

type AuthCheckRes struct {
	Active    *bool
	AuthLevel *uint
}

// AuthCheck handler
func (c *Controller) AuthCheck(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	authCheckRes := AuthCheckRes{
		Active:    &ctx.APIKey.Active,
		AuthLevel: (*uint)(&ctx.APIKey.AuthLevel),
	}
	res, err := json.Marshal(authCheckRes)
	if err != nil {
		return
	}
	_, err = w.Write(res)
	return
}

func (c *Controller) AuthenticateDeviceRequest(ctx *app.Context, r *http.Request, authLevel models.AuthLevel) (*models.Device, error) {
	switch authLevel {
	case models.RegisteredDeviceAuthLevel:
		uid := c.handler.GetUIDFromRequest(r)
		if uid == "" {
			return nil, errors.New("unable to get device uid")
		}
		dev, err := c.devSvc.GetByUID(uid)
		if dev == nil {
			err = &app.AuthorizationError{Message: "DEV_NOT_REGISTERED"}
		}
		return dev, err

	case models.NoAuthLevel:
		return nil, nil

	default:
		err := &app.ValidationError{Message: "INVALID_AUTH_TYPE"}
		return nil, err
	}
}
