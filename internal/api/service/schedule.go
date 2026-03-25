package service

import (
	"errors"
	"test-backend-1-W1zzK1/internal/api/domain"
	"test-backend-1-W1zzK1/internal/api/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScheduleService struct {
	scheduleRepo *repository.ScheduleRepository
	roomRepo     *repository.RoomRepository
	slotRepo     *repository.SlotRepository
}

func NewScheduleService(
	scheduleRepo *repository.ScheduleRepository,
	roomRepo *repository.RoomRepository,
	slotRepo *repository.SlotRepository,
) *ScheduleService {
	return &ScheduleService{
		scheduleRepo: scheduleRepo,
		roomRepo:     roomRepo,
		slotRepo:     slotRepo,
	}
}

func (s *ScheduleService) CreateSchedule(roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*domain.Schedule, error) {
	// Проверяем существование комнаты
	_, err := s.roomRepo.GetByID(roomID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}

	// Проверяем, не создано ли уже расписание
	exists, err := s.scheduleRepo.ExistsByRoomID(roomID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrScheduleExists
	}

	// Валидация daysOfWeek
	for _, day := range daysOfWeek {
		if day < 1 || day > 7 {
			return nil, ErrInvalidDaysOfWeek
		}
	}

	schedule := &domain.Schedule{
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	if err := s.scheduleRepo.Create(schedule); err != nil {
		return nil, err
	}

	return schedule, nil
}

func (s *ScheduleService) GetScheduleByRoomID(roomID uuid.UUID) (*domain.Schedule, error) {
	schedule, err := s.scheduleRepo.GetByRoomID(roomID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return schedule, nil
}

var (
	ErrScheduleExists    = errors.New("schedule already exists")
	ErrInvalidDaysOfWeek = errors.New("invalid days of week")
)
