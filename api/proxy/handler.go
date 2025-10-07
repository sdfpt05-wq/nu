package proxy

import (
	"io/ioutil"
	"net/http"
	"strings"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/proxy"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

type Handler struct {
	validate *validator.Validate
}

func NewHandler(v *validator.Validate) Handler {
	return Handler{validate: v}
}

func (h Handler) addNovekHeaders(w http.ResponseWriter, res *http.Response) {
	header := w.Header()
	for name, values := range res.Header {
		for _, value := range values {
			if strings.HasPrefix(name, "X-Novek") {
				header.Add(name, value)
			}
		}
	}
}

// HandleExpireRFIDTag handles rfid
func (h Handler) HandleExpireRFIDTag(r *http.Request) (string, error) {
	uid, _ := getDeviceUID(r)
	log.Infof("HandleExpireRFIDTag(%s)", uid)

	vars := mux.Vars(r)
	tag, ok := vars["tag"]
	if !ok || tag == "" {
		return tag, errors.New("invalid tag")
	}

	return strings.ToUpper(tag), nil
}

func (h Handler) HandleRFIDTag(r *http.Request) (proxy.RFIDTagReq, error) {
	var rfidTagReq proxy.RFIDTagReq
	uid, _ := getDeviceUID(r)
	log.Infof("HandleRFIDTag(%s)", uid)

	vars := mux.Vars(r)
	tag, ok := vars["tag"]

	if !ok || tag == "" {
		return rfidTagReq, errors.New("invalid tag")
	}

	dropUid, ok := vars["drop_uid"]

	if !ok || dropUid == "" {
		return rfidTagReq, errors.New("invalid drop uid")
	}

	log.Infof("RFID(tag=%s, drop=%s)", tag, dropUid)

	amount := r.URL.Query().Get("a")
	quantity := r.URL.Query().Get("v")
	return proxy.RFIDTagReq{
		Uid:      uid,
		DropUid:  dropUid,
		Tag:      tag,
		Amount:   amount,
		Quantity: quantity,
	}, nil
}

func (h Handler) GetRFIDTags(ctx *app.Context, r *http.Request) (proxy.GetRFIDTagReq, error) {
	uid, _ := getDeviceUID(r)
	log.Infof("HandleGetRFIDTags(%s)", uid)

	page := r.URL.Query().Get("page")
	page_size := r.URL.Query().Get("page_size")

	return proxy.GetRFIDTagReq{
		Uid:      uid,
		Page:     page,
		PageSize: page_size,
		Device:   ctx.Device,
	}, nil
}

func (h Handler) HandleMessages(ctx *app.Context, r *http.Request) (proxy.HandleMessagesReq, error) {
	var msgsReq proxy.HandleMessagesReq
	uid, _ := getDeviceUID(r)
	log.Infof("handleAPIMessages(%s)", uid)

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		log.Error(err)
		err = &app.ServerError{Message: "ERR_BODY_ERR"}
		return msgsReq, err
	}
	return proxy.HandleMessagesReq{
		Data: data,
		Uid:  uid,
	}, nil
}

//func (h Handler) GetProxyBaseURL(ctx *app.Context) (url string, err error) {
//	if ctx.Device == nil {
//		return "", &app.ValidationError{Message: "device cannot be null"}
//	}
//
//	orgID := ctx.Device.OrganizationID
//	orgService, err := services.NewOrganizationService(ctx)
//	if err != nil {
//		return
//	}
//
//	org, err := orgService.GetOrganizationByID(orgID)
//	if err != nil {
//		return
//	}
//
//	return org.URI, nil
//}
