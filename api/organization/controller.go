package organization

import (
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/common/api/response"
	"azure.com/novek/nu_device_manager/interfaces/api/organization"
)

type Controller struct {
	handler organization.IHandler
	service organization.IService
}

func NewController(handler organization.IHandler, orgService organization.IService) Controller {
	return Controller{
		handler: handler,
		service: orgService,
	}
}

// Create creates update session
func (c *Controller) Create(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	orgReq, err := c.handler.Create(ctx, r)
	if err != nil {
		return
	}
	org, err := c.service.Create(orgReq, true)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: org,
	})
	return
}

// Update updates update session
func (c *Controller) Update(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	updateReq, err := c.handler.Update(ctx, r)
	if err != nil {
		return
	}
	org, err := c.service.Update(*updateReq)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: org,
	})
	return
}

// Get gets updates
func (c *Controller) Get(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	URI := c.handler.GetURI(r)
	org, err := c.service.Find(URI)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: org,
	})
	return
}

// GetByID get single update
func (c *Controller) GetByID(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	ID, err := c.handler.GetID(r)
	if err != nil {
		return
	}

	org, err := c.service.FindByID(ID)
	if err != nil {
		return
	}

	if org == nil {
		err = &app.NotFoundError{Message: "organization with that id does not exist"}
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: org,
	})

	return
}
