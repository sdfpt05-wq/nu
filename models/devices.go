package models

// Device model
type Device struct {
	Model
	UID string `json:"uid" gorm:"Column:uuid"`
	//@todo make NOT NULL
	Serial           *string          `json:"serial" gorm:"Column:serial"`
	Organization     *Organization    `json:"organization" gorm:"foreignKey:OrganizationID"`
	OrganizationID   uint             `json:"organization_id" gorm:"Column:organization_id"`
	CurrentRelease   *FirmwareRelease `json:"release" gorm:"foreignKey:current_release_id"`
	CurrentReleaseID *uint            `json:"current_release_id" gorm:"Column:current_release_id"`
	Active           bool             `json:"active" gorm:"Column:active"`
	FilesPath        string           `json:"files_path" gorm:"Column:files_path"`
	AllowUpdates     bool             `json:"allow_updates" gorm:"Column:allow_updates"`
	SIM              *Sim             `json:"sim,omitempty" gorm:"foreignKey:DeviceID"`
}

type DeviceMessageCount struct {
	DeviceID     int64  `json:"device_id"`
	DeviceName   string `json:"device_name,omitempty"`
	MessageCount int    `json:"message_count"`
}
