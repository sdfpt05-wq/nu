package firmwaredownload

import "azure.com/novek/nu_device_manager/models"

type IRepository interface {
	GetInSessionUpdate(updateID uint) (update *models.UpdateSession, err error)
	GetUpdateSession(device *models.Device) (update *models.UpdateSession, err error)
	CreateDownloadEvent(dEvent *models.DownloadEvent) error
	CreateUpdateSession(session *models.UpdateSession) error
	UpdateSession(session *models.UpdateSession) error
	DeleteUpdateSession(session *models.UpdateSession) error
	GetEvents(updateID *uint) (events []models.DownloadEvent, err error)
	GetUpdateSessionByID(ID uint) (sessiom *models.UpdateSession, err error)
	GetEventByID(updateID *uint) (*models.DownloadEvent, error)
	GetLatestEventsByIDs(updateIDs []uint) ([]*models.DownloadEvent, error)
}
