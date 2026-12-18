package services

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/morng-dev/erp/internal/core/domain/entities"
	"github.com/morng-dev/erp/internal/core/domain/ports/repositories"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockRepairRepository struct {
	repositories.RepairRepository
	mock.Mock
}

type MockNotificationPublisher struct {
	mock.Mock
}

func (m *MockRepairRepository) GetByID(ctx context.Context, repairID uuid.UUID) (*entities.Repair, error) {

	args := m.Called(ctx, repairID)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*entities.Repair), args.Error(1)
}

func (m *MockNotificationPublisher) Publish(ctx context.Context, notification *entities.Notification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}
func (m *MockRepairRepository) UpdateStatus(ctx context.Context, repairID uuid.UUID, status entities.RepairStatus) error {
	args := m.Called(ctx, repairID, status)
	return args.Error(0)
}
func TestUpdateStatusRepair_Success(t *testing.T) {
	mockRepo := new(MockRepairRepository)
	mockPublisher := new(MockNotificationPublisher)
	repairID, err := uuid.NewV7()
	require.NoError(t, err)
	repair := &entities.Repair{
		ID:     repairID,
		Status: entities.RepairStatusPending,
	}
	mockPublisher.On("Publish", mock.Anything, mock.AnythingOfType("*entities.Notification")).Return(nil).Once()

	repairService := NewRepairService(mockRepo, nil, nil, nil, mockPublisher, nil)
	mockRepo.On("UpdateStatus", mock.Anything, repairID, entities.RepairStatusInProgress).Return(nil).Once()
	mockRepo.On("GetByID", mock.Anything, repairID).Return(repair, nil).Once()
	err = repairService.UpdateStatusRepair(context.Background(), repairID, entities.RepairStatusInProgress)
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)
	mockPublisher.AssertExpectations(t)
}

func TestUpdateStatusRepair_InvalidStatus(t *testing.T) {
	mockRepo := new(MockRepairRepository)
	mockPublisher := new(MockNotificationPublisher)

	repairService := NewRepairService(
		mockRepo,
		nil,
		nil,
		nil,
		mockPublisher,
		nil,
	)

	// Act: ส่ง Status ที่ไม่ถูกต้อง
	err := repairService.UpdateStatusRepair(context.Background(), uuid.New(), entities.RepairStatus("invalid"))

	// Assert: ต้องเกิด Error
	require.Error(t, err)
	require.EqualError(t, err, "invalid repair status")
	// Assert: ต้องไม่มีการเรียก Repository และ Publisher
	mockRepo.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	mockRepo.AssertNotCalled(t, "UpdateStatus", mock.Anything, mock.Anything, mock.Anything)
	mockPublisher.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything)
}
func TestUpdateStatusRepair_GetByIDError(t *testing.T) {
	mockRepo := new(MockRepairRepository)
	mockPublisher := new(MockNotificationPublisher)

	repairID := uuid.New()

	repairService := NewRepairService(
		mockRepo,
		nil,
		nil,
		nil,
		mockPublisher,
		nil,
	)

	// TODO: กำหนดให้ GetByID คืน Error
	repoErr := errors.New("database connection failed")

	mockRepo.On("GetByID", mock.Anything, repairID).Return(nil, repoErr).Once()
	// TODO: เรียก UpdateStatusRepair()
	err := repairService.UpdateStatusRepair(context.Background(), repairID, entities.RepairStatusInProgress)
	// TODO: ตรวจสอบ Error
	require.Error(t, err)
	require.ErrorIs(t, err, repoErr)
	// TODO: ตรวจสอบว่า UpdateStatus และ Publish ไม่ถูกเรียก
	mockRepo.AssertNotCalled(t, "UpdateStatus", mock.Anything, mock.Anything, mock.Anything)
	mockPublisher.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything)
}
