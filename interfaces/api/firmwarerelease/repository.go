package firmwarerelease

import (
	"azure.com/novek/nu_device_manager/models"
)

type IRepository interface {
	ReleaseExists(req FindRelease) error
	FindList() ([]models.FirmwareRelease, error)
	CreateRelease(req *models.FirmwareRelease) error
	FindByID(ID *uint) (*models.FirmwareRelease, error)
	FindByVersion(version string) (*models.FirmwareRelease, error)
	Update(release *models.FirmwareRelease) (*models.FirmwareRelease, error)
	FindByTestReleaseID(testReleaseID uint) (*models.FirmwareRelease, error)
}
