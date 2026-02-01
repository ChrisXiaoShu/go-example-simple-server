package controller

import (
	"net/http"

	"github.com/gofrs/uuid"
	"github.com/labstack/echo/v4"
	"xrspace.io/one-migrator/internal/common/syserr"
	"xrspace.io/one-migrator/internal/domain/entity"
	"xrspace.io/one-migrator/internal/service"
	"xrspace.io/one-migrator/pkg/util/sliceutil"
)

func (s *HTTPServer) CreateSyncRequest(ctx echo.Context) error {
	var request CreateSyncRequestRequest
	if err := s.shouldBind(ctx, &request); err != nil {
		return err
	}

	tasks, err := sliceutil.MustMap(request.Tasks, func(i DataSyncTaskItem) (any, error) {
		return dtoHelper{}.toCreateSyncRequestTask(i)
	})

	if err != nil {
		return err
	}

	resp, err := s.IService.CreateSyncRequest(ctx.Request().Context(), service.CreateSyncRequestRequest{
		AppID:   request.AppId,
		HashHex: request.HashHex,
		Tasks:   tasks,
	})

	if err != nil {
		return err
	}

	return ctx.JSON(http.StatusCreated, CreateSyncRequestResponse{
		Id: resp.ID.String(),
	})
}

func (s *HTTPServer) GetSyncRequest(ctx echo.Context, id string) error {
	uid, err := uuid.FromString(id)
	if err != nil {
		return err
	}

	resp, err := s.IService.GetSyncRequest(ctx.Request().Context(), service.GetSyncRequestRequest{
		ID: uid,
	})

	if err != nil {
		return err
	}

	return ctx.JSON(http.StatusOK, dtoHelper{}.fromSyncRequest(resp.SyncRequest))
}

func (s *HTTPServer) ListSyncRequest(ctx echo.Context, params ListSyncRequestParams) error {
	if err := ctx.Validate(params); err != nil {
		return syserr.ErrValidationFailure.WithInternal(err)
	}

	ids, err := dtoHelper{}.toUUIDSlice(params.Ids)
	if err != nil {
		return syserr.ErrValidationFailure.WithInternal(err)
	}

	resp, err := s.IService.ListSyncRequest(ctx.Request().Context(), service.ListSyncRequestRequest{
		AppID:           params.AppId,
		IDs:             ids,
		PaginationQuery: dtoHelper{}.toPaginationQuery(params.PaginationQuery),
	})

	if err != nil {
		return err
	}

	return ctx.JSON(http.StatusOK, ListSyncRequestResponse{
		Total: int(resp.Total),
		Items: sliceutil.Map(resp.Items, func(e *entity.SyncRequest) SyncRequest {
			return dtoHelper{}.fromSyncRequest(e)
		}),
	})
}
