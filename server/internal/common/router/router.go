package router

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go-micro.dev/v5/broker"

	"xrspace.io/one-migrator/internal/common/controller"
	"xrspace.io/one-migrator/internal/repository"
	"xrspace.io/one-migrator/internal/service"
)

type Router struct {
	*echo.Echo
}

type Dependency struct {
	Repo                repository.IRepository
	Broker              broker.Broker
	TaskBrokerQueueName string
}

func NewRouter(dep Dependency) (ret *Router) {
	ret = &Router{
		Echo: echo.New(),
	}

	ret.Use(middleware.Recover())

	ret.registerStructValidator()
	ret.registerErrorHandler()

	server := controller.NewHTTPServer(service.NewService(service.Dependency{
		Repo:                dep.Repo,
		Broker:              dep.Broker,
		TaskBrokerQueueName: dep.TaskBrokerQueueName,
	}))

	controller.RegisterHandlers(ret, server)

	return
}
