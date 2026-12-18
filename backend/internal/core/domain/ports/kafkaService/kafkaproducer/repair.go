package kafkaproducer

import (
	"context"

	"github.com/morng-dev/erp/internal/core/domain/entities"
)

type RepairKafkaService interface {
	Publish(ctx context.Context, repair *entities.Repair, eventType entities.EventType) error
}
