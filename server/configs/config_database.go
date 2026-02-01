package configs

import (
	"github.com/pkg/errors"
)

type Database struct {
	Driver   string `mapstructure:"DATABASE_DRIVER" validate:"required"`
	Host     string `mapstructure:"DATABASE_HOST" validate:"required"`
	Port     string `mapstructure:"DATABASE_PORT" validate:"required"`
	User     string `mapstructure:"DATABASE_USER" validate:"required"`
	Password string `mapstructure:"DATABASE_PASSWORD" validate:"required"`
	DB       string `mapstructure:"DATABASE_DB" validate:"required"`
}

func (c *Configs) loadDatabase() (err error) {
	if err = c.v.Unmarshal(&c.Database); err != nil {
		err = errors.Wrapf(err, "load database")
		return
	}

	return
}
