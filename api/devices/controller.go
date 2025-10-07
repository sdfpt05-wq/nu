package devices

import (
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/common/api/response"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
)

type Controller struct {
	handler devices.IHandler
	service devices.IService
}

func NewController(handler devices.IHandler, devicesService devices.IService) Controller {
	return Controller{
		handler: handler,
		service: devicesService,
	}
}

// Create creates device
func (c *Controller) Create(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	deviceBody, err := c.handler.Create(ctx, r)
	if err != nil {
		return
	}
	err = deviceBody.OK()
	if err != nil {
		return
	}
	dev, err := c.service.Create(&deviceBody, true)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: dev,
	})
	return
}

// CreateMany creates multiple devices
func (c *Controller) CreateMany(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	err = &app.ValidationError{Message: "API not supported yet for lack of serial"}
	return
}

// Update updates device
func (c *Controller) Update(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	deviceBody, err := c.handler.Update(ctx, r)
	if err != nil {
		return
	}
	err = deviceBody.OK()
	if err != nil {
		return
	}

	dev, err := c.service.Update(&deviceBody)
	if err != nil {
		return
	}

	response.HandleResponse(ctx, w, response.RequestData{
		Data: dev,
	})
	return
}

// Get gets devices
func (c *Controller) Get(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	param, err := c.handler.Get(ctx, r)
	if err != nil {
		return
	}
	var resp *Response
	// var dev models.Device
	if param.UID != "" {
		// dev := &models.Device{}
		dev, err := c.service.GetByUID(param.UID)
		if err != nil {
			return err
		}
		if dev == nil {
			return &app.NotFoundError{Message: "device with uid does not exist"}
		}
	} else {
		devs, err := c.service.Get(param.OrganizationID)
		if err != nil {
			return err
		}
		resp = &Response{
			Count:   uint(len(devs)),
			Results: devs,
		}
	}

	if err != nil {
		return err
	}

	response.HandleResponse(ctx, w, response.RequestData{
		Data: resp,
	})
	return
}

// GetByID get single device
func (c *Controller) GetByID(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	id, err := c.handler.GetID(r)
	if err != nil {
		return
	}

	dev, err := c.service.GetByID(id)
	if err != nil {
		return
	}

	if dev == nil {
		err = &app.NotFoundError{Message: "Device with that id does not exist"}
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: dev,
	})
	return
}
