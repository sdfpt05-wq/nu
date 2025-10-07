package http

import (
	"encoding/json"
	"io"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	log "github.com/sirupsen/logrus"
)

func WriteHTTPError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	var status int
	var perr interface{}

	if errP, ok := err.(*app.ValidationError); ok {
		status = http.StatusBadRequest
		perr = errP
	} else if errP, ok := err.(*app.FieldValidationErrors); ok {
		status = http.StatusBadRequest
		perr = errP
	} else if errP, ok := err.(*app.ServerError); ok {
		status = http.StatusInternalServerError
		perr = errP
	} else if errP, ok := err.(*app.AuthorizationError); ok {
		status = http.StatusUnauthorized
		perr = errP
	} else if errP, ok := err.(*app.NotFoundError); ok {
		status = http.StatusNotFound
		perr = errP
	} else {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(perr)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	} else if err == nil {
		w.WriteHeader(status)
		_, err := w.Write(data)
		if err != nil {
			return
		}
	}
}

func DecodeReponse(w http.ResponseWriter, r *http.Request, res *http.Response) error {
	defer res.Body.Close()
	resData, err := io.ReadAll(res.Body)
	defer r.Body.Close()
	if err != nil {
		log.Error(err)
		return &app.ServerError{Message: "ERR_HTTP_PROXY_RES"}
	}

	w.WriteHeader(res.StatusCode)

	// an error must have occured, strip response
	if res.StatusCode != http.StatusOK && len(resData) > 256 {
		resData = resData[:256]
	}

	_, err = w.Write(resData)
	if err != nil {
		return err
	}
	return nil
}
