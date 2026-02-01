package controller

import (
	"github.com/pkg/errors"

	"xrspace.io/one-migrator/internal/common/validator"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/service"
	"xrspace.io/one-migrator/pkg/util/sliceutil"
)

func (h dtoHelper) fromSyncTask(e *entity.SyncTask) SyncTask {
	if e == nil {
		return SyncTask{}
	}

	return SyncTask{
		Id:         e.ID.String(),
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
		Type:       SyncTaskType(e.Type.String()),
		Status:     SyncTaskStatus(e.Status.String()),
		Sequence:   int(e.Sequence),
		S3Detail:   h.fromSyncTaskS3Detail(e.S3Detail),
		DataDetail: h.fromSyncTaskDataDetail(e.DataDetail),
	}
}

func (dtoHelper) fromSyncTaskS3Detail(e *entity.SyncTaskS3Detail) *SyncTaskS3Detail {
	if e == nil {
		return nil
	}

	return &SyncTaskS3Detail{
		SourceBucket:      e.SourceBucket,
		DestinationBucket: e.DestinationBucket,
		Files:             e.Files,
	}
}

func (dtoHelper) fromSyncTaskDataDetail(e *entity.SyncTaskDataDetail) *SyncTaskDataDetail {
	if e == nil {
		return nil
	}

	return &SyncTaskDataDetail{
		Version:    int(e.Version),
		EventTopic: e.EventTopic,
		Filepath:   e.Filepath,
	}
}

func (h dtoHelper) toCreateSyncRequestTask(task DataSyncTaskItem) (any, error) {
	if t, err := task.AsCreateSyncRequestS3Task(); err == nil && validator.Struct(t) == nil {
		return service.CreateSyncRequestS3Task{
			Source:      t.Source,
			Destination: t.Destination,
			Files:       t.Files,
		}, nil

	}

	if t, err := task.AsCreateSyncRequestDataTask(); err == nil && validator.Struct(t) == nil {
		return service.CreateSyncRequestDataTask{
			Version:    int16(t.Version),
			EventTopic: t.EventTopic,
			Filepath:   t.Filepath,
		}, nil
	}

	return nil, errors.Errorf("invalid task body")
}

func (h dtoHelper) fromSyncRequest(e *entity.SyncRequest) SyncRequest {
	if e == nil {
		return SyncRequest{}
	}

	return SyncRequest{
		Id:        e.ID.String(),
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		Tasks: sliceutil.Map(e.ReadOnlyTasks, func(t *entity.SyncTask) SyncTask {
			return h.fromSyncTask(t)
		}),
	}
}
