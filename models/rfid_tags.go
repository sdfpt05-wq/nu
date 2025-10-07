package models

// RFIDTag model
type RFIDTag struct {
	Model
	Device   *Device `json:"-" gorm:"foreignkey:DeviceID"`
	DeviceID uint    `json:"device_id" gorm:"Column:device_id"`
	Tag      string  `json:"tag" gorm:"Column:tag"`
	Active   bool    `json:"active" gorm:"Column:active"`
}

func (RFIDTag) TableName() string {
	return "rfid_tags"
}
