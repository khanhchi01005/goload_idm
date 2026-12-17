package logic

import (
	"context"
	"errors"
	"io"

	"github.com/doug-martin/goqu/v9"

	go_load "go_load/internal/generated"
)

// Lỗi tạm thời cho các hàm chưa viết logic.
var errNotImplemented = errors.New("not implemented")

type CreateDownloadTaskParams struct {
	Token        string
	DownloadType go_load.DownloadType
	URL          string
}

type CreateDownloadTaskOutput struct {
	DownloadTask *go_load.DownloadTask
}

type GetDownloadTaskListParams struct {
	Token  string
	Offset uint64
	Limit  uint64
}

type GetDownloadTaskListOutput struct {
	DownloadTaskList       []*go_load.DownloadTask
	TotalDownloadTaskCount uint64
}

type UpdateDownloadTaskParams struct {
	Token          string
	DownloadTaskID uint64
	URL            string
}

type UpdateDownloadTaskOutput struct {
	DownloadTask *go_load.DownloadTask
}

type DeleteDownloadTaskParams struct {
	Token          string
	DownloadTaskID uint64
}

type GetDownloadTaskFileParams struct {
	Token          string
	DownloadTaskID uint64
}

type DownloadTask interface {
	CreateDownloadTask(context.Context, CreateDownloadTaskParams) (CreateDownloadTaskOutput, error)
	GetDownloadTaskList(context.Context, GetDownloadTaskListParams) (GetDownloadTaskListOutput, error)
	UpdateDownloadTask(context.Context, UpdateDownloadTaskParams) (UpdateDownloadTaskOutput, error)
	DeleteDownloadTask(context.Context, DeleteDownloadTaskParams) error
	ExecuteAllPendingDownloadTask(context.Context) error
	ExecuteDownloadTask(context.Context, uint64) error
	GetDownloadTaskFile(context.Context, GetDownloadTaskFileParams) (io.ReadCloser, error)
	UpdateDownloadingAndFailedDownloadTaskStatusToPending(context.Context) error
}

type downloadTask struct {
	goquDatabase *goqu.Database
}

func NewDownloadTask(
	goquDatabase *goqu.Database,
) DownloadTask {
	return &downloadTask{
		goquDatabase: goquDatabase,
	}
}

// TODO: viết logic thật cho các hàm bên dưới.

func (d *downloadTask) CreateDownloadTask(ctx context.Context, params CreateDownloadTaskParams) (CreateDownloadTaskOutput, error) {
	return CreateDownloadTaskOutput{}, errNotImplemented
}

func (d *downloadTask) GetDownloadTaskList(ctx context.Context, params GetDownloadTaskListParams) (GetDownloadTaskListOutput, error) {
	return GetDownloadTaskListOutput{}, errNotImplemented
}

func (d *downloadTask) UpdateDownloadTask(ctx context.Context, params UpdateDownloadTaskParams) (UpdateDownloadTaskOutput, error) {
	return UpdateDownloadTaskOutput{}, errNotImplemented
}

func (d *downloadTask) DeleteDownloadTask(ctx context.Context, params DeleteDownloadTaskParams) error {
	return errNotImplemented
}

func (d *downloadTask) ExecuteAllPendingDownloadTask(ctx context.Context) error {
	return errNotImplemented
}

func (d *downloadTask) ExecuteDownloadTask(ctx context.Context, id uint64) error {
	return errNotImplemented
}

func (d *downloadTask) GetDownloadTaskFile(ctx context.Context, params GetDownloadTaskFileParams) (io.ReadCloser, error) {
	return nil, errNotImplemented
}

func (d *downloadTask) UpdateDownloadingAndFailedDownloadTaskStatusToPending(ctx context.Context) error {
	return errNotImplemented
}
