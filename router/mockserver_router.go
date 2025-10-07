package router

import (
	"net/http"
	"strconv"
	"time"

	"azure.com/novek/nu_device_manager/api/firmwaredownload"

	"azure.com/novek/nu_device_manager/api/auth"
	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/api/proxy"
	"azure.com/novek/nu_device_manager/api/updates"
	"azure.com/novek/nu_device_manager/database"
	"azure.com/novek/nu_device_manager/http/device"
	"azure.com/novek/nu_device_manager/middleware"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/tracing"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
)

func (api *V1) InitMockServerRouter(router *mux.Router, throttleCount int) (err error) {
	dbClient := database.NewDBConnection()
	authRepo := auth.NewRepository(dbClient)
	validate := validator.New()

	// start dependencies
	timeout, err := config.GetAsInt64(HTTPTimeout)
	if err != nil {
		timeout = 120
		log.Printf("no http client timeout variable provided, using default %s", strconv.FormatInt(timeout, 10))
	}

	httpClient := http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}
	httpRequest := cHttp.Request{}
	// client
	client := device.NewClient(httpClient, &httpRequest)

	// repositories
	devicesRepo := devices.NewRepository(dbClient)
	orgRepo := organization.NewRepository(dbClient)
	proxyRepo := proxy.NewRepository(dbClient)
	fwrRepo := firmwarerelease.NewRepository(dbClient)
	updatesRepo := updates.NewRepository(dbClient)
	fwdRepo := firmwaredownload.NewRepository(dbClient)

	// tracer
	tracer := tracing.GetTracerInstance()

	// services
	devSvc := devices.NewService(devicesRepo, orgRepo)
	orgSvc := organization.NewService(orgRepo)
	updateService := updates.NewService(updatesRepo, devicesRepo, orgRepo, fwrRepo, fwdRepo)
	fwdService := firmwaredownload.NewService(fwdRepo, devicesRepo, fwrRepo, updateService)
	proxyService := proxy.NewService(proxyRepo, client, devicesRepo, false, devSvc, orgRepo, orgSvc, fwrRepo, updatesRepo, fwdService, tracer)

	authService := auth.NewService(authRepo)

	// Handlers
	proxyHandler := proxy.NewHandler(validate)
	authHandler := auth.NewHandler(validate)

	// controllers
	proxyCtl := proxy.NewController(proxyHandler, proxyService)
	authCtl := auth.NewController(authHandler, authService, devSvc)

	// route + tracer

	r := TracedRouter{router, tracer}

	middleware.ProxyThrottleInit(throttleCount)
	r.Handle("/",
		api.ProxyHandle(proxyCtl.HandleVersion, models.NoAuthLevel, authCtl)).Methods(http.MethodGet)

	r.Handle(`/v1/uploads/{uid:[\da-fA-F-]+}`,
		api.ProxyHandle(proxyCtl.HandleProxiedUploads, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/messages`,
		api.ProxyHandle(proxyCtl.HandleProxiedMessages, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/cells/raw`,
		api.ProxyHandle(proxyCtl.HandleProxiedCells, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	//NotFoundHandler := func(w http.ResponseWriter, r *http.Request) {
	//	err := app.NotFoundError{}
	//	log.WithError(err).Errorf("Route not found: %s", r.URL.Path)
	//	cHttpw.WriteHTTPError(w, err)
	//}
	//h := http.HandlerFunc(NotFoundHandler)
	//r.Router.NotFoundHandler = h

	return
}
