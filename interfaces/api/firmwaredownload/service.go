package firmwaredownload

import "azure.com/novek/nu_device_manager/models"

type IService interface {
	Check(devUID string) (update *models.UpdateSession, err error)
	GetBytes(updateID uint, hash *string) (data []byte, err error)
	GetChunkBytes(updateID uint, chunkData *ChunkData) ([]byte, error)
	GetEvents(updateID *uint) (events []models.DownloadEvent, err error)
	ACKUpdate(updateID uint) (err error)
	CompleteDownload(updateID uint) (err error)
	UpdateTests(release *models.FirmwareRelease) (err error)
	CompleteFlash(updateID uint) (err error)
	GetInSessionUpdate(updateID uint) (update *models.UpdateSession, err error)
	GetEventByID(updateID *uint) (*models.DownloadEvent, error)
}
