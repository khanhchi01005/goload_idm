package producer

import (
	"context"
	"go_load/internal/configs"
	"fmt"
	"github.com/IBM/sarama"
)

type Client interface{
	Produce(ctx context.Context, queueName string, payload []byte) error
}


type client struct{
	saramaSyncProducer sarama.SyncProducer
}

func NewSaramaConfig(mq configs.MQ) *sarama.Config{
	conf:= sarama.NewConfig()
	conf.Producer.Retry.Max = 1
	conf.Producer.RequiredAcks = sarama.WaitForAll
	conf.Producer.Return.Successes = true
	conf.ClientID = mq.ClientID
	return conf 
}

func NewClient(mq configs.MQ) (Client, error){
	saramaSyncProducer, err := sarama.NewSyncProducer(mq.Addresses, NewSaramaConfig(mq))
	if err != nil{
		return nil,  fmt.Errorf("failed to create sarama sync producer: %w", err)
	}
	return &client{
		saramaSyncProducer: saramaSyncProducer,
	}, nil 
}

func (c *client) Produce (ctx context.Context, queueName string, payload []byte) error{
	if _, _, err := c.saramaSyncProducer.SendMessage(&sarama.ProducerMessage{
		Topic: queueName,
		Value: sarama.ByteEncoder(payload)
	}), err != nil{
		return status.Error(codes.Internal, "failed to produce message")
	}
	return nil 
}