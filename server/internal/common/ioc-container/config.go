package container

import (
	"github.com/pkg/errors"

	"xrspace.io/one-migrator/configs"
)

var config *configs.Configs

func LoadConfigs() (ret *configs.Configs, err error) {
	if config, err = configs.Load(); err != nil {
		err = errors.Wrapf(err, "load configs")
		return
	}

	ret, err = Configs()

	return
}

func Configs() (ret *configs.Configs, err error) {
	if config == nil {
		err = errors.Errorf("config not init")
		return
	}

	ret = config

	return
}
