package firmwarerelease

import (
	"azure.com/novek/nu_device_manager/models"
)

type IService interface {
	CreateReleaseFromForm(req HandleFormRequest) (release *models.FirmwareRelease, err error)
	CreateRelease(req *CreateReleaseReq) (release *models.FirmwareRelease, err error)
	GetFirmwareReleases() (releases []models.FirmwareRelease, err error)
}
