package updates

import "azure.com/novek/nu_device_manager/models"

type IRepository interface {
	GetBatchUpdateByID(ID uint) (*models.BatchUpdateSession, error)
	GetBatchUpdateBySessionID(ID uint) ([]models.BatchUpdateSession, error)
	GetUpdateBySessionID(ID uint) ([]models.UpdateSession, error)
	DeleteUpdateDissociatedDevices(batchID uint, Ids []uint) error
	CreateTargetSession(tb *models.TargetedBatchUpdateSession) error
	DeleteTargetSession(tb *models.TargetedBatchUpdateSession) error
	UpdateTargetSession(tb *models.TargetedBatchUpdateSession) error
	UpdateSession(session *models.UpdateSession) error
	CleanTargetSession(batchUpdate *models.BatchUpdateSession) error
	TargetSessionOrganizationAssociation(ts *models.TargetedBatchUpdateSession, orgs []models.Organization) error
	UpdateBatchUpdateSession(session *models.BatchUpdateSession) error
	UpdateSessions(session []*models.UpdateSession) error
	CreateUpdateSessions(session []*models.UpdateSession) error
	GetUpdateSessionByID(ID uint) (*models.UpdateSession, error)
	CreateBatchUpdateSession(batchUpdate *models.BatchUpdateSession) error
	DeleteBatchUpdateSession(batchUpdate *models.BatchUpdateSession) error
	GetBatchUpdateSessionStats(bus *models.BatchUpdateSession) (*models.BatchUpdateSession, error)
	GetBatchUpdateSessionStatsBulk(bus []models.BatchUpdateSession) ([]models.BatchUpdateSession, error)
	GetBatchUpdateSessionsByFilters(filters *GetBatchUpdateSessionFilters, filtersList []string) ([]models.BatchUpdateSession, error)
	GetUpdateSessionsByFilters(filters *GetUpdateSessionFilters, filtersList []string) ([]*models.UpdateSession, error)
	FilterCompletedUpdateSession(filter FilterUpdateSession) (*models.UpdateSession, error)
	CreateUpdateSession(session *models.UpdateSession) error
	GetUpdateSessionsByDeviceID(ID uint) ([]models.UpdateSession, error)
}
