package middleware

import (
	"encoding/json"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
)

func writeHTTPError(w http.ResponseWriter, err error) {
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
