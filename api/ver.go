package api

import (
	"encoding/json"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
)

// VersionResponse http response
type VersionResponse struct {
	Version string `json:"version"`
}

// VersionHandler returns API version
type VersionHandler struct{}

// Get handles GET request
func (h *VersionHandler) Get(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	apiVersion, err := config.Get("API_VERSION")
	if err != nil {
		return err
	}
	ver := &VersionResponse{Version: apiVersion}
	res, err := json.Marshal(ver)
	if err != nil {
		return err
	}
	_, err = w.Write(res)
	return err
}
