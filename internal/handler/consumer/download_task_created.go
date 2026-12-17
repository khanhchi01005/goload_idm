package consumer

import (
	"context"

	"go_load/internal/dataacess/mq/producer"
	"go_load/internal/logic"
)

type DownloadTaskCreated interface {
	Handle(ctx context.Context, event producer.DownloadTaskCreated) error
}

type downloadTaskCreated struct {
	downloadTaskLogic logic.DownloadTask
}

func NewDownloadTaskCreated(downloadTaskLogic logic.DownloadTask) DownloadTaskCreated {
	return &downloadTaskCreated{
		downloadTaskLogic: downloadTaskLogic,
	}
}

func (d *downloadTaskCreated) Handle(ctx context.Context, event producer.DownloadTaskCreated) error {
	err :=  d.downloadTaskLogic.ExecuteDownloadTask(ctx, event.ID)
	if err != nil{
		return err
	}
	return nil 
}
