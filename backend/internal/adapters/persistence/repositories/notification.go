package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/morng-dev/erp/internal/adapters/persistence/models"
	"github.com/morng-dev/erp/internal/core/domain/entities"
	"github.com/morng-dev/erp/internal/core/domain/ports/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NotificationsRepository struct {
	db *gorm.DB
}

func NewNotificationsRepository(db *gorm.DB) repositories.NotificationsRepository {
	return &NotificationsRepository{db: db}
}

func (r *NotificationsRepository) Create(ctx context.Context, notification *entities.Notification) error {
	notif := models.Notification{
		ID:          notification.ID,
		Title:       notification.Title,
		ReferenceID: notification.ReferenceID,
		UserID:      notification.UserID,
		Content:     notification.Content,
		Type:        notification.Type,
		Status:      notification.Status,
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "user_id"},
				{Name: "reference_id"},
				{Name: "type"},
			},
			DoNothing: true,
		}).
		Create(&notif).Error
}

func (r *NotificationsRepository) UpdateStatus(ctx context.Context, notifID uuid.UUID, status *entities.UpdateStatusNotif) error {
	return r.db.WithContext(ctx).Model(&models.Notification{}).Where("id = ?", notifID).Update("status = ?", status).Error
}

func (r *NotificationsRepository) GetNotiOwner(ctx context.Context, ownerID uuid.UUID) ([]*entities.NotificationResponse, error) {
	var notifications []models.Notification
	if err := r.db.WithContext(ctx).Where("owner_id = ?", ownerID).Find(&notifications).Error; err != nil {
		return nil, err
	}
	var result []*entities.NotificationResponse
	for _, notifi := range notifications {
		result = append(result, &entities.NotificationResponse{
			ID:        notifi.ID,
			Title:     notifi.Title,
			Content:   notifi.Content,
			Type:      notifi.Type,
			Status:    notifi.Status,
			CreatedAt: notifi.CreatedAt,
		})
	}
	return result, nil

}

func (r *NotificationsRepository) GetByUser(ctx context.Context, userID uuid.UUID) (*entities.Notification, error) {
	var notif models.Notification
	if err := r.db.WithContext(ctx).First(&notif, "user_id = ?", userID).Order("created_at DESC").Error; err != nil {
		return nil, err
	}
	return &entities.Notification{
		ID:          notif.ID,
		Title:       notif.Title,
		ReferenceID: notif.ReferenceID,
		UserID:      notif.UserID,
		Content:     notif.Content,
		Type:        notif.Type,
		Status:      notif.Status,
		CreatedAt:   notif.CreatedAt,
	}, nil
}
func (r *NotificationsRepository) GetByID(ctx context.Context, notifID uuid.UUID) (*entities.Notification, error) {
	var notif models.Notification
	if err := r.db.WithContext(ctx).First(&notif, "id = ?", notifID).Error; err != nil {
		return nil, err
	}
	return &entities.Notification{
		ID:          notif.ID,
		Title:       notif.Title,
		ReferenceID: notif.ReferenceID,
		UserID:      notif.UserID,
		Content:     notif.Content,
		Type:        notif.Type,
		Status:      notif.Status,
		CreatedAt:   notif.CreatedAt,
	}, nil
}
func (r *NotificationsRepository) Delete(ctx context.Context, notifID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Notification{}, "id = ?", notifID).Error
}
