package main

import (
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/ziflex/lecho/v3"
	"go-micro.dev/v5/broker"

	"xrspace.io/one-migrator/configs"
	container "xrspace.io/one-migrator/internal/common/ioc-container"
	"xrspace.io/one-migrator/internal/common/router"
	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/common/validator"
	"xrspace.io/one-migrator/internal/repository"
)

type serviceLoader struct {
	cfg *configs.Configs
}

func (l *serviceLoader) initValidator() error {
	return validator.Init()
}

func (l *serviceLoader) initLogger() error {
	zerolog.ErrorStackMarshaler = func(err error) interface{} {
		type stackTracer interface {
			StackTrace() errors.StackTrace
		}

		if err, ok := err.(stackTracer); ok {
			return err.StackTrace()
		}

		switch e := err.(type) {
		case *syserr.SysErr:
			if e.Internal() == nil {
				return nil
			}

			if internalErr, ok := e.Internal().(stackTracer); ok {
				return internalErr.StackTrace()
			}

			return nil
		default:
			return nil
		}
	}

	return nil
}

func (l *serviceLoader) initContainer() (err error) {
	if err = container.Load(); err != nil {
		return
	}

	if l.cfg, err = container.Configs(); err != nil {
		return
	}

	return
}

func (l *serviceLoader) setupTimezone() (err error) {
	var (
		timezone string
		loc      *time.Location
	)

	timezone = l.cfg.Service.Timezone

	if loc, err = time.LoadLocation(timezone); err != nil {
		log.Info().Msgf("failed to set server timezone to %s, fallback to %s", timezone, time.UTC.String())

		timezone = time.UTC.String()
		if loc, err = time.LoadLocation(timezone); err != nil {
			err = errors.WithStack(err)
			log.Info().Msgf("failed to set server timezone to %s, skip", timezone)

			return
		}
	}

	log.Info().Msgf("set server timezone to %s", timezone)

	// this is setting the global timezone
	time.Local = loc

	log.Info().Msgf("%-20s: %v", "server-time", time.Now())
	log.Info().Msgf("%-20s: %v", "server-time in UTC", time.Now().UTC())

	return
}

func (l *serviceLoader) start() (err error) {
	var (
		repo      repository.IRepository
		sqsBroker broker.Broker
	)

	if repo, err = container.Repo(); err != nil {
		return
	}

	if sqsBroker, err = container.SQSBroker(); err != nil {
		return
	}

	router := router.NewRouter(router.Dependency{
		Repo:                repo,
		Broker:              sqsBroker,
		TaskBrokerQueueName: l.cfg.Brokers.SQS.QueueName,
	})
	router.Logger = lecho.From(log.Logger)

	if err = router.Start(fmt.Sprintf(":%s", l.cfg.Service.Port)); err != nil {
		err = errors.WithStack(err)
		return
	}

	return
}

func main() {
	loader := serviceLoader{}

	if err := loader.initLogger(); err != nil {
		log.Fatal().Err(err).Msg("init logger")
	}

	if err := loader.initValidator(); err != nil {
		log.Fatal().Err(err).Msg("init validator")
	}

	if err := loader.initContainer(); err != nil {
		log.Fatal().Err(err).Msg("init container")
	}

	if err := loader.setupTimezone(); err != nil {
		log.Fatal().Err(err).Msg("setup server timezone")
	}

	if err := loader.start(); err != nil {
		log.Fatal().Err(err).Msg("start server")
	}
}
