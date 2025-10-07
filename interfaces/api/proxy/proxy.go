package proxy

import (
	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/utils"
)

type Version struct {
	Version string `json:"version"`
}

type FileUploadPayload struct {
	Type string `json:"type" validate:"required"`
	Size int    `json:"size" validate:"required"`
}

func (p *FileUploadPayload) OK() (err error) {
	err = utils.ValidateStruct(p)

	switch p.Type {
	case models.MDBFileType:
	case models.DDCMPFileType:
	case models.DEXFileType:
	case models.LogFileType:
	case models.ErrorFileType:
	case models.InfoFileType:
		break
	default:
		err = &app.ValidationError{Message: "Invalid type"}
	}

	if err != nil {
		return
	}

	if p.Size <= 0 {
		err = &app.ValidationError{Message: "Invalid file size"}
	}

	return
}

type RFIDTagReq struct {
	Uid      string
	DropUid  string
	Tag      string
	Amount   string
	Quantity string
	Device   *models.Device
}

type GetRFIDTagReq struct {
	Uid      string
	Page     string
	PageSize string
	Device   *models.Device
}

type ExpiredFRIDTagReq struct {
	Tag    string
	Device *models.Device
}
type HandleMessagesReq struct {
	Data                []byte
	Uid                 string
	BaseURL             string
	TransactionsBaseURL string
	Device              *models.Device
}

type Event struct {
	Type string `json:"ev"`
}

type CheckEvent struct {
	Event
	SoftwareVersion string `json:"v"`
}
type UpdateDeviceReleaseRequest struct {
	Data   []byte
	Device *models.Device
}

type FileUploadRes struct {
	CurrentSize int  `json:"file_size_current"`
	TotalSize   int  `json:"file_size_total"`
	Updated     bool `json:"is_updated"`
}

type Cell struct {
	Lac int `json:"lac"`
	Cid int `json:"cid"`
	Dbm int `json:"dbm"`
}

type Towers struct {
	Ev    string `json:"ev"`
	Mcc   *int   `json:"mcc"`
	Mnc   *int   `json:"mnc"`
	Cells []Cell `json:"tws"`
}

type UploadReq struct {
	Device *models.Device
	Data   []byte
	Uid    string
}

type ProxiedUploadRequest struct {
	Payload     FileUploadPayload
	Device      *models.Device
	Uid         string
	Data        []byte
	FileUid     string
	LengthBytes int
	IsForced    bool
	MaxLength   int
}

type ProxyResponse struct {
	ResponseBody []byte
	StatusCode   int
}
