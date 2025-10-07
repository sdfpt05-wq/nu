package updates

import (
	"encoding/json"
	"io/ioutil"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/updates"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/api/request"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	validate *validator.Validate
}

func NewHandler(v *validator.Validate) Handler {
	return Handler{validate: v}
}

func (h Handler) Create(ctx *app.Context, r *http.Request) (updateReq *updates.CreateUpdateReq, err error) {
	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		return
	}

	updateReq = &updates.CreateUpdateReq{}
	err = json.Unmarshal(data, updateReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return
	}
	return
}

func (h Handler) CreateBatch(ctx *app.Context, r *http.Request) (updateReq *updates.CreateBatchUpdateReq, err error) {
	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		return
	}

	updateReq = &updates.CreateBatchUpdateReq{}
	err = json.Unmarshal(data, updateReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return
	}
	return
}

func (h Handler) Update(ctx *app.Context, r *http.Request) (updateReq *updates.UpdateSessionReq, id uint, err error) {
	id, err = request.GetIDFromRequest(r)
	if err != nil {
		return
	}

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		return
	}

	updateReq = &updates.UpdateSessionReq{}
	err = json.Unmarshal(data, updateReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return
	}
	return
}

func (h Handler) UpdateBatch(ctx *app.Context, r *http.Request) (updateReq *updates.UpdateSessionReq, id uint, err error) {
	id, err = request.GetIDFromRequest(r)
	if err != nil {
		return
	}

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		return
	}

	updateReq = &updates.UpdateSessionReq{}
	err = json.Unmarshal(data, updateReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return
	}
	return
}

func (h Handler) RevertBatch(ctx *app.Context, r *http.Request) (revertReq *updates.RevertUpdateReq, id uint, err error) {
	id, err = request.GetIDFromRequest(r)
	if err != nil {
		return
	}

	data, err := ioutil.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		return
	}

	revertReq = &updates.RevertUpdateReq{}
	err = json.Unmarshal(data, revertReq)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "JSON_DECODE_ERR"}
		return
	}
	err = revertReq.OK()
	return
}

func (h Handler) Get(ctx *app.Context, r *http.Request) (filters *updates.GetUpdateSessionFilters, err error) {
	filters = &updates.GetUpdateSessionFilters{}
	err = urlQueryDecoder.Decode(filters, r.URL.Query())
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "URL_DECODE_ERR"}
		return
	}
	return
}

func (h Handler) GetBatch(ctx *app.Context, r *http.Request) (filters *updates.GetBatchUpdateSessionFilters, err error) {
	filters = &updates.GetBatchUpdateSessionFilters{}
	err = urlQueryDecoder.Decode(filters, r.URL.Query())
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ServerError{Message: "URL_DECODE_ERR"}
		return
	}
	return
}

func (h Handler) GetID(r *http.Request) (id uint, err error) {
	id, err = request.GetIDFromRequest(r)
	if err != nil {
		return
	}
	return
}
