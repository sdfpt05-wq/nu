package organization

import (
	"net/http"

	"azure.com/novek/nu_device_manager/app"
)

type IHandler interface {
	Create(ctx *app.Context, r *http.Request) (*CreateOrganizationReq, error)
	Update(ctx *app.Context, r *http.Request) (*UpdateOrganizationOpt, error)
	GetURI(r *http.Request) *string
	GetID(r *http.Request) (ID uint, err error)
}
