package ws

import (
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"github.com/morng-dev/erp/internal/adapters/realtime"
	"github.com/morng-dev/erp/pkg/utils"
)

type RepairWsHandler struct {
	repairHub *realtime.RepairHub
}

func NewRepairWsHandler(repairHub *realtime.RepairHub) *RepairWsHandler {
	return &RepairWsHandler{repairHub: repairHub}
}

func (h *RepairWsHandler) Handle(conn *websocket.Conn) {
	var userID uuid.UUID
	if val := conn.Locals("userID"); val != nil {
		if uid, ok := val.(uuid.UUID); ok {
			userID = uid
		}
	}
	if userID == uuid.Nil {
		tokenString := conn.Cookies("access_token")
		if tokenString == "" {
			conn.Close()
			return
		}
		claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			conn.Close()
			return
		}
		Parsed, err := uuid.Parse(claims.UserID)
		if err != nil {
			conn.Close()
			return
		}
		userID = Parsed
	}
	if userID == uuid.Nil {
		conn.Close()
		return
	}
	client := h.repairHub.Register(userID, conn)
	go h.writeRepairPump(client)
	defer func() {
		h.repairHub.UnregisterClient(userID, conn)
		conn.Close()
	}()
	h.readRepairPump(client)
}

func (h *RepairWsHandler) readRepairPump(client *realtime.Client) {
	conn := client.Conn

	conn.SetReadLimit(maxMessageSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))

	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			return
		}
	}
}

func (h *RepairWsHandler) writeRepairPump(client *realtime.Client) {
	conn := client.Conn
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			{
				if !ok {
					return
				}
				if err := conn.WriteJSON(message); err != nil {
					return
				}
			}
		case <-ticker.C:
			{
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}
}
