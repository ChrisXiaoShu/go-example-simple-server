package mapper

import (
	"time"

	"github.com/gofrs/uuid"
	"github.com/volatiletech/null/v8"
	"xrspace.io/one-migrator/internal/domain/entity"
)

type baseMapper struct{}

type baseModelParam struct {
	ID        string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt null.Time
}

func (baseMapper) toDomain(md baseModelParam) (*entity.BaseEntity, error) {
	id, err := uuid.FromString(md.ID)
	if err != nil {
		return nil, err
	}

	var deleteAt *time.Time
	if md.DeletedAt.Valid {
		deleteAt = &md.DeletedAt.Time
	}

	return entity.NewBaseEntityFrom(&entity.BaseEntityParam{
		ID:        id,
		CreatedAt: md.CreatedAt,
		UpdatedAt: md.UpdatedAt,
		DeletedAt: deleteAt,
	})
}
