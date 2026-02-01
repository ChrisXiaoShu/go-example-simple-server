//nolint:dupl
package mapper

import (
	"github.com/gofrs/uuid"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/model"
)

type SyncTaskS3DetailMapper struct{}

func (SyncTaskS3DetailMapper) ToDomain(md *model.SyncTaskS3Detail) (*entity.SyncTaskS3Detail, error) {
	id, err := uuid.FromString(md.ID)
	if err != nil {
		return nil, err
	}

	taskID, err := uuid.FromString(md.TaskID)
	if err != nil {
		return nil, err
	}

	return entity.NewSyncTaskS3DetailFrom(entity.SyncTaskS3DetailsParam{
		ID:                id,
		TaskID:            taskID,
		SourceBucket:      md.SourceBucket,
		DestinationBucket: md.DestinationBucket,
		Files:             md.Files,
	})
}

func (SyncTaskS3DetailMapper) ToModel(e *entity.SyncTaskS3Detail) (*model.SyncTaskS3Detail, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}

	return &model.SyncTaskS3Detail{
		ID:                e.ID.String(),
		TaskID:            e.TaskID.String(),
		SourceBucket:      e.SourceBucket,
		DestinationBucket: e.DestinationBucket,
		Files:             e.Files,
	}, nil
}
