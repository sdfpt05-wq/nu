package router

import (
	"net/http"

	"azure.com/novek/nu_device_manager/api/proxy"
	"azure.com/novek/nu_device_manager/interfaces/api/auth"
	"azure.com/novek/nu_device_manager/middleware"
	"azure.com/novek/nu_device_manager/models"
)

func MockServerInitRouter(r TracedRouter, proxyCtl proxy.Controller, authSvc auth.IService, throttleCount int) {
	api := middleware.NewMiddleware(authSvc, r.Tracer)
	middleware.ProxyThrottleInit(throttleCount)
	r.Handle("/",
		api.ProxyHandle(proxyCtl.HandleVersion, models.NoAuthLevel)).Methods(http.MethodGet)

	// router.Handle(`/v1/uploads/{uid:[\da-fA-F-]+}`,
	//	api.ProxyHandle(proxyCtlr.HandleProxiedUploads, models.RegisteredDeviceAuthLevel)).Methods(http.MethodPost)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/messages`,
		api.ProxyHandle(proxyCtl.HandleProxiedMessages, models.RegisteredDeviceAuthLevel)).Methods(http.MethodPost)

	r.Handle(`/-/{uid:[\da-fA-F-]+}/cells/raw`,
		api.ProxyHandle(proxyCtl.HandleProxiedCells, models.RegisteredDeviceAuthLevel)).Methods(http.MethodPost)
}
