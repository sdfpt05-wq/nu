package organization

import (
	"encoding/json"
	"io/ioutil"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/organization"
	req "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/api/request"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	validate *validator.Validate
}

func NewHandler(v *validator.Validate) organization.IHandler {
	return Handler{validate: v}
}

func (h Handler) Create(ctx *app.Context, r *http.Request) (*organization.CreateOrganizationReq, error) {
	data, err := ioutil.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if err != nil {
		return nil, err
	}
	orgReq := &organization.CreateOrganizationReq{}
	err = json.Unmarshal(data, orgReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return nil, err
	}
	return orgReq, nil
}

func (h Handler) Update(ctx *app.Context, r *http.Request) (*organization.UpdateOrganizationOpt, error) {
	id, err := req.GetIDFromRequest(r)
	if err != nil {
		return nil, err
	}

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		return nil, err
	}

	updateReq := &organization.UpdateOrganizationOpt{}
	err = json.Unmarshal(data, updateReq)
	if err != nil {
		ctx.Logger.Error(err)
		return updateReq, &app.ServerError{Message: "JSON_DECODE_ERR"}
	}
	updateReq.ID = id
	return updateReq, err
}

func (h Handler) GetURI(r *http.Request) *string {
	uriS := r.URL.Query().Get("uri")
	var URI *string

	if uriS != "" {
		URI = &uriS
	}
	return URI
}

func (h Handler) GetID(r *http.Request) (ID uint, err error) {
	ID, err = req.GetIDFromRequest(r)
	if err != nil {
		return
	}
	return
}
