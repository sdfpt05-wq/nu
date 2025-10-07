package models

// Sim model
type Sim struct {
	Model
	Device   *Device `json:"-" gorm:"foreignkey:DeviceID"`
	DeviceID uint    `json:"device_id" gorm:"Column:device_id"`
	ICCID    string  `json:"iccid" gorm:"Column:iccid"`
	IMSI     *string `json:"imsi" gorm:"Column:imsi"`
	Active   bool    `json:"active" gorm:"Column:active"`
}
