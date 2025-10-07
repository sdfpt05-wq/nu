package firmwareupload

import (
	"net/url"

	"azure.com/novek/nu_device_manager/models"
	"github.com/hashicorp/go-version"
	log "github.com/sirupsen/logrus"
)

// FirmwareUploadOpt opt
type FirmwareUploadOpt struct {
	URL         string
	FilePath    string
	APIToken    string
	Version     string
	ReleaseType models.ReleaseType
}

// OK validates
func (r *FirmwareUploadOpt) OK() (err error) {
	v, err := version.NewVersion(r.Version)
	if err != nil {
		log.Error("Invalid version string")
		return
	}
	r.Version = v.String()
	_, err = url.ParseRequestURI(r.URL)
	if err != nil {
		log.Error("Error parsing URL")
	}
	return
}
