package mapper

import (
	"github.com/gofrs/uuid"
	"github.com/volatiletech/null/v8"

	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/model"
	"xrspace.io/one-migrator/pkg/util/sliceutil"
)

type SyncTaskMapper struct{}

func (m SyncTaskMapper) ToDomainList(mds []*model.SyncTask) ([]*entity.SyncTask, error) {
	return sliceutil.MustMap(mds, func(md *model.SyncTask) (*entity.SyncTask, error) {
		return m.ToDomain(md)
	})
}

//nolint:cyclop
func (SyncTaskMapper) ToDomain(md *model.SyncTask) (*entity.SyncTask, error) {
	base, err := baseMapper{}.toDomain(baseModelParam{
		ID:        md.ID,
		CreatedAt: md.CreatedAt,
		UpdatedAt: md.UpdatedAt,
		DeletedAt: md.DeletedAt,
	})
	if err != nil {
		return nil, err
	}

	requestID, err := uuid.FromString(md.RequestID)
	if err != nil {
		return nil, err
	}

	status, err := entity.NewSyncTaskStatusFromUint(uint8(md.Status))
	if err != nil {
		return nil, err
	}

	t, err := entity.NewSyncTaskTypeFromUint(uint8(md.Type))
	if err != nil {
		return nil, err
	}

	var (
		request    *entity.SyncRequest
		s3Detail   *entity.SyncTaskS3Detail
		dataDetail *entity.SyncTaskDataDetail
	)
	if md.R != nil {
		if md.R.Request != nil {
			md.R.Request.R = nil // remove to prevent infinite recursive
			if request, err = (SyncRequestMapper{}).ToDomain(md.R.Request); err != nil {
				return nil, err
			}
		}

		if md.R.TaskSyncTaskS3Detail != nil {
			if s3Detail, err = (SyncTaskS3DetailMapper{}).ToDomain(md.R.TaskSyncTaskS3Detail); err != nil {
				return nil, err
			}
		}

		if md.R.TaskSyncTaskDataDetail != nil {
			if dataDetail, err = (SyncTaskDataDetailMapper{}).ToDomain(md.R.TaskSyncTaskDataDetail); err != nil {
				return nil, err
			}
		}
	}

	return entity.NewSyncTaskFrom(entity.SyncTaskParam{
		BaseEntity: base,
		RequestID:  requestID,
		Status:     status,
		Type:       t,
		Sequence:   md.Sequence,
		Request:    request,
		S3Detail:   s3Detail,
		DataDetail: dataDetail,
	})
}

func (SyncTaskMapper) ToModel(e *entity.SyncTask) (*model.SyncTask, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}

	return &model.SyncTask{
		ID:        e.ID.String(),
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		DeletedAt: null.TimeFromPtr(e.DeletedAt),
		RequestID: e.RequestID.String(),
		Status:    int16(e.Status),
		Type:      int16(e.Type),
		Sequence:  e.Sequence,
	}, nil
}
