package service

import (
	"go-micro.dev/v5/broker"
	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/pkg/event"
)

func (s *service) dataTaskFromCreateSyncRequest(request *entity.SyncRequest, idxTask int16, t CreateSyncRequestDataTask) (*entity.SyncTask, error) {
	task, err := entity.NewSyncTask(entity.SyncTaskParam{
		Type:      entity.SyncTaskTypeData,
		RequestID: request.ID,
		Sequence:  idxTask,
	})
	if err != nil {
		return nil, syserr.ErrEntityCreationFailure.WithInternal(err)
	}

	dataDetail, err := entity.NewSyncTaskDataDetail(entity.SyncTaskDataDetailParam{
		TaskID:     task.ID,
		Version:    t.Version,
		EventTopic: t.EventTopic,
		Filepath:   t.Filepath,
	})
	if err != nil {
		return nil, syserr.ErrEntityCreationFailure.WithInternal(err)
	}

	task.DataDetail = dataDetail

	return task, nil
}

func (s *service) executeDataTask(task *entity.SyncTask) error {
	if task.Type != entity.SyncTaskTypeData {
		return syserr.ErrInvalidSyncTaskType.WithSelfInternal()
	}

	if task.DataDetail == nil {
		return syserr.ErrInvalidSyncTaskDetail.WithSelfInternal()
	}

	if err := s.dep.Broker.Publish(s.dep.TaskBrokerQueueName, &broker.Message{
		Header: map[string]string{
			event.EventKeyTopic:                 task.DataDetail.EventTopic,
			event.TaskEventKeyDataTaskID:        task.ID.String(),
			event.TaskEventKeyDataTaskRequestID: task.RequestID.String(),
			event.TaskEventKeyDataTaskFilepath:  task.DataDetail.Filepath,
		},
		Body: []byte(event.TaskEventPayloadDataTaskDone), // empty body will lead publish failed
	}); err != nil {
		return syserr.ErrEventPublishFailure.WithInternal(err)
	}

	return nil
}
