package realtime

import (
	"sync"
)

type RepairHub struct {
	mu     sync.RWMutex
	client map[string]*Client
	nodeID string
}

func NewRepairHub(nodeID string) *RepairHub {
	hub := &RepairHub{
		client: make(map[string]*Client),
		nodeID: nodeID,
	}
	return hub
}
