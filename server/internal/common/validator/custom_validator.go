package validator

import (
	goValidator "github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/gofrs/uuid"
)

type customValidator struct {
	Name string
	Fn   goValidator.Func
}

var customValidators = []customValidator{
	{
		Name: "uuid_string",
		Fn:   validateUUIDString,
	},
	{
		Name: "notblank",
		Fn:   validators.NotBlank,
	},
}

func validateUUIDString(fl goValidator.FieldLevel) bool {
	if val, ok := fl.Field().Interface().(string); ok {
		return !uuid.FromStringOrNil(val).IsNil()
	}
	return false
}
