package firmwarerelease

import (
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/common/api/response"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwarerelease"
)

type Controller struct {
	handler Handler
	service firmwarerelease.IService
}

func NewController(handler Handler, fwReleasesService firmwarerelease.IService) Controller {
	return Controller{
		handler: handler,
		service: fwReleasesService,
	}
}

func (c *Controller) CreateReleaseFromForm(ctx *app.Context, w http.ResponseWriter,
	r *http.Request,
) (err error) {
	resp, err := c.handler.HandleFormFile(r)
	if err != nil {
		return
	}
	release, err := c.service.CreateReleaseFromForm(resp)
	if err != nil {
		return
	}
	//@todo create a proxy struct for response
	response.HandleResponse(ctx, w, response.RequestData{
		Data: release,
	})
	return
}

func (c *Controller) Get(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	releases, err := c.service.GetFirmwareReleases()
	if err != nil {
		return
	}

	//@todo create a proxy struct for response
	response.HandleResponse(ctx, w, response.RequestData{
		Data: releases,
	})
	return
}
