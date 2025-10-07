package models

import (
	"time"
)

// UpdateSession model
type UpdateSession struct {
	Model
	DeviceID             uint                `json:"device_id" gorm:"Column:device_id"`
	Device               *Device             `json:"device" gorm:"foreignkey:DeviceID"`
	ImagePath            string              `json:"image_path" gorm:"Column:image_path"`
	DeviceUID            *string             `json:"device_uid" gorm:"-"`
	BatchUpdateSessionID *uint               `json:"batch_update_id" gorm:"Column:batch_update_id"`
	BatchUpdateSession   *BatchUpdateSession `json:"-" gorm:"foreignkey:BatchUpdateSessionID"`
	ScheduledAt          time.Time           `json:"scheduled_at" gorm:"Column:scheduled_at"`
	ExpiresAt            time.Time           `json:"expires_at" gorm:"Column:expires_at"`
	CurrentReleaseID     *uint               `json:"current_release_id" gorm:"Column:current_release_id"`
	CurrentRelease       *FirmwareRelease    `json:"current_release" gorm:"foreignkey:CurrentReleaseID"`
	TargetReleaseID      uint                `json:"target_release_id" gorm:"Column:target_release_id"`
	TargetRelease        *FirmwareRelease    `json:"target_release" gorm:"foreignkey:TargetReleaseID"`
	AcknowledgedAt       *time.Time          `json:"acknowledged_at" gorm:"Column:acknowledged_at"`
	Acknowledged         bool                `json:"acknowledged" gorm:"Column:acknowledged"`
	DownloadStartedAt    *time.Time          `json:"download_started_at" gorm:"Column:download_started_at"`
	DownloadStarted      bool                `json:"download_started" gorm:"Column:download_started"`
	DownloadCompletedAt  *time.Time          `json:"download_completed_at" gorm:"Column:download_completed_at"`
	DownloadCompleted    bool                `json:"download_completed" gorm:"Column:download_completed"`
	FlashCompletedAt     *time.Time          `json:"flash_completed_at" gorm:"Column:flash_completed_at"`
	FlashCompleted       bool                `json:"flash_completed" gorm:"Column:flash_completed"`
	Active               bool                `json:"active" gorm:"Column:active"`
	Cancelled            bool                `json:"cancelled" gorm:"Column:cancelled"`
	Valid                bool                `json:"valid" gorm:"Column:valid"`
	Complete             bool                `json:"complete" gorm:"Column:complete"`
	IsReverted           bool                `json:"is_reverted" gorm:"Column:is_reverted"`
	ErrorMessage         *string             `json:"error_message" gorm:"Column:error_message"`
	Error                bool                `json:"error" gorm:"error"`
	// Only for revert updates
	IsRevert bool `json:"is_revert" gorm:"Column:is_revert"`
	// Points to original parent
	RevertSessionID *uint          `json:"revert_session_id" gorm:"Column:revert_session_id"`
	RevertSession   *UpdateSession `json:"revert_session" gorm:"foreignkey:RevertSessionID"`
}

// BatchUpdateSession model
type BatchUpdateSession struct {
	Model
	ScheduledAt       time.Time                   `json:"scheduled_at" gorm:"Column:scheduled_at"`
	ExpiresAt         time.Time                   `json:"expires_at" gorm:"Column:expires_at"`
	TargetReleaseID   uint                        `json:"target_release_id" gorm:"Column:target_release_id"`
	TargetRelease     *FirmwareRelease            `json:"release" gorm:"foreignkey:TargetReleaseID"`
	Active            bool                        `json:"active" gorm:"Column:active"`
	Cancelled         bool                        `json:"cancel" gorm:"Column:cancelled"`
	Valid             bool                        `json:"valid" gorm:"Column:valid"`
	UpdateSessions    []UpdateSession             `gorm:"foreignKey:BatchUpdateSessionID"`
	TargetedSessionID *uint                       `json:"-" gorm:"foreignkey:targeted_session_id"`
	TargetedSession   *TargetedBatchUpdateSession `json:"target" gorm:"foreignkey:targeted_session_id"`
	IsReverted        bool                        `json:"is_reverted" gorm:"Column:is_reverted"`
	Completed         bool                        `json:"completed" gorm:"-"`
	// Only for revert updates
	IsRevert bool `json:"is_revert" gorm:"Column:is_revert"`
	// Points to original parent
	RevertSessionID *uint               `json:"revert_session_id" gorm:"Column:revert_session_id"`
	RevertSession   *BatchUpdateSession `json:"revert_session" gorm:"foreignkey:RevertSessionID"`
}

type TargetedBatchUpdateSession struct {
	Model
	Title                string         `json:"title" gorm:"Column:title"`
	Product              string         `json:"product" gorm:"Column:product"`
	Description          string         `json:"description" gorm:"Column:description"`
	Organizations        []Organization `json:"organizations" gorm:"many2many:organization_sessions"`
	DeviceCount          int64          `json:"devices_targeted" gorm:"-"`
	CompletedDeviceCount int64          `json:"completed_targeted" gorm:"-"`
}

// DownloadEvent model
type DownloadEvent struct {
	Model
	SessionID  uint           `json:"session_id" gorm:"Column:session_id"`
	Session    *UpdateSession `json:"-" gorm:"foreignkey:SessionID"`
	ChunkStart uint           `json:"chunk_start" gorm:"Column:chunk_start"`
	ChunkEnd   uint           `json:"chunk_end" gorm:"Column:chunk_end"`
	ChunkSize  uint           `json:"chunk_size" gorm:"Column:chunk_size"`
	Error      string         `json:"error" gorm:"Column:error"`
	Valid      bool           `json:"valid" gorm:"Column:valid"`
	Complete   bool           `json:"complete" gorm:"Column:complete"`
}
