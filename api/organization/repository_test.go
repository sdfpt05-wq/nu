package organization_test

import (
	"testing"

	org "azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/models"
	mocks "dev.azure.com/novekio/novek-cloud/_git/common-go.git/mocks/pkg/db"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func setUpRepository() (org.Repository, *mocks.DBInterface) {
	dbMock := new(mocks.DBInterface)
	repo := org.NewRepository(dbMock)
	return *repo, dbMock
}

func mockOrg() models.Organization {
	return models.Organization{
		Model:   models.Model{},
		Name:    "Org1",
		URI:     "www.test.com/",
		Active:  true,
		Persist: true,
	}
}

func TestRepository_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		organization := mockOrg()
		m.On("Debug").Return(m)
		m.On("Create", &organization).Return(m)
		m.On("Error").Return(nil)
		resp, err := repo.Create(&organization)
		assert.Nil(t, err)
		assert.NotNil(t, resp)
		m.AssertExpectations(t)
	})
}

func TestRepository_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		organization := mockOrg()
		org := organization
		m.On("Debug").Return(m)
		m.On("Model", &org).Return(m)
		m.On("Updates", organization).Return(m)
		m.On("Error").Return(nil)
		resp, err := repo.Update(&organization)
		assert.Nil(t, err)
		assert.NotNil(t, resp)
		m.AssertExpectations(t)
	})
}

func TestRepository_FindByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(1)
		q := models.Organization{Model: models.Model{ID: ID}}
		m.On("Debug").Return(m)
		m.On("First", &models.Organization{}, q).Return(m)
		m.On("Error").Return(nil)
		resp, err := repo.FindByID(&ID)
		assert.Nil(t, err)
		assert.NotNil(t, resp)
		m.AssertExpectations(t)
	})
}

func TestRepository_Find(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		orgs := []models.Organization{}
		filter := models.Organization{}
		uri := "testURI"
		filter.URI = uri
		m.On("Debug").Return(m)
		m.On("Order", "created_at desc").Return(m)
		m.On("Find", &orgs, filter).Return(m)
		m.On("Error").Return(nil)

		resp, err := repo.Find(&uri)
		assert.Nil(t, err)
		assert.NotNil(t, resp)
		m.AssertExpectations(t)
	})
}

func TestRepository_FindBy(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		// orgs := *models.Organization{}
		col := "name"
		val := "test"
		m.On("Debug").Return(m)
		m.On("Where", "?=?", col, val).Return(m)
		m.On("First", &models.Organization{}).Return(m)
		m.On("Error").Return(nil)

		_, err := repo.FindBy(col, val)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestRepository_NameExist(t *testing.T) {
	t.Run("success - exist", func(t *testing.T) {
		repo, m := setUpRepository()
		name := "test"
		filter := models.Organization{Name: name}
		m.On("Debug").Return(m)
		m.On("First", &models.Organization{}, filter).Return(m)
		m.On("Error").Return(nil)
		err := repo.NameExist(name)
		assert.NotNil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("success - not exist", func(t *testing.T) {
		repo, m := setUpRepository()
		name := "test"
		filter := models.Organization{Name: name}
		m.On("Debug").Return(m)
		m.On("First", &models.Organization{}, filter).Return(m)
		m.On("Error").Return(errors.New("record not found"))
		err := repo.NameExist(name)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error - db", func(t *testing.T) {
		repo, m := setUpRepository()
		name := "test"
		filter := models.Organization{Name: name}
		m.On("Debug").Return(m)
		m.On("First", &models.Organization{}, filter).Return(m)
		m.On("Error").Return(errors.New("error"))
		err := repo.NameExist(name)
		assert.NotNil(t, err)
		m.AssertExpectations(t)
	})
}
