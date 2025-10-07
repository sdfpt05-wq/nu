package organization

import (
	"net/url"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/utils"
	log "github.com/sirupsen/logrus"
)

// CreateOrganizationReq request body
type CreateOrganizationReq struct {
	Name   string `json:"name" validate:"required"`
	URI    string `json:"uri" validate:"required"`
	Active bool   `json:"active" validate:"required"`
}

// UpdateOrganizationOpt request body
type UpdateOrganizationOpt struct {
	ID      uint    `json:"id"`
	Name    *string `json:"name"`
	Active  *bool   `json:"active"`
	Persist *bool   `json:"persist"`
	URI     *string `json:"uri"`
}

func (req *CreateOrganizationReq) OK() (err error) {
	err = utils.ValidateStruct(req)
	if err != nil {
		return
	}
	_, err = url.ParseRequestURI(req.URI)
	if err != nil {
		log.Error(err)
		err = &app.ValidationError{Message: err.Error()}
	}
	return
}
