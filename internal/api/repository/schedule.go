package repository

import (
	"test-backend-1-W1zzK1/internal/api/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScheduleRepository struct {
	db *gorm.DB
}

func NewScheduleRepository(db *gorm.DB) *ScheduleRepository {
	return &ScheduleRepository{
		db: db,
	}
}

func (r *ScheduleRepository) Create(schedule *domain.Schedule) error {
	return r.db.Create(schedule).Error
}

func (r *ScheduleRepository) GetAll() ([]domain.Schedule, error) {
	var schedules []domain.Schedule
	err := r.db.Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepository) GetByRoomID(roomID uuid.UUID) (*domain.Schedule, error) {
	var schedule domain.Schedule
	err := r.db.Where("room_id = ?", roomID).First(&schedule).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

func (r *ScheduleRepository) ExistsByRoomID(roomID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Schedule{}).Where("id = ?", roomID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
