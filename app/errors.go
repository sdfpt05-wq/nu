package app

import (
	"fmt"
	"time"
)

// ServerError 500
type ServerError struct {
	Message string `json:"msg"`
}

func (e ServerError) Error() string {
	return e.Message
}

// ValidationError 400
type ValidationError struct {
	Message string `json:"msg"`
}

func (e ValidationError) Error() string {
	return e.Message
}

// ValidationErrors array of ValidationError
type ValidationErrors []ValidationError

// TooManyRequestsError 429 Too many requests
type TooManyRequestsError struct {
	Validity  *time.Time `json:"validity"`
	Remaining *int       `json:"remaining"`
	Message   string     `json:"msg"`
}

func (e TooManyRequestsError) Error() string {
	return e.Message
}

// AuthorizationError error
type AuthorizationError struct {
	Message string `json:"msg"`
}

func (e AuthorizationError) Error() string {
	return e.Message
}

// NotFoundError error
type NotFoundError struct {
	Message string `json:"msg"`
}

func (e NotFoundError) Error() string {
	return e.Message
}

// FieldValidationError error
type FieldValidationError struct {
	Field        string `json:"field"`
	ErrorMessage string `json:"error"`
}

func (e *FieldValidationError) Error() string {
	return fmt.Sprintf("Field: %s Error:%s", e.Field, e.ErrorMessage)
}

// FieldValidationErrors array of FieldValidationError
type FieldValidationErrors []FieldValidationError

func (e FieldValidationErrors) Error() string {
	msg := ""
	for _, r := range e {
		msg = msg + "\n" + r.Error()
	}
	return msg
}
