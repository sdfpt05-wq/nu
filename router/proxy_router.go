package router

import (
	"net/http"
	"strconv"
	"time"

	"azure.com/novek/nu_device_manager/api/auth"
	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/api/proxy"
	"azure.com/novek/nu_device_manager/api/updates"
	"azure.com/novek/nu_device_manager/http/device"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/tracing"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
)

func (api *V1) InitProxyRouter(router *mux.Router, dbClient db.DBInterface) (err error) {
	authRepo := auth.NewRepository(dbClient)
	validator := validator.New()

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
	fwdRepo := firmwaredownload.NewRepository(dbClient)
	fwrRepo := firmwarerelease.NewRepository(dbClient)
	orgRepo := organization.NewRepository(dbClient)
	orgSvc := organization.NewService(orgRepo)
	proxyRepo := proxy.NewRepository(dbClient)
	updatesRepo := updates.NewRepository(dbClient)

	// Contexts
	// ctx, err := configs.NewContext(context.Background())

	// tracer
	tracer := tracing.GetTracerInstance()

	// services
	updateService := updates.NewService(updatesRepo, devicesRepo, orgRepo, fwrRepo, fwdRepo)
	fwdService := firmwaredownload.NewService(fwdRepo, devicesRepo, fwrRepo, updateService)
	devSvc := devices.NewService(devicesRepo, orgRepo)
	proxyService := proxy.NewService(proxyRepo, client, devicesRepo, false, devSvc, orgRepo, orgSvc, fwrRepo, updatesRepo, fwdService, tracer)
	authService := auth.NewService(authRepo)

	// Handlers
	fwdHandler := firmwaredownload.NewHandler(validator)
	proxyHandler := proxy.NewHandler(validator)
	authHandler := auth.NewHandler(validator)

	// controllers
	fwdCtlr := firmwaredownload.NewController(fwdHandler, fwdService)
	proxyCtlr := proxy.NewController(proxyHandler, proxyService)
	authCtl := auth.NewController(authHandler, authService, devSvc)

	// api := middleware.NewMiddleware(authService, tracer)
	r := TracedRouter{router, tracer}

	oRouter := router.PathPrefix("/-/ota").Subrouter()
	otaRouter := TracedRouter{oRouter, tracer}

	r.Handle("/",
		api.ProxyHandle(proxyCtlr.HandleVersion, models.NoAuthLevel, authCtl)).Methods(http.MethodGet)

	// rfid
	r.Handle(`/-/{uid:[\da-fA-F-]+}/messages`,
		api.ProxyHandle(proxyCtlr.HandleMessages, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/messages_batch`,
		api.ProxyHandle(proxyCtlr.HandleMessagesBatch, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/rfid/{tag:[\da-fA-F-]+}`,
		api.ProxyHandle(proxyCtlr.HandleExpireRFIDTag, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodGet)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/rfid/multiple/{tag:[\da-fA-F-]+}/{drop_uid:[\da-fA-F-]+}`,
		api.ProxyHandle(proxyCtlr.HandleRFIDTag, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodGet)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/rfid/tags`,
		api.ProxyHandle(proxyCtlr.HandleGetRFIDTags, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodGet)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/cells/raw`,
		api.ProxyHandle(proxyCtlr.HandleCellsRaw, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/v1/uploads/{uid:[\da-fA-F-]+}`,
		api.ProxyHandle(proxyCtlr.HandleUploads, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/-/p/uploads/{uid:[\da-fA-F-]+}`,
		api.ProxyHandle(proxyCtlr.HandleProxiedUploads, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/-/p/{uid:[\da-fA-F-]+}/messages`,
		api.ProxyHandle(proxyCtlr.HandleProxiedMessages, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	r.Handle(`/-/p/{uid:[\da-fA-F-]+}/cells/raw`,
		api.ProxyHandle(proxyCtlr.HandleProxiedCells, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost)

	// ops

	r.Handle(`/ops/op/{uid:[\da-fA-F-]+}`,
		api.ProxyHandle(proxyCtlr.HandleOps, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost, http.MethodGet)
	r.Handle(`/ops/opg/{uid:[\da-fA-F-]+}`,
		api.ProxyHandle(proxyCtlr.HandleOps, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost, http.MethodGet)
	r.Handle(`/ops/op/{uid:[\da-fA-F-]+}/events`,
		api.ProxyHandle(proxyCtlr.HandleOps, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost, http.MethodGet)
	r.Handle(`/ops/opg/{uid:[\da-fA-F-]+}/events`,
		api.ProxyHandle(proxyCtlr.HandleOps, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodPost, http.MethodGet)

	// ota
	otaRouter.Handle(`/check/{uid:[\da-fA-F-]+}`, api.ProxyHandle(fwdCtlr.Check, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodGet)
	// This is probably a bug, endpoint is not usable @todo Ask Jack
	otaRouter.Handle(`/download/{id:[0-9]+}`, api.ProxyHandle(fwdCtlr.Get, models.RegisteredDeviceAuthLevel, authCtl)).Methods(http.MethodGet)
	otaRouter.Handle(`/download/chunked/{id:[0-9]+}`, api.ProxyHandle(fwdCtlr.GetChunk, models.NoAuthLevel, authCtl)).Methods(http.MethodGet)
	otaRouter.Handle(`/ack/{id:[0-9]+}`, api.ProxyHandle(fwdCtlr.ACKUpdate, models.NoAuthLevel, authCtl)).Methods(http.MethodGet)
	otaRouter.Handle(`/download/complete/{id:[0-9]+}`, api.ProxyHandle(fwdCtlr.CompleteDownload, models.NoAuthLevel, authCtl)).Methods(http.MethodGet)
	otaRouter.Handle(`/flash/complete/{id:[0-9]+}`, api.ProxyHandle(fwdCtlr.CompleteFlash, models.NoAuthLevel, authCtl)).Methods(http.MethodGet)

	return
}
