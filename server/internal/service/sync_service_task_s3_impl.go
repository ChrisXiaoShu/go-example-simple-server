package service

import (
	"xrspace.io/one-migrator/internal/common/cli/awscli"
	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/domain/entity"
)

func (s *service) s3TaskFromCreateSyncRequest(request *entity.SyncRequest, idxTask int16, t CreateSyncRequestS3Task) (*entity.SyncTask, error) {
	task, err := entity.NewSyncTask(entity.SyncTaskParam{
		Type:      entity.SyncTaskTypeS3,
		RequestID: request.ID,
		Sequence:  idxTask,
	})
	if err != nil {
		return nil, syserr.ErrEntityCreationFailure.WithInternal(err)
	}

	s3Detail, err := entity.NewSyncTaskS3Detail(entity.SyncTaskS3DetailsParam{
		TaskID:            task.ID,
		SourceBucket:      t.Source,
		DestinationBucket: t.Destination,
		Files:             t.Files,
	})
	if err != nil {
		return nil, syserr.ErrEntityCreationFailure.WithInternal(err)
	}

	task.S3Detail = s3Detail

	return task, nil
}

func (s *service) executeS3Task(task *entity.SyncTask) error {
	if task.Type != entity.SyncTaskTypeS3 {
		return syserr.ErrInvalidSyncTaskType.WithSelfInternal()
	}

	if task.S3Detail == nil {
		return syserr.ErrInvalidSyncTaskDetail.WithSelfInternal()
	}

	if err := awscli.S3Sync(awscli.S3SyncRequest{
		SrcBucket: task.S3Detail.SourceBucket,
		DstBucket: task.S3Detail.DestinationBucket,
		Excludes:  []string{"*"},
		Includes:  task.S3Detail.Files,
	}); err != nil {
		return syserr.ErrPerformTaskFailure.WithInternal(err)
	}

	return nil
}
