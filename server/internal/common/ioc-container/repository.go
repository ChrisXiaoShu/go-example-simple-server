package container

import (
	"database/sql"

	"github.com/pkg/errors"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres"
	"xrspace.io/one-migrator/internal/repository"
)

var repo repository.IRepository

type RepositoryConfig struct {
	DB *sql.DB
}

func LoadRepository(cfg RepositoryConfig) (ret repository.IRepository, err error) {
	if repo, err = postgres.NewRepository(cfg.DB); err != nil {
		err = errors.Wrapf(err, "new repository")
		return
	}

	ret, err = Repo()

	return
}

func Repo() (ret repository.IRepository, err error) {
	if repo == nil {
		err = errors.Errorf("repository not init")
		return
	}

	ret = repo

	return
}
