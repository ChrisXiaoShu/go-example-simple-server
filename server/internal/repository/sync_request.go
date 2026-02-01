package repository

import (
	"context"

	"github.com/gofrs/uuid"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/pkg/common/paginated"
)

type GetSyncRequestFilter struct {
	ID *uuid.UUID
}

type GetSyncRequestOption struct {
	JoinTask       bool
	JoinTaskDetail bool
}

type ListSyncRequestFilter struct {
	AppID           *string
	IDs             []uuid.UUID
	PaginationQuery *paginated.Query
}

type ListSyncRequestOption struct {
	JoinTask       bool
	JoinTaskDetail bool
}

type syncRequestReadRepository interface {
	GetSyncRequest(ctx context.Context, filter GetSyncRequestFilter, option GetSyncRequestOption) (*entity.SyncRequest, error)
	ListSyncRequest(ctx context.Context, filter ListSyncRequestFilter, option ListSyncRequestOption) (*paginated.Response[*entity.SyncRequest], error)
}

type syncRequestWriteRepository interface {
	syncRequestReadRepository
	CreateSyncRequestTx(ctx context.Context, request *entity.SyncRequest, tasks []*entity.SyncTask) error
}
