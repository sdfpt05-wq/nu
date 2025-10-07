package firmwarerelease

import (
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/api/request"
	"github.com/go-playground/validator/v10"
)

const (
	releaseFormVersionKey     string = "version"
	releaseFormTestVersionKey string = "test_version"
	releaseFormReleaseTypeKey string = "release_type"
	releaseFormTestDeviceKey  string = "test_device_uid"
	releaseFormFirmwareKey    string = "firmware"
)

type Handler struct {
	validate *validator.Validate
}

func NewHandler(v *validator.Validate) Handler {
	return Handler{validate: v}
}

func (h Handler) HandleFormFile(r *http.Request) (fhresp firmwarerelease.HandleFormRequest, err error) {
	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		return firmwarerelease.HandleFormRequest{}, err
	}
	// get version
	if v, ok := r.Form[releaseFormVersionKey]; ok {
		fhresp.CreateRelease.Version = v[0]
	} else {
		err = &app.ValidationError{Message: "Missing field <version>"}
		return
	}

	if v, ok := r.Form[releaseFormTestVersionKey]; ok {
		fhresp.CreateRelease.TestVersion = v[0]
	} else {
		err = &app.ValidationError{Message: "Missing field <test_version>"}
		return
	}

	if v, ok := r.Form[releaseFormTestDeviceKey]; ok {
		fhresp.CreateRelease.TestDeviceUID = v[0]
	} else {
		err = &app.ValidationError{Message: "Missing field <test_device_uid>"}
		return
	}

	if v, ok := r.Form[releaseFormReleaseTypeKey]; ok {
		fhresp.CreateRelease.ReleaseType = models.ReleaseType(v[0])
		if fhresp.CreateRelease.ReleaseType != models.MajorRelease &&
			fhresp.CreateRelease.ReleaseType != models.MinorRelease &&
			fhresp.CreateRelease.ReleaseType != models.PatchRelease {
			err = &app.ValidationError{Message: "Invalid release_type"}
			return
		}
	} else {
		err = &app.ValidationError{Message: "Missing field <version>"}
		return
	}
	// Get handler for filename, size and headers
	file, handler, err := r.FormFile(releaseFormFirmwareKey)
	if err != nil {
		err = &app.ValidationError{Message: "Error retrieving file"}
		return
	}
	fhresp.File = file
	fhresp.Handler = handler
	defer file.Close()
	return
}

func (h Handler) GetIDFromRequest(r *http.Request) (uint, error) {
	id, err := request.GetIDFromRequest(r)
	if err != nil {
		// ctx.Logger.Error(err)
		err = &app.ValidationError{Message: "INVALID_ID"}
		return id, err
	}
	return id, nil
}
