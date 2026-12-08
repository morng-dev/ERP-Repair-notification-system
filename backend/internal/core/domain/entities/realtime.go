package entities

import (
	"sync"

	"github.com/gofiber/websocket/v2"
)

type NotificationHub struct {
	UserID string
	Conn   websocket.Conn
	Send   chan interface{}
	Mu     sync.RWMutex
	Closed bool
}
