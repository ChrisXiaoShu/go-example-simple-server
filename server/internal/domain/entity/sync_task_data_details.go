package entity

import (
	"github.com/gofrs/uuid"
	"github.com/pkg/errors"

	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/common/validator"
)

type SyncTaskDataDetailParam SyncTaskDataDetail

type SyncTaskDataDetail struct {
	ID         uuid.UUID `json:"id" validate:"required,uuid"`
	TaskID     uuid.UUID `json:"task_id" validate:"required,uuid"`
	Version    int16     `json:"version" validate:"required"`
	EventTopic string    `json:"event_topic" validate:"required"`
	Filepath   string    `json:"filepath" validate:"required"`
}

func NewSyncTaskDataDetail(param SyncTaskDataDetailParam) (*SyncTaskDataDetail, error) {
	id, err := uuid.NewV4()
	if err != nil {
		return nil, errors.Wrap(err, "generate uuid")
	}

	param.ID = id

	return NewSyncTaskDataDetailFrom(param)
}

func NewSyncTaskDataDetailFrom(param SyncTaskDataDetailParam) (*SyncTaskDataDetail, error) {
	ret := &SyncTaskDataDetail{
		ID:         param.ID,
		TaskID:     param.TaskID,
		Version:    param.Version,
		EventTopic: param.EventTopic,
		Filepath:   param.Filepath,
	}
	return ret, ret.Validate()
}

func (d *SyncTaskDataDetail) Validate() (err error) {
	if err = validator.Struct(d); err != nil {
		err = syserr.ErrValidationFailure.WithInternal(err)
		return
	}

	return
}
