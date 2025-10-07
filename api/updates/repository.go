package updates

import (
	"reflect"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/updates"
	_db "azure.com/novek/nu_device_manager/migrations/db"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/db"
	"github.com/sirupsen/logrus"
)

type Repository struct {
	DB db.DBInterface
}

func NewRepository(db db.DBInterface) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) GetBatchUpdateByID(ID uint) (*models.BatchUpdateSession, error) {
	var batchUpdate models.BatchUpdateSession
	q := models.BatchUpdateSession{
		Model: models.Model{ID: ID},
	}
	err := r.DB.Debug().Preload("TargetRelease").Preload("TargetedSession").
		Preload("TargetedSession.Organizations").Preload("UpdateSessions").First(&batchUpdate, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			err = &app.NotFoundError{Message: "update session with id not found"}
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	return &batchUpdate, err
}

func (r *Repository) GetBatchUpdateBySessionID(ID uint) ([]models.BatchUpdateSession, error) {
	var batchUpdate []models.BatchUpdateSession
	err := r.DB.Debug().Where("batch_update_id=?", ID).Find(&batchUpdate).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return batchUpdate, err
}

func (r *Repository) GetUpdateBySessionID(ID uint) ([]models.UpdateSession, error) {
	var update []models.UpdateSession
	q := models.UpdateSession{BatchUpdateSessionID: &ID}
	err := r.DB.Debug().Find(&update, q).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return update, err
}

func (r *Repository) DeleteUpdateDissociatedDevices(batchID uint, Ids []uint) (err error) {
	query := r.DB.Debug().Where("batch_update_id=?", batchID)
	query.Not("device_id in ?", Ids)
	err = query.Delete(models.UpdateSession{}).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_DELETE_ERR"}
		return
	}
	return
}

func (r *Repository) CreateTargetSession(tb *models.TargetedBatchUpdateSession) error {
	err := r.DB.Debug().Create(tb).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) DeleteTargetSession(tb *models.TargetedBatchUpdateSession) error {
	err := r.DB.Debug().Delete(tb).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_DELETE_ERR"}
	}
	return err
}

func (r *Repository) DeleteBatchUpdateSession(batchUpdate *models.BatchUpdateSession) error {
	err := r.DB.Debug().Delete(batchUpdate).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_DELETE_ERR"}
	}
	return err
}

func (r *Repository) CreateBatchUpdateSession(batchUpdate *models.BatchUpdateSession) error {
	err := r.DB.Debug().Create(batchUpdate).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) UpdateTargetSession(tb *models.TargetedBatchUpdateSession) error {
	err := r.DB.Debug().Model(tb).Updates(*tb).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) UpdateSession(session *models.UpdateSession) error {
	err := r.DB.Save(session).Error()
	// err := r.DB.Debug().Model(session).Updates(*session).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) CreateUpdateSessions(sessions []*models.UpdateSession) error {
	err := r.DB.Debug().Create(sessions).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) UpdateSessions(session []*models.UpdateSession) error {
	err := r.DB.Debug().Model(session).Updates(session).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) CleanTargetSession(batchUpdate *models.BatchUpdateSession) error {
	query := r.DB.Model(&models.BatchUpdateSession{})
	err := query.Debug().Where("targeted_session_id = ?", batchUpdate.TargetedSessionID).Update("targeted_session_id", nil).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_CLEAN_ERR"}
	}
	err = r.DB.Delete(batchUpdate.TargetedSession).Error()
	if err != nil {
		return &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return nil
}

func (r *Repository) TargetSessionOrganizationAssociation(ts *models.TargetedBatchUpdateSession, orgs []models.Organization) error {
	err := r.DB.Debug().Model(ts).Association("Organizations").Replace(&orgs)
	if err != nil {
		err = &app.ServerError{Message: "DB_ASSOCIATION_ERR"}
	}
	return err
}

func (r *Repository) UpdateBatchUpdateSession(session *models.BatchUpdateSession) error {
	err := r.DB.Debug().Model(session).Updates(*session).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) GetUpdateSessionByID(ID uint) (*models.UpdateSession, error) {
	var updateSession models.UpdateSession
	err := r.DB.Debug().Where("id=?", ID).Preload("TargetRelease").First(&updateSession).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return nil, &app.ServerError{Message: "update session not found"}
		}
		return &updateSession, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return &updateSession, nil
}

// GetBatchUpdateSessionStats gets a batch update session
func (r *Repository) GetBatchUpdateSessionStats(bus *models.BatchUpdateSession) (*models.BatchUpdateSession, error) {
	// update := models.BatchUpdateSession{}
	updatesQuery := r.DB.Debug().Model(&models.UpdateSession{}).Where("batch_update_id = ?", bus.ID)

	if bus.TargetedSession != nil {
		var deviceIds []uint
		updatesQuery.Pluck("device_id", &deviceIds)
		bus.TargetedSession.DeviceCount = int64(len(deviceIds))

		var completeDeviceIds []uint
		updatesQuery.Where("complete = true").Pluck("device_id", &completeDeviceIds)
		bus.TargetedSession.CompletedDeviceCount = int64(len(completeDeviceIds))
	}

	var updatesIncompleteCount int64
	updatesQuery.Where("complete", false).Count(&updatesIncompleteCount)
	bus.Completed = updatesIncompleteCount == 0

	err := updatesQuery.Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return nil, nil
		}

		return bus, &app.ServerError{Message: "DB_QUERY_ERR"}
	}
	return bus, nil
}

