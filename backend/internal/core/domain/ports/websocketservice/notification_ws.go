package websocketservice

import (
	"context"

	"github.com/morng-dev/erp/internal/core/domain/entities"
)

type NotificationWsService interface {
	Deliver(ctx context.Context, notification *entities.Notification) error
}
