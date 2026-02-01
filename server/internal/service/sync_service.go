package service

import (
	"context"
	"encoding/hex"

	"github.com/gofrs/uuid"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/infrastructure/persistence"
	"xrspace.io/one-migrator/internal/repository"
	"xrspace.io/one-migrator/pkg/common/paginated"
	"xrspace.io/one-migrator/pkg/util/sliceutil"
)

func (s *service) CreateSyncRequest(ctx context.Context, args CreateSyncRequestRequest) (*CreateSyncRequestResponse, error) {
	hash, err := hex.DecodeString(args.HashHex)
	if err != nil {
		return nil, syserr.ErrValidationFailure.WithInternal(err)
	}

	request, err := entity.NewSyncRequest(entity.SyncRequestParam{
		AppID: args.AppID,
		Hash:  hash,
	})
	if err != nil {
		return nil, syserr.ErrEntityCreationFailure.WithInternal(err)
	}

	var (
		taskCount int16
		tasks     []*entity.SyncTask
	)
	if tasks, err = sliceutil.MustMap(args.Tasks, func(anyTask any) (*entity.SyncTask, error) {
		taskCount++
		return s.syncTaskFromAnyTask(request, taskCount, anyTask)
	}); err != nil {
		return nil, err
	}

	if err := s.dep.Repo.CreateSyncRequestTx(ctx, request, tasks); err != nil {
		switch err {
		case persistence.ErrDuplicateKey:
			return nil, syserr.ErrEntityExisted.WithInternal(err)
		}

		return nil, syserr.ErrEntityCreationFailure.WithInternal(err)
	}

	go s.scheduleSyncTasks(tasks)

	return &CreateSyncRequestResponse{
		ID: request.ID,
	}, nil
}

func (s *service) syncTaskFromAnyTask(request *entity.SyncRequest, idxTask int16, anyTask any) (*entity.SyncTask, error) {
	switch t := anyTask.(type) {
	case CreateSyncRequestS3Task:
		return s.s3TaskFromCreateSyncRequest(request, idxTask, t)
	case CreateSyncRequestDataTask:
		return s.dataTaskFromCreateSyncRequest(request, idxTask, t)
	default:
		return nil, syserr.ErrInvalidSyncTaskType.WithSelfInternal()
	}
}

func (s *service) scheduleSyncTasks(tasks []*entity.SyncTask) {
	defer func() {
		if r := recover(); r != nil {
			log.Info().Msgf("Recovered from panic: %v", r)
		}
	}()

	ctx := context.Background()
	for _, t := range tasks {
		if isSucceed := s.executeSyncTask(ctx, t); !isSucceed {
			return
		}
	}
}

// TODO: consider to put task execute workflow control into some template pattern
// scheduleSyncTask return if task succeed
func (s *service) executeSyncTask(ctx context.Context, task *entity.SyncTask) bool {
	log.Info().
		Str("request_id", task.RequestID.String()).
		Str("task_id", task.ID.String()).
		Str("task_type", task.Type.String()).
		Msgf("execute sync task")

	updateTaskStatusFunc := func(ctx context.Context, taskID uuid.UUID, statusToUpdate entity.SyncTaskStatus) error {
		log.Info().
			Str("task_id", taskID.String()).
			Msgf("execute sync task - update task status to (%s)", statusToUpdate.String())

		if err := s.dep.Repo.UpdateSyncTaskTx(ctx, taskID, func(old entity.SyncTask) (new entity.SyncTask, err error) {
			return old, old.Update(entity.UpdateSyncTaskArgs{
				Status: &statusToUpdate,
			})
		}); err != nil {
			log.Error().Stack().
				Err(err).
				Str("task_id", task.ID.String()).
				Str("status", statusToUpdate.String()).
				Msgf("failed to update task")

			return errors.Wrapf(err, "update task(%s) status to %s", taskID.String(), statusToUpdate.String())
		}

		return nil
	}

	// update task status to processing
	if err := updateTaskStatusFunc(ctx, task.ID, entity.SyncTaskStatusProcessing); err != nil {
		return false
	}

	// perform task
	statusToUpdate := entity.SyncTaskStatusCompleted
	if err := s.executeSyncTaskByType(ctx, task); err != nil {
		log.Error().Stack().Err(err).Str("task_id", task.ID.String()).Msg("perform task")
		statusToUpdate = entity.SyncTaskStatusFailed
	}

	// update task status after performing
	if err := updateTaskStatusFunc(ctx, task.ID, statusToUpdate); err != nil {
		return false
	}

	return statusToUpdate == entity.SyncTaskStatusCompleted
}

func (s *service) executeSyncTaskByType(_ context.Context, task *entity.SyncTask) error {
	switch task.Type {
	case entity.SyncTaskTypeS3:
		return s.executeS3Task(task)
	case entity.SyncTaskTypeData:
		return s.executeDataTask(task)
	default:
		return nil
	}
}

func (s *service) GetSyncRequest(ctx context.Context, args GetSyncRequestRequest) (*GetSyncRequestResponse, error) {
	request, err := s.dep.Repo.GetSyncRequest(ctx, repository.GetSyncRequestFilter{
		ID: &args.ID,
	}, repository.GetSyncRequestOption{
		JoinTask:       true,
		JoinTaskDetail: true,
	})
	if err != nil {
		return nil, syserr.ErrEntityNotFound.WithInternal(err)
	}

	return &GetSyncRequestResponse{
		SyncRequest: request,
	}, nil
}

func (s *service) ListSyncRequest(ctx context.Context, args ListSyncRequestRequest) (*ListSyncRequestResponse, error) {
	// pre-build empty response
	resp := &ListSyncRequestResponse{
		paginated.NewResponse([]*entity.SyncRequest{}, 0),
	}

	listResp, err := s.dep.Repo.ListSyncRequest(ctx, repository.ListSyncRequestFilter{
		AppID:           &args.AppID,
		IDs:             args.IDs,
		PaginationQuery: args.PaginationQuery,
	}, repository.ListSyncRequestOption{
		JoinTask:       true,
		JoinTaskDetail: true,
	})
	if err != nil {
		// do not return err in list query, return empty instead
		log.Error().Stack().Err(err).Msgf("list sync request")
		return resp, nil
	}

	resp.Total = listResp.Total
	resp.Items = listResp.Items

	return resp, nil
}
