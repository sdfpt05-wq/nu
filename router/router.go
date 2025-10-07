package router

import (
	"net/http"

	"azure.com/novek/nu_device_manager/api/auth"
	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/api/updates"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/tracing"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func (api *V1) InitRouter(router *mux.Router, dbClient db.DBInterface) (err error) {
	subRouter := router.PathPrefix("/api/v1").Subrouter()
	validator := validator.New()

	// repositories
	orgRepo := organization.NewRepository(dbClient)
	devicesRepo := devices.NewRepository(dbClient)
	fwrRepo := firmwarerelease.NewRepository(dbClient)
	fwdRepo := firmwaredownload.NewRepository(dbClient)
	udRepo := updates.NewRepository(dbClient)
	authRepo := auth.NewRepository(dbClient)

	// log
	log := logrus.New()

	// services
	authService := auth.NewService(authRepo)
	orgService := organization.NewService(orgRepo)
	devicesService := devices.NewService(devicesRepo, orgRepo)
	updateService := updates.NewService(udRepo, devicesRepo, orgRepo, fwrRepo, fwdRepo)
	firmwareService := firmwarerelease.NewService(fwrRepo, devicesRepo, updateService, log)
	fwdService := firmwaredownload.NewService(fwdRepo, devicesRepo, fwrRepo, updateService)

	// Handlers
	orgHandler := organization.NewHandler(validator)
	devHandler := devices.NewHandler(validator)
	fwHandler := firmwarerelease.NewHandler(validator)
	fwdHandler := firmwaredownload.NewHandler(validator)
	updateHandler := updates.NewHandler(validator)
	authHandler := auth.NewHandler(validator)

	// controllers
	orgCtrl := organization.NewController(orgHandler, orgService)
	devicesCtrl := devices.NewController(devHandler, devicesService)
	fwrCtl := firmwarerelease.NewController(fwHandler, firmwareService)
	fwdCtl := firmwaredownload.NewController(fwdHandler, fwdService)
	updateCtl := updates.NewController(updateHandler, updateService)
	authCtl := auth.NewController(authHandler, authService, devicesService)
	err = godotenv.Load()
	if err != nil {
		logrus.Error(err)
		return
	}
	// route + tracer
	tracer := tracing.GetTracerInstance()

	r := TracedRouter{subRouter, tracer}

	r.Handle("/devices", api.Handle(devicesCtrl.Get, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle(`/devices/{id:[0-9]+}`, api.Handle(devicesCtrl.GetByID, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle("/devices/", api.Handle(devicesCtrl.Create, models.WriterAuthLevel, authCtl)).Methods(http.MethodPost)
	r.Handle("/devices/batch/", api.Handle(devicesCtrl.CreateMany, models.WriterAuthLevel, authCtl)).Methods(http.MethodPost)
	r.Handle(`/devices/{id:[0-9]+}`, api.Handle(devicesCtrl.Update, models.WriterAuthLevel, authCtl)).Methods(http.MethodPut)

	// organizations
	r.Handle("/organizations", api.Handle(orgCtrl.Get, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle(`/organizations/{id:[0-9]+}`, api.Handle(orgCtrl.GetByID, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle("/organizations/", api.Handle(orgCtrl.Create, models.WriterAuthLevel, authCtl)).Methods(http.MethodPost)
	r.Handle(`/organizations/{id:[0-9]+}`, api.Handle(orgCtrl.Update, models.WriterAuthLevel, authCtl)).Methods(http.MethodPut)

	// downloads
	r.Handle(`/download/events`, api.Handle(fwdCtl.Events, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)

	// releases
	r.Handle("/releases", api.Handle(fwrCtl.Get, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle("/releases/form/", api.Handle(fwrCtl.CreateReleaseFromForm, models.WriterAuthLevel, authCtl)).Methods(http.MethodPost)

	// updates
	r.Handle("/updates", api.Handle(updateCtl.Get, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle(`/updates/{id:[0-9]+}`, api.Handle(updateCtl.GetByID, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle("/updates/batch", api.Handle(updateCtl.GetBatch, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle(`/updates/batch/{id:[0-9]+}`, api.Handle(updateCtl.GetBatchByID, models.ViewerAuthLevel, authCtl)).Methods(http.MethodGet)
	r.Handle("/updates/", api.Handle(updateCtl.Create, models.WriterAuthLevel, authCtl)).Methods(http.MethodPost)
	r.Handle("/updates/batch/", api.Handle(updateCtl.CreateBatch, models.WriterAuthLevel, authCtl)).Methods(http.MethodPost)
	r.Handle(`/updates/{id:[0-9]+}`, api.Handle(updateCtl.Update, models.WriterAuthLevel, authCtl)).Methods(http.MethodPut)
	r.Handle(`/updates/batch/{id:[0-9]+}`, api.Handle(updateCtl.UpdateBatch, models.WriterAuthLevel, authCtl)).Methods(http.MethodPut)
	r.Handle(`/updates/batch/{id:[0-9]+}/revert`, api.Handle(updateCtl.RevertBatch, models.WriterAuthLevel, authCtl)).Methods(http.MethodPut)

	return
}
