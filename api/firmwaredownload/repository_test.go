package firmwaredownload_test

import (
	"testing"
	"time"

	"azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/models"
	"bou.ke/monkey"
	mocks "dev.azure.com/novekio/novek-cloud/_git/common-go.git/mocks/pkg/db"
	"github.com/stretchr/testify/assert"
)

func setUpRepository() (firmwaredownload.Repository, *mocks.DBInterface) {
	dbMock := new(mocks.DBInterface)
	repo := firmwaredownload.NewRepository(dbMock)
	return *repo, dbMock
}

func TestRepository_GetInSessionUpdate(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		updateID := uint(7)
		monkey.Patch(time.Now, func() time.Time {
			return time.Date(2009, 11, 17, 20, 34, 58, 651387237, time.UTC)
		})
		now := time.Now()
		update := &models.UpdateSession{}
		filters := models.UpdateSession{
			Model: models.Model{
				ID: updateID,
			},
			Active:      true,
			Valid:       true,
			Complete:    false,
			ScheduledAt: now,
			ExpiresAt:   now,
		}
		m.On("Debug").Return(m)
		m.On("Where", "active = ? and valid = ? and complete = ? and scheduled_at < ? and expires_at > ? and id = ?", filters.Active,
			filters.Valid, filters.Complete, filters.ScheduledAt, filters.ExpiresAt, filters.ID).Return(m)
		m.On("Order", "scheduled_at desc").Return(m)
		m.On("First", update).Return(m)
		m.On("Error").Return(nil)
		res, err := repo.GetInSessionUpdate(updateID)
		assert.NotNil(t, res)
		assert.Nil(t, err)
		m.AssertExpectations(t)
	})
}

func TestRepository_DeleteUpdateSession(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		session := &models.UpdateSession{}
		m.On("Debug").Return(m)
		m.On("Delete", session).Return(m)
		m.On("Error").Return(nil)
		err := repo.DeleteUpdateSession(session)
		assert.Nil(t, err)
	})
}

func TestRepository_GetUpdateSessionByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		ID := uint(1)
		q := models.UpdateSession{
			Model: models.Model{
				ID: ID,
			},
		}
		session := &models.UpdateSession{}
		m.On("Debug").Return(m)
		m.On("First", session, q).Return(m)
		m.On("Error").Return(nil)
		resp, err := repo.GetUpdateSessionByID(ID)
		assert.NotNil(t, resp)
		assert.Nil(t, err)
	})
}

func TestRepository_GetEventByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		updateID := uint(1)
		event := &models.DownloadEvent{}
		q := models.DownloadEvent{SessionID: updateID}
		m.On("Debug").Return(m)
		m.On("Order", "created_at DESC").Return(m)
		m.On("First", event, q).Return(m)
		m.On("Error").Return(nil)
		resp, err := repo.GetEventByID(&updateID)
		assert.NotNil(t, resp)
		assert.Nil(t, err)
	})
}

func TestRepository_GetEvents(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, m := setUpRepository()
		var events []models.DownloadEvent
		filter := models.DownloadEvent{}
		m.On("Debug").Return(m)
		m.On("Find", &events, filter).Return(m)
		m.On("Error").Return(nil)
		resp, err := repo.GetEvents(nil)
		assert.Equal(t, events, resp)
		assert.Nil(t, err)
	})
}
