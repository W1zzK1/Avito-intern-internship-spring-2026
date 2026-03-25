package service

import (
	"test-backend-1-W1zzK1/internal/api/domain"
	"test-backend-1-W1zzK1/internal/api/repository"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScheduleService_CreateSchedule(t *testing.T) {
	cleanDB(t, testDB)

	roomRepo := repository.NewRoomRepository(testDB)
	scheduleRepo := repository.NewScheduleRepository(testDB)
	slotRepo := repository.NewSlotRepository(testDB)
	svc := NewScheduleService(scheduleRepo, roomRepo, slotRepo)

	room := &domain.Room{
		ID:   uuid.New(),
		Name: "Test Conference Room",
	}

	err := testDB.Create(room).Error
	require.NoError(t, err)

	roomID := room.ID

	t.Run("create schedule successfully", func(t *testing.T) {
		sched, err := svc.CreateSchedule(roomID, []int{1, 2, 3, 4, 5}, "09:00", "18:00")
		require.NoError(t, err)
		assert.Equal(t, roomID, sched.RoomID)
		assert.Equal(t, domain.IntArray{1, 2, 3, 4, 5}, sched.DaysOfWeek)
		assert.Equal(t, "09:00", sched.StartTime)
		assert.Equal(t, "18:00", sched.EndTime)
	})

	t.Run("cannot create schedule twice for same room", func(t *testing.T) {
		_, err := svc.CreateSchedule(roomID, []int{1, 2, 3}, "10:00", "17:00")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate key value violates unique constraint")
	})

	t.Run("invalid daysOfWeek should fail", func(t *testing.T) {
		otherRoom := &domain.Room{Name: "Other Room"}
		err := testDB.Create(otherRoom).Error
		require.NoError(t, err)

		_, err = svc.CreateSchedule(otherRoom.ID, []int{1, 2, 8}, "09:00", "18:00") // 8 недопустимо
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid days of week")
	})
}
