package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/interfaces/api/organization"
	"azure.com/novek/nu_device_manager/interfaces/api/proxy"
	"azure.com/novek/nu_device_manager/interfaces/api/updates"
	"azure.com/novek/nu_device_manager/interfaces/http/device"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/tracing"
	cUtils "azure.com/novek/nu_device_manager/utils"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
)

const (
	messagesEndpoint  = "/-/%s/messages"
	SentViaHTTP       = "http"
	SentViaServiceBus = "service_bus"
)

type service struct {
	repository            proxy.IRepository
	client                device.IClient
	devRepo               devices.IRepository
	fwrRepo               firmwarerelease.IRepository
	fwrDownloadSvc        firmwaredownload.IService
	updatesRepo           updates.IRepository
	orgRepo               organization.IRepository
	orgSvc                organization.IService
	devSvc                devices.IService
	mockServer            bool
	transactionsEngineURL string
	Tracer                tracing.TracerInterface
	opsServiceURL         string
	serviceBusClient      *azservicebus.Client
	serviceBusSender      *azservicebus.Sender
}

func NewService(repo proxy.IRepository, client device.IClient, devRepo devices.IRepository, mockServer bool, devSvc devices.IService, orgRepo organization.IRepository, orgSvc organization.IService, fwrRepo firmwarerelease.IRepository, updatesRepo updates.IRepository, fwrDownloadSvc firmwaredownload.IService, Tracer tracing.TracerInterface) proxy.IService {
	transactionsEngineURL, err := config.Get(TransactionsEngineURL)
	if err != nil {
		log.Fatal("Can't find transactions engine url in env vars.")
	}
	opsServiceURL, err := config.Get(OperationsServiceURL)
	if err != nil {
		log.Fatal("Can't find operations service url in env vars.")
	}

	connectionString, err := config.Get("SERVICE_BUS_CONNECTION_STRING")
	if err != nil {
		log.Fatal("Can't find Service Bus connection string in env vars.")
	}
	queueName, err := config.Get("SERVICE_BUS_QUEUE_NAME")
	if err != nil {
		log.Fatal("Can't find Service Bus queue name in env vars.")
	}

	serviceBusClient, err := azservicebus.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		log.Fatal("Failed to create Service Bus client.")
	}

	serviceBusSender, err := serviceBusClient.NewSender(queueName, nil)
	if err != nil {
		log.Fatal("Failed to create Service Bus sender.")
	}

	return service{
		repository:            repo,
		client:                client,
		devRepo:               devRepo,
		mockServer:            mockServer,
		transactionsEngineURL: transactionsEngineURL,
		opsServiceURL:         opsServiceURL,
		fwrDownloadSvc:        fwrDownloadSvc,
		devSvc:                devSvc,
		orgRepo:               orgRepo,
		orgSvc:                orgSvc,
		fwrRepo:               fwrRepo,
		updatesRepo:           updatesRepo,
		Tracer:                Tracer,
		serviceBusClient:      serviceBusClient,
		serviceBusSender:      serviceBusSender,
	}
}

func (s service) GetVersion() (proxy.Version, error) {
	log.Info("handleAPIVersion()")
	var ver proxy.Version
	version, err := config.Get("API_VERSION")
	if err != nil {
		return ver, err
	}
	ver.Version = version
	return ver, nil
}

