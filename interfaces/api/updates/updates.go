package updates

import (
	"fmt"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/utils"
	"github.com/hashicorp/go-version"
)

// CreateUpdateReq request body
type CreateUpdateReq struct {
	DeviceUID   string    `json:"device_uid" validate:"required"`
	ScheduledAt time.Time `json:"scheduled_at" validate:"required"`
	ExpiresAt   time.Time `json:"expires_at" validate:"required"`
	ReleaseID   uint      `json:"release_id" validate:"required"`
	Active      bool      `json:"active" validate:"required"`
}

// OK validates request body
func (r *CreateUpdateReq) OK() (err error) {
	err = utils.ValidateStruct(r)
	if err != nil {
		return
	}

	now := time.Now().UTC()

	if r.ScheduledAt.UTC().Before(now) {
		err = &app.ValidationError{Message: "scheduled_at < now"}
		return
	}

	if r.ExpiresAt.UTC().Before(now) {
		err = &app.ValidationError{Message: "expires_at < now"}
		return
	}

	if r.ExpiresAt.UTC().Before(r.ScheduledAt.UTC()) {
		err = &app.ValidationError{Message: "expires_at < schedule_at"}
	}

	return
}

// CreateBatchUpdateReq request body
type CreateBatchUpdateReq struct {
	DeviceUIDs  []string                `json:"device_uids" validate:"required"`
	ScheduledAt time.Time               `json:"scheduled_at" validate:"required"`
	ExpiresAt   time.Time               `json:"expires_at" validate:"required"`
	ReleaseID   uint                    `json:"release_id" validate:"required"`
	Active      bool                    `json:"active" validate:"required"`
	Target      *TargetedBatchUpdateReq `json:"target" validate:"required"`
}

// OK validates request body
func (r *CreateBatchUpdateReq) OK() (err error) {
	err = utils.ValidateStruct(r)
	if err != nil {
		return
	}

	if len(r.DeviceUIDs) <= 0 {
		err = &app.ValidationError{Message: "device_uids cannot be empty"}
		return
	}

	now := time.Now().UTC()

	if r.ScheduledAt.UTC().Before(now) {
		err = &app.ValidationError{Message: "scheduled_at < now"}
		return
	}

	if r.ExpiresAt.UTC().Before(now) {
		err = &app.ValidationError{Message: "expires_at < now"}
		return
	}

	if r.ExpiresAt.UTC().Before(r.ScheduledAt.UTC()) {
		err = &app.ValidationError{Message: "expires_at < schedule_at"}
	}

	return
}

// RevertUpdateReq request body
type RevertUpdateReq struct {
	ScheduledAt          time.Time `json:"scheduled_at" validate:"required"`
	ExpiresAt            time.Time `json:"expires_at" validate:"required"`
	ReleaseID            uint      `json:"release_id" validate:"required"`
	RevertReleaseVersion string    `json:"revert_release_version" validate:"required"`
}

// OK validates request body
func (r *RevertUpdateReq) OK() (err error) {
	err = utils.ValidateStruct(r)
	if err != nil {
		return
	}

	now := time.Now().UTC()

	if r.ScheduledAt.UTC().Before(now) {
		err = &app.ValidationError{Message: "scheduled_at < now"}
		return
	}

	if r.ExpiresAt.UTC().Before(now) {
		err = &app.ValidationError{Message: "expires_at < now"}
		return
	}

	if r.ExpiresAt.UTC().Before(r.ScheduledAt.UTC()) {
		err = &app.ValidationError{Message: "expires_at < schedule_at"}
	}
	// check that version is valid
	revertVersion, err := version.NewVersion(r.RevertReleaseVersion)
	if err != nil {
		err = &app.ValidationError{Message: fmt.Sprintf("invalid revert release version: %s", err.Error())}
		return
	}
	r.RevertReleaseVersion = revertVersion.String()
	return
}

// TargetedBatchUpdateReq request body
type TargetedBatchUpdateReq struct {
	Title           string   `json:"title" validate:"required"`
	Product         string   `json:"product" validate:"required"`
	Description     string   `json:"description" validate:"required"`
	OrganizationIds []string `json:"organizations" validate:"required"`
}

// GetBatchUpdateSessionFilters filters
type GetBatchUpdateSessionFilters struct {
	ReleaseID *uint `schema:"release_id"`
	Active    *bool `schema:"active"`
	Complete  *bool `schema:"complete"`
	Cancelled *bool `schema:"cancelled"`
}

type UpdateSessionStats struct {
	models.UpdateSession
	LastEvent *models.DownloadEvent `json:"last_event"`
	TotalSize *int64                `json:"total_size"`
}

// GetUpdateSessionFilters filters
type GetUpdateSessionFilters struct {
	DeviceID         *uint `schema:"device_id"`
	BatchID          *uint `schema:"batch_id"`
	ReleaseID        *uint `schema:"release_id"`
	Active           *bool `schema:"active"`
	Error            *bool `schema:"error"`
	Complete         *bool `schema:"complete"`
	Cancelled        *bool `schema:"cancelled"`
	Acknowledged     *bool `schema:"acknowledged"`
	DownloadStarted  *bool `schema:"download_started"`
	DownloadComplete *bool `schema:"download_complete"`
	FlashComplete    *bool `schema:"flash_complete"`
	IsTestSession    *bool `schema:"is_test"`
}

// UpdateSessionReq request body
type UpdateSessionReq struct {
	ScheduledAt *time.Time              `json:"scheduled_at"`
	ExpiresAt   *time.Time              `json:"expires_at"`
	ReleaseID   *uint                   `json:"release_id"`
	Active      *bool                   `json:"active"`
	Cancel      *bool                   `json:"cancel"`
	DeviceUIDs  *[]string               `json:"device_uids"`
	Target      *TargetedBatchUpdateReq `json:"target"`
}

type FilterUpdateSession struct {
	DeviceID  uint
	ReleaseID uint
}

// OK validates request body
func (r *UpdateSessionReq) OK() (err error) {
	err = utils.ValidateStruct(r)
	if err != nil {
		return
	}

	now := time.Now().UTC()

	if r.DeviceUIDs != nil && len(*r.DeviceUIDs) <= 0 {
		err = &app.ValidationError{Message: "device_uids cannot be empty"}
		return
	}

	if r.ScheduledAt != nil && (*r.ScheduledAt).UTC().Before(now) {
		err = &app.ValidationError{Message: "scheduled_at < now"}
		return
	}

	if r.ExpiresAt != nil && (*r.ExpiresAt).UTC().Before(now) {
		err = &app.ValidationError{Message: "expires_at < now"}
		return
	}

	if r.ExpiresAt != nil && r.ScheduledAt != nil {
		if (*r.ExpiresAt).UTC().Before((*r.ScheduledAt).UTC()) {
			err = &app.ValidationError{Message: "expires_at < schedule_at"}
		}
	}

	return
}
