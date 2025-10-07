package firmwaredownload

import (
	"time"

	"azure.com/novek/nu_device_manager/app"
	_db "azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
)

type Repository struct {
	DB db.DBInterface
}

func NewRepository(db db.DBInterface) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) GetInSessionUpdate(updateID uint) (update *models.UpdateSession, err error) {
	update = &models.UpdateSession{}
	now := time.Now().UTC()
	err = r.DB.Debug().Where(
		"active = ? and valid = ? and complete = ? and scheduled_at < ? and expires_at > ? and id = ?",
		true, true, false, now, now, updateID,
	).Order("scheduled_at desc").First(update).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			err = &app.ValidationError{Message: "invalid id or update"}
			update = nil
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	return update, err
}

// Check checks for available updates
func (r *Repository) GetUpdateSession(device *models.Device) (update *models.UpdateSession, err error) {
	now := time.Now().UTC()
	update = &models.UpdateSession{}
	err = r.DB.Debug().Where(
		"device_id = ? and scheduled_at < ? and expires_at > ? and complete = ? and download_completed = ?",
		device.ID,
		now,
		now,
		false,
		false,
	).Order("scheduled_at desc").First(update).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			update = nil
			err = nil
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
		return
	}

	return
}

func (r *Repository) CreateDownloadEvent(dEvent *models.DownloadEvent) error {
	resp := r.DB.Debug().Create(dEvent)
	err := resp.Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) CreateUpdateSession(session *models.UpdateSession) error {
	err := r.DB.Create(&session).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_CREATE_ERR"}
	}
	return err
}

func (r *Repository) UpdateSession(session *models.UpdateSession) error {
	err := r.DB.Debug().Model(session).Updates(*session).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_CREATE_ERR"}
	}
	return err
}

func (r *Repository) GetEvents(updateID *uint) ([]models.DownloadEvent, error) {
	var events []models.DownloadEvent
	var err error
	filter := models.DownloadEvent{}
	q := r.DB.Debug()
	if updateID != nil {
		filter.SessionID = *updateID
	} else {
		err = q.Find(&events, filter).Error()
	}
	if err != nil {
		err = &app.ServerError{Message: "DB_QUERY_ERR"}
	}

	return events, err
}

func (r *Repository) DeleteUpdateSession(session *models.UpdateSession) error {
	err := r.DB.Debug().Delete(session).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_DELETE_ERR"}
	}
	return err
}

func (r *Repository) GetUpdateSessionByID(ID uint) (*models.UpdateSession, error) {
	var session models.UpdateSession
	q := models.UpdateSession{
		Model: models.Model{
			ID: ID,
		},
	}
	err := r.DB.Debug().First(&session, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return &session, &app.NotFoundError{Message: "release with that id not found"}
		}
		return &session, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return &session, nil
}

func (r *Repository) GetEventByID(updateID *uint) (*models.DownloadEvent, error) {
	var event models.DownloadEvent
	q := models.DownloadEvent{
		SessionID: *updateID,
	}
	err := r.DB.Debug().Order("created_at DESC").First(&event, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return &event, &app.NotFoundError{Message: "event with that session id not found"}
		}
		return &event, &app.ServerError{Message: "DB_QUERY_ERR"}
	}

	return &event, err
}

func (r *Repository) GetLatestEventsByIDs(updateIDs []uint) ([]*models.DownloadEvent, error) {
	events := make([]*models.DownloadEvent, 0)
	// Get single latest event for each session
	var eventIds []uint
	err := r.DB.Debug().
		Table("download_events").
		Select("MAX(id) as id").
		Where("session_id IN (?)", updateIDs).
		Group("session_id").
		Scan(&eventIds).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return events, nil
		}
		return events, &app.ServerError{Message: "DB_QUERY_ERR"}
	}

	// Get events by ids
	err = r.DB.Debug().
		Where("id IN (?)", eventIds).
		Find(&events).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return events, nil
		}
		return events, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return events, err
}
