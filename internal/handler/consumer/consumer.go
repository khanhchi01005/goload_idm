package consumer

import (
	"context"
	"go_load/internal/dataacess/mq/consumer"
	"go_load/internal/dataacess/mq/producer"
)
type Root interface {
	Start(ctx context.Context) error
}

type root struct{
	downloadTaskCreatedHandler downloadTaskCreated
	mqConsumer consumer.Consumer 
}

func NewRoot(
	downloadTaskCreatedHandler downloadTaskCreated,
	mqConsumer consumer.Consumer,
	) Root{
	return &root{
		downloadTaskCreatedHandler: downloadTaskCreatedHandler,
		mqConsumer: mqConsumer,
	}
}

func (r *root) Start(ctx context.Context) error {
	r.mqConsumer.RegisterHandler(
		producer.MessageQueueDownloadTaskCreated,
		func(ctx context.Context, queueName string, payload []byte) error {
			var event producer.DownloadTaskCreated
			if err := json.Unmarshal(payload, &event); err != nil {
				return err
			}

			return r.downloadTaskCreatedHandler.Handle(ctx, event)
		},
	)

	return r.mqConsumer.Start(ctx)
}