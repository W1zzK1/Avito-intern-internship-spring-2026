package repository

import (
	"test-backend-1-W1zzK1/internal/api/domain"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SlotRepository struct {
	db *gorm.DB
}

func NewSlotRepository(db *gorm.DB) *SlotRepository {
	return &SlotRepository{
		db: db,
	}
}

func (r *SlotRepository) Create(slot *domain.Slot) error {
	return r.db.Create(slot).Error
}

func (r *SlotRepository) CreateBatch(slots []domain.Slot) error {
	return r.db.CreateInBatches(slots, 100).Error
}

func (r *SlotRepository) GetByID(id uuid.UUID) (*domain.Slot, error) {
	var slot domain.Slot
	err := r.db.First(&slot, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &slot, nil
}

func (r *SlotRepository) GetByRoomAndDateRange(roomID uuid.UUID, startDate, endDate time.Time) ([]domain.Slot, error) {
	var slots []domain.Slot
	err := r.db.Where("room_id = ? AND start_time >= ? AND start_time < ?", roomID, startDate, endDate).
		Order("start_time ASC").
		Find(&slots).Error
	return slots, err
}

func (r *SlotRepository) GetAvailableSlots(roomID uuid.UUID, startDate, endDate time.Time) ([]domain.Slot, error) {
	var slots []domain.Slot

	// Находим слоты, которые не заняты активной бронью
	err := r.db.Where("room_id = ? AND start_time >= ? AND start_time < ?", roomID, startDate, endDate).
		Where("id NOT IN (?)",
			r.db.Table("bookings").
				Select("slot_id").
				Where("status = ?", "active"),
		).
		Order("start_time ASC").
		Find(&slots).Error

	return slots, err
}

func (r *SlotRepository) ExistsByRoomAndTime(roomID uuid.UUID, startTime time.Time) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Slot{}).
		Where("room_id = ? AND start_time = ?", roomID, startTime).
		Count(&count).Error
	return count > 0, err
}

func (r *SlotRepository) GetFutureSlotsByIDs(slotIDs []uuid.UUID, now time.Time) ([]domain.Slot, error) {
	var slots []domain.Slot
	err := r.db.Where("id IN ? AND start_time >= ?", slotIDs, now).Find(&slots).Error
	return slots, err
}
