package configs

import (
	"github.com/pkg/errors"
)

type Service struct {
	Port     string `mapstructure:"SERVICE_PORT" validate:"required"`
	Timezone string `mapstructure:"SERVICE_TIMEZONE" validate:"required"`
}

func (c *Configs) loadService() (err error) {
	if err = c.v.Unmarshal(&c.Service); err != nil {
		err = errors.Wrapf(err, "load service")
		return
	}

	return
}
