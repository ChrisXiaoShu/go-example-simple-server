package configs

import (
	"github.com/go-playground/validator/v10"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
)

type Configs struct {
	v        *viper.Viper
	Service  Service
	Database Database
	Brokers  Brokers
	K8S      K8S
}

func Load() (cfg *Configs, err error) {
	v := viper.New()
	v.AutomaticEnv()
	v.SetConfigFile("./configs/.env")

	if err = v.ReadInConfig(); err != nil {
		err = errors.Wrapf(err, "read in config")
		return
	}

	cfg = &Configs{
		v: v,
	}

	if err = cfg.load(); err != nil {
		return
	}

	if err = cfg.validate(); err != nil {
		err = errors.Wrapf(err, "validate config")
	}

	return
}

func (c *Configs) load() (err error) {
	if err = c.loadService(); err != nil {
		return
	}

	if err = c.loadDatabase(); err != nil {
		return
	}

	if err = c.loadBrokers(); err != nil {
		return
	}

	if err = c.loadK8S(); err != nil {
		return
	}

	return
}

func (c Configs) validate() error {
	return validator.New().Struct(c)
}
