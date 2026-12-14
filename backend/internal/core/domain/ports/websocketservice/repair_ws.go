package websocketservice

import (
	"context"

	"github.com/morng-dev/erp/internal/core/domain/entities"
)

type RepairWsService interface {
	Deliver(ctx context.Context, eventType entities.EventType, repair *entities.Repair) error
}
