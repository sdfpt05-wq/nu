package proxy

import "azure.com/novek/nu_device_manager/models"

type IRepository interface {
	GetRFIDTagByDeviceID(ID uint, tag string) (*models.RFIDTag, error)
	CreateRFIDTag(rfidTag *models.RFIDTag) error
}
