package database 

import (
	"context"
	go_load "go_load/internal/generated"
	"database/sql"
	"github.com/doug-martin/goqu/v9"
)

var TabNameDownloadTask = goqu.T("download_tasks")

const (
	ColNameDownloadTaskID          	  = "id"
	ColNameDownloadTaskOfAccountID    = "of_account_id"
	ColNameDownloadTaskDownloadType   = "download_type"
	ColNameDownloadTaskURL            = "url"
	ColNameDownloadTaskDownloadStatus = "download_status"
	ColNameDownloadTaskMetadata       = "metadata"
)

type DownloadTask struct{
	ID             uint64                 `db:"id" goqu:"skipinsert,skipupdate"`
	OfAccountID    uint64                 `db:"of_account_id" goqu:"skipupdate"`
	DownloadType   go_load.DownloadType   `db:"download_type"`
	URL            string                 `db:"url"`
	DownloadStatus go_load.DownloadStatus `db:"download_status"`
	Metadata       JSON                   `db:"metadata"`
}
type DownloadTaskDataAccessor interface{
	CreateDownloadTask (ctx context.Context, task DownloadTask) (uint64, error)
	GetDownloadTaskListOfAccount (ctx context.Context, accountID, offset, limit uint64) ([]DownloadTask, error)
	GetDownloadTaskCountOfAccount (ctx context.Context, accountID uint64) (uint64, error)
	UpdateDownloadTask (ctx context.Context, task DownloadTask) (DownloadTask, error)
	DeleteDownloadTask(ctx context.Context, id uint64) error
	WithDatabase(database database.Database) DownLoadTaskDataAccessor
}

type downLoadTaskDataAccessor struct{
	database database.Database, 
}

func NewDownloadTaskDataAcessor(
	database  *goqu.Database
) DownloadTaskDataAccessor{
	return &downLoadTaskDataAccessor{
		database : databse,
	}
}

func (d *downLoadTaskDataAccessor) CreateDownloadTask (ctx context.Context, task DownloadTask) (uint64, error){
	result, err := d.database.
		Insert(TabNameDownloadTask).
		Rows(task).
		Executor().
		ExecContext(ctx)
	
		if err != nil {
			return 0, err
		}

		lastInsertedID, err := result.LastInsertId()
		if err != nil{
			return 0, err
		}
		return uint64(lastInsertedID), nil
}