package repository

import (
	"context"

	"github.com/gofrs/uuid"

	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/pkg/common/paginated"
)

type GetSyncTaskFilter struct {
	ID     *uuid.UUID
	Status *entity.SyncTaskStatus
}

type GetSyncTaskOption struct {
	JoinRequest bool
	JoinDetail  bool
}

type ListSyncTaskFilter struct {
	RequestID       *uuid.UUID
	PaginationQuery *paginated.Query
}

type ListSyncTaskOption struct {
	JoinRequest bool
	JoinDetail  bool
}

type syncTaskReadRepository interface {
	GetSyncTask(ctx context.Context, filter GetSyncTaskFilter, option GetSyncTaskOption) (*entity.SyncTask, error)
	ListSyncTask(ctx context.Context, filter ListSyncTaskFilter, option ListSyncTaskOption) (*paginated.Response[*entity.SyncTask], error)
}

type syncTaskWriteRepository interface {
	syncTaskReadRepository
	CreateSyncTaskTx(ctx context.Context, e *entity.SyncTask) error
	UpdateSyncTaskTx(
		ctx context.Context,
		id uuid.UUID,
		updateFuncInTx func(old entity.SyncTask) (new entity.SyncTask, err error),
	) error
	DeleteSyncTaskTx(
		ctx context.Context,
		id uuid.UUID,
	) error
}
