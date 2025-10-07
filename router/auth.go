package router

import (
	"net/http"

	"azure.com/novek/nu_device_manager/api/auth"
	auths "azure.com/novek/nu_device_manager/interfaces/api/auth"
	"azure.com/novek/nu_device_manager/middleware"
	"azure.com/novek/nu_device_manager/models"
)

func AuthInitRouter(r TracedRouter, authCtl auth.Controller, authSvc auths.IService) {
	api := middleware.V1{
		Tracing: r.Tracer,
		AuthSvc: authSvc,
	}
	r.Handle("/auth/check", api.Handle(authCtl.AuthCheck, models.NoAuthLevel)).Methods(http.MethodGet)
}
