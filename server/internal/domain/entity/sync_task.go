package entity

import (
	"github.com/gofrs/uuid"
	"github.com/pkg/errors"

	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/common/validator"
)

type SyncTaskType uint8

const (
	SyncTaskTypeS3 SyncTaskType = iota + 1
	_                           // 2 reserved
	_                           // 3 reserved
	SyncTaskTypeData
	_ // 5 reserved
)

func NewSyncTaskTypeFromString(s string) (ret SyncTaskType, err error) {
	switch s {
	case SyncTaskTypeS3.String():
		ret = SyncTaskTypeS3
	case SyncTaskTypeData.String():
		ret = SyncTaskTypeData
	default:
		err = errors.Errorf("invalid SyncTaskType %s", s)
	}

	return
}

func NewSyncTaskTypeFromUint(i uint8) (ret SyncTaskType, err error) {
	switch i {
	case SyncTaskTypeS3.Uint8():
		ret = SyncTaskTypeS3
	case SyncTaskTypeData.Uint8():
		ret = SyncTaskTypeData
	default:
		err = errors.Errorf("invalid SyncTaskType %d", i)
	}

	return
}

func (s SyncTaskType) String() string {
	switch s {
	case SyncTaskTypeS3:
		return "s3"
	case SyncTaskTypeData:
		return "data"
	default:
		panic(errors.Errorf("invalid SyncTaskType %d", s))
	}
}

func (s SyncTaskType) Uint8() uint8 {
	if !s.IsValid() {
		panic(errors.Errorf("invalid SyncTaskType %d", s))
	}

	return uint8(s)
}

func (s SyncTaskType) IsValid() bool {
	switch s {
	case SyncTaskTypeS3, SyncTaskTypeData:
		return true
	default:
		return false
	}
}

type SyncTaskStatus uint8

const (
	SyncTaskStatusInit SyncTaskStatus = iota + 1
	_                                 // 2 reserved
	_                                 // 3 reserved
	SyncTaskStatusProcessing
	_ // 5 reserved
	_ // 6 reserved
	SyncTaskStatusPending
	SyncTaskStatusCompleted
	_ // 9 reserved
	_ // 10 reserved
	SyncTaskStatusFailed
	_ // 12 reserved
	_ // 13 reserved
	SyncTaskStatusCanceled
)

func NewSyncTaskStatusFromString(s string) (ret SyncTaskStatus, err error) {
	switch s {
	case SyncTaskStatusInit.String():
		ret = SyncTaskStatusInit
	case SyncTaskStatusProcessing.String():
		ret = SyncTaskStatusProcessing
	case SyncTaskStatusCompleted.String():
		ret = SyncTaskStatusCompleted
	case SyncTaskStatusFailed.String():
		ret = SyncTaskStatusFailed
	case SyncTaskStatusCanceled.String():
		ret = SyncTaskStatusCanceled
	default:
		err = errors.Errorf("invalid SyncTaskStatus %s", s)
	}

	return
}

func NewSyncTaskStatusFromUint(i uint8) (ret SyncTaskStatus, err error) {
	switch i {
	case SyncTaskStatusInit.Uint8():
		ret = SyncTaskStatusInit
	case SyncTaskStatusProcessing.Uint8():
		ret = SyncTaskStatusProcessing
	case SyncTaskStatusCompleted.Uint8():
		ret = SyncTaskStatusCompleted
	case SyncTaskStatusFailed.Uint8():
		ret = SyncTaskStatusFailed
	case SyncTaskStatusCanceled.Uint8():
		ret = SyncTaskStatusCanceled
	default:
		err = errors.Errorf("invalid SyncTaskStatus %d", i)
	}

	return
}

func (s SyncTaskStatus) String() string {
	switch s {
	case SyncTaskStatusInit:
		return "init"
	case SyncTaskStatusProcessing:
		return "processing"
	case SyncTaskStatusPending:
		return "pending"
	case SyncTaskStatusCompleted:
		return "completed"
	case SyncTaskStatusFailed:
		return "failed"
	case SyncTaskStatusCanceled:
		return "canceled"
	default:
		panic(errors.Errorf("invalid SyncTaskStatus %d", s))
	}
}

func (s SyncTaskStatus) Uint8() uint8 {
	if !s.IsValid() {
		panic(errors.Errorf("invalid SyncTaskStatus %d", s))
	}

	return uint8(s)
}

func (s SyncTaskStatus) IsValid() bool {
	switch s {
	case SyncTaskStatusInit,
		SyncTaskStatusProcessing,
		SyncTaskStatusPending,
		SyncTaskStatusCompleted,
		SyncTaskStatusFailed,
		SyncTaskStatusCanceled:
		return true
	default:
		return false
	}
}

type SyncTaskParam SyncTask

type SyncTask struct {
	*BaseEntity
	RequestID uuid.UUID      `json:"request_id" validate:"required"`
	Status    SyncTaskStatus `json:"status" validate:"required"`
	Type      SyncTaskType   `json:"type" validate:"required"`
	Sequence  int16          `json:"sequence" validate:"required"`

	Request    *SyncRequest        `json:"request" validate:"omitempty"`
	S3Detail   *SyncTaskS3Detail   `json:"s3_detail" validate:"omitempty"`
	DataDetail *SyncTaskDataDetail `json:"data_detail" validate:"omitempty"`
}

func NewSyncTask(param SyncTaskParam) (*SyncTask, error) {
	base, err := NewBaseEntity()
	if err != nil {
		return nil, err
	}

	param.BaseEntity = base
	param.Status = SyncTaskStatusInit

	return NewSyncTaskFrom(param)
}

func NewSyncTaskFrom(param SyncTaskParam) (*SyncTask, error) {
	ret := &SyncTask{
		BaseEntity: param.BaseEntity,
		RequestID:  param.RequestID,
		Status:     param.Status,
		Type:       param.Type,
		Sequence:   param.Sequence,
		Request:    param.Request,
		S3Detail:   param.S3Detail,
		DataDetail: param.DataDetail,
	}
	return ret, ret.Validate()
}

type UpdateSyncTaskArgs struct {
	Status *SyncTaskStatus
}

func (t *SyncTask) Update(args UpdateSyncTaskArgs) (err error) {
	if args.Status != nil {
		if !t.isValidNewStatus(*args.Status) {
			err = syserr.ErrInvalidNewSyncTaskStatus
			return
		}

		t.Status = *args.Status
	}

	return
}

func (t *SyncTask) isValidNewStatus(newStatus SyncTaskStatus) bool {
	switch t.Status {
	case SyncTaskStatusInit:
		return newStatus == SyncTaskStatusProcessing || newStatus == SyncTaskStatusCanceled
	case SyncTaskStatusProcessing:
		return newStatus == SyncTaskStatusCompleted || newStatus == SyncTaskStatusFailed || newStatus == SyncTaskStatusCanceled
	default:
		return false
	}
}

func (t *SyncTask) Validate() (err error) {
	if !t.Status.IsValid() {
		err = syserr.ErrInvalidSyncTaskStatus.WithSelfInternal()
		return
	}

	if err = validator.Struct(t); err != nil {
		err = syserr.ErrValidationFailure.WithInternal(err)
		return
	}

	return
}
