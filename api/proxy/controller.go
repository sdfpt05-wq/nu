package proxy

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"encoding/json"
	"io"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/common/api/response"
	"azure.com/novek/nu_device_manager/interfaces/api/proxy"
	"azure.com/novek/nu_device_manager/models"
	utilshttp "azure.com/novek/nu_device_manager/utils/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
)

type Controller struct {
	handler Handler
	service proxy.IService
}

func NewController(handler Handler, proxyService proxy.IService) Controller {
	return Controller{
		handler: handler,
		service: proxyService,
	}
}

const (
	// NovekUIDHeader NovekUIDHeader
	NovekUIDHeader = "X-Novek-ID"
	// NovekMaxLengthHeader NovekMaxLengthHeader
	NovekMaxLengthHeader = "X-Novek-Max-Length"
	// NovekBytesHeader NovekBytesHeader
	NovekBytesHeader = "X-Novek-Bytes"
	// NoveKForceHeader NoveKForceHeader
	NoveKForceHeader = "X-Novek-Force"
)

// HandleVersion handles GET version
func (c *Controller) HandleVersion(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	log.Info("handleAPIVersion()")
	v, err := c.service.GetVersion()
	if err != nil {
		return err
	}
	response.HandleResponse(ctx, w, response.RequestData{Data: v})
	return nil
}

// HandleExpireRFIDTag handles rfid
func (c *Controller) HandleExpireRFIDTag(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("HandleExpireRFIDTag(%s)", uid)

	vars := mux.Vars(r)
	tag, ok := vars["tag"]

	if !ok || tag == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, err := w.Write([]byte(`{"msg":"invalid tag"`))
		if err != nil {
			return err
		}
	}

	tag = strings.ToUpper(tag)
	req := proxy.ExpiredFRIDTagReq{
		Device: ctx.Device,
		Tag:    tag,
	}

	err = c.service.HandleExpireRFIDTag(req)
	if err != nil {
		return
	}
	// TODO: change response body
	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte(`{"msg":"tag OK"`))
	if err != nil {
		return err
	}

	return nil
}

// HandleRFIDTag handles rfid
func (c *Controller) HandleRFIDTag(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("HandleRFIDTag(%s)", uid)

	vars := mux.Vars(r)
	tag, ok := vars["tag"]

	if !ok || tag == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, err := w.Write([]byte(`{"msg":"invalid tag"`))
		if err != nil {
			return err
		}
		return err
	}

	dropUid, ok := vars["drop_uid"]

	if !ok || dropUid == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, err := w.Write([]byte(`{"msg":"invalid drop uid"`))
		if err != nil {
			return err
		}
	}

	log.Infof("RFID(tag=%s, drop=%s)", tag, dropUid)

	amount := r.URL.Query().Get("a")
	quantity := r.URL.Query().Get("v")

	req := proxy.RFIDTagReq{
		Uid:      uid,
		DropUid:  dropUid,
		Tag:      tag,
		Amount:   amount,
		Quantity: quantity,
		Device:   ctx.Device,
	}
	res, err := c.service.HandleRFIDTag(req)
	defer utilshttp.CloseResponse(res)
	if err != nil {
		return err
	}

	header := w.Header()
	for name, values := range res.Header {
		for _, value := range values {
			if strings.HasPrefix(name, "X-Novek") {
				header.Add(name, value)
			}
		}
	}
	err = utilshttp.DecodeReponse(w, r, res)
	if err != nil {
		return err
	}
	return
}

// HandleGetRFIDTags handles getting rfid tags for a device
func (c *Controller) HandleGetRFIDTags(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("HandleGetRFIDTags(%s)", uid)

	page := r.URL.Query().Get("page")
	page_size := r.URL.Query().Get("page_size")

	req := proxy.GetRFIDTagReq{
		Uid:      uid,
		Page:     page,
		PageSize: page_size,
		Device:   ctx.Device,
	}
	res, err := c.service.GetRFIDTags(req)
	defer utilshttp.CloseResponse(res)
	header := w.Header()
	for name, values := range res.Header {
		for _, value := range values {
			if strings.HasPrefix(name, "X-Novek") {
				header.Add(name, value)
			}
		}
	}
	err = utilshttp.DecodeReponse(w, r, res)
	if err != nil {
		return err
	}
	return nil
}

