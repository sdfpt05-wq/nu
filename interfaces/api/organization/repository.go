package organization

import "azure.com/novek/nu_device_manager/models"

type IRepository interface {
	Create(org *models.Organization) (*models.Organization, error)
	Update(org *models.Organization) (*models.Organization, error)
	FindByID(ID *uint) (*models.Organization, error)
	Find(uri *string) ([]models.Organization, error)
	NameExist(name string) (err error)
	FindBy(column, val string) (org *models.Organization, err error)
}
