package devices

import (
	"strings"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/utils"
)

type CreateDeviceReq struct {
	UID            string `json:"uid" validate:"required"`
	Serial         string `json:"serial" validate:"required"`
	ReleaseID      *uint  `json:"release_id"`
	OrganizationID uint   `json:"organization_id" validate:"required"`
	Active         bool   `json:"active"`
	AllowUpdates   bool   `json:"allow_updates" validate:"required"`
	//@todo only for provisioning, Keys MUST not be shared over http(s)
	PrivateKey *string `json:"private_key"`
	PublicKey  *string `json:"public_key"`
}

// OK validates request body
func (r *CreateDeviceReq) OK() (err error) {
	err = utils.ValidateStruct(r)
	r.UID = strings.ToUpper(r.UID)
	if r.PrivateKey != nil || r.PublicKey != nil {
		if r.PrivateKey == nil || r.PublicKey == nil {
			err = &app.ValidationError{Message: "must provide both public and private key"}
		}
	}
	return
}

// UpdateDeviceOpt request body
// serial not supported here yet
type UpdateDeviceOpt struct {
	ID             *uint `json:"id"`
	OrganizationID *uint `json:"organization_id"`
	ReleaseID      *uint `json:"release_id"`
	Active         *bool `json:"active"`
	AllowUpdates   *bool `json:"allow_updates"`
}

// CreateManyDeviceReq request body
// Avoid using this because it does not support serial numbers
// @todo add nested field with serial and uuid {uuid:1234, serial:4321}
type CreateManyDeviceReq struct {
	UIDs           []string `json:"uids" validate:"required"`
	ReleaseID      *uint    `json:"release_id" `
	OrganizationID uint     `json:"organization_id" validate:"required"`
	Active         bool     `json:"active" validate:"required"`
	AllowUpdates   bool     `json:"allow_updates" validate:"required"`
}

// OK validates request body
func (r *CreateManyDeviceReq) OK() (err error) {
	err = utils.ValidateStruct(r)
	if err != nil {
		return err
	}

	if len(r.UIDs) <= 0 {
		err = &app.ValidationError{Message: "uids length must be > 0"}
	}
	return
}

// OK validates request body
func (r *UpdateDeviceOpt) OK() (err error) {
	err = utils.ValidateStruct(r)
	return
}

type GetParam struct {
	UID            string
	OrganizationID *uint
}
