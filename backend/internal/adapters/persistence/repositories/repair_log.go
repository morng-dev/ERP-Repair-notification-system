package repositories

import (
	"context"

	"github.com/morng-dev/erp/internal/adapters/persistence/models"
	"github.com/morng-dev/erp/internal/core/domain/entities"
	"github.com/morng-dev/erp/internal/core/domain/ports/repositories"
	"gorm.io/gorm"
)

type RepairLogRepository struct {
	db *gorm.DB
}

func NewRepairLogRepository(db *gorm.DB) repositories.RepairLogRepository {
	return &RepairLogRepository{db: db}
}

func (r *RepairLogRepository) Create(ctx context.Context, repairLog *entities.RepairLog) error {
	repairLogModel := models.RepairLogs{
		ID:          repairLog.ID,
		RequestID:   repairLog.RequestID,
		ActorID:     repairLog.ActorID,
		Description: repairLog.Description,
		Status:      string(repairLog.Status),
	}

	err := r.db.WithContext(ctx).Model(&models.RepairLogs{}).Create(&repairLogModel).Error
	if err != nil {
		return err
	}
	repairLog.CreatedAt = repairLogModel.CreatedAt
	return nil
}
