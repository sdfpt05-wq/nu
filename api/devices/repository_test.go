package devices_test

import (
	"strings"
	"testing"

	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/models"
	mocks "dev.azure.com/novekio/novek-cloud/_git/common-go.git/mocks/pkg/db"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setUpRepository() (devices.Repository, *mocks.DBInterface) {
	dbMock := new(mocks.DBInterface)
	repo := devices.NewRepository(dbMock)
	return *repo, dbMock
}

func mockDevice() models.Device {
	serial := "testSerial"
	curr_RealeaseID := uint(12)
	orgID := uint(1)
	return models.Device{
		Active:           true,
		FilesPath:        "",
		Serial:           &serial,
		CurrentReleaseID: &curr_RealeaseID,
		OrganizationID:   orgID,
	}
}

func mockDevices(device models.Device) []models.Device {
	var devs []models.Device
	return append(devs, device)
}

func TestRepository_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		dev := mockDevice()
		m.On("Debug").Return(m)
		m.On("Create", &dev).Return(m)
		m.On("Error").Return(nil)
		err := repo.Create(&dev)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error", func(t *testing.T) {
		repo, m := setUpRepository()
		dev := mockDevice()
		m.On("Debug").Return(m)
		m.On("Create", &dev).Return(m)
		m.On("Error").Return(errors.New("error"))
		err := repo.Create(&dev)
		assert.NotNil(t, err)
		m.AssertExpectations(t)
	})
}

func TestRepository_CreateMany(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		devs := mockDevices(mockDevice())
		m.On("Debug").Return(m)
		m.On("Create", &devs).Return(m)
		m.On("Error").Return(nil)
		err := repo.CreateMany(devs)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error", func(t *testing.T) {
		repo, m := setUpRepository()
		devs := mockDevices(mockDevice())
		m.On("Debug").Return(m)
		m.On("Create", &devs).Return(m)
		m.On("Error").Return(errors.New("error"))
		err := repo.CreateMany(devs)
		assert.NotNil(t, err)
		m.AssertExpectations(t)
	})
}

func TestRepository_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		dev := mockDevice()
		m.On("Debug").Return(m)
		m.On("Delete", &dev).Return(m)
		m.On("Error").Return(nil)
		err := repo.Delete(&dev)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error", func(t *testing.T) {
		repo, m := setUpRepository()
		dev := mockDevice()
		m.On("Debug").Return(m)
		m.On("Delete", &dev).Return(m)
		m.On("Error").Return(errors.New("error"))
		err := repo.Delete(&dev)
		assert.NotNil(t, err)
		m.AssertExpectations(t)
	})
}

func TestRepository_FindFirmWareReleaseByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		releaseID := uint(8)
		q := models.FirmwareRelease{
			Model: models.Model{
				ID: releaseID,
			},
		}
		m.On("Debug").Return(m)
		m.On("First", mock.AnythingOfType("*models.FirmwareRelease"), q).Return(m)
		m.On("Error").Return(nil)
		_, err := repo.FindFirmWareReleaseByID(&releaseID)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error not found", func(t *testing.T) {
		repo, m := setUpRepository()
		releaseID := uint(8)
		q := models.FirmwareRelease{
			Model: models.Model{
				ID: releaseID,
			},
		}
		m.On("Debug").Return(m)
		m.On("First", mock.AnythingOfType("*models.FirmwareRelease"), q).Return(m)
		m.On("Error").Return(errors.New("record not found"))
		_, err := repo.FindFirmWareReleaseByID(&releaseID)
		assert.NotNil(t, err)
		assert.Equal(t, "release with that id not found", err.Error())
		m.AssertExpectations(t)
	})
	t.Run("error - db", func(t *testing.T) {
		repo, m := setUpRepository()
		releaseID := uint(8)
		q := models.FirmwareRelease{
			Model: models.Model{
				ID: releaseID,
			},
		}
		m.On("Debug").Return(m)
		m.On("First", mock.AnythingOfType("*models.FirmwareRelease"), q).Return(m)
		m.On("Error").Return(errors.New("some error"))
		_, err := repo.FindFirmWareReleaseByID(&releaseID)
		assert.NotNil(t, err)
		assert.Equal(t, "DB_QUERY_ERR", err.Error())
		m.AssertExpectations(t)
	})
}

