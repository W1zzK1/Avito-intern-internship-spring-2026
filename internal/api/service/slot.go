package service

import (
	"errors"
	"fmt"
	"time"

	"test-backend-1-W1zzK1/internal/api/domain"
	"test-backend-1-W1zzK1/internal/api/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SlotService struct {
	slotRepo     *repository.SlotRepository
	scheduleRepo *repository.ScheduleRepository
	roomRepo     *repository.RoomRepository
}

func NewSlotService(
	slotRepo *repository.SlotRepository,
	scheduleRepo *repository.ScheduleRepository,
	roomRepo *repository.RoomRepository,
) *SlotService {
	return &SlotService{
		slotRepo:     slotRepo,
		scheduleRepo: scheduleRepo,
		roomRepo:     roomRepo,
	}
}

// GetAvailableSlots возвращает доступные слоты для комнаты на указанную дату
func (s *SlotService) GetAvailableSlots(roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	fmt.Printf("=== GetAvailableSlots START ===\n")
	fmt.Printf("RoomID: %s\n", roomID)
	fmt.Printf("Date: %s\n", date.Format("2006-01-02"))

	// Проверяем существование комнаты
	room, err := s.roomRepo.GetByID(roomID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Printf("ERROR: Room not found\n")
			return nil, ErrRoomNotFound
		}
		fmt.Printf("ERROR: %v\n", err)
		return nil, err
	}
	fmt.Printf("Room found: %s\n", room.Name)

	// Получаем расписание комнаты
	schedule, err := s.scheduleRepo.GetByRoomID(roomID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Printf("WARNING: No schedule found, returning empty slots\n")
			return []domain.Slot{}, nil
		}
		fmt.Printf("ERROR getting schedule: %v\n", err)
		return nil, err
	}
	fmt.Printf("Schedule found: %+v\n", schedule)

	// Генерируем слоты для данной даты, если их еще нет
	fmt.Printf("Calling generateSlotsForDate...\n")
	if err := s.generateSlotsForDate(roomID, schedule, date); err != nil {
		fmt.Printf("ERROR in generateSlotsForDate: %v\n", err)
		return nil, err
	}
	fmt.Printf("generateSlotsForDate completed\n")

	// Получаем доступные слоты
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	fmt.Printf("Fetching slots between %s and %s\n", startOfDay, endOfDay)

	slots, err := s.slotRepo.GetAvailableSlots(roomID, startOfDay, endOfDay)
	if err != nil {
		fmt.Printf("ERROR getting available slots: %v\n", err)
		return nil, err
	}

	fmt.Printf("Found %d available slots\n", len(slots))
	fmt.Printf("=== GetAvailableSlots END ===\n")
	return slots, nil
}

func (s *SlotService) generateSlotsForDate(roomID uuid.UUID, schedule *domain.Schedule, date time.Time) error {
	fmt.Printf("  === generateSlotsForDate START ===\n")

	// Проверяем, соответствует ли день недели расписанию
	weekday := int(date.Weekday())
	isoWeekday := weekday
	if weekday == 0 {
		isoWeekday = 7
	}

	fmt.Printf("  Date: %s\n", date.Format("2006-01-02 Monday"))
	fmt.Printf("  Go Weekday: %d\n", weekday)
	fmt.Printf("  ISO Weekday: %d\n", isoWeekday)
	fmt.Printf("  Schedule Days: %v (type: %T)\n", schedule.DaysOfWeek, schedule.DaysOfWeek)

	isAllowedDay := false
	for i, day := range schedule.DaysOfWeek {
		fmt.Printf("  Checking schedule.DaysOfWeek[%d] = %d (type: %T) == %d ?\n",
			i, day, day, isoWeekday)

		// Приведение типов для безопасности
		dayInt := int(day)
		if dayInt == isoWeekday {
			isAllowedDay = true
			fmt.Printf("  ✓ MATCH! Day is allowed\n")
			break
		}
	}

	fmt.Printf("  Is allowed day: %v\n", isAllowedDay)

	if !isAllowedDay {
		fmt.Printf("  Day not in schedule, skipping slot generation\n")
		fmt.Printf("  === generateSlotsForDate END ===\n")
		return nil
	}

	// Парсим время начала и окончания
	startTime, err := time.Parse("15:04:00", schedule.StartTime)
	if err != nil {
		fmt.Printf("  ERROR parsing start time: %v\n", err)
		return err
	}
	endTime, err := time.Parse("15:04:00", schedule.EndTime)
	if err != nil {
		fmt.Printf("  ERROR parsing end time: %v\n", err)
		return err
	}

	fmt.Printf("  Start time: %s\n", startTime.Format("15:04"))
	fmt.Printf("  End time: %s\n", endTime.Format("15:04"))

	// Генерируем слоты с интервалом 30 минут
	var slots []domain.Slot
	currentTime := time.Date(
		date.Year(), date.Month(), date.Day(),
		startTime.Hour(), startTime.Minute(), 0, 0, time.UTC,
	)
	endDateTime := time.Date(
		date.Year(), date.Month(), date.Day(),
		endTime.Hour(), endTime.Minute(), 0, 0, time.UTC,
	)

	fmt.Printf("  Generating slots from %s to %s\n", currentTime, endDateTime)

	slotCount := 0
	for currentTime.Before(endDateTime) {
		slotEnd := currentTime.Add(30 * time.Minute)
		if slotEnd.After(endDateTime) {
			break
		}

		// Проверяем, не существует ли уже такой слот
		exists, err := s.slotRepo.ExistsByRoomAndTime(roomID, currentTime)
		if err != nil {
			fmt.Printf("  ERROR checking slot existence: %v\n", err)
			return err
		}

		if !exists {
			slots = append(slots, domain.Slot{
				RoomID: roomID,
				Start:  currentTime,
				End:    slotEnd,
			})
			slotCount++
			if slotCount <= 3 {
				fmt.Printf("  Adding slot: %s - %s\n", currentTime.Format("15:04"), slotEnd.Format("15:04"))
			}
		}

		currentTime = slotEnd
	}

	fmt.Printf("  Total slots to create: %d\n", len(slots))

	// Сохраняем новые слоты пакетом
	if len(slots) > 0 {
		fmt.Printf("  Saving slots to database...\n")
		if err := s.slotRepo.CreateBatch(slots); err != nil {
			fmt.Printf("  ERROR saving slots: %v\n", err)
			return err
		}
		fmt.Printf("  ✓ Successfully saved %d slots\n", len(slots))
	} else {
		fmt.Printf("  No new slots to create (all already exist)\n")
	}

	fmt.Printf("  === generateSlotsForDate END ===\n")
	return nil
}

// GenerateSlotsForWindow генерирует слоты для окна дат (например, 7 дней вперед)
func (s *SlotService) GenerateSlotsForWindow(daysAhead int) error {
	// Этот метод можно вызывать по расписанию (cron) для предгенерации слотов
	today := time.Now().UTC()

	// Получаем все расписания
	// Здесь нужно добавить метод GetAll в ScheduleRepository

	for i := 0; i < daysAhead; i++ {
		date := today.Add(time.Duration(i) * 24 * time.Hour)
		// Генерация слотов для каждого расписания
		_ = date // Placeholder для реализации
	}

	return nil
}

var (
	ErrSlotNotFound = errors.New("slot not found")
)
