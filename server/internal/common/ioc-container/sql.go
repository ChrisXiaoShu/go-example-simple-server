package container

import (
	"database/sql"
	"fmt"

	"github.com/pkg/errors"
)

var db *sql.DB

type DatabaseConfig struct {
	Driver   string
	Host     string
	User     string
	Password string
	DB       string
}

func OpenDatabase(cfg DatabaseConfig) (ret *sql.DB, err error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.DB,
	)

	if db, err = sql.Open(cfg.Driver, dsn); err != nil {
		err = errors.Wrapf(err, "open database")
		return
	}

	if err = db.Ping(); err != nil {
		err = errors.Wrapf(err, "ping database")
		return
	}

	ret, err = DB()

	return
}

func DB() (ret *sql.DB, err error) {
	if db == nil {
		err = errors.Errorf("db not init")
		return
	}

	ret = db

	return
}
