package router

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/pkg/errors"
	"xrspace.io/one-migrator/internal/common/syserr"
)

type httpError struct {
	*echo.HTTPError
	ErrorCode string `json:"error_code"`
}

func newHttpError(statusCode int, errorCode string, err error) *httpError {
	return &httpError{
		HTTPError: echo.NewHTTPError(statusCode, err.Error()).SetInternal(err),
		ErrorCode: errorCode,
	}
}

func (r *Router) registerErrorHandler() {
	r.HTTPErrorHandler = func(err error, c echo.Context) {
		switch err {
		case syserr.ErrUnauthorized:
			err = newHttpError(http.StatusUnauthorized, err.(*syserr.SysErr).Code(), err)
		case syserr.ErrForbidden:
			err = newHttpError(http.StatusForbidden, err.(*syserr.SysErr).Code(), err)
		case syserr.ErrValidationFailure:
			err = newHttpError(http.StatusBadRequest, err.(*syserr.SysErr).Code(), err)
		case syserr.ErrEntityNotFound:
			err = newHttpError(http.StatusNotFound, err.(*syserr.SysErr).Code(), err)
		case syserr.ErrEntityExisted:
			err = newHttpError(http.StatusConflict, err.(*syserr.SysErr).Code(), err)
		case syserr.ErrEntityCreationFailure,
			syserr.ErrInvalidSyncTaskType,
			syserr.ErrInvalidSyncTaskStatus,
			syserr.ErrInvalidNewSyncTaskStatus,
			syserr.ErrInvalidSyncTaskDetail,
			syserr.ErrPerformTaskFailure:
			err = newHttpError(http.StatusBadRequest, err.(*syserr.SysErr).Code(), err)
		default:
			if he, ok := err.(*echo.HTTPError); ok {
				// currently, echo.HTTPError is thrown by the oapi-codegen framework only when binding query parameters fails
				err = newHttpError(he.Code, syserr.ErrValidationFailure.Code(), errors.Errorf("%v", he.Message))
			}

			if ve, ok := err.(validator.ValidationErrors); ok {
				err = newHttpError(http.StatusBadRequest, syserr.ErrValidationFailure.Code(), errors.Errorf("%v", ve.Error()))
			}
		}

		r.customHTTPErrorHandler(err, c)
	}
}

func (r *Router) customHTTPErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	he, ok := err.(*httpError)
	if !ok {
		sysErr := syserr.ErrInternalServerError.WithInternal(err)
		he = newHttpError(http.StatusInternalServerError, sysErr.Code(), sysErr)
	}

	// send error response
	if c.Request().Method == http.MethodHead {
		if err := c.NoContent(he.Code); err != nil {
			c.Logger().Errorf("response no-content error: %+v", err)
		}
	} else {
		if err := c.JSON(he.Code, he); err != nil {
			c.Logger().Errorf("response JSON error: %+v", err)
		}
	}

	c.Logger().Errorf("error: %+v", he.Internal)
}
