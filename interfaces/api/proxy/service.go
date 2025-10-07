package proxy

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"azure.com/novek/nu_device_manager/models"
)

type IService interface {
	GetRFIDTags(req GetRFIDTagReq) (*http.Response, error)
	HandleMessages(req HandleMessagesReq, r *http.Request) (err error)
	HandleOps(r *http.Request) (response *http.Response, err error)
	Upload(req UploadReq, r *http.Request) (*http.Response, error)
	CellsRaw(req UploadReq, r *http.Request) (*http.Response, error)
	ProxiedUpload(request ProxiedUploadRequest) (ProxyResponse, error)
	ProxiedMessages(msg models.DeviceMessage) error
	ProxiedCells(message models.DeviceMessage) error
	UpdateDeviceRelease(req UpdateDeviceReleaseRequest) (err error)
	HandleRFIDTag(req RFIDTagReq) (*http.Response, error)
	GetVersion() (Version, error)
	HandleExpireRFIDTag(req ExpiredFRIDTagReq) (err error)
	GetMessagesByDuration(nowMin, nowMax time.Time, msgChan chan<- models.DeviceMessage)
	GetMissingMessages(ids []uuid.UUID, msgChan chan<- models.DeviceMessage)
	RepublishMessages(messages []models.DeviceMessage, eventType string, printMessages bool)
	SendToServiceBusQueue(data *models.DeviceMessage) error
	GetProxyBaseURL(orgID *uint) (url string, err error)
	// GetDispenseMessagesForRepublishing(start, stop time.Time, msgChan chan<- models.DeviceMessage)
}