// HandleOps handles operations proxy
func (c *Controller) HandleOps(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	res, err := c.service.HandleOps(r)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_HTTP_PROXY_RES"}
		return
	}
	defer res.Body.Close()

	header := w.Header()
	for name, values := range res.Header {
		for _, value := range values {
			if strings.HasPrefix(name, "X-Novek") {
				header.Add(name, value)
			}
		}
	}
	resData, err := io.ReadAll(res.Body)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Error(err)
		}
	}(r.Body)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_HTTP_PROXY_RES"}
		return
	}
	w.WriteHeader(res.StatusCode)
	// an error must have occured, strip response
	if res.StatusCode != http.StatusOK && len(resData) > 256 {
		resData = resData[:256]
	}
	w.Write(resData)

	return nil
}

// HandleMessages handles messages
func (c *Controller) HandleMessages(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("handleAPIMessages(%s)", uid)

	data, err := io.ReadAll(r.Body)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Error(err)
			err = &app.ServerError{Message: "ERR_BODY_CLOSE"}
			return
		}
	}(r.Body)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_BODY_ERR"}
		return
	}
	updateDeviceReq := proxy.UpdateDeviceReleaseRequest{
		Data:   data,
		Device: ctx.Device,
	}

	err = c.service.UpdateDeviceRelease(updateDeviceReq)
	if err != nil {
		return
	}

	req := proxy.HandleMessagesReq{
		Data:   data,
		Uid:    uid,
		Device: ctx.Device,
	}
	return c.service.HandleMessages(req, r)
}

// HandleMessagesBatch processes a batch of messages sent as NDJSON.
// The request body can be uncompressed, gzipped, or deflated.
// Messages are processed concurrently, with a configurable limit on concurrency.
func (c *Controller) HandleMessagesBatch(ctx *app.Context, w http.ResponseWriter, r *http.Request) error {
	deviceID, _ := getDeviceUID(r)
	log.Infof("HandleMessagesBatch: processing NDJSON batch (Compressed or Uncompressed) for device %s", deviceID)
	var requestBodyStream io.Reader = r.Body
	var decompressor io.ReadCloser
	var err error
	contentEncoding := r.Header.Get("Content-Encoding")
	if contentEncoding != "" {
		switch strings.ToLower(contentEncoding) {
		case "gzip":
			decompressor, err = gzip.NewReader(r.Body)
			if err != nil {
				log.Errorf("HandleMessagesBatch: failed to create gzip reader for device %s: %v", deviceID, err)
				r.Body.Close() // Close original body as decompressor creation failed
				return &app.ServerError{Message: "ERR_GZIP_READ"}
			}
			requestBodyStream = decompressor
			log.Infof("HandleMessagesBatch: processing gzipped batch from device %s", deviceID)
		case "deflate":
			decompressor, err = zlib.NewReader(r.Body)
			if err != nil {
				log.Errorf("HandleMessagesBatch: failed to create deflate reader for device %s: %v", deviceID, err)
				r.Body.Close() // Close original body as decompressor creation failed
				return &app.ServerError{Message: "ERR_DEFLATE_READ"}
			}
			requestBodyStream = decompressor
			log.Infof("HandleMessagesBatch: processing deflated batch from device %s", deviceID)
		default:
			log.Errorf("HandleMessagesBatch: unsupported Content-Encoding '%s' for device %s", contentEncoding, deviceID)
			r.Body.Close() // Close original body as encoding is unsupported
			return &app.ValidationError{Message: "UNSUPPORTED_ENCODING"}
		}
	} else {
		log.Infof("HandleMessagesBatch: processing uncompressed batch from device %s", deviceID)
	}
	// Ensure request body and decompressor (if any) are closed.
	defer r.Body.Close()
	if decompressor != nil {
		defer decompressor.Close()
	}
	// Read all lines from the request body.
	reader := bufio.NewReader(requestBodyStream)
	var messages [][]byte
	for {
		line, err := reader.ReadBytes('\n')
		if err == io.EOF {
			if len(line) > 0 {
				msgBytes := trimTrailingWhitespace(line)
				if len(msgBytes) > 0 {
					messages = append(messages, msgBytes)
				}
			}
			break // End of file reached
		}
		if err != nil {
			log.Errorf("HandleMessagesBatch: error reading batch message line for device %s: %v", deviceID, err)
			return &app.ServerError{Message: "ERR_BATCH_READ"}
		}
		msgBytes := trimTrailingWhitespace(line)
		if len(msgBytes) == 0 {
			continue // Skip empty lines
		}
		messages = append(messages, msgBytes)
	}
	messageCount := len(messages)
	if messageCount == 0 {
		log.Infof("HandleMessagesBatch: no messages found in batch for device %s", deviceID)
		response.HandleResponse(ctx, w, response.RequestData{Data: map[string]interface{}{
			"status":          "no messages processed",
			"total_messages":  0,
			"failed_messages": 0,
		}})
		return nil
	}
	log.Infof("HandleMessagesBatch: processing %d messages concurrently for device %s", messageCount, deviceID)
	var wg sync.WaitGroup
	var mu sync.Mutex
	errorCount := 0
	// Define max concurrent goroutines. TODO: Make this configurable
	const maxConcurrent = 10
	sem := make(chan struct{}, maxConcurrent)
	for i, msgBytes := range messages {
		wg.Add(1)
		sem <- struct{}{} // Acquire semaphore slot
		go func(index int, data []byte) {
			defer wg.Done()
			defer func() { <-sem }() // Release semaphore slot
			// Create a copy of data as it's going to be held onto by HandleMessages
			msgData := make([]byte, len(data))
			copy(msgData, data)
			msgReq := proxy.HandleMessagesReq{
				Data:   msgData,
				Uid:    deviceID,
				Device: ctx.Device,
			}
			if processErr := c.service.HandleMessages(msgReq, r); processErr != nil {
				mu.Lock()
				errorCount++
				mu.Unlock()
				log.Errorf("HandleMessagesBatch: error processing message %d/%d in batch for device %s: %v", index+1, messageCount, deviceID, processErr)
			} else {
				log.Debugf("HandleMessagesBatch: successfully processed message %d/%d in batch for device %s", index+1, messageCount, deviceID)
			}
		}(i, msgBytes)
	}
	wg.Wait() // Wait for all message processing goroutines to complete.
	log.Infof("HandleMessagesBatch: finished processing batch from device %s. Total: %d, Failed: %d", deviceID, messageCount, errorCount)
	responsePayload := map[string]any{
		"status":          "batch processing completed",
		"total_messages":  messageCount,
		"failed_messages": errorCount,
	}
	response.HandleResponse(ctx, w, response.RequestData{Data: responsePayload})
	return nil
}

