package controller

import (
	"github.com/gofrs/uuid"
	"xrspace.io/one-migrator/pkg/common/paginated"
	"xrspace.io/one-migrator/pkg/util/uuidutil"
)

type dtoHelper struct{}

func (dtoHelper) toPaginationQuery(p *PaginationQuery) *paginated.Query {
	if p == nil {
		return nil
	}

	return paginated.NewQuery(p.Size, p.Page)
}

// TODO: remove this function after this bugfix (https://github.com/oapi-codegen/runtime/pull/47) released
func (dtoHelper) toUUIDSlice(ids *[]string) ([]uuid.UUID, error) {
	if ids == nil {
		return nil, nil
	}

	return uuidutil.FromStringSlice(*ids)
}
