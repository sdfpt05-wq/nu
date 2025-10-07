package utils

import (
	"fmt"

	"azure.com/novek/nu_device_manager/app"
	validator "github.com/go-playground/validator/v10"
)

// ValidateStruct struct validation
func ValidateStruct(s interface{}) (err error) {
	validate := validator.New()
	err = validate.Struct(s)

	if verr, ok := err.(validator.ValidationErrors); ok {
		var errs app.FieldValidationErrors
		for _, ferr := range verr {
			fve := app.FieldValidationError{
				Field: ferr.Field(),
			}
			errM := fmt.Sprintf("Field validation for %s failed on the %s tag", ferr.Field(), ferr.Tag())
			fve.ErrorMessage = errM
			errs = append(errs, fve)
		}
		return &errs
	}
	return
}
