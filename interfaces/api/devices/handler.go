package devices

import (
	"net/http"

	"azure.com/novek/nu_device_manager/app"
)

type IHandler interface {
	// Create creates device
	Create(ctx *app.Context, r *http.Request) (devReq CreateDeviceReq, err error)
	Update(ctx *app.Context, r *http.Request) (devUpdateReq UpdateDeviceOpt, err error)
	Get(ctx *app.Context, r *http.Request) (GetParam, error)
	GetID(r *http.Request) (ID uint, err error)
}
