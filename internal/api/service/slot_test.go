package service

import (
	"testing"
	"time"

	"test-backend-1-W1zzK1/internal/api/domain"
	"test-backend-1-W1zzK1/internal/api/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlotService_GetAvailableSlots_Generation(t *testing.T) {
	cleanDB(t, testDB)

	roomRepo := repository.NewRoomRepository(testDB)
	scheduleRepo := repository.NewScheduleRepository(testDB)
	slotRepo := repository.NewSlotRepository(testDB)
	svc := NewSlotService(slotRepo, scheduleRepo, roomRepo)

	testDate := time.Date(2026, 3, 25, 0, 0, 0, 0, time.UTC) // Среда

	room := &domain.Room{
		ID:   uuid.New(),
		Name: "Test",
	}

	err := testDB.Create(room).Error
	require.NoError(t, err)

	schedule := &domain.Schedule{
		RoomID:     room.ID,
		DaysOfWeek: domain.IntArray{1, 2, 3, 4, 5}, // Будни
		StartTime:  "09:00:00",
		EndTime:    "18:00:00",
	}
	require.NoError(t, testDB.Create(schedule).Error)

	roomID := room.ID

	t.Run("generates slots for correct day and interval", func(t *testing.T) {
		slots, err := svc.GetAvailableSlots(roomID, testDate)
		require.NoError(t, err)
		assert.Greater(t, len(slots), 0)

		// Проверим, что все слоты лежат в пределах дня 09:00-18:00 и интервал 30 мин
		for _, s := range slots {
			assert.Equal(t, roomID, s.RoomID)
			assert.True(t, s.Start.After(testDate))
			assert.True(t, s.Start.Before(testDate.Add(24*time.Hour)))
			assert.Equal(t, 30*time.Minute, s.End.Sub(s.Start)) // 30 минут
		}
	})

	t.Run("second call does not duplicate slots", func(t *testing.T) {
		slots1, err := svc.GetAvailableSlots(roomID, testDate)
		require.NoError(t, err)
		slots2, err := svc.GetAvailableSlots(roomID, testDate)
		require.NoError(t, err)
		assert.Equal(t, len(slots1), len(slots2)) // одинаковое количество
	})

	t.Run("weekend returns empty slots", func(t *testing.T) {
		weekendDate := time.Date(2026, 3, 28, 0, 0, 0, 0, time.UTC) // суббота
		slots, err := svc.GetAvailableSlots(roomID, weekendDate)
		require.NoError(t, err)
		assert.Empty(t, slots)
	})
}

func TestSlotService_Availability_WithBooking(t *testing.T) {
	cleanDB(t, testDB)

	roomRepo := repository.NewRoomRepository(testDB)
	scheduleRepo := repository.NewScheduleRepository(testDB)
	slotRepo := repository.NewSlotRepository(testDB)
	bookingRepo := repository.NewBookingRepository(testDB)
	svc := NewSlotService(slotRepo, scheduleRepo, roomRepo)
	bookingSvc := NewBookingService(bookingRepo, slotRepo, testDB)

	testDate := time.Now().AddDate(0, 0, 1).Truncate(24 * time.Hour)

	room := &domain.Room{
		ID:   uuid.New(),
		Name: "Test",
	}

	err := testDB.Create(room).Error
	require.NoError(t, err)

	schedule := &domain.Schedule{
		RoomID:     room.ID,
		DaysOfWeek: domain.IntArray{1, 2, 3, 4, 5}, // Будни
		StartTime:  "09:00:00",
		EndTime:    "18:00:00",
	}
	require.NoError(t, testDB.Create(schedule).Error)

	roomID := room.ID

	t.Run("slot becomes unavailable after booking", func(t *testing.T) {
		slots, err := svc.GetAvailableSlots(roomID, testDate)
		require.NoError(t, err)
		require.Greater(t, len(slots), 0)

		slot := slots[0] // берем первый слот

		// создаём бронь
		booking, err := bookingSvc.CreateBooking(uuid.New(), slot.ID, false)
		require.NoError(t, err)
		assert.Equal(t, "active", booking.Status)

		// теперь список доступных слотов не содержит этот слот
		slotsAfter, err := svc.GetAvailableSlots(roomID, testDate)
		require.NoError(t, err)
		assert.NotContains(t, slotsAfter, slot)
	})

	t.Run("cancelling booking frees the slot", func(t *testing.T) {
		// берём ещё один слот
		slots, err := svc.GetAvailableSlots(roomID, testDate)
		require.NoError(t, err)
		require.Greater(t, len(slots), 1)
		slot := slots[1]

		booking, err := bookingSvc.CreateBooking(uuid.New(), slot.ID, false)
		require.NoError(t, err)

		// отменяем бронь
		cancelled, err := bookingSvc.CancelBooking(booking.ID, booking.UserID)
		require.NoError(t, err)
		assert.Equal(t, "cancelled", cancelled.Status)

		// слот снова доступен
		slotsAgain, err := svc.GetAvailableSlots(roomID, testDate)
		require.NoError(t, err)
		assert.Contains(t, slotsAgain, slot)
	})
}
