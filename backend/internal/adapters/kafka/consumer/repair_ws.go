package consumer

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

type RepairConsumer struct {
	reader *kafka.Reader
	ctx    context.Context
	cancel context.CancelFunc
}

func NewRepairConsumer(kafkaAddr []string, nodeID string) *RepairConsumer {
	ctx, cancel := context.WithCancel(context.Background())
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           kafkaAddr,
		Topic:             "repair-topic",
		GroupID:           "repair-group-" + nodeID,
		MaxBytes:          10e6,
		HeartbeatInterval: time.Second,
	})
	repair := &RepairConsumer{
		reader: reader,
		ctx:    ctx,
		cancel: cancel,
	}
	return repair
}

func (c *RepairConsumer) Listen() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
		}
	}
}
