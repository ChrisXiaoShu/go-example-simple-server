package validator

import (
	goValidator "github.com/go-playground/validator/v10"
	"github.com/pkg/errors"
)

var validator *goValidator.Validate

func Init() (err error) {
	validator = goValidator.New()
	for _, cv := range customValidators {
		if err = validator.RegisterValidation(cv.Name, cv.Fn); err != nil {
			err = errors.Wrapf(err, "register cutsomized validation %+v", cv.Name)
			return
		}
	}

	return
}

func Struct(s any) error {
	if err := ensureInit(); err != nil {
		return err
	}

	return validator.Struct(s)
}

func ensureInit() error {
	if validator == nil {
		return errors.New("validator not init")
	}

	return nil
}
