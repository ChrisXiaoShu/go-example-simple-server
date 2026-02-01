package service

import (
	"context"

	"github.com/gofrs/uuid"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/pkg/common/paginated"
)

type CreateSyncRequestS3Task struct {
	Source      string
	Destination string
	Files       []string
}

type CreateSyncRequestDataTask struct {
	Version    int16
	EventTopic string
	Filepath   string
}

type CreateSyncRequestRequest struct {
	AppID   string
	HashHex string
	Tasks   []any
}

type CreateSyncRequestResponse struct {
	ID uuid.UUID
}

type GetSyncRequestRequest struct {
	ID uuid.UUID
}

type GetSyncRequestResponse struct {
	*entity.SyncRequest
}

type ListSyncRequestRequest struct {
	AppID           string
	IDs             []uuid.UUID
	PaginationQuery *paginated.Query
}

type ListSyncRequestResponse struct {
	*paginated.Response[*entity.SyncRequest]
}

type syncService interface {
	CreateSyncRequest(ctx context.Context, args CreateSyncRequestRequest) (*CreateSyncRequestResponse, error)
	GetSyncRequest(ctx context.Context, args GetSyncRequestRequest) (*GetSyncRequestResponse, error)
	ListSyncRequest(ctx context.Context, args ListSyncRequestRequest) (*ListSyncRequestResponse, error)
}
