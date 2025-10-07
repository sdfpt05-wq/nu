package organization

import (
	"azure.com/novek/nu_device_manager/models"
)

type IService interface {
	Create(orgReq *CreateOrganizationReq, commit bool) (*models.Organization, error)
	Update(org UpdateOrganizationOpt) (*models.Organization, error)
	FindByID(uuid uint) (*models.Organization, error)
	Find(uri *string) ([]models.Organization, error)
}