// GetBatchUpdateSessionStats gets a batch update session
func (r *Repository) GetBatchUpdateSessionStatsBulk(bus []models.BatchUpdateSession) ([]models.BatchUpdateSession, error) {
	if len(bus) == 0 {
		return bus, nil
	}
	// get stats in bulk using a scalable query
	updateIds := make([]uint, 0)
	for _, b := range bus {
		updateIds = append(updateIds, b.ID)
	}
	type UpdateSessionStats struct {
		BatchUpdateID  uint
		Complete       bool
		CompletedCount int64
		DeviceCount    int64
	}
	var stats []UpdateSessionStats

	err := r.DB.Debug().
		Model(&models.UpdateSession{}).
		Select("batch_update_id, count(*) filter (where complete) as completed_count, count(distinct device_id) as device_count, every(complete) as complete").
		Where("batch_update_id in (?)", updateIds).
		Group("batch_update_id").
		Scan(&stats).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return bus, nil
		}
		return bus, &app.ServerError{Message: "DB_QUERY_ERR"}
	}

	updateStatsByBatchUpdateId := map[uint]UpdateSessionStats{}
	for _, s := range stats {
		updateStatsByBatchUpdateId[s.BatchUpdateID] = s
	}

	// map stats to batch update sessions
	for _, b := range bus {
		if s, ok := updateStatsByBatchUpdateId[b.ID]; ok {
			if b.TargetedSession != nil {
				b.TargetedSession.DeviceCount = s.DeviceCount
				b.TargetedSession.CompletedDeviceCount = s.CompletedCount
			}
			b.Completed = s.Complete
		}
	}

	return bus, nil
}

func (r *Repository) GetBatchUpdateSessionsByFilters(filters *updates.GetBatchUpdateSessionFilters, filtersList []string) ([]models.BatchUpdateSession, error) {
	updates := []models.BatchUpdateSession{}
	q := r.DB.Debug().Order("scheduled_at desc").Preload("TargetRelease").Preload("TargetedSession").Preload("TargetedSession.Organizations")

	v := reflect.ValueOf(*filters)

	for i := 0; i < v.NumField(); i++ {
		val := v.Field(i).Interface()
		if val == nil || reflect.ValueOf(val).IsNil() {
			continue
		}

		q = q.Where(filtersList[i], val)
	}

	err := q.Find(&updates).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			err = nil
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
		return updates, err
	}
	return updates, nil
}

func (r *Repository) GetUpdateSessionsByFilters(filters *updates.GetUpdateSessionFilters, filtersList []string) ([]*models.UpdateSession, error) {
	updates := []*models.UpdateSession{}
	q := r.DB.Debug().Order("scheduled_at desc").Preload("Device").Preload("TargetRelease").Preload("Device.CurrentRelease")

	v := reflect.ValueOf(*filters)

	for i := 0; i < v.NumField(); i++ {
		val := v.Field(i).Interface()
		if val == nil || reflect.ValueOf(val).IsNil() {
			continue
		}

		logrus.Infof("Filter: %s", filtersList[i])
		if filtersList[i] == "tests_query" {
			var testIds []uint
			err := r.DB.Model(models.FirmwareRelease{}).
				Raw(`
					select us.id
					from firmware_releases fw
					inner join update_sessions us on (fw.id = us.target_release_id or fw.id = us.current_release_id)
					where is_test
				`).
				Scan(&testIds).
				Error()
			if err != nil {
				return nil, &app.ServerError{Message: "DB_QUERY_ERR"}
			}
			logrus.Infof("Test ids: %v", testIds)
			if *val.(*bool) {
				q = q.Where("id in (?)", testIds)
			} else {
				q = q.Where("id not in (?)", testIds)
			}
			continue
		}

		q = q.Where(filtersList[i], val)
	}

	err := q.Find(&updates).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			err = nil
		} else {
			err = &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	return updates, err
}

func (r *Repository) FilterCompletedUpdateSession(filter updates.FilterUpdateSession) (*models.UpdateSession, error) {
	currentUpdate := &models.UpdateSession{}
	q := models.UpdateSession{
		DeviceID:          filter.DeviceID,
		TargetReleaseID:   filter.ReleaseID,
		DownloadCompleted: true,
		Active:            true,
		Cancelled:         false,
		Complete:          false,
	}
	err := r.DB.Debug().Order("scheduled_at DESC").First(&currentUpdate, q).Error()
	if err != nil {
		if _db.IsRecordNotFoundError(err) {
			return currentUpdate, &app.NotFoundError{Message: "Device does not have a completed update"}
		} else {
			return currentUpdate, &app.ServerError{Message: "DB_QUERY_ERR"}
		}
	}
	return currentUpdate, err
}

func (r *Repository) CreateUpdateSession(session *models.UpdateSession) error {
	err := r.DB.Debug().Create(*session).Error()
	if err != nil {
		err = &app.ServerError{Message: "DB_SAVE_ERR"}
	}
	return err
}

func (r *Repository) GetUpdateSessionsByDeviceID(ID uint) ([]models.UpdateSession, error) {
	var updates []models.UpdateSession
	q := models.UpdateSession{
		DeviceID: ID,
	}
	if err := r.DB.Debug().Order("created_at ASC").Find(&updates, q).Error(); err != nil {
		logrus.WithError(err).Error("unable to find updates for device")
		return updates, err
	}
	return updates, nil
}