func (s service) GetRFIDTags(req proxy.GetRFIDTagReq) (*http.Response, error) {
	org, err := s.orgRepo.FindByID(&req.Device.OrganizationID)
	if err != nil {
		log.Error("org cannot be nil")
	}
	transactionsBaseURL := s.transactionsEngineURL
	if org != nil {
		transactionsBaseURL = s.getProxyBaseTransactionEngineURL(org.Name)
	}
	url := transactionsBaseURL + fmt.Sprintf("/device/%s/rfid", req.Uid)
	if req.Page != "" {
		url += "?page=" + req.Page
	}
	if req.PageSize != "" {
		vparam := "?"
		if strings.Contains(url, "?") {
			vparam = "&"
		}
		url += vparam + "page_size=" + req.PageSize
	}
	res, err := s.client.Get(url)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// save message  to database before publishing  and do three retries if the request fails

func (s service) HandleMessages(req proxy.HandleMessagesReq, r *http.Request) (err error) {
	if req.Device == nil {
		log.Error("device cannot be nil")
		err = &app.ServerError{Message: "ERR_DEVICE_NIL"}
		return err
	}

	baseURL, err := s.GetProxyBaseURL(&req.Device.OrganizationID)
	if err != nil {
		return err
	}

	deviceManagerMessageId := uuid.NewString()

	// unmarshal message payload
	var data map[string]interface{}
	err = json.Unmarshal(req.Data, &data)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "JSON_UNMARSHAL_ERR"}
		return err
	}

	// check if data is a map
	if data == nil {
		log.Error("req.Data is not a valid Json object")
		err = &app.ServerError{Message: "INVALID_JSON_OBJECT"}
		return err
	}

	// Add trace uuid to data map
	data["uuid"] = deviceManagerMessageId

	// Marshal updated message payload
	updatedData, err := json.Marshal(data)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "JSON_MARSHAL_ERR"}
		return err
	}

	url := baseURL + fmt.Sprintf("/-/%s/messages?uuid=%s", req.Uid, deviceManagerMessageId)
	txn := tracing.GetTransactionFromRequest(r)

	deviceMessage := &models.DeviceMessage{
		DeviceID:     req.Device.ID,
		DeviceMCU:    req.Device.UID,
		UUID:         deviceManagerMessageId,
		Message:      string(updatedData),
		Published:    false,
		Error:        false,
		ErrorMessage: "",
		EventType:    data["ev"].(string),
		PublishedAt:  new(time.Time),
	}

	err = s.devRepo.CreateDeviceMessages(deviceMessage)
	if err != nil {
		log.Error(err)
		deviceMessage.ErrorMessage = "Unable to save to DB"
	}

	success := false
	// Always attempt to send to Service Bus first
	for i := 0; i < 3; i++ {
		err := s.SendToServiceBusQueue(deviceMessage)
		if err != nil {
			log.Error(err)
			time.Sleep(time.Millisecond * 1)
			continue
		}
		deviceMessage.SentVia = SentViaServiceBus
		success = true
		break
	}

	// If sending to Service Bus fails, send via HTTP
	if !success {
		for i := 0; i < 3; i++ {
			request, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(req.Data))
			if err != nil {
				log.Error(err)
				time.Sleep(time.Second * 2)
				continue
			}
			request.Header.Set("Content-Type", "application/json")
			res, err := tracing.NewTracedRequest(txn, request)
			if err != nil {
				res.Body.Close()
				log.Error(err)
				time.Sleep(time.Second * 2)
				continue
			}

			if res.StatusCode == http.StatusOK {
				res.Body.Close()
				success = true
				deviceMessage.SentVia = SentViaHTTP
				break
			}
			res.Body.Close()
		}
	}

	if !success {
		deviceMessage.Error = true
		deviceMessage.ErrorMessage = "Failed to publish message after 3 retries."

		outboxMessage := &models.OutboxMessage{
			DeviceID:     req.Device.ID,
			DeviceMCU:    req.Device.UID,
			UUID:         deviceManagerMessageId,
			Message:      string(req.Data),
			Published:    false,
			Error:        true,
			ErrorMessage: "",
			PublishedAt:  new(time.Time),
		}

		err = s.devRepo.CreateOutboxMessage(outboxMessage)
		if err != nil {
			log.Error(err)
			return err
		}

	} else {
		deviceMessage.Published = true
		now := time.Now().UTC()
		deviceMessage.PublishedAt = &now
	}

	err = s.devRepo.UpdateDeviceMessage(deviceMessage)
	if err != nil {
		log.Error(err)
		return err
	}

	// // Proxy messages via http to transaction engine
	// type eventMessage struct {
	//     Event string `json:"ev"`
	// }
	// message := &eventMessage{}
	// err = json.Unmarshal(req.Data, &message)
	// if err != nil {
	//     err = &app.ServerError{Message: "MESSAGE_DECODE"}
	//     return err
	// }
	// if message.Event == "dispense" {
	//     org, err := s.orgRepo.FindByID(&req.Device.OrganizationID)
	//     if err != nil {
	//         log.Error("org cannot be nil")
	//         err = &app.ServerError{Message: "ERR_ORG_NIL"}
	//         return err
	//     }
	//     transactionsBaseURL := s.getProxyBaseTransactionEngineURL(org.Name)
	//     messageUrl := transactionsBaseURL + fmt.Sprintf("/messages/%s", req.Uid)
	//     respReader := bytes.NewReader(req.Data)
	//     request, tErr := http.NewRequest(http.MethodPost, messageUrl, respReader)
	//     if tErr != nil {
	//         log.Error(tErr)
	//         tErr = &app.ServerError{Message: "ERR_HTTP_PROXY"}
	//         return tErr
	//     }
	//     request.Header.Add("Content-Type", "application/json")
	//     res, tErr := tracing.NewTracedRequest(txn, request)
	//     if tErr != nil {
	//         log.Error(tErr)
	//         tErr = &app.ServerError{Message: "ERR_HTTP_PROXY_REQ"}
	//         return tErr
	//     }
	//     defer res.Body.Close()
	// }

	return nil
}

