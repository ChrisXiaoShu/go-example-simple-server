package entity

import (
	"time"

	"github.com/gofrs/uuid"
	"github.com/pkg/errors"

	"xrspace.io/one-migrator/internal/common/validator"
)

type BaseEntityParam BaseEntity

type BaseEntity struct {
	ID        uuid.UUID  `json:"id" validate:"required,uuid"`
	CreatedAt time.Time  `json:"created_at" validate:"required"`
	UpdatedAt time.Time  `json:"updated_at" validate:"required"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

func NewBaseEntity() (*BaseEntity, error) {
	id, err := uuid.NewV4()
	if err != nil {
		return nil, errors.Wrap(err, "generate uuid")
	}

	now := time.Now()

	return NewBaseEntityFrom(&BaseEntityParam{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

func NewBaseEntityFrom(param *BaseEntityParam) (*BaseEntity, error) {
	ret := &BaseEntity{
		ID:        param.ID,
		CreatedAt: param.CreatedAt,
		UpdatedAt: param.UpdatedAt,
		DeletedAt: param.DeletedAt,
	}

	return ret, ret.Validate()
}

func (b *BaseEntity) Validate() error {
	return validator.Struct(b)
}
