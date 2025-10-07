package models

import (
	"time"
)

const (

	// CheckEventMessageType message
	CheckEventMessageType = "check"

	// LocationEventMessageType message
	LocationEventMessageType = "loc"
)

// DeviceMessage model
type DeviceMessage struct {
	UUID         string     `json:"uuid" gorm:"primary_key"`
	CreatedAt    time.Time  `json:"created_at" gorm:"Column:created_at"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"Column:updated_at"`
	Device       *Device    `json:"-" gorm:"foreignkey:DeviceID"`
	DeviceMCU    string     `json:"device_uid" gorm:"Column:device_mcu"`
	DeviceID     uint       `json:"device_id" gorm:"Column:device_id"`
	Message      string     `json:"message" gorm:"Column:message"`
	Published    bool       `json:"published" gorm:"Column:published"`
	PublishedAt  *time.Time `json:"published_at" gorm:"Column:published_at"`
	Republished  bool       `json:"republished" gorm:"Column:republished"`
	Error        bool       `json:"error" gorm:"Column:error"`
	ErrorMessage string     `json:"error_message" gorm:"Column:error_message"`
	SentVia      string     `json:"sent_via" gorm:"Column:sent_via"`
	EventType    string     `json:"event_type" gorm:"Column:event_type"`
}
