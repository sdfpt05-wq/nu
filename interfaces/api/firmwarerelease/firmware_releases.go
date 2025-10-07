package firmwarerelease

import (
	"mime/multipart"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/utils"
	"github.com/hashicorp/go-version"
	log "github.com/sirupsen/logrus"
)

// FindRelease req
type FindRelease struct {
	Version string
	Path    string
	OrderBy string
}

type HandleFormRequest struct {
	File          multipart.File
	Handler       *multipart.FileHeader
	CreateRelease CreateReleaseReq
}

// CreateReleaseReq req
type CreateReleaseReq struct {
	Version       string             `json:"version" validate:"required"`
	Path          string             `json:"path" validate:"required"`
	ReleaseType   models.ReleaseType `json:"release_type" validate:"required"`
	TestVersion   string             `json:"test_version" validate:"required"`
	TestPath      string             `json:"test_path" validate:"required"`
	TestDeviceUID string             `json:"test_device_uid" validate:"required"`
	TestDeviceID  *uint
}

// OK validates
func (r *CreateReleaseReq) OK() (err error) {
	err = utils.ValidateStruct(r)
	if err != nil {
		return
	}
	v, err := version.NewVersion(r.Version)
	if err != nil {
		log.Error(err)
		err = &app.ValidationError{Message: "Invalid version string"}
		return
	}
	r.Version = v.String()

	tv, err := version.NewVersion(r.TestVersion)
	if err != nil {
		log.Error(err)
		err = &app.ValidationError{Message: "Invalid test version string"}
		return
	}
	r.TestVersion = tv.String()

	if !tv.GreaterThan(v) {
		err = &app.ValidationError{Message: "Test version must be higher than version"}
		return
	}

	return
}