func (s service) SendToServiceBusQueue(data *models.DeviceMessage) error {
	// Convert the event payload to JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return &app.ServerError{Message: "JSON_ENCODE_ERR"}
	}

	// Create a new message
	message := azservicebus.Message{
		Body: jsonData,
	}

	// Send the message with context
	ctx := context.Background()
	err = s.serviceBusSender.SendMessage(ctx, &message, nil)
	if err != nil {
		return &app.ServerError{Message: "SERVICE_MESSAGE_SEND"}
	}

	return nil
}

func (s service) GetProxyBaseURL(orgID *uint) (url string, err error) {
	org, err := s.orgRepo.FindByID(orgID)
	if err != nil {
		return
	}
	return org.URI, nil
}

func (s service) HandleOps(r *http.Request) (res *http.Response, err error) {
	// NOTE: ! You are responsible for closing the response body!
	// Not doing so will cause a resource leak.
	url := fmt.Sprintf("%s%s", s.opsServiceURL, r.URL.Path)

	var req *http.Request
	if r.Method == http.MethodGet {
		req, err = http.NewRequest(r.Method, url, nil)
	} else {
		req, err = http.NewRequest(r.Method, url, r.Body)
	}

	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_HTTP_PROXY_REQ"}
		return
	}

	res, err = doRequest(req)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_HTTP_PROXY_REQ"}
		return
	}
	return
}

// Upload proxy file uploads from a device. You are responsible for closing the response body.
func (s service) Upload(req proxy.UploadReq, r *http.Request) (*http.Response, error) {
	err := s.devSvc.ActivateDevice(req.Device)
	if err != nil {
		return nil, err
	}
	baseURL, err := s.getBaseURL(req.Device.OrganizationID)
	if err != nil {
		log.Info(err.Error())
		return nil, err
	}
	url := baseURL + fmt.Sprintf("/v1/uploads/%s", req.Uid)
	txn := tracing.GetTransactionFromRequest(r)

	request, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(req.Data))
	if err != nil {
		return nil, err
	}

	for name, values := range r.Header {
		for _, value := range values {
			if strings.HasPrefix(name, "X-Novek") {
				request.Header.Add(name, value)
			}
		}
	}

	res, err := tracing.NewTracedRequest(txn, request)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return res, nil
}

func (s service) CellsRaw(req proxy.UploadReq, r *http.Request) (*http.Response, error) {
	err := s.devSvc.ActivateDevice(req.Device)
	if err != nil {
		return nil, err
	}
	baseURL, err := s.getBaseURL(req.Device.OrganizationID)
	if err != nil {
		return nil, err
	}
	url := baseURL + fmt.Sprintf("/-/%s/messages", req.Uid)
	txn := tracing.GetTransactionFromRequest(r)

	request, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(req.Data))
	if err != nil {
		return nil, err
	}

	res, err := tracing.NewTracedRequest(txn, request)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s service) getBaseURL(orgID uint) (string, error) {
	org, err := s.orgRepo.FindByID(&orgID)
	if err != nil {
		return "", err
	}
	return org.URI, nil
}

