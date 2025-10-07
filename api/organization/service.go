package organization

import (
	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/organization"
	"azure.com/novek/nu_device_manager/models"
)

type service struct {
	repository organization.IRepository
}

func NewService(orgRepository organization.IRepository) organization.IService {
	return service{
		repository: orgRepository,
	}
}

func (s service) Create(orgReq *organization.CreateOrganizationReq, commit bool) (*models.Organization, error) {
	var org *models.Organization
	if err := orgReq.OK(); err != nil {
		return org, err
	}
	org = &models.Organization{
		Name:   orgReq.Name,
		URI:    orgReq.URI,
		Active: orgReq.Active,
	}
	if err := s.repository.NameExist(org.Name); err != nil {
		return org, err
	}
	if commit {
		return s.repository.Create(org)
	}
	return org, nil
}

func (s service) Update(org organization.UpdateOrganizationOpt) (*models.Organization, error) {
	var orgztn *models.Organization
	organization, err := s.repository.FindByID(&org.ID)
	if err != nil {
		return orgztn, err
	}
	if org.Name != nil {
		orgCheckName, err := s.repository.FindBy("name", *org.Name)
		if err != nil {
			return orgztn, err
		} else if orgCheckName.Name != *org.Name {
			err = &app.ValidationError{Message: "Name already used"}
			return orgztn, err
		}
		organization.Name = *org.Name
	}
	if org.Active != nil {
		organization.Active = *org.Active
	}

	if org.Persist != nil {
		organization.Persist = *org.Persist
	}

	if org.URI != nil {
		organization.URI = *org.URI
	}

	return s.repository.Update(organization)
}

func (s service) FindByID(ID uint) (*models.Organization, error) {
	return s.repository.FindByID(&ID)
}

func (s service) Find(uri *string) ([]models.Organization, error) {
	return s.repository.Find(uri)
}
