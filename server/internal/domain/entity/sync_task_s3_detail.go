package entity

import (
	"github.com/gofrs/uuid"
	"github.com/pkg/errors"

	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/common/validator"
)

type SyncTaskS3DetailsParam SyncTaskS3Detail

type SyncTaskS3Detail struct {
	ID                uuid.UUID `json:"id" validate:"required,uuid"`
	TaskID            uuid.UUID `json:"task_id" validate:"required,uuid"`
	SourceBucket      string    `json:"source_bucket" validate:"required"`
	DestinationBucket string    `json:"destination_bucket" validate:"required"`
	Files             []string  `json:"files" validate:"min=1"`
}

func NewSyncTaskS3Detail(param SyncTaskS3DetailsParam) (*SyncTaskS3Detail, error) {
	id, err := uuid.NewV4()
	if err != nil {
		return nil, errors.Wrap(err, "generate uuid")
	}

	param.ID = id

	return NewSyncTaskS3DetailFrom(param)
}

func NewSyncTaskS3DetailFrom(param SyncTaskS3DetailsParam) (*SyncTaskS3Detail, error) {
	ret := &SyncTaskS3Detail{
		ID:                param.ID,
		TaskID:            param.TaskID,
		SourceBucket:      param.SourceBucket,
		DestinationBucket: param.DestinationBucket,
		Files:             param.Files,
	}
	return ret, ret.Validate()
}

func (d *SyncTaskS3Detail) Validate() (err error) {
	if err = validator.Struct(d); err != nil {
		err = syserr.ErrValidationFailure.WithInternal(err)
		return
	}

	return
}