func (s service) ProxiedUpload(request proxy.ProxiedUploadRequest) (proxy.ProxyResponse, error) {
	err := s.devSvc.ActivateDevice(request.Device)
	proxyResp := proxy.ProxyResponse{}
	if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusBadRequest
	}
	err = request.Payload.OK()
	if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusBadRequest
		return proxyResp, err
	}

	uid := uuid.New()

	// https://stackoverflow.com/questions/17830607/what-is-better-for-performance-many-files-in-one-directory-or-many-subdirecto

	// check if path exists
	_, err = os.Stat(request.Device.FilesPath)
	if os.IsNotExist(err) || err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		err = &app.ServerError{Message: "ERR_DEVICE_FILES_PATH"}
		return proxyResp, err
	}

	filesFolder := request.Device.FilesPath + "/files"

	// check if filesFolder exists
	_, err = os.Stat(filesFolder)
	if os.IsNotExist(err) {
		err = os.Mkdir(filesFolder, 0o755)
		if err != nil {
			log.Error(err)
			proxyResp.StatusCode = http.StatusInternalServerError
			err = &app.ServerError{Message: "FILES_DIR_CREATE"}
			return proxyResp, err
		}

	} else if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		err = &app.ServerError{Message: "ERR_DEVICE_FILES_PATH"}
		return proxyResp, err
	}

	today := time.Now().UTC()
	todayStr := today.Format("2006/01/02")

	tpath := filesFolder + "/" + todayStr

	_, err = os.Stat(tpath)
	if os.IsNotExist(err) {
		err = os.MkdirAll(tpath, 0o755)
		if err != nil {
			log.Error(err)
			proxyResp.StatusCode = http.StatusInternalServerError
			err = &app.ServerError{Message: "FILES_T_DIR_CREATE"}
			return proxyResp, err
		}

	} else if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		err = &app.ServerError{Message: "ERR_DEVICE_FILES_PATH"}
		return proxyResp, err
	}

	path := tpath + "/" + uid.String()

	_, err = os.Create(path)
	if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		err = &app.ServerError{Message: "FILE_CREATE_ERR"}
		return proxyResp, err
	}

	upload := &models.DeviceFileUpload{
		DeviceID:             request.Device.ID,
		Type:                 request.Payload.Type,
		Size:                 request.Payload.Size,
		FilePath:             path,
		DeviceUploadUID:      uid.String(),
		DeviceUploadComplete: false,
		CloudUploadComplete:  false,
		CloudUploadUID:       nil,
		Error:                false,
		ErrorMessage:         "",
	}

	err = s.devRepo.CreateDeviceFileUpload(upload)
	if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		return proxyResp, err
	}

	log.Infof("%s:%s", NovekUIDHeader, request.FileUid)

	_, err = s.devRepo.GetDeviceUploadByUid(request.FileUid)
	if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		return proxyResp, err
	}

	fileInfo, err := os.Stat(upload.FilePath)
	if os.IsNotExist(err) || err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		err = &app.ServerError{Message: "FILE_ACCESS_ERR"}
		return proxyResp, err
	}

	if upload.DeviceUploadComplete {
		res := fmt.Sprintf(`{"size":%d}`, fileInfo.Size())
		proxyResp.StatusCode = http.StatusOK
		proxyResp.ResponseBody = []byte(res)
		return proxyResp, nil
	}

	if request.LengthBytes != 0 && !request.IsForced {
		if request.MaxLength == int(fileInfo.Size()) {

			upload.DeviceUploadComplete = true
			now := time.Now().UTC()
			upload.DeviceUploadCompletedAt = &now
			if s.mockServer {
				upload.CloudUploadComplete = true
				upload.CloudUploadCompletedAt = upload.DeviceUploadCompletedAt
				upload.CloudUploadUID = &upload.DeviceUploadUID
			}
			err = s.devRepo.CreateDeviceFileUpload(upload)
			if err != nil {
				log.Error(err)

				return proxyResp, err
			}
			proxyResp.StatusCode = http.StatusOK
			return proxyResp, nil
		}

		if int(fileInfo.Size()) >= request.LengthBytes {
			proxyResp.StatusCode = http.StatusCreated
			proxyResp.ResponseBody = nil
			return proxyResp, nil
		}
	}

	if !request.IsForced && (int(fileInfo.Size())+len(request.Data) > request.MaxLength) {
		err = &app.ServerError{Message: "FILESIZE_NOT_MATCH"}
		proxyResp.StatusCode = http.StatusInternalServerError
		return proxyResp, err
	}

	isUpdated := false
	if request.LengthBytes > 0 {

		f, err := os.OpenFile(upload.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			log.Error(err)
			proxyResp.StatusCode = http.StatusInternalServerError
			err = &app.ServerError{Message: "FILE_OPEN_ERR"}
			return proxyResp, err
		}

		defer f.Close()
		_, err = f.Write(request.Data)
		if err != nil {
			log.Error(err)
			proxyResp.StatusCode = http.StatusInternalServerError
			err = &app.ServerError{Message: "FILE_WRITE_ERR"}
			return proxyResp, err
		}
		isUpdated = true

	}

	// update files info
	fileInfo, err = os.Stat(upload.FilePath)
	if os.IsNotExist(err) || err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		err = &app.ServerError{Message: "FILE_ACCESS_ERR"}
		return proxyResp, err
	}

	fRes := proxy.FileUploadRes{
		CurrentSize: int(fileInfo.Size()),
		TotalSize:   request.MaxLength,
		Updated:     isUpdated,
	}

	res, err := json.Marshal(fRes)
	if err != nil {
		log.Error(err)
		proxyResp.StatusCode = http.StatusInternalServerError
		err = &app.ServerError{Message: "JSON_ENCODE_ERR"}
		return proxyResp, err
	}

	status := 0
	if int(fileInfo.Size()) == request.MaxLength || request.IsForced {
		status = http.StatusOK

		upload.DeviceUploadComplete = true
		err = s.devRepo.CreateDeviceFileUpload(upload)
		if err != nil {
			log.Error(err)
			return proxyResp, err
		}
	} else {
		proxyResp.StatusCode = http.StatusCreated
		status = http.StatusCreated
	}
	proxyResp.StatusCode = status
	proxyResp.ResponseBody = res
	return proxyResp, nil
}

