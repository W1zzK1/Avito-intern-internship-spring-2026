package repository

import (
	"test-backend-1-W1zzK1/internal/api/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(room *domain.Room) error {
	return r.db.Create(room).Error
}

func (r *RoomRepository) GetAll() ([]domain.Room, error) {
	var rooms []domain.Room
	err := r.db.Find(&rooms).Error
	return rooms, err
}

func (r *RoomRepository) GetByID(id uuid.UUID) (*domain.Room, error) {
	var room domain.Room
	err := r.db.First(&room, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}
