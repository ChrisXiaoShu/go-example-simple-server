package service

import (
	"go-micro.dev/v5/broker"

	"xrspace.io/one-migrator/internal/repository"
)

type IService interface {
	syncService
}

var _ IService = (*service)(nil)

type Dependency struct {
	Repo                repository.IRepository
	Broker              broker.Broker
	TaskBrokerQueueName string
}

type service struct {
	dep Dependency
}

func NewService(dep Dependency) IService {
	return &service{
		dep: dep,
	}
}
