package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/volatiletech/sqlboiler/v4/boil"
	"github.com/volatiletech/sqlboiler/v4/queries/qm"

	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/infrastructure/persistence"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/mapper"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/model"
	repo "xrspace.io/one-migrator/internal/repository"
	"xrspace.io/one-migrator/pkg/common/paginated"
	"xrspace.io/one-migrator/pkg/util/ptrutil"
	"xrspace.io/one-migrator/pkg/util/uuidutil"
)

//nolint:cyclop
func (r *repository) CreateSyncRequestTx(ctx context.Context, request *entity.SyncRequest, tasks []*entity.SyncTask) (err error) {
	defer func() {
		err = r.retErr(err)
	}()

	var (
		tx           *sql.Tx
		mdRequest    *model.SyncRequest
		mdTask       *model.SyncTask
		mdS3Detail   *model.SyncTaskS3Detail
		mdDataDetail *model.SyncTaskDataDetail
	)

	if tx, err = r.beginTx(ctx); err != nil {
		return
	}

	defer func() {
		err = r.endTx(err, tx)
	}()

	if mdRequest, err = (mapper.SyncRequestMapper{}).ToModel(request); err != nil {
		return
	}

	if err = mdRequest.Insert(ctx, tx, boil.Infer()); err != nil {
		return
	}

	for _, task := range tasks {
		if task.RequestID != request.ID {
			err = persistence.ErrInvalidArguments.WithInternal(fmt.Errorf("task not belong to request"))
			return
		}

		if mdTask, err = (mapper.SyncTaskMapper{}).ToModel(task); err != nil {
			return
		}

		if err = mdTask.Insert(ctx, tx, boil.Infer()); err != nil {
			return
		}

		switch task.Type {
		case entity.SyncTaskTypeS3:
			if task.S3Detail == nil {
				err = persistence.ErrInvalidArguments.WithSelfInternal()
				return
			}

			if mdS3Detail, err = (mapper.SyncTaskS3DetailMapper{}).ToModel(task.S3Detail); err != nil {
				return
			}

			if err = mdS3Detail.Insert(ctx, tx, boil.Infer()); err != nil {
				return
			}

		case entity.SyncTaskTypeData:
			if task.DataDetail == nil {
				err = persistence.ErrInvalidArguments.WithSelfInternal()
				return
			}

			if mdDataDetail, err = (mapper.SyncTaskDataDetailMapper{}).ToModel(task.DataDetail); err != nil {
				return
			}

			if err = mdDataDetail.Insert(ctx, tx, boil.Infer()); err != nil {
				return
			}
		}
	}

	return
}

func (r *repository) GetSyncRequest(ctx context.Context, filter repo.GetSyncRequestFilter, option repo.GetSyncRequestOption) (
	ret *entity.SyncRequest,
	err error,
) {
	defer func() {
		err = r.retErr(err)
	}()

	queries := []qm.QueryMod{
		model.SyncRequestWhere.DeletedAt.IsNull(),
	}

	if id := ptrutil.ValueOrZero(filter.ID); !id.IsNil() {
		queries = append(queries, model.SyncRequestWhere.ID.EQ(id.String()))
	}

	if option.JoinTask {
		queries = append(queries,
			qm.Load(model.SyncRequestRels.RequestSyncTasks, model.SyncTaskWhere.DeletedAt.IsNull()),
		)

		if option.JoinTaskDetail {
			queries = append(queries,
				qm.Load(model.SyncRequestRels.RequestSyncTasks+"."+model.SyncTaskRels.TaskSyncTaskS3Detail),
				qm.Load(model.SyncRequestRels.RequestSyncTasks+"."+model.SyncTaskRels.TaskSyncTaskDataDetail),
			)
		}
	}

	var md *model.SyncRequest
	if md, err = model.SyncRequests(queries...).One(ctx, r.db); err != nil {
		return
	}

	ret, err = (mapper.SyncRequestMapper{}).ToDomain(md)

	return
}

func (r *repository) ListSyncRequest(ctx context.Context, filter repo.ListSyncRequestFilter, option repo.ListSyncRequestOption) (
	ret *paginated.Response[*entity.SyncRequest],
	err error,
) {
	defer func() {
		err = r.retErr(err)
	}()

	queries := []qm.QueryMod{
		model.SyncRequestWhere.DeletedAt.IsNull(),
	}

	if filter.AppID != nil {
		queries = append(queries, model.SyncRequestWhere.AppID.EQ(*filter.AppID))
	}

	if len(filter.IDs) > 0 {
		queries = append(queries, model.SyncRequestWhere.ID.IN(uuidutil.ToStringSlice(filter.IDs)))
	}

	// copy queries before apply pagination query
	cntQueries := append([]qm.QueryMod{}, queries...)

	if filter.PaginationQuery != nil {
		queries = append(queries,
			qm.Offset(filter.PaginationQuery.Offset()),
			qm.Limit(filter.PaginationQuery.Size()),
		)
	}

	if option.JoinTask {
		queries = append(queries,
			qm.Load(model.SyncRequestRels.RequestSyncTasks, model.SyncTaskWhere.DeletedAt.IsNull()),
		)

		if option.JoinTaskDetail {
			queries = append(queries,
				qm.Load(model.SyncRequestRels.RequestSyncTasks+"."+model.SyncTaskRels.TaskSyncTaskS3Detail),
				qm.Load(model.SyncRequestRels.RequestSyncTasks+"."+model.SyncTaskRels.TaskSyncTaskDataDetail),
			)
		}
	}

	var (
		total    int64
		mds      []*model.SyncRequest
		entities []*entity.SyncRequest
	)

	if total, err = model.SyncRequests(cntQueries...).Count(ctx, r.db); err != nil {
		return
	}

	if mds, err = model.SyncRequests(queries...).All(ctx, r.db); err != nil {
		return
	}

	if entities, err = (mapper.SyncRequestMapper{}).ToDomainList(mds); err != nil {
		return
	}

	ret = paginated.NewResponse(entities, total)

	return
}
