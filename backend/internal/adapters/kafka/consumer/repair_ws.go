package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/morng-dev/erp/internal/core/domain/entities"
	"github.com/morng-dev/erp/internal/core/domain/ports/websocketservice"
	"github.com/segmentio/kafka-go"
)

type RepairConsumer struct {
	reader  *kafka.Reader
	handler websocketservice.RepairWsService
	ctx     context.Context
	cancel  context.CancelFunc
}

func NewRepairConsumer(kafkaAddr []string, nodeID string, handler websocketservice.RepairWsService) *RepairConsumer {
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
		kafkaMsg, err := c.reader.ReadMessage(c.ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("error to read message Kafkamessage")
			time.Sleep(time.Second)
			continue
		}
		var event entities.Event
		if err := json.Unmarshal(kafkaMsg.Value, &event); err != nil {
			log.Printf("failed to unmarshal repair event: %v", err)
			continue
		}
		if event.Type != "repair" {
			log.Printf("skip unsupported event type: %s", event.Type)

			if err := c.reader.CommitMessages(c.ctx, kafkaMsg); err != nil {
				log.Printf("failed to commit skipped message: %v", err)
				return
			}
			continue
		}
		var repair entities.Repair
		if err := c.handler.Deliver(c.ctx, &repair); err != nil {
			log.Printf("failed to handle repair event: %v", err)
			continue
		}
		if err := c.reader.CommitMessages(c.ctx, kafkaMsg); err != nil {
			log.Printf("failed to commit repair message: %v", err)
		}
	}
}
