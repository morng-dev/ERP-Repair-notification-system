package entities

type RealtimeEvent struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}
