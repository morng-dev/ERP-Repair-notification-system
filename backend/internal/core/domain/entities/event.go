package entities

import "encoding/json"

type EventType string

const (
	EventRepairCreated       EventType = "repair_created"
	EventRepairUpdated       EventType = "repair_updated"
	EventRepairAssigned      EventType = "repair_assigned"
	EventRepairStatusChanged EventType = "repair_status_changed"
)

type Event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}
