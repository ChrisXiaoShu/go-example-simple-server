package mapper

import (
	"github.com/volatiletech/null/v8"

	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/model"
	"xrspace.io/one-migrator/pkg/util/sliceutil"
)

type SyncRequestMapper struct{}

func (m SyncRequestMapper) ToDomainList(mds []*model.SyncRequest) ([]*entity.SyncRequest, error) {
	return sliceutil.MustMap(mds, func(md *model.SyncRequest) (*entity.SyncRequest, error) {
		return m.ToDomain(md)
	})
}

func (SyncRequestMapper) ToDomain(md *model.SyncRequest) (*entity.SyncRequest, error) {
	base, err := baseMapper{}.toDomain(baseModelParam{
		ID:        md.ID,
		CreatedAt: md.CreatedAt,
		UpdatedAt: md.UpdatedAt,
		DeletedAt: md.DeletedAt,
	})
	if err != nil {
		return nil, err
	}

	var tasks []*entity.SyncTask
	if md.R != nil {
		if md.R.RequestSyncTasks != nil {
			if tasks, err = (SyncTaskMapper{}).ToDomainList(md.R.RequestSyncTasks); err != nil {
				return nil, err
			}
		}
	}

	return entity.NewSyncRequestFrom(entity.SyncRequestParam{
		BaseEntity:    base,
		AppID:         md.AppID,
		Hash:          md.Hash,
		ReadOnlyTasks: tasks,
	})
}

func (SyncRequestMapper) ToModel(e *entity.SyncRequest) (*model.SyncRequest, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}

	return &model.SyncRequest{
		ID:        e.ID.String(),
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		DeletedAt: null.TimeFromPtr(e.DeletedAt),
		AppID:     e.AppID,
		Hash:      e.Hash,
	}, nil
}
