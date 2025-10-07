package firmwaredownload_test

import (
	"testing"
	"time"

	fd "azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwaredownload"
	devMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/devices"
	fdMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/firmwaredownload"
	frMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/firmwarerelease"
	updateSvcMock "azure.com/novek/nu_device_manager/mocks/interfaces/api/updates"
	"azure.com/novek/nu_device_manager/models"
	"github.com/stretchr/testify/assert"
)

func setUpService() (firmwaredownload.IService, *fdMock.IRepository, *devMock.IRepository, *frMock.IRepository) {
	repo := new(devMock.IRepository)
	fdRepo := new(fdMock.IRepository)
	frRepo := new(frMock.IRepository)
	uSvc := new(updateSvcMock.IService)
	service := fd.NewService(fdRepo, repo, frRepo, uSvc)
	return service, fdRepo, repo, frRepo
}

func TestService_GetInSessionUpdate(t *testing.T) {
	s, fdRepo, _, _ := setUpService()
	updateID := uint(1)
	updateSession := &models.UpdateSession{
		Model: models.Model{ID: 1},
	}
	fdRepo.On("GetInSessionUpdate", updateID).Return(updateSession, nil)

	result, err := s.GetInSessionUpdate(updateID)

	assert.Nil(t, err)
	assert.Equal(t, updateSession, result)
	fdRepo.AssertExpectations(t)
}

func TestService_Check(t *testing.T) {
	// Given
	service, mockFwRepo, mockDeviceRepo, _ := setUpService()
	devUID := "ABC123"
	device := &models.Device{
		UID: devUID,
	}

	updateSession := &models.UpdateSession{
		Model: models.Model{ID: 1},
	}
	// When
	mockDeviceRepo.On("FindByUID", devUID).Return(device, nil)
	mockFwRepo.On("GetUpdateSession", device).Return(updateSession, nil)

	result, err := service.Check(devUID)

	// Then
	assert.NoError(t, err)
	assert.Equal(t, updateSession, result)
	mockDeviceRepo.AssertExpectations(t)
	mockFwRepo.AssertExpectations(t)
}

func TestService_GetEvents(t *testing.T) {
	service, mockFWRepo, _, _ := setUpService()
	expectedEvents := []models.DownloadEvent{
		{SessionID: 1, ChunkStart: 0, ChunkEnd: 100, ChunkSize: 100, Valid: true, Complete: true},
		{SessionID: 1, ChunkStart: 100, ChunkEnd: 200, ChunkSize: 100, Valid: true, Complete: true},
	}
	updateID := uint(1)
	mockFWRepo.On("GetEvents", &updateID).Return(expectedEvents, nil)

	events, err := service.GetEvents(&updateID)
	assert.Nil(t, err)
	assert.Equal(t, expectedEvents, events)

	mockFWRepo.AssertExpectations(t)
}

func TestService_ACKUpdate(t *testing.T) {
	s, fwRepository, _, _ := setUpService()
	now := time.Now().UTC()

	// mock update session
	update := &models.UpdateSession{
		Model:          models.Model{ID: 1},
		Acknowledged:   false,
		AcknowledgedAt: nil,
	}

	// mock fwRepository
	fwRepository.On("GetInSessionUpdate", update.ID).Return(update, nil)
	fwRepository.On("UpdateSession", update).Return(nil)

	// call ACKUpdate
	err := s.ACKUpdate(update.ID)

	// test assertions
	assert.Nil(t, err)
	assert.True(t, update.Acknowledged)
	assert.Equal(t, now.Truncate(time.Second), update.AcknowledgedAt.Truncate(time.Second))

	fwRepository.AssertExpectations(t)
}

func TestService_CompleteDownload(t *testing.T) {
	s, fwRepository, _, _ := setUpService()
	now := time.Now().UTC()

	// mock update session
	update := &models.UpdateSession{
		Model:          models.Model{ID: 1},
		Acknowledged:   false,
		AcknowledgedAt: nil,
	}

	// mock fwRepository
	fwRepository.On("GetInSessionUpdate", update.ID).Return(update, nil)
	fwRepository.On("UpdateSession", update).Return(nil)

	// call ACKUpdate
	err := s.CompleteDownload(update.ID)

	// test assertions
	assert.Nil(t, err)
	assert.True(t, update.DownloadCompleted)
	assert.Equal(t, now.Truncate(time.Second), update.DownloadCompletedAt.Truncate(time.Second))

	fwRepository.AssertExpectations(t)
}

func TestService_GetEventByID(t *testing.T) {
	s, fwRepo, _, _ := setUpService()
	downLoadEvent := models.DownloadEvent{}
	updateID := uint(1)
	fwRepo.On("GetEventByID", &updateID).Return(&downLoadEvent, nil)

	_, err := s.GetEventByID(&updateID)
	assert.Nil(t, err)
	fwRepo.AssertExpectations(t)
}

func TestCompleteFlash(t *testing.T) {
	// setup
	service, mockFWRepo, uSvc, frMockRepo := setUpService()
	updateID := uint(1)
	update := &models.UpdateSession{
		Model:            models.Model{ID: updateID},
		FlashCompleted:   false,
		FlashCompletedAt: nil,
		Complete:         false,
		TargetReleaseID:  uint(1),
	}

	release := models.FirmwareRelease{}
	mockFWRepo.On("GetInSessionUpdate", updateID).Return(update, nil)
	mockFWRepo.On("UpdateSession", update).Return(nil)
	frMockRepo.On("FindByID", &update.TargetReleaseID).Return(&release, nil)
	uSvc.On("UpdateTests", &release).Return(nil)
	// run
	err := service.CompleteFlash(updateID)
	// assert
	if err != nil {
		t.Errorf("Error was not expected: %s", err)
	}
	if !update.FlashCompleted {
		t.Errorf("FlashCompleted was expected to be true")
	}
	if update.FlashCompletedAt == nil {
		t.Errorf("FlashCompletedAt was expected to be set")
	}
	if !update.Complete {
		t.Errorf("Complete was expected to be true")
	}
	mockFWRepo.AssertExpectations(t)
}
