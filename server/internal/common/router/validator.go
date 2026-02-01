package router

import (
	"github.com/labstack/echo/v4"
	"xrspace.io/one-migrator/internal/common/validator"
)

var _ echo.Validator = (*structValidator)(nil)

type structValidator struct{}

func (s *structValidator) Validate(i interface{}) error {
	return validator.Struct(i)
}

func (r *Router) registerStructValidator() {
	r.Validator = &structValidator{}
}
