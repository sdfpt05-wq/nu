package auth

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

type Handler struct {
	validate *validator.Validate
}

func NewHandler(v *validator.Validate) Handler {
	return Handler{validate: v}
}

func (h Handler) GetAuthToken(r *http.Request) string {
	return r.Header.Get("Authorization")
}

func (h Handler) GetUIDFromRequest(r *http.Request) string {
	vars := mux.Vars(r)
	return vars["uid"]
}
