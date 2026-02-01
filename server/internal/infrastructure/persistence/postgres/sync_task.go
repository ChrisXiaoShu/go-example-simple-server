package postgres

import (
	"context"
	"database/sql"

	"github.com/gofrs/uuid"
	"github.com/volatiletech/sqlboiler/v4/boil"
	_ "github.com/volatiletech/sqlboiler/v4/queries"
	"github.com/volatiletech/sqlboiler/v4/queries/qm"

	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/infrastructure/persistence"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/mapper"
	"xrspace.io/one-migrator/internal/infrastructure/persistence/postgres/model"
	repo "xrspace.io/one-migrator/internal/repository"
	"xrspace.io/one-migrator/pkg/common/paginated"
	"xrspace.io/one-migrator/pkg/util/ptrutil"
)

func (r *repository) CreateSyncTaskTx(ctx context.Context, e *entity.SyncTask) (err error) {
	defer func() {
		err = r.retErr(err)
	}()

	var (
		tx *sql.Tx
		md *model.SyncTask
	)

	if tx, err = r.beginTx(ctx); err != nil {
		return
	}

	defer func() {
		err = r.endTx(err, tx)
	}()

	if md, err = (mapper.SyncTaskMapper{}).ToModel(e); err != nil {
		return
	}

	if err = md.Insert(ctx, tx, boil.Infer()); err != nil {
		return
	}

	return
}

func (r *repository) UpdateSyncTaskTx(
	ctx context.Context,
	id uuid.UUID,
	updateFuncInTx func(old entity.SyncTask) (new entity.SyncTask, err error),
) (err error) {
	defer func() {
		err = r.retErr(err)
	}()

	var (
		tx  *sql.Tx
		md  *model.SyncTask
		old *entity.SyncTask
		new entity.SyncTask
	)

	if tx, err = r.beginTx(ctx); err != nil {
		return
	}

	defer func() {
		err = r.endTx(err, tx)
	}()

	if old, err = r.GetSyncTask(ctx, repo.GetSyncTaskFilter{
		ID: &id,
	}, repo.GetSyncTaskOption{}); err != nil {
		return
	}

	if new, err = updateFuncInTx(*old); err != nil {
		err = persistence.ErrEntityOperation.WithInternal(err)
		return
	}

	if md, err = (mapper.SyncTaskMapper{}).ToModel(&new); err != nil {
		return
	}

	if _, err = md.Update(ctx, r.db, boil.Infer()); err != nil {
		return
	}

	return
}

func (r *repository) DeleteSyncTaskTx(ctx context.Context, id uuid.UUID) (err error) {
	defer func() {
		err = r.retErr(err)
	}()

	var (
		tx  *sql.Tx
		md  *model.SyncTask
		old *entity.SyncTask
	)

	if tx, err = r.beginTx(ctx); err != nil {
		return
	}

	defer func() {
		err = r.endTx(err, tx)
	}()

	if old, err = r.GetSyncTask(ctx, repo.GetSyncTaskFilter{
		ID: &id,
	}, repo.GetSyncTaskOption{}); err != nil {
		return
	}

	if md, err = (mapper.SyncTaskMapper{}).ToModel(old); err != nil {
		return
	}

	if _, err = md.Delete(ctx, r.db); err != nil {
		return
	}

	return
}

func (r *repository) GetSyncTask(ctx context.Context, filter repo.GetSyncTaskFilter, option repo.GetSyncTaskOption) (
	ret *entity.SyncTask,
	err error,
) {
	defer func() {
		err = r.retErr(err)
	}()

	queries := []qm.QueryMod{
		model.SyncTaskWhere.DeletedAt.IsNull(),
	}

	if id := ptrutil.ValueOrZero(filter.ID); !id.IsNil() {
		queries = append(queries, model.SyncTaskWhere.ID.EQ(id.String()))
	}

	if filter.Status != nil {
		queries = append(queries, model.SyncTaskWhere.Status.EQ(int16(*filter.Status)))
	}

	if option.JoinRequest {
		queries = append(queries,
			qm.Load(model.SyncTaskRels.Request),
		)
	}

	if option.JoinDetail {
		queries = append(queries,
			qm.Load(model.SyncTaskRels.TaskSyncTaskS3Detail),
			qm.Load(model.SyncTaskRels.TaskSyncTaskDataDetail),
		)
	}

	var md *model.SyncTask
	if md, err = model.SyncTasks(queries...).One(ctx, r.db); err != nil {
		return
	}

	ret, err = (mapper.SyncTaskMapper{}).ToDomain(md)

	return
}

func (r *repository) ListSyncTask(ctx context.Context, filter repo.ListSyncTaskFilter, option repo.ListSyncTaskOption) (
	ret *paginated.Response[*entity.SyncTask],
	err error,
) {
	defer func() {
		err = r.retErr(err)
	}()

	queries := []qm.QueryMod{
		model.SyncTaskWhere.DeletedAt.IsNull(),
	}

	if requestID := ptrutil.ValueOrZero(filter.RequestID); !requestID.IsNil() {
		queries = append(queries, model.SyncTaskWhere.RequestID.EQ(requestID.String()))
	}

	// copy queries before apply pagination query
	cntQueries := append([]qm.QueryMod{}, queries...)

	if filter.PaginationQuery != nil {
		queries = append(queries,
			qm.Offset(filter.PaginationQuery.Offset()),
			qm.Limit(filter.PaginationQuery.Size()),
		)
	}

	if option.JoinRequest {
		queries = append(queries,
			qm.Load(model.SyncTaskRels.Request),
		)
	}

	if option.JoinDetail {
		queries = append(queries,
			qm.Load(model.SyncTaskRels.TaskSyncTaskS3Detail),
			qm.Load(model.SyncTaskRels.TaskSyncTaskDataDetail),
		)
	}

	var (
		total    int64
		mds      []*model.SyncTask
		entities []*entity.SyncTask
	)

	if total, err = model.SyncTasks(cntQueries...).Count(ctx, r.db); err != nil {
		return
	}

	if mds, err = model.SyncTasks(queries...).All(ctx, r.db); err != nil {
		return
	}

	if entities, err = (mapper.SyncTaskMapper{}).ToDomainList(mds); err != nil {
		return
	}

	ret = paginated.NewResponse(entities, total)

	return
}
