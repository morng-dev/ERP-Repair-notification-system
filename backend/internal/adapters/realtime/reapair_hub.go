package realtime

import (
	"errors"
	"sync"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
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

func (h *RepairHub) Register(userID uuid.UUID, conn *websocket.Conn) *Client {
	h.mu.Lock()
	defer h.mu.Unlock()

	userkey := userID.String()

	if oldClient, ok := h.client[userkey]; ok {
		h.closeClient(oldClient)
		oldClient.Conn.Close()
	}
	client := &Client{
		UserID: userkey,
		Conn:   conn,
		Send:   make(chan interface{}, 256),
		Closed: false,
	}
	h.client[userkey] = client
	return client
}

func (h *RepairHub) UnregisterClient(userID uuid.UUID, conn *websocket.Conn) *Client {
	h.mu.Lock()
	defer h.mu.Unlock()

	userKey := userID.String()
	client, ok := h.client[userKey]
	if !ok {
		return nil
	}
	if client.Conn != conn {
		return nil
	}
	h.closeClient(client)
	delete(h.client, userKey)
	return client
}

func (h *RepairHub) SendToUser(userID uuid.UUID, message interface{}) error {
	h.mu.RLock()
	userKey := userID.String()
	client, ok := h.client[userKey]

	h.mu.RUnlock()

	if !ok {
		return errors.New("user is offline")
	}

	client.Mu.Lock()
	defer client.Mu.Unlock()

	if client.Closed {
		return errors.New("client is closed")
	}

	select {
	case client.Send <- message:
		return nil
	default:
		return errors.New("send buffer is full")
	}
}

func (h *RepairHub) closeClient(Client *Client) {
	Client.Mu.Lock()
	defer Client.Mu.Unlock()

	if Client.Closed {
		return
	}
	Client.Closed = true
	close(Client.Send)
}
