package database

import (
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"

	go_load "go_load/internal/generated"
)

var TabNameDownloadTask = goqu.T("download_tasks")

const (
	ColNameDownloadTaskID             = "id"
	ColNameDownloadTaskOfAccountID    = "of_account_id"
	ColNameDownloadTaskDownloadType   = "download_type"
	ColNameDownloadTaskURL            = "url"
	ColNameDownloadTaskDownloadStatus = "download_status"
	ColNameDownloadTaskMetadata       = "metadata"
)

type DownloadTask struct {
	ID             uint64                 `db:"id" goqu:"skipinsert,skipupdate"`
	OfAccountID    uint64                 `db:"of_account_id" goqu:"skipupdate"`
	DownloadType   go_load.DownloadType   `db:"download_type"`
	URL            string                 `db:"url"`
	DownloadStatus go_load.DownloadStatus `db:"download_status"`
	// Kiểu JSON chưa được khai báo ở đâu cả, nên tạm dùng string (chuỗi JSON thô).
	Metadata string `db:"metadata"`
}

type DownloadTaskDataAccessor interface {
	CreateDownloadTask(ctx context.Context, task DownloadTask) (uint64, error)
	GetDownloadTaskListOfAccount(ctx context.Context, accountID, offset, limit uint64) ([]DownloadTask, error)
	GetDownloadTaskCountOfAccount(ctx context.Context, accountID uint64) (uint64, error)
	UpdateDownloadTask(ctx context.Context, task DownloadTask) (DownloadTask, error)
	DeleteDownloadTask(ctx context.Context, id uint64) error
	GetDownloadTaskWithXLock(ctx context.Context, id uint64) (DownloadTask, error)
	GetPendingDownloadTaskIDList(ctx context.Context) ([]uint64, error)
	UpdateDownloadingAndFailedDownloadTaskStatusToPending(ctx context.Context) error
	WithDatabase(database Database) DownloadTaskDataAccessor
}

type downloadTaskDataAccessor struct {
	database Database
}

func NewDownloadTaskDataAccessor(
	database *goqu.Database,
) DownloadTaskDataAccessor {
	return &downloadTaskDataAccessor{
		database: database,
	}
}

func (d *downloadTaskDataAccessor) WithDatabase(database Database) DownloadTaskDataAccessor {
	return &downloadTaskDataAccessor{
		database: database,
	}
}

func (d *downloadTaskDataAccessor) CreateDownloadTask(ctx context.Context, task DownloadTask) (uint64, error) {
	result, err := d.database.
		Insert(TabNameDownloadTask).
		Rows(task).
		Executor().
		ExecContext(ctx)
	if err != nil {
		return 0, err
	}

	lastInsertedID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(lastInsertedID), nil
}

func (d *downloadTaskDataAccessor) GetDownloadTaskListOfAccount(
	ctx context.Context,
	accountID, offset, limit uint64,
) ([]DownloadTask, error) {
	downloadTaskList := make([]DownloadTask, 0)
	err := d.database.
		From(TabNameDownloadTask).
		Where(goqu.C(ColNameDownloadTaskOfAccountID).Eq(accountID)).
		Offset(uint(offset)).
		Limit(uint(limit)).
		ScanStructsContext(ctx, &downloadTaskList)
	if err != nil {
		return nil, err
	}
	return downloadTaskList, nil
}

func (d *downloadTaskDataAccessor) GetDownloadTaskCountOfAccount(ctx context.Context, accountID uint64) (uint64, error) {
	count, err := d.database.
		From(TabNameDownloadTask).
		Where(goqu.C(ColNameDownloadTaskOfAccountID).Eq(accountID)).
		CountContext(ctx)
	if err != nil {
		return 0, err
	}
	return uint64(count), nil
}

func (d *downloadTaskDataAccessor) UpdateDownloadTask(ctx context.Context, task DownloadTask) (DownloadTask, error) {
	_, err := d.database.
		Update(TabNameDownloadTask).
		Set(task).
		Where(goqu.C(ColNameDownloadTaskID).Eq(task.ID)).
		Executor().
		ExecContext(ctx)
	if err != nil {
		return DownloadTask{}, err
	}

	updatedTask := DownloadTask{}
	found, err := d.database.
		From(TabNameDownloadTask).
		Where(goqu.C(ColNameDownloadTaskID).Eq(task.ID)).
		ScanStructContext(ctx, &updatedTask)
	if err != nil {
		return DownloadTask{}, err
	}
	if !found {
		return DownloadTask{}, sql.ErrNoRows
	}
	return updatedTask, nil
}

func (d *downloadTaskDataAccessor) DeleteDownloadTask(ctx context.Context, id uint64) error {
	_, err := d.database.
		Delete(TabNameDownloadTask).
		Where(goqu.C(ColNameDownloadTaskID).Eq(id)).
		Executor().
		ExecContext(ctx)
	return err
}

func (d *downloadTaskDataAccessor) GetDownloadTaskWithXLock(ctx context.Context, id uint64) (DownloadTask, error){
	downloadTask := DownloadTask{}
	found, err := d.database.From(TabNameDownloadTask).
	Select().
	Where(goqu.C(ColNameDownloadTaskID).Eq(id)).
	ForUpdate(goqu.Wait).
	ScanStructContext(ctx, &downloadTask)

	if err != nil{
		return DownloadTask{}, err
	}

	if !found{
		return DownloadTask{}, ErrDownloadTaskNotFound
	}
	return downloadTask, nil 
}

func (d *downloadTaskDataAccessor) GetPendingDownloadTaskIDList(ctx context.Context) ([]uint64, error){
	downloadTaskListID := make([]uint64, 0)
	err := d.database.From(TabNameDownloadTask).
	Where(goqu.Ex{
			ColNameDownloadTaskDownloadStatus: go_load.DownloadStatus_DOWNLOAD_STATUS_PENDING,
	}).
	ScanStructContext(ctx, &downloadTaskListID)
	if err != nil{
		return nil, err
	}
	return downloadTaskListID, nil
}

func (d *downloadTaskDataAccessor) UpdateDownloadingAndFailedDownloadTaskStatusToPending(ctx context.Context) error {
	if _, err := d.database.Update(TabNameDownloadTask).
	Set(goqu.Record{
		ColNameDownloadTaskDownloadStatus: go_load.DownloadStatus_DOWNLOAD_STATUS_PENDING,
	}).
	Where(
		goqu.C(ColNameDownloadTaskDownloadStatus). In(go_load.DownloadStatus_DOWNLOAD_STATUS_FAILED, go_load.DownloadStatus_DOWNLOAD_STATUS_DOWNLOADING)
	).Executor().
	ExecContext(ctx); err != nil{
		return err
	}
	return nil 
}
