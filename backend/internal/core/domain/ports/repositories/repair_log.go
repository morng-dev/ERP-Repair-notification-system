package repositories

import (
	"context"

	"github.com/morng-dev/erp/internal/core/domain/entities"
)

type RepairLogRepository interface {
	Create(ctx context.Context, repairLog *entities.RepairLog) error
}
