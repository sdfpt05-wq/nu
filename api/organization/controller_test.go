package organization_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/app"
	org "azure.com/novek/nu_device_manager/interfaces/api/organization"
	orgMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/organization"
	"azure.com/novek/nu_device_manager/models"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func setupController() (organization.Controller, *orgMock.IHandler, *orgMock.IService) {
	serviceMck := new(orgMock.IService)
	handler := new(orgMock.IHandler)
	c := organization.NewController(handler, serviceMck)
	return c, handler, serviceMck
}

func TestController_Create(t *testing.T) {
	// Setup
	t.Run("success", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/devices", nil)
		ctx := &app.Context{}
		orgReq := org.CreateOrganizationReq{
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		org := &models.Organization{
			Model: models.Model{
				ID: 1,
			},
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		// mocks
		handler.On("Create", ctx, r).Return(&orgReq, nil)
		service.On("Create", &orgReq, true).Return(org, nil)
		// Test
		err := controller.Create(ctx, w, r)

		// Assertions
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error_handler", func(t *testing.T) {
		controller, handler, _ := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/devices", nil)
		ctx := &app.Context{}
		orgReq := org.CreateOrganizationReq{
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}

		// mocks
		handler.On("Create", ctx, r).Return(&orgReq, errors.New("error"))
		// Test
		err := controller.Create(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})
	t.Run("error service", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/devices", nil)
		ctx := &app.Context{}
		orgReq := org.CreateOrganizationReq{
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		org := &models.Organization{
			Model: models.Model{
				ID: 1,
			},
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		// mocks
		handler.On("Create", ctx, r).Return(&orgReq, nil)
		service.On("Create", &orgReq, true).Return(org, errors.New("error"))
		// Test
		err := controller.Create(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})
}

func TestController_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("PUT", "/devices", nil)
		ctx := &app.Context{}
		name := "test"
		uri := "http://link.com"
		active := true
		orgReq := org.UpdateOrganizationOpt{
			ID:     1,
			Name:   &name,
			URI:    &uri,
			Active: &active,
		}
		org := &models.Organization{
			Model: models.Model{
				ID: 1,
			},
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		// mocks
		handler.On("Update", ctx, r).Return(&orgReq, nil)
		service.On("Update", orgReq).Return(org, nil)
		// Test
		err := controller.Update(ctx, w, r)

		// Assertions
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error_handler", func(t *testing.T) {
		controller, handler, _ := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("PUT", "/devices", nil)
		ctx := &app.Context{}
		name := "test"
		uri := "http://link.com"
		active := true
		orgReq := org.UpdateOrganizationOpt{
			ID:     1,
			Name:   &name,
			URI:    &uri,
			Active: &active,
		}

		// mocks
		handler.On("Update", ctx, r).Return(&orgReq, errors.New("error"))

		// Test
		err := controller.Update(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})

	t.Run("success", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("PUT", "/devices", nil)
		ctx := &app.Context{}
		name := "test"
		uri := "http://link.com"
		active := true
		orgReq := org.UpdateOrganizationOpt{
			ID:     1,
			Name:   &name,
			URI:    &uri,
			Active: &active,
		}
		org := &models.Organization{
			Model: models.Model{
				ID: 1,
			},
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		// mocks
		handler.On("Update", ctx, r).Return(&orgReq, nil)
		service.On("Update", orgReq).Return(org, errors.New("error"))
		// Test
		err := controller.Update(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})
}

func TestController_Get(t *testing.T) {
	// Setup
	t.Run("success", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/devices", nil)
		ctx := &app.Context{}
		uri := "http://link.com"

		org := []models.Organization{
			{
				Model: models.Model{
					ID: 1,
				},
				Name:   "test",
				URI:    "http://link.com",
				Active: true,
			},
		}
		// mocks
		handler.On("GetURI", r).Return(&uri)
		service.On("Find", &uri).Return(org, nil)
		// Test
		err := controller.Get(ctx, w, r)

		// Assertions
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error service", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/devices", nil)
		ctx := &app.Context{}
		uri := "http://link.com"

		org := []models.Organization{
			{
				Model: models.Model{
					ID: 1,
				},
				Name:   "test",
				URI:    "http://link.com",
				Active: true,
			},
		}
		// mocks
		handler.On("GetURI", r).Return(&uri)
		service.On("Find", &uri).Return(org, errors.New("error"))
		// Test
		err := controller.Get(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})
}

func TestController_GetByID(t *testing.T) {
	// Setup
	t.Run("success", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/devices", nil)
		ctx := &app.Context{}
		ID := uint(1)

		org := models.Organization{
			Model: models.Model{
				ID: 1,
			},
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		// mocks
		handler.On("GetID", r).Return(ID, nil)
		service.On("FindByID", ID).Return(&org, nil)
		// Test
		err := controller.GetByID(ctx, w, r)

		// Assertions
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error handler", func(t *testing.T) {
		controller, handler, _ := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/devices", nil)
		ctx := &app.Context{}
		ID := uint(1)

		// mocks
		handler.On("GetID", r).Return(ID, errors.New("error"))
		// Test
		err := controller.GetByID(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})

	t.Run("error service", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/devices", nil)
		ctx := &app.Context{}
		ID := uint(1)

		org := models.Organization{
			Model: models.Model{
				ID: 1,
			},
			Name:   "test",
			URI:    "http://link.com",
			Active: true,
		}
		// mocks
		handler.On("GetID", r).Return(ID, nil)
		service.On("FindByID", ID).Return(&org, errors.New("error"))
		// Test
		err := controller.GetByID(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})

	t.Run("error organization nil", func(t *testing.T) {
		controller, handler, service := setupController()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/devices", nil)
		ctx := &app.Context{}
		ID := uint(1)

		// mocks
		handler.On("GetID", r).Return(ID, nil)
		service.On("FindByID", ID).Return(nil, nil)
		// Test
		err := controller.GetByID(ctx, w, r)

		// Assertions
		assert.Error(t, err)
	})
}
