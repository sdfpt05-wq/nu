package middleware

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/auth"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/tracing"
	"azure.com/novek/nu_device_manager/utils"
	"github.com/sirupsen/logrus"
)

// V1 type implements API
type V1 struct {
	Tracing   tracing.TracerInterface
	AuthSvc   auth.IService
	deviceSvc devices.IService
}

// Handle  API middleware
func (api *V1) Handle(f func(*app.Context, http.ResponseWriter, *http.Request) error, authLevel models.AuthLevel) http.HandlerFunc {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// err := api.authenticate()
			ctx, err := api.handler(w, r, f)
			if err != nil {
				return
			}
			err = f(ctx, w, r)
			if err != nil {
				return
			}
			if err != nil {
				logrus.Error(err)
				writeHTTPError(w, err)
				return
			}
			return
		},
	)
}

func (api *V1) authenticate(ctx *app.Context, w http.ResponseWriter, r *http.Request, authLevel models.AuthLevel) error {
	authToken := utils.GetAuthToken(r)
	apiKey, err := api.AuthSvc.GetAPIKey(authToken, authLevel)
	if err != nil {
		return err
	}
	ctx = ctx.WithAPIKey(apiKey)
	if apiKey.AuthLevel < authLevel {
		return &app.AuthorizationError{Message: "Invalid Permissions"}
	}
	if !apiKey.Valid || !apiKey.Active {
		return &app.AuthorizationError{Message: "Revoked API Key"}
	}
	return nil
}

// ProxyHandle http Handler for the Proxy
func (api *V1) ProxyHandle(f func(*app.Context, http.ResponseWriter, *http.Request) error, authLevel models.AuthLevel) http.HandlerFunc {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if !ProxyThrottleLock() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			uid := utils.GetUIDFromRequest(r)
			var dev *models.Device
			if authLevel != models.NoAuthLevel {
				var err error
				dev, err = api.authenicateDevice(authLevel, uid)
				if err != nil {
					// does  not close
					r.Close = true
					return
				}
			}

			ctx, err := api.handler(w, r, f)
			if err != nil {
				logrus.Error(err)
				writeHTTPError(w, err)
			}
			ctx = ctx.WithDevice(dev)
			ProxyThrottleUnlock()
		},
	)
}

func (api *V1) authenicateDevice(authLevel models.AuthLevel, uid string) (*models.Device, error) {
	switch authLevel {
	case models.RegisteredDeviceAuthLevel:
		dev, err := api.deviceSvc.GetByUID(uid)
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

func (api *V1) handler(w http.ResponseWriter, r *http.Request, f func(*app.Context, http.ResponseWriter, *http.Request) error) (*app.Context, error) {
	startTime := time.Now()
	c := context.Background()
	ctx, err := app.NewContext(c)
	if err != nil {
		return ctx, err
	}

	stdLogger := logrus.StandardLogger()
	// @todo: use distinct logger instance per request
	manager := tracing.NewManagerFromRequest(r, stdLogger)
	manager.AddLoggerHook(stdLogger, []logrus.Level{logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel})

	defer func() {
		duration := time.Since(startTime)
		logger := ctx.Logger.WithFields(logrus.Fields{
			"duration": duration,
		})
		logger.Info(r.Method + " " + r.URL.RequestURI())
		manager.RemoveLoggerHooks()
	}()

	defer func() {
		if r := recover(); r != nil {
			ctx.Logger.Error(fmt.Errorf("%v: %s", r, debug.Stack()))
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}()

	requestID := make([]byte, 20)
	if _, err := rand.Read(requestID); err != nil {
		// ctx.Logger.Error(err)
		// writeHTTPError(w, err)
		return ctx, err
	}

	// with logger
	ctx = ctx.WithLogger(logrus.StandardLogger().WithField("request_id", base64.URLEncoding.EncodeToString(requestID)))

	return ctx, nil
}

func NewMiddleware(authSvc auth.IService, tracer tracing.TracerInterface) V1 {
	return V1{
		Tracing: tracer,
		AuthSvc: authSvc,
	}
}
