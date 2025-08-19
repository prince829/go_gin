package utils

import (
	"github.com/go-playground/validator/v10"
)

// FormatValidationError converts validator errors to a clean map
func FormatValidationError(err error) map[string]string {
	errors := make(map[string]string)
	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range errs {
			field := e.Field()
			switch e.Tag() {
			case "required":
				errors[field] = field + " is required"
			case "email":
				errors[field] = "Invalid email format"
			case "min":
				errors[field] = field + " must be at least " + e.Param() + " characters long"
			default:
				errors[field] = "Invalid value for " + field
			}
		}
	}
	return errors
}
