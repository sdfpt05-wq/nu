package organization_test

import (
	"testing"

	org "azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/interfaces/api/organization"
	orgMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/organization"
	"azure.com/novek/nu_device_manager/models"
	"github.com/stretchr/testify/assert"
)

func setUpService() (organization.IService, *orgMock.IRepository) {
	repo := new(orgMock.IRepository)
	service := org.NewService(repo)
	return service, repo
}

func TestService_FindByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m := setUpService()
		ID := uint(2)
		org := models.Organization{}
		m.On("FindByID", &ID).Return(&org, nil)
		res, err := service.FindByID(ID)
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_Find(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m := setUpService()
		URI := "https://www.random.com/"
		org := []models.Organization{}
		m.On("Find", &URI).Return(org, nil)
		res, err := service.Find(&URI)
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m := setUpService()
		ID := uint(2)
		name := "test name"
		URI := "https://www.random.com/"
		active := true
		orgReq := organization.UpdateOrganizationOpt{
			Name:   &name,
			URI:    &URI,
			Active: &active,
			ID:     ID,
		}
		org := models.Organization{
			Name:   *orgReq.Name,
			URI:    *orgReq.URI,
			Active: *orgReq.Active,
		}
		orgCheckName := models.Organization{
			Name:   *orgReq.Name,
			URI:    *orgReq.URI,
			Active: *orgReq.Active,
		}
		m.On("FindByID", &orgReq.ID).Return(&org, nil)
		m.On("FindBy", "name", org.Name).Return(&orgCheckName, nil)
		m.On("Update", &org).Return(&org, nil)

		res, err := service.Update(orgReq)
		assert.Nil(t, err)
		assert.NotNil(t, res)
		m.AssertExpectations(t)
	})
}

func TestService_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m := setUpService()
		commit := true
		orgReq := organization.CreateOrganizationReq{
			Name:   "test name",
			URI:    "https://www.random.com/",
			Active: true,
		}
		org := models.Organization{
			Name:   orgReq.Name,
			URI:    orgReq.URI,
			Active: orgReq.Active,
		}
		m.On("NameExist", org.Name).Return(nil)
		m.On("Create", &org).Return(&org, nil)
		res, err := service.Create(&orgReq, commit)
		assert.Nil(t, err)
		assert.NotNil(t, res)
		m.AssertExpectations(t)
	})
}
