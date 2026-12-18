package producer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/morng-dev/erp/internal/core/domain/entities"
	"github.com/morng-dev/erp/internal/core/domain/ports/kafkaService/kafkaproducer"
	"github.com/segmentio/kafka-go"
)

type RepairProducer struct {
	writer *kafka.Writer
}

var _ kafkaproducer.RepairKafkaService = (*RepairProducer)(nil)

func NewRepairProducer(kafkaAddr ...string) *RepairProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(kafkaAddr...),
		Balancer:     &kafka.Hash{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireAll,
	}
	return &RepairProducer{writer: writer}
}

func (p *RepairProducer) Publish(ctx context.Context, repair *entities.Repair, eventType entities.EventType) error {
	if repair == nil {
		return errors.New("repair is nil")
	}

	switch eventType {
	case entities.EventRepairCreated,
		entities.EventRepairUpdated,
		entities.EventRepairAssigned,
		entities.EventRepairStatusChanged:
	default:
		return fmt.Errorf("unsupported repair event type: %s", eventType)
	}

	dataByte, err := json.Marshal(repair)
	if err != nil {
		return fmt.Errorf("marshal repair: %w", err)
	}
	event := entities.Event{
		Type: string(eventType),
		Data: dataByte,
	}
	eventByte, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal repair event: %w", err)
	}
	msg := kafka.Message{
		Topic: "repair-topic",
		Key:   []byte(repair.ID.String()),
		Value: eventByte,
	}
	return p.writer.WriteMessages(ctx, msg)
}

func (p *RepairProducer) Close() error {
	return p.writer.Close()
}