func TestRepository_SerialExist(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		serial := "testSerial"
		q := models.Device{Serial: &serial}
		m.On("Debug").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(errors.New("record not found"))
		err := repo.SerialExist(&serial)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error-exists", func(t *testing.T) {
		repo, m := setUpRepository()
		serial := "testSerial"
		q := models.Device{Serial: &serial}
		m.On("Debug").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(nil)
		err := repo.SerialExist(&serial)
		assert.NotNil(t, err)
		assert.Equal(t, "Serial already exists", err.Error())
		m.AssertExpectations(t)
	})
	t.Run("error-db", func(t *testing.T) {
		repo, m := setUpRepository()
		serial := "testSerial"
		q := models.Device{Serial: &serial}
		m.On("Debug").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(errors.New("error"))
		err := repo.SerialExist(&serial)
		assert.NotNil(t, err)
		assert.Equal(t, "DB_QUERY_ERR", err.Error())
		m.AssertExpectations(t)
	})
}

func TestRepository_FindByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(8)
		q := models.Device{
			Model: models.Model{
				ID: ID,
			},
		}
		m.On("Debug").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(nil)
		_, err := repo.FindByID(&ID)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error - not found", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(8)
		q := models.Device{
			Model: models.Model{
				ID: ID,
			},
		}
		m.On("Debug").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(errors.New("record not found"))
		_, err := repo.FindByID(&ID)
		assert.NotNil(t, err)
		assert.Equal(t, "device with that id not found", err.Error())
		m.AssertExpectations(t)
	})
	t.Run("error - db", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(8)
		q := models.Device{
			Model: models.Model{
				ID: ID,
			},
		}
		m.On("Debug").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(errors.New("some error"))
		_, err := repo.FindByID(&ID)
		assert.NotNil(t, err)
		assert.Equal(t, "DB_QUERY_ERR", err.Error())
		m.AssertExpectations(t)
	})
}

func TestRepository_FindByUID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		uid := strings.ToUpper("190e7b92-02c3-41ac-b85b-f3e15aa59536")
		q := models.Device{UID: uid}
		m.On("Debug").Return(m)
		m.On("Preload", "CurrentRelease").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(nil)
		_, err := repo.FindByUID(uid)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error-not found", func(t *testing.T) {
		repo, m := setUpRepository()
		uid := strings.ToUpper("190e7b92-02c3-41ac-b85b-f3e15aa59536")
		err := errors.New("record not found")
		q := models.Device{UID: uid}
		m.On("Debug").Return(m)
		m.On("Preload", "CurrentRelease").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(err)
		_, err = repo.FindByUID(uid)
		assert.NotNil(t, err)
		assert.Equal(t, "device with that uid not found", err.Error())
		m.AssertExpectations(t)
	})
	t.Run("error - db", func(t *testing.T) {
		repo, m := setUpRepository()
		uid := strings.ToUpper("190e7b92-02c3-41ac-b85b-f3e15aa59536")
		err := errors.New("error")
		q := models.Device{UID: uid}
		m.On("Debug").Return(m)
		m.On("Preload", "CurrentRelease").Return(m)
		m.On("First", &models.Device{}, q).Return(m)
		m.On("Error").Return(err)
		_, err = repo.FindByUID(uid)
		assert.NotNil(t, err)
		assert.Equal(t, "DB_QUERY_ERR", err.Error())
		m.AssertExpectations(t)
	})
}

func TestRepository_Find(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(2)
		filter := models.Device{}
		filter.OrganizationID = ID
		m.On("Debug").Return(m)
		m.On("Order", "active desc, updated_at desc").Return(m)
		m.On("Preload", "CurrentRelease").Return(m)
		m.On("Preload", "Organization").Return(m)
		m.On("Find", mock.AnythingOfType("*[]models.Device"), filter).Return(m)
		m.On("Error").Return(nil)
		_, err := repo.Find(&ID)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(2)
		filter := models.Device{}
		filter.OrganizationID = ID
		err := errors.New("record not found")
		m.On("Debug").Return(m)
		m.On("Order", "active desc, updated_at desc").Return(m)
		m.On("Preload", "CurrentRelease").Return(m)
		m.On("Preload", "Organization").Return(m)
		m.On("Find", mock.AnythingOfType("*[]models.Device"), filter).Return(m)
		m.On("Error").Return(err)
		_, err = repo.Find(&ID)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
	t.Run("error-db", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(2)
		filter := models.Device{}
		filter.OrganizationID = ID
		err := errors.New("error")
		m.On("Debug").Return(m)
		m.On("Order", "active desc, updated_at desc").Return(m)
		m.On("Preload", "CurrentRelease").Return(m)
		m.On("Preload", "Organization").Return(m)
		m.On("Find", mock.AnythingOfType("*[]models.Device"), filter).Return(m)
		m.On("Error").Return(err)
		_, err = repo.Find(&ID)
		assert.NotNil(t, err)
		assert.Equal(t, "DB_QUERY_ERR", err.Error())
		m.AssertExpectations(t)
	})
}
