package updates

import (
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/common/api/response"
	"azure.com/novek/nu_device_manager/interfaces/api/updates"
	"github.com/gorilla/schema"
	log "github.com/sirupsen/logrus"
)

var urlQueryDecoder = schema.NewDecoder()

type Controller struct {
	handler Handler
	service updates.IService
}

func NewController(handler Handler, service updates.IService) Controller {
	return Controller{
		handler: handler,
		service: service,
	}
}

// Create creates update session
func (c *Controller) Create(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	updateReq, err := c.handler.Create(ctx, r)
	if err != nil {
		return
	}
	update, err := c.service.CreateUpdate(updateReq, true)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: update,
	})
	return
}

// CreateBatch creates BatchUpdate sessions
func (c *Controller) CreateBatch(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	updateReq, err := c.handler.CreateBatch(ctx, r)
	if err != nil {
		return
	}

	update, err := c.service.CreateBatchUpdate(updateReq)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: update,
	})

	return
}

// Update updates updatesession
func (c *Controller) Update(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	updateReq, id, err := c.handler.Update(ctx, r)
	if err != nil {
		return
	}

	update, err := c.service.UpdateSession(id, updateReq, true)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: update,
	})
	return
}

// UpdateBatch updates batchUpdateSession
func (c *Controller) UpdateBatch(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	updateReq, id, err := c.handler.UpdateBatch(ctx, r)
	if err != nil {
		return
	}
	update, err := c.service.UpdateBatchSession(id, updateReq)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: update,
	})
	return
}

// RevertBatch updates batchUpdateSession
func (c *Controller) RevertBatch(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	revertReq, id, err := c.handler.RevertBatch(ctx, r)
	if err != nil {
		return
	}
	update, err := c.service.RevertBatchSession(id, revertReq)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: update,
	})
	return
}

// Get gets updates
func (c *Controller) Get(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	filters, err := c.handler.Get(ctx, r)
	if err != nil {
		return
	}

	updates, err := c.service.GetUpdateSessions(filters)
	if err != nil {
		return
	}

	updateStats, err := c.service.GetUpdateSessionsStats(updates)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: updateStats,
	})
	return
}

// GetBatch gets batch updates
func (c *Controller) GetBatch(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	filters, err := c.handler.GetBatch(ctx, r)
	if err != nil {
		log.Errorf("error getting batch update filters: %v", err)
		return
	}

	batchUpdates, err := c.service.GetBatchUpdateSessions(filters)
	if err != nil {
		log.Errorf("error getting batch updates: %v", err)
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: batchUpdates,
	})
	return
}

// GetByID get single update
func (c *Controller) GetByID(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	id, err := c.handler.GetID(r)
	if err != nil {
		return
	}

	update, err := c.service.GetUpdateSessionByID(id)
	if err != nil {
		return
	}

	if update == nil {
		err = &app.NotFoundError{Message: "update with that id does not exist"}
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: update,
	})
	return
}

// GetBatchByID get single batchupdate
func (c *Controller) GetBatchByID(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	id, err := c.handler.GetID(r)
	if err != nil {
		return
	}

	batchUpdate, err := c.service.GetBatchUpdateSessionByID(id)
	if err != nil {
		return
	}

	if batchUpdate == nil {
		err = &app.NotFoundError{Message: "batch update with that id does not exist"}
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: batchUpdate,
	})

	return
}
