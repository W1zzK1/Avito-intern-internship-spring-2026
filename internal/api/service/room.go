package service

import (
	"errors"

	"test-backend-1-W1zzK1/internal/api/domain"
	"test-backend-1-W1zzK1/internal/api/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoomService struct {
	repo *repository.RoomRepository
}

func NewRoomService(repo *repository.RoomRepository) *RoomService {
	return &RoomService{repo: repo}
}

func (s *RoomService) CreateRoom(name string, description *string, capacity *int) (*domain.Room, error) {
	room := &domain.Room{
		Name:        name,
		Description: description,
		Capacity:    capacity,
	}

	if err := s.repo.Create(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *RoomService) GetAllRooms() ([]domain.Room, error) {
	return s.repo.GetAll()
}

func (s *RoomService) GetRoomByID(id uuid.UUID) (*domain.Room, error) {
	room, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	return room, nil
}

var (
	ErrRoomNotFound = errors.New("room not found")
)
