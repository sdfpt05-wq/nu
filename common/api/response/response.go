package response

import (
	"encoding/json"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
)

type RequestData struct {
	Data interface{}
}

func HandleResponse(ctx *app.Context, w http.ResponseWriter, data RequestData) {
	res, err := json.Marshal(data.Data)
	if err != nil {
		ctx.Logger.Error(err)
	}
	_, err = w.Write(res)
	if err != nil {
		return
	}
}
