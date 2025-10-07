package devices

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/devices"
	"azure.com/novek/nu_device_manager/models"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/api/request"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	validate *validator.Validate
}

// Response get devices res
type Response struct {
	Count   uint            `json:"count"`
	Results []models.Device `json:"results"`
}

func NewHandler(v *validator.Validate) devices.IHandler {
	return &Handler{validate: v}
}

// Create creates device
func (h *Handler) Create(ctx *app.Context, r *http.Request) (devReq devices.CreateDeviceReq, err error) {
	data, err := io.ReadAll(r.Body)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Println(err)
		}
	}(r.Body)
	if err != nil {
		return
	}

	err = json.Unmarshal(data, &devReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return
	}
	return
}

// Update updates device
func (h *Handler) Update(ctx *app.Context, r *http.Request) (devUpdateReq devices.UpdateDeviceOpt, err error) {
	ID, err := request.GetIDFromRequest(r)
	if err != nil {
		return
	}

	data, err := io.ReadAll(r.Body)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Println(err)
		}
	}(r.Body)
	if err != nil {
		return
	}

	err = json.Unmarshal(data, &devUpdateReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return
	}
	devUpdateReq.ID = &ID
	return
}

// Get gets devices
func (h *Handler) Get(ctx *app.Context, r *http.Request) (devices.GetParam, error) {
	//@todo sim
	query := r.URL.Query()
	uid := query.Get("uid")
	uid = strings.ToUpper(uid)
	param := devices.GetParam{}
	var orgID *uint
	org := query.Get("organization_id")

	if org != "" {
		orgI, err := strconv.Atoi(org)
		if err != nil {
			ctx.Logger.Error(err)
			return param, &app.ServerError{Message: "unable to parse url"}
		}
		orgID = new(uint)
		*orgID = uint(orgI)
	}
	param.UID = uid
	param.OrganizationID = orgID

	return param, nil
}

// GetID get single device
func (h *Handler) GetID(r *http.Request) (ID uint, err error) {
	ID, err = request.GetIDFromRequest(r)
	if err != nil {
		return
	}
	return
}
