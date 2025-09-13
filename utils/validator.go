package utils

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func ValidateDTO(dto any) ([]map[string]string, error) {
	validate := validator.New()
	if err := validate.Struct(dto); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			var errorDetails []map[string]string
			for _, ve := range validationErrors {
				errorDetails = append(errorDetails, map[string]string{
					"field":   ve.Field(),
					"tag":     ve.Tag(),
					"value":   fmt.Sprintf("%v", ve.Value()),
					"message": fmt.Sprintf("Field '%s' failed validation with tag '%s'", ve.Field(), ve.Tag()),
				})
			}
			return errorDetails, nil
		}
		return nil, err
	}
	return nil, nil
}
