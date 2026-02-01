//nolint:dupl
package mapper

import (
	"github.com/gofrs/uuid"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/model"
)

type SyncTaskDataDetailMapper struct{}

func (SyncTaskDataDetailMapper) ToDomain(md *model.SyncTaskDataDetail) (*entity.SyncTaskDataDetail, error) {
	id, err := uuid.FromString(md.ID)
	if err != nil {
		return nil, err
	}

	taskID, err := uuid.FromString(md.TaskID)
	if err != nil {
		return nil, err
	}

	return entity.NewSyncTaskDataDetailFrom(entity.SyncTaskDataDetailParam{
		ID:         id,
		TaskID:     taskID,
		Version:    md.Version,
		EventTopic: md.EventTopic,
		Filepath:   md.Filepath,
	})
}

func (SyncTaskDataDetailMapper) ToModel(e *entity.SyncTaskDataDetail) (*model.SyncTaskDataDetail, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}

	return &model.SyncTaskDataDetail{
		ID:         e.ID.String(),
		TaskID:     e.TaskID.String(),
		Version:    e.Version,
		EventTopic: e.EventTopic,
		Filepath:   e.Filepath,
	}, nil
}
