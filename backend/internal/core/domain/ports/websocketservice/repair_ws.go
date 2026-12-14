package websocketservice

import (
	"context"

	"github.com/morng-dev/erp/internal/core/domain/entities"
)

type RepairWsService interface {
	Deliver(ctx context.Context, repair *entities.Repair) error
}
