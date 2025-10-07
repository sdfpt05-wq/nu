package updates

import (
	"azure.com/novek/nu_device_manager/models"
)

type IService interface {
	SignUpdateSession(release *models.FirmwareRelease, update *models.UpdateSession, commit bool) (err error)
	CreateUpdate(updateReq *CreateUpdateReq, commit bool) (update *models.UpdateSession, err error)
	CreateBatchUpdate(updatesReq *CreateBatchUpdateReq) (batchUpdate *models.BatchUpdateSession, err error)
	UpdateSession(id uint, updateReq *UpdateSessionReq, commit bool) (update *models.UpdateSession, err error)
	UpdateBatchSession(id uint, updateReq *UpdateSessionReq) (batchUpdate *models.BatchUpdateSession, err error)
	RevertSession(id uint, revertReq *RevertUpdateReq, commit bool) (update *models.UpdateSession, err error)
	RevertBatchSession(id uint, revertReq *RevertUpdateReq) (batchUpdate *models.BatchUpdateSession, err error)
	GetUpdateSessionByID(id uint) (update *models.UpdateSession, err error)
	GetBatchUpdateSessionByID(id uint) (*models.BatchUpdateSession, error)
	GetUpdateSessions(filters *GetUpdateSessionFilters) ([]*models.UpdateSession, error)
	GetUpdateSessionsStats(updts []*models.UpdateSession) (updateStats []UpdateSessionStats, err error)
	GetBatchUpdateSessions(filters *GetBatchUpdateSessionFilters) ([]models.BatchUpdateSession, error)
	GetUpdateSessionsByDeviceID(ID uint) ([]models.UpdateSession, error)
	CreateUpdateSession(session *models.UpdateSession) error
}
