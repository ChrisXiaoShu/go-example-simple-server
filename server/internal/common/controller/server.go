package controller

import (
	"github.com/labstack/echo/v4"
	"xrspace.io/one-migrator/internal/service"
)

var _ ServerInterface = (*HTTPServer)(nil)

type HTTPServer struct {
	service.IService
}

func NewHTTPServer(service service.IService) *HTTPServer {
	return &HTTPServer{
		IService: service,
	}
}

func (h *HTTPServer) shouldBind(ctx echo.Context, obj any) (err error) {
	if err = ctx.Bind(obj); err != nil {
		return
	}

	if err = ctx.Validate(obj); err != nil {
		return
	}

	return
}
