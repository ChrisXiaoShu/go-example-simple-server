package entity

import (
	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/common/validator"
)

type SyncRequestParam SyncRequest

type SyncRequest struct {
	*BaseEntity
	AppID string `json:"app_id" validate:"required"`
	Hash  []byte `json:"hash" validate:"required,gt=0"`

	ReadOnlyTasks []*SyncTask `json:"tasks" validate:"omitempty"`
}

func NewSyncRequest(param SyncRequestParam) (*SyncRequest, error) {
	base, err := NewBaseEntity()
	if err != nil {
		return nil, err
	}

	param.BaseEntity = base

	return NewSyncRequestFrom(param)
}

func NewSyncRequestFrom(param SyncRequestParam) (*SyncRequest, error) {
	ret := &SyncRequest{
		BaseEntity:    param.BaseEntity,
		AppID:         param.AppID,
		Hash:          param.Hash,
		ReadOnlyTasks: param.ReadOnlyTasks,
	}
	return ret, ret.Validate()
}

func (t *SyncRequest) Validate() (err error) {
	if err = validator.Struct(t); err != nil {
		err = syserr.ErrValidationFailure.WithInternal(err)
		return
	}

	return
}