func trimTrailingWhitespace(b []byte) []byte {
	return bytes.TrimRightFunc(b, func(r rune) bool {
		return unicode.IsSpace(r)
	})
}

// HandleUploads handles chunk uploads
func (c *Controller) HandleUploads(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("handleAPIFileUpload(%s)", uid)

	data, err := io.ReadAll(r.Body)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Error(err)
			err = &app.ServerError{Message: "ERR_BODY_CLOSE"}
			return
		}
	}(r.Body)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_BODY_ERR"}
		return
	}

	req := proxy.UploadReq{
		Device: ctx.Device,
		Data:   data,
		Uid:    uid,
	}
	res, err := c.service.Upload(req, r)
	defer utilshttp.CloseResponse(res)
	if err != nil {
		return err
	}
	c.handler.addNovekHeaders(w, res)
	err = utilshttp.DecodeReponse(w, r, res)
	if err != nil {
		return err
	}
	return
}

// HandleCellsRaw handles raw cells
func (c *Controller) HandleCellsRaw(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("handleCellsRaw(%s)", uid)

	data, err := io.ReadAll(r.Body)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Error(err)
			err = &app.ServerError{Message: "ERR_BODY_CLOSE"}
			return
		}
	}(r.Body)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_BODY_ERR"}
		return
	}

	tws, err := parseCells(string(data))
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "CELLS_PARSE_ERR"}
		return
	}

	if tws.Mcc == nil || tws.Mnc == nil {
		log.Error("No MCC or MNC found")
		err = &app.ServerError{Message: "CELLS_PARSE_ERR MCC||MNC"}
		return
	}

	tws.Ev = "loc"

	payload, err := json.Marshal(tws)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "JSON_ENCODE_ERR"}
		return
	}
	req := proxy.UploadReq{
		Device: ctx.Device,
		Data:   payload,
		Uid:    uid,
	}
	res, err := c.service.CellsRaw(req, r)
	if err != nil {
		return err
	}
	// will close response body
	err = utilshttp.DecodeReponse(w, r, res)
	if err != nil {
		return err
	}
	return nil
}

