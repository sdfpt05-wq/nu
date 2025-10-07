package router

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/pkg/errors"

	"azure.com/novek/nu_device_manager/api/auth"
	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/tracing"
	cHttp "azure.com/novek/nu_device_manager/utils/http"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// V1 type implements API
type V1 struct {
	App *app.App
}

// API interface
type API interface {
	// Router initializes the api router
	InitRouter(r *mux.Router, dbClient db.DBInterface) (err error)
	InitProxyRouter(r *mux.Router, dbClient db.DBInterface) (err error)
	InitMockServerRouter(router *mux.Router, throttleCount int) (err error)
	Handle(f func(*app.Context, http.ResponseWriter, *http.Request) error,
		authLevel models.AuthLevel, authCtl *auth.Controller) http.HandlerFunc
	ProxyHandle(f func(*app.Context, http.ResponseWriter, *http.Request) error, authLevel models.AuthLevel,
		controller *auth.Controller) http.HandlerFunc
}

var proxyThrottleCap chan uint8

func proxyThrottleLock() bool {
	if proxyThrottleCap == nil {
		return true
	}

	select {
	case proxyThrottleCap <- 0:
		return true
	default:
		return false

	}
}

func proxyThrottleUnlock() {
	if proxyThrottleCap == nil {
		return
	}

	<-proxyThrottleCap
}

// Handle  API middleware
func (api *V1) Handle(f func(*app.Context, http.ResponseWriter, *http.Request) error, authLevel models.AuthLevel, authCtl *auth.Controller) http.HandlerFunc {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			var err error
			startTime := time.Now()
			c := context.Background()
			ctx, err := app.NewContext(c)
			if err != nil {
				logrus.Error("Unable to create request context")
				logrus.Error(err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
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
					stdLogger.Errorf("Recovered from panic: %v: %s", r, debug.Stack())
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()

			requestID := make([]byte, 20)
			if _, err := rand.Read(requestID); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			// with logger
			ctx = ctx.WithLogger(logrus.StandardLogger().WithField("request_id", base64.URLEncoding.EncodeToString(requestID)))

			// content type
			w.Header().Set("Content-Type", "application/json")

			// auth
			err = api.authenticate(ctx, authCtl, w, r, authLevel)
			if err != nil {
				logrus.Error(err)
				cHttp.WriteHTTPError(w, err)
				return
			}
			err = f(ctx, w, r)
			if err != nil {
				if !errors.Is(err, &app.NotFoundError{}) {
					logrus.Error(err)
				}
				cHttp.WriteHTTPError(w, err)
			}
			return
		},
	)
}

// ProxyHandle http Handler for the Proxy
func (api *V1) ProxyHandle(f func(*app.Context, http.ResponseWriter, *http.Request) error, authLevel models.AuthLevel, authCtl *auth.Controller) http.HandlerFunc {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if !proxyThrottleLock() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}

			var err error

			startTime := time.Now()
			c := context.Background()
			ctx, err := app.NewContext(c)
			if err != nil {
				logrus.Error(err)
				logrus.Error("Unable to create request context")
				cHttp.WriteHTTPError(w, err)
				return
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
					stdLogger.Errorf("Recovered from panic: %v: %s", r, debug.Stack())
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()

			requestID := make([]byte, 20)
			if _, err := rand.Read(requestID); err != nil {
				ctx.Logger.Error(err)
				cHttp.WriteHTTPError(w, err)
				return
			}

			// with logger
			ctx = ctx.WithLogger(logrus.StandardLogger().WithField("request_id", base64.URLEncoding.EncodeToString(requestID)))

			// with config
			// ctx = ctx.WithConfig(api.App.Config)

			dev, err := authCtl.AuthenticateDeviceRequest(ctx, r, authLevel)
			if err != nil {
				ctx.Logger.Error(err)
				cHttp.WriteHTTPError(w, err)
				return
			}

			ctx = ctx.WithDevice(dev)

			err = f(ctx, w, r)
			if err != nil {
				if !errors.Is(err, &app.NotFoundError{}) {
					ctx.Logger.Error(err)
				}
				cHttp.WriteHTTPError(w, err)
			}

			proxyThrottleUnlock()
		},
	)
}

func (api *V1) authenticate(ctx *app.Context, authCtl *auth.Controller, w http.ResponseWriter, r *http.Request, authLevel models.AuthLevel) error {
	apiKey, err := authCtl.Authenticate(ctx, w, r, authLevel)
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

// New returns *API instance
func New(app *app.App) (api API, err error) {
	apiV1 := &V1{
		App: app,
	}
	api = apiV1
	return
}
