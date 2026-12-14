package websocketservice

import (
	"context"

	"github.com/morng-dev/erp/internal/adapters/realtime"
	"github.com/morng-dev/erp/internal/core/domain/entities"
	"github.com/morng-dev/erp/internal/core/domain/ports/websocketservice"
)

type RepairWsService struct {
	repairHub *realtime.RepairHub
}

func NewRepairWsService(repairHub *realtime.RepairHub) websocketservice.RepairWsService {
	return &RepairWsService{repairHub: repairHub}
}

func (s *RepairWsService) Deliver(ctx context.Context, eventType entities.EventType, repair *entities.Repair) error {
	event := map[string]interface{}{
		"type": string(eventType),
		"data": repair,
	}

	return s.repairHub.SendToUser(repair.ReportedBy, event)
}
