package repository

import (
	"time"

	"test-backend-1-W1zzK1/internal/api/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(booking *domain.Booking) error {
	return r.db.Create(booking).Error
}

func (r *BookingRepository) GetByID(id uuid.UUID) (*domain.Booking, error) {
	var booking domain.Booking
	err := r.db.First(&booking, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *BookingRepository) Update(booking *domain.Booking) error {
	return r.db.Save(booking).Error
}

func (r *BookingRepository) GetActiveBySlotID(slotID uuid.UUID) (*domain.Booking, error) {
	var booking domain.Booking
	err := r.db.Where("slot_id = ? AND status = ?", slotID, "active").First(&booking).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *BookingRepository) GetByUserIDFuture(userID uuid.UUID, now time.Time) ([]domain.Booking, error) {
	var bookings []domain.Booking

	// Получаем брони пользователя, где слот начинается в будущем
	err := r.db.
		Joins("JOIN slots ON bookings.slot_id = slots.id").
		Where("bookings.user_id = ? AND slots.start_time >= ?", userID, now).
		Order("slots.start_time ASC").
		Find(&bookings).Error

	return bookings, err
}

func (r *BookingRepository) GetAllPaginated(page, pageSize int) ([]domain.Booking, int64, error) {
	var bookings []domain.Booking
	var total int64

	offset := (page - 1) * pageSize

	if err := r.db.Model(&domain.Booking{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&bookings).Error

	return bookings, total, err
}

func (r *BookingRepository) HasActiveBooking(slotID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Booking{}).
		Where("slot_id = ? AND status = ?", slotID, "active").
		Count(&count).Error
	return count > 0, err
}
