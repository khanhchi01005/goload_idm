package producer

import (
	"context"
	"go_load/internal/dataacess/database"
	"encoding/json"
	"google.golang.org/grpc/status"

)

const(
	MessageQueueDownloadTaskCreated = "download_task_created"
)
type DownloadTaskCreated struct{
	ID uint64 
}

type DownloadTaskCreatedProducer interface{
	Produce(ctx context.Context, event DownloadTaskCreated)
}

type downloadTaskCreatedProducer struct{
	
	client Client 
}

func NewDownloadTaskCreatedProducer(client Client)DownloadTaskCreatedProducer{
	return &downloadTaskCreatedProducer{
		client: client,
	}
}

func (d *downloadTaskCreatedProducer)Produce(ctx context.Context, event DownloadTaskCreated){
	eventBytes, err := json.Marshal(event)
	if err != nil {
		return status.Error( "failed to marshal download task created event")
	}

	err := d.client.Produce(ctx, MessageQueueDownloadTaskCreated,eventBytes)
	if err != nil{
		return status.Error("failed to produce download task created event")
	}
	return nil 
}