func (s service) ProxiedMessages(msg models.DeviceMessage) error {
	dev, err := s.devSvc.GetByID(msg.DeviceID)
	if err != nil {
		return err
	}

	err = s.devSvc.ActivateDevice(dev)
	if err != nil {
		log.Error(err)
		return err
	}
	if s.mockServer {
		msg.Published = true
		msg.PublishedAt = new(time.Time)
		*msg.PublishedAt = time.Now().UTC()
	}

	err = s.devRepo.CreateDeviceMessages(&msg)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func (s service) ProxiedCells(message models.DeviceMessage) error {
	dev, err := s.devSvc.GetByID(message.DeviceID)
	if err != nil {
		return err
	}

	err = s.devSvc.ActivateDevice(dev)
	if err != nil {
		return err
	}
	if s.mockServer {
		message.Published = true
		message.PublishedAt = new(time.Time)
		*message.PublishedAt = time.Now().UTC()
	}
	err = s.devRepo.CreateDeviceMessages(&message)
	if err != nil {
		return err
	}
	return err
}

func (s service) HandleRFIDTag(req proxy.RFIDTagReq) (*http.Response, error) {
	org, err := s.orgRepo.FindByID(&req.Device.OrganizationID)
	if err != nil {
		return nil, err
	}
	baseURL := s.getProxyBaseTransactionEngineURL(org.Name)
	if err != nil {
		return nil, err
	}

	url := baseURL + fmt.Sprintf("/transactions/rfid/cb/%s/%s/%s", req.Uid, req.Tag, req.DropUid)
	if req.Amount != "" {
		url += "?a=" + req.Amount
	}
	if req.Quantity != "" {
		vparam := "?"
		if strings.Contains(url, "?") {
			vparam = "&"
		}
		url += vparam + "v=" + req.Quantity
	}
	res, err := s.client.Get(url)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s service) HandleExpireRFIDTag(req proxy.ExpiredFRIDTagReq) (err error) {
	//@todo move this to a service
	rfidTag, err := s.repository.GetRFIDTagByDeviceID(req.Device.ID, req.Tag)
	if err != nil || rfidTag == nil {
		// ctx.Logger.Error(err)
		return
	}
	if !rfidTag.Active {
		err = &app.AuthorizationError{Message: "Tag inactive"}
		return
	}

	//@todo does this make sense
	rfidTag.Active = false
	err = s.repository.CreateRFIDTag(rfidTag)
	if err != nil {
		return err
	}
	return nil
}

func getDeviceUID(r *http.Request) (uid string, ok bool) {
	vars := mux.Vars(r)
	uid, ok = vars["uid"]
	uid = strings.ToUpper(uid)
	return
}

func (s service) UpdateDeviceRelease(req proxy.UpdateDeviceReleaseRequest) (err error) {
	if req.Device == nil {
		log.Error("device cannot be nil")
		err = &app.ServerError{Message: "ERR_DEVICE_NIL"}
		return err
	}
	//@todo remove after provisioning ends
	err = s.devRepo.Update(req.Device)
	if err != nil {
		return
	}

	event := proxy.Event{}
	err = json.Unmarshal(req.Data, &event)
	if err == nil && event.Type == "check" {
		checkEvent := proxy.CheckEvent{}
		err := json.Unmarshal(req.Data, &checkEvent)

		if err == nil && checkEvent.SoftwareVersion != "" {
			release, err := s.fwrRepo.FindByVersion(checkEvent.SoftwareVersion)
			if err == nil {

				if req.Device.CurrentReleaseID == nil || *req.Device.CurrentReleaseID != release.ID {
					if req.Device.CurrentReleaseID == nil {
						req.Device.CurrentReleaseID = new(uint)
					}
					*req.Device.CurrentReleaseID = release.ID
					req.Device.CurrentRelease = nil
					err := s.devRepo.Update(req.Device)
					if err != nil {
						log.Error(err)
					}
				}

				filter := updates.FilterUpdateSession{
					DeviceID:  req.Device.ID,
					ReleaseID: release.ID,
				}
				currentUpdate, err := s.updatesRepo.FilterCompletedUpdateSession(filter)
				if err == nil {
					currentUpdate.Complete = true
					currentUpdate.FlashCompleted = true
					now := time.Now().UTC()
					currentUpdate.FlashCompletedAt = &now

					err = s.updatesRepo.UpdateSession(currentUpdate)
					if err != nil {
						log.Error(err)
						return err
					}

					err = s.fwrDownloadSvc.UpdateTests(release)
					if err != nil {
						log.Error(err)
						return err
					}
				}
			}
		} else {
			if err != nil {
				// log check Error
				log.Error(err)
			}
			return err
		}
	} else {
		if err != nil {
			// log decode Error
			log.Error(err)
		}
		return err
	}

	return nil
}

func (s service) getProxyBaseTransactionEngineURL(name string) string {
	if name == "mock.server" || name == "staging.sandbox" {
		return "https://api.transactions.m-vend.dev/api/v1"
	}
	return s.transactionsEngineURL
}

// +CPSI:<System Mode>,<Operation Mode>,<MCC>-<MNC>,<LAC>,<Cell ID>,<Absolute RF Ch Num>,<RxLev >,<Track LO Adjust>,<C1-C2>
type Device2G struct {
	SystemMode      string
	OperationMode   string
	AbsoluteRFChNum string
}

// +CPSI: <System Mode>, <Operation Mode>,<MCC>-<MNC>,<LAC>,<Cell ID>,<Frequency Band>,<PSC>,<Freq>,<SSC>,<EC/IO>,<RSCP >,<Qual>,<RxLev>,<TXPWR>
type Device3G struct {
	SystemMode    string
	OperationMode string
	FrequencyBand string
}

func (d *Device2G) Parse2GNetEvent(token string) {
	vals := strings.Split(token, ",")
	sMode := strings.Split(vals[0], ":")
	d.SystemMode = sMode[1]
	d.OperationMode = vals[1]
	d.AbsoluteRFChNum = vals[5]
}

func (d *Device3G) Parse3GNetEvent(token string) {
	vals := strings.Split(token, ",")
	sMode := strings.Split(vals[0], ":")
	d.SystemMode = sMode[1]
	d.OperationMode = vals[1]
	d.FrequencyBand = vals[5]
}

func doRequest(req *http.Request) (res *http.Response, err error) {
	client := http.Client{}
	return client.Do(req)
}

func parseCells(cells string) (tws *proxy.Towers, err error) {
	tws = &proxy.Towers{}

	//+CPSI: GSM,Online,639-02,0x100d,5202,13 EGSM 900,-48,0,55-51

	adjCellToken := "#MONI: Adj Cell"
	//#MONI: Adj Cell5,[LAC: 6180,Id: 41074],ARFCN: 14,PWR: -92dbm,C1:10-C2:10

	adjCellTmpl := "#MONI: Adj Cell%d,[LAC: %d,Id: %d],ARFCN: %d,PWR: %d"

	//#MONI: SAF-COM,BSIC: 19,RXQual: 255,LAC: 4109,Id: 5202,ARFCN: 13,PWR: -48dBm,C1:55-C2:51
	mainCellTmpl := ",LAC: %d,Id: %d,ARFCN: %d,PWR: %d"

	for _, token := range strings.Split(cells, "\n") {
		// fmt.Println(token)
		if strings.Contains(token, "+CPSI:") {
			subTokens := strings.Split(token, ",")

			if len(subTokens) > 3 && strings.Contains(subTokens[2], "-") {

				info := strings.Split(subTokens[2], "-")
				tws.Mcc = new(int)
				*tws.Mcc, err = strconv.Atoi(info[0])
				if err != nil {
					return
				}
				tws.Mnc = new(int)
				*tws.Mnc, err = strconv.Atoi(info[1])
				if err != nil {
					return
				}
			}

		} else if strings.Contains(token, adjCellToken) {
			i := strings.Index(token, adjCellToken)
			var cellno, lac, cid, arfcn, dbm int
			_, err = fmt.Sscanf(token[i:], adjCellTmpl, &cellno, &lac, &cid, &arfcn, &dbm)
			if err != nil {
				return
			}

			cell := proxy.Cell{}
			cell.Lac = lac
			cell.Cid = cid
			cell.Dbm = dbm

			tws.Cells = append(tws.Cells, cell)

		} else if strings.Contains(token, ",LAC: ") {
			i := strings.Index(token, ",LAC: ")
			var lac, cid, arfcn, dbm int

			_, err := fmt.Sscanf(token[i:], mainCellTmpl, &lac, &cid, &arfcn, &dbm)
			if err != nil {
				return nil, err
			}

			cell := proxy.Cell{}
			cell.Lac = lac
			cell.Cid = cid
			cell.Dbm = dbm
			tws.Cells = append(tws.Cells, cell)
		}

		if strings.Contains(token, "+CPSI: WCDMA,") {
			//+CPSI: WCDMA,Online,639-02,0x1196,65581202,WCDMA 900,256,2949,0,3.5,55,26,57,-23
			i := strings.Index(token, "+CPSI: WCDMA,")
			token = token[i:]
			subTokens := strings.Split(token, ",")

			if len(subTokens) >= 14 {
				cell := proxy.Cell{}
				dbmS, err := cUtils.ReFindInt(subTokens[13])
				if err != nil {
					return tws, err
				}

				cell.Dbm, err = strconv.Atoi(dbmS)
				if err != nil {
					return tws, err
				}

				lacX := strings.Replace(subTokens[3], "0X", "", -1)
				lacX = strings.Replace(lacX, "0x", "", -1)

				lac, err := strconv.ParseInt(lacX, 16, 64)
				if err != nil {
					return tws, err
				}
				cell.Lac = int(lac)

				cell.Cid, err = strconv.Atoi(subTokens[4])
				if err != nil {
					return tws, err
				}

				tws.Cells = append(tws.Cells, cell)

			}
		}
	}

	return
}

func (s service) GetMessagesByDuration(nowMin, nowMax time.Time, msgChan chan<- models.DeviceMessage) {
	nowMax = time.Now().UTC()

	nowMin = nowMin.Add(time.Hour * -10)

	log.Infof("Republish To Date: %s", nowMax)
	log.Infof("Republish From Date: %s", nowMin)

	// get all messages
	messages, err := s.devSvc.FindDeviceMessages(nowMin, nowMax)

	log.Debugf("Messages found %d", len(messages))

	if err != nil {
		log.Error(err)
		time.Sleep(time.Second * 10)
		return
	}

	for _, message := range messages {
		msgChan <- message
	}
	close(msgChan) // Close the channel.
}

func (s service) GetMissingMessages(ids []uuid.UUID, msgChan chan<- models.DeviceMessage) {
	// get all messages
	messages, err := s.devSvc.FindDeviceMessagesByMessageIDs(ids)
	if err != nil {
		log.Error(err)
		time.Sleep(time.Second * 10)
		return
	}

	for _, message := range messages {
		msgChan <- message
	}
	close(msgChan) // Close the channel.
}

func (s service) RepublishMessages(messages []models.DeviceMessage, eventType string, printMessages bool) {
	deviceCache := make(map[uint]*models.Device)
	orgCache := make(map[uint]*models.Organization)
	log.Infof("Total Messages within the Time is %d", len(messages))
	republishedCount := 0

	for _, deviceMessage := range messages {
		messageStartTime := time.Now()

		// Check if the message is a dispense message of the specified event type
		isDispense, err := isMessageDispense(deviceMessage, eventType)
		if err != nil {
			log.Error(err)
			continue
		}

		// If the eventType is not empty and the message is not a dispense message, skip it
		if eventType != "" && !isDispense {
			continue
		}

		// Print message content if requested
		if printMessages {
			log.Infof("Republishing message UUID: %s, DeviceID: %d", deviceMessage.UUID, deviceMessage.DeviceID)
			log.Infof("Message Content: %v/n", deviceMessage)
			log.Infof("Message Created At: %s", deviceMessage.CreatedAt.Format("2006-01-02T15:04:05"))
			log.Info("---")
		}

		// Use cached device if available
		dvc, found := deviceCache[deviceMessage.DeviceID]
		if !found {
			var err error
			dvc, err = s.devSvc.GetByID(deviceMessage.DeviceID)
			if err != nil {
				log.Error(err)
				time.Sleep(time.Second * 1)
				continue
			}
			deviceCache[deviceMessage.DeviceID] = dvc
		}

		// *** FIX: Ensure the DeviceMCU is populated from the full device object before sending. ***
		deviceMessage.DeviceMCU = dvc.UID

		// Similar caching logic for organizations
		org, found := orgCache[dvc.OrganizationID]
		if !found {
			var err error
			org, err = s.orgSvc.FindByID(dvc.OrganizationID)
			if err != nil {
				log.Error(err)
				time.Sleep(time.Second * 1)
				continue
			}
			orgCache[dvc.OrganizationID] = org
		}

		// Retry logic for republishing
		for r := 0; r < 3; r++ {
			err := s.SendToServiceBusQueue(&deviceMessage)
			if err != nil {
				log.Error(err)
				time.Sleep(time.Millisecond * 1)
				continue
			}
			break
		}

		if err != nil {
			deviceMessage.Error = true
			deviceMessage.ErrorMessage = err.Error()
		} else {
			deviceMessage.Published = true
			now := time.Now().UTC()
			deviceMessage.PublishedAt = &now
		}

		// Update device message
		err = s.devSvc.UpdateDeviceMessages(&deviceMessage)
		if err != nil {
			log.Error(err)
		}

		// If no error occurred during republishing, increment the counter
		if err == nil {
			republishedCount++
		}

		messageDuration := time.Since(messageStartTime)
		log.Infof("Processing message ID %s took %s", deviceMessage.UUID, messageDuration)
	}

	// Log summary information
	log.Infof("Total messages republished: %d", republishedCount)
	log.Infof("Device cache size: %d", len(deviceCache))
	log.Infof("Organization cache size: %d", len(orgCache))
}

func isMessageDispense(message models.DeviceMessage, eventType string) (bool, error) {
	type eventMessage struct {
		Event string `json:"ev"`
	}
	messageData := &eventMessage{}
	err := json.Unmarshal([]byte(message.Message), &messageData)
	if err != nil {
		return false, err
	}

	// If eventType is empty, publish all events
	if eventType == "" {
		log.Infof("Publishing all events: %s", message.Message)
		return true, nil
	}

	// If eventType matches the message event, publish the message
	if messageData.Event == eventType {
		log.Infof("Found : %s datapoint to republish", eventType)
		return true, nil
	}
	return false, nil
}
