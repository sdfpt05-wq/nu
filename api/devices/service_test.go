package devices_test

import (
	"os"
	"strings"
	"testing"
	"time"

	dev "azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	devMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/devices"
	orgMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/organization"
	"azure.com/novek/nu_device_manager/models"
	"github.com/stretchr/testify/assert"
)

func setUpService() (devices.IService, *devMock.IRepository, *orgMock.IRepository) {
	repo := new(devMock.IRepository)
	orgRepo := new(orgMock.IRepository)
	// set env vars in order to have tests done
	_ = os.Setenv("DEVICES_VOLUME", ".")
	service := dev.NewService(repo, orgRepo)
	return service, repo, orgRepo
}

func TestService_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m, _ := setUpService()
		ID := uint(2)
		dev := models.Device{}
		m.On("FindByID", &ID).Return(&dev, nil)
		res, err := service.GetByID(ID)
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_Get(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m, _ := setUpService()
		orgID := uint(2)
		devs := []models.Device{}
		m.On("Find", &orgID).Return(devs, nil)
		res, err := service.Get(&orgID)
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_FindByUID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m, _ := setUpService()
		uid := "0228ff5b-a0c5-488c-a046-671883911714"
		uid = strings.ToUpper(uid)
		dev := models.Device{}
		m.On("FindByUID", uid).Return(&dev, nil)
		res, err := service.GetByUID(uid)
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m, om := setUpService()
		ID := uint(2)
		orgID := uint(1)
		releaseID := uint(23)
		active := true
		allowUpdates := true
		devReq := &devices.UpdateDeviceOpt{
			OrganizationID: &orgID,
			ReleaseID:      &releaseID,
			Active:         &active,
			AllowUpdates:   &allowUpdates,
			ID:             &ID,
		}
		dev := models.Device{}
		org := &models.Organization{}
		release := models.FirmwareRelease{}
		m.On("FindByID", devReq.ID).Return(&dev, nil)
		m.On("FindFirmWareReleaseByID", devReq.ReleaseID).Return(&release, nil)
		om.On("FindByID", devReq.OrganizationID).Return(org, nil)
		m.On("Update", &dev).Return(nil)
		res, err := service.Update(devReq)
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_FindAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m, _ := setUpService()
		devs := []models.Device{}
		m.On("FindAll").Return(devs, nil)
		res, err := service.FindAll()
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_CreateDeviceFileUpload(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m, _ := setUpService()
		file := &models.DeviceFileUpload{}
		m.On("CreateDeviceFileUpload", file).Return(nil)
		err := service.CreateDeviceFileUpload(file)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestService_FindDeviceMessages(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, m, _ := setUpService()
		eventExpire := time.Now()
		messages := []models.DeviceMessage{}
		m.On("FindDeviceMessages", eventExpire).Return(messages, nil)
		msgs, err := service.FindDeviceMessages(eventExpire)
		assert.Nil(t, err)
		assert.NotNil(t, msgs)
		m.AssertExpectations(t)
	})
}