func (c *Controller) HandleProxiedUploads(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	maxLenH := r.Header.Get(NovekMaxLengthHeader)
	if maxLenH == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Infof("%s:%s", NovekMaxLengthHeader, maxLenH)

	maxLen, err := strconv.Atoi(maxLenH)
	if err != nil {
		log.Error(err)
		w.WriteHeader(http.StatusInternalServerError)
		// proxyResp.StatusCode = http.StatusInternalServerError
		return err
	}

	lenBytesH := r.Header.Get(NovekBytesHeader)
	if lenBytesH == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Infof("%s:%s", NovekBytesHeader, lenBytesH)

	lenBytes, err := strconv.Atoi(lenBytesH)
	if err != nil {
		log.Error(err)
		return err
	}

	forceH := r.Header.Get(NoveKForceHeader)
	isForced := false
	if forceH != "" {
		isForced = true
	}

	uid, _ := getDeviceUID(r)
	log.Infof("HandleProxiedUploads(%s)", uid)

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_BODY_READ"}
		return err
	}

	device := ctx.Device

	if device == nil {
		log.Error("device cannot be nil")
		err = &app.ServerError{Message: "ERR_DEVICE_NIL"}
		return err
	}

	fileUID := r.Header.Get(NovekUIDHeader)

	log.Infof("%s:%s", NovekUIDHeader, fileUID)

	var payload proxy.FileUploadPayload
	if fileUID == "" {
		err = json.Unmarshal(data, &payload)
		if err != nil {
			log.Error(err)
			err = &app.ServerError{Message: "JSON_DECODE_ERR"}
			return err
		}
	}
	req := proxy.ProxiedUploadRequest{
		Payload:     payload,
		Device:      device,
		Uid:         uid,
		Data:        data,
		FileUid:     fileUID,
		IsForced:    isForced,
		LengthBytes: lenBytes,
		MaxLength:   maxLen,
	}

	_, err = c.service.ProxiedUpload(req)
	w.Header()[NovekUIDHeader] = []string{uid}
	w.WriteHeader(http.StatusNoContent)
	return
}

// HandleProxiedMessages handler
func (c *Controller) HandleProxiedMessages(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("HandleProxiedMessages(%s)", uid)

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_BODY_ERR"}
		return
	}

	device := ctx.Device

	if device == nil {
		log.Error("device cannot be nil")
		err = &app.ServerError{Message: "ERR_DEVICE_NIL"}
		return err
	}

	message := &models.DeviceMessage{
		UUID:         uuid.NewString(),
		DeviceID:     device.ID,
		Message:      string(data),
		Published:    false,
		Error:        false,
		ErrorMessage: "",
	}

	_ = c.service.ProxiedMessages(*message)

	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte(`{}`))
	if err != nil {
		return err
	}
	return nil
}

// HandleProxiedCells handler
func (c *Controller) HandleProxiedCells(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	uid, _ := getDeviceUID(r)
	log.Infof("HandleProxiedCells(%s)", uid)

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_BODY_ERR"}
		return
	}

	tws, err := parseCells(string(data))
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "CELLS_PARSE_ERR"}
		return
	}

	if tws.Mcc == nil || tws.Mnc == nil {
		log.Error("No MCC or MNC found")
		err = &app.ServerError{Message: "CELLS_PARSE_ERR MCC||MNC"}
		return
	}

	tws.Ev = "loc"

	payload, err := json.Marshal(tws)
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "JSON_ENCODE_ERR"}
		return
	}

	device := ctx.Device

	if device == nil {
		log.Error("device cannot be nil")
		err = &app.ServerError{Message: "ERR_DEVICE_NIL"}
		return err
	}

	message := &models.DeviceMessage{
		UUID:         uuid.NewString(),
		DeviceID:     device.ID,
		Message:      string(payload),
		Published:    false,
		Error:        false,
		ErrorMessage: "",
	}
	_ = c.service.ProxiedCells(*message)
	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte(`{}`))
	if err != nil {
		return err
	}

	return nil
}
