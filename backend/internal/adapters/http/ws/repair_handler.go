package ws

import (
	"github.com/morng-dev/erp/internal/adapters/realtime"
)

type RepairWsHandler struct {
	repairHub *realtime.RepairHub
}

func NewRepairWsHandler(repairHub *realtime.RepairHub) *RepairWsHandler {
	return &RepairWsHandler{repairHub: repairHub}
}
