package logic 
import(
	go_load "go_load/internal/generated"
	"context"
	"go_load/internal/dataacess/database"
)

type CreateDownloadTaskParams struct{
	Token string 
	DownloadType go_load.DownloadType
	URL string 
}

type CreateDownloadTaskOutput struct{
	DownloadTask *go_load.DownloadTask
}

type GetDownloadTaskListParams struct{
	Token string 
	Offset uint64 
	Limit uint64 
}

type GetDownloadTaskListOutput struct{
	DownloadTaskList []*go_load.DownloadTask
	TotalDownloadTaskCount uint64 
}

type UpdateDownloadTaskParams struct{
	Token string 
	DownloadTaskID uint64 
	URL string
}

type UpdateDownloadTaskOutput struct{
	DownloadTask *go_load.DownloadTask 
}

type DeleteDownloadTaskParams struct{
	DownloadTaskID uint64
}

type DownloadTask interface{
	CreateDownloadTask(ctx context.Context, param CreateDownloadTaskParams) (CreateDownloadTaskOutput, error)
	GetDownloadTaskList(ctx context.Context, param GetDownloadTaskListParams) ( GetDownloadTaskListOutput, error)
	UpdateDownloadTask(ctx context.Context, param UpdateDownloadTaskParams) (UpdateDownloadTaskOutput, error)
	DeleteDownloadTask(ctx context.Context, param DeleteDownloadTaskParams) error 
}

type downloadTask struct{
	goquDatabase *goqu.Database,
}

func NewDownloadTask() DownloadTask{
	goquDatabase *goqu.Database,

	return &downloadTask(
		goquDatabase: goquDatabase,
	)
}

func ( d *downloadTask )CreateDownloadTask(ctx context.Context, param CreateDownloadTaskParams) (CreateDownloadTaskOutput, error)
func ( d *downloadTask )GetDownloadTaskList(ctx context.Context, param GetDownloadTaskListParams) ( GetDownloadTaskListOutput, error)
func ( d *downloadTask )UpdateDownloadTask(ctx context.Context, param UpdateDownloadTaskParams) (UpdateDownloadTaskOutput, error)
func ( d *downloadTask )DeleteDownloadTask(ctx context.Context, param DeleteDownloadTaskParams) error 