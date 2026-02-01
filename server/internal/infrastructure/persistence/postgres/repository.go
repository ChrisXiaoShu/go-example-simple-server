package postgres

import (
	"context"
	"database/sql"

	"github.com/lib/pq"
	"github.com/pkg/errors"
	"go.uber.org/multierr"

	"xrspace.io/one-migrator/internal/infrastructure/persistence"
	repo "xrspace.io/one-migrator/internal/repository"
)

var _ repo.IRepository = (*repository)(nil)

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (repo.IRepository, error) {
	if db == nil {
		return nil, errors.Errorf("missing db")
	}

	return &repository{
		db: db,
	}, nil
}

func (r *repository) retErr(err error) error {
	if err == nil {
		return nil
	}

	persistenceErr := &persistence.PersistenceErr{}
	if errors.As(err, &persistenceErr) {
		return err
	}

	pqErr := &pq.Error{}
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505":
			return persistence.ErrDuplicateKey.WithInternal(err)
		}
	}

	if errors.Is(err, sql.ErrNoRows) {
		return persistence.ErrRecordNotFound.WithInternal(err)
	}

	return persistence.NewPersistenceErr().WithInternal(err)
}

func (r *repository) beginTx(ctx context.Context) (tx *sql.Tx, err error) {
	if tx, err = r.db.BeginTx(ctx, nil); err != nil {
		err = persistence.ErrBeginTxFailure.WithInternal(err)
		return
	}

	return
}

func (r *repository) endTx(txErr error, tx *sql.Tx) (err error) {
	if txErr != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			combinedErr := multierr.Combine(
				txErr,
				persistence.ErrRollbackTxFailure.WithInternal(rollbackErr),
			)
			err = persistence.ErrMultiErrors.WithInternal(combinedErr)
			return
		}

		err = txErr
		return
	}

	if commitErr := tx.Commit(); commitErr != nil {
		err = persistence.ErrCommitTxFailure.WithInternal(err)
		return
	}

	return
}
