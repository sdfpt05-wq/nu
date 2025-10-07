package devices_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/app"
	dev "azure.com/novek/nu_device_manager/interfaces/api/devices"
	devSvcMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/models"
	"github.com/stretchr/testify/assert"
)

func setupController() (devices.Controller, *devSvcMock.IHandler, *devSvcMock.IService) {
	serviceMck := new(devSvcMock.IService)
	handler := new(devSvcMock.IHandler)
	c := devices.NewController(handler, serviceMck)
	return c, handler, serviceMck
}

func TestControllerCreate(t *testing.T) {
	// Setup

	controller, handler, service := setupController()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/devices", nil)
	ctx := &app.Context{}
	devBody := dev.CreateDeviceReq{
		UID:            "TEST-UID",
		Serial:         "test-serial",
		ReleaseID:      nil,
		OrganizationID: 1,
		Active:         false,
		AllowUpdates:   true,
		PrivateKey:     nil,
		PublicKey:      nil,
	}
	dev := &models.Device{
		Model:            models.Model{},
		UID:              "TEST-UID",
		Serial:           nil,
		Organization:     nil,
		OrganizationID:   1,
		CurrentRelease:   nil,
		CurrentReleaseID: nil,
		Active:           false,
		FilesPath:        "",
		AllowUpdates:     true,
	}
	// mocks
	handler.On("Create", ctx, r).Return(devBody, nil)
	service.On("Create", &devBody, true).Return(dev, nil)
	// Test
	err := controller.Create(ctx, w, r)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestControllerCreateMany(t *testing.T) {
	// Setup
	controller := &devices.Controller{}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/devices", nil)
	ctx := &app.Context{}

	// Test
	err := controller.CreateMany(ctx, w, r)

	// Assertions
	assert.Equal(t, &app.ValidationError{Message: "API not supported yet for lack of serial"}, err)
}

func TestController_Update(t *testing.T) {
	// Setup

	controller, handler, service := setupController()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("PUT", "/devices", nil)
	ctx := &app.Context{}
	ID := uint(1)
	allowUpdates := true
	active := true
	devBody := dev.UpdateDeviceOpt{
		ID:             &ID,
		ReleaseID:      nil,
		OrganizationID: &ID,
		Active:         &active,
		AllowUpdates:   &allowUpdates,
	}
	dev := &models.Device{
		Model:            models.Model{},
		UID:              "TEST-UID",
		Serial:           nil,
		Organization:     nil,
		OrganizationID:   1,
		CurrentRelease:   nil,
		CurrentReleaseID: nil,
		Active:           false,
		FilesPath:        "",
		AllowUpdates:     true,
	}
	// mocks
	handler.On("Update", ctx, r).Return(devBody, nil)
	service.On("Update", &devBody).Return(dev, nil)
	// Test
	err := controller.Update(ctx, w, r)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestController_GetByID(t *testing.T) {
	// Setup

	controller, handler, service := setupController()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/devices", nil)
	ctx := &app.Context{}
	ID := uint(1)
	dev := &models.Device{
		Model:            models.Model{},
		UID:              "TEST-UID",
		Serial:           nil,
		Organization:     nil,
		OrganizationID:   1,
		CurrentRelease:   nil,
		CurrentReleaseID: nil,
		Active:           false,
		FilesPath:        "",
		AllowUpdates:     true,
	}
	// mocks
	handler.On("GetID", r).Return(ID, nil)
	service.On("GetByID", ID).Return(dev, nil)
	// Test
	err := controller.GetByID(ctx, w, r)

	// Assertions
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestController_Get(t *testing.T) {
	// Setup
	controller, handler, service := setupController()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/devices", nil)
	ctx := &app.Context{}
	t.Run("success", func(t *testing.T) {
		ID := uint(1)
		param := dev.GetParam{
			OrganizationID: &ID,
		}

		dev := []models.Device{
			{
				Model:            models.Model{},
				UID:              "TEST-UID",
				Serial:           nil,
				Organization:     nil,
				OrganizationID:   1,
				CurrentRelease:   nil,
				CurrentReleaseID: nil,
				Active:           false,
				FilesPath:        "",
				AllowUpdates:     true,
			},
		}
		// mocks
		handler.On("Get", ctx, r).Return(param, nil)
		service.On("Get", &ID).Return(dev, nil)
		// Test
		err := controller.Get(ctx, w, r)

		// Assertions
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, w.Code)
	})
	t.Run("success with uid", func(t *testing.T) {
		ID := uint(1)
		param := dev.GetParam{
			UID:            "TEST-UID",
			OrganizationID: &ID,
		}

		dev := []models.Device{
			{
				Model:            models.Model{},
				UID:              "TEST-UID",
				Serial:           nil,
				Organization:     nil,
				OrganizationID:   1,
				CurrentRelease:   nil,
				CurrentReleaseID: nil,
				Active:           false,
				FilesPath:        "",
				AllowUpdates:     true,
			},
		}
		// mocks
		handler.On("Get", ctx, r).Return(param, nil)
		service.On("GetByUID", param.UID).Return(dev, nil)
		// Test
		err := controller.Get(ctx, w, r)

		// Assertions
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, w.Code)
	})
}
