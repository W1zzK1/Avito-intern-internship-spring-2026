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

func TestBookingService_CreateBooking(t *testing.T) {
	cleanDB(t, testDB)
	slotRepo := repository.NewSlotRepository(testDB)
	bookingRepo := repository.NewBookingRepository(testDB)
	svc := NewBookingService(bookingRepo, slotRepo, testDB)

	userID := uuid.New()
	slotID := uuid.New()

	futureSlot := &domain.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  time.Now().Add(24 * time.Hour),
		End:    time.Now().Add(25 * time.Hour),
	}
	require.NoError(t, testDB.Create(futureSlot).Error)

	t.Run("create booking successfully", func(t *testing.T) {
		b, err := svc.CreateBooking(userID, slotID, false)
		require.NoError(t, err)
		assert.Equal(t, "active", b.Status)
		assert.Equal(t, userID, b.UserID)
		assert.Equal(t, slotID, b.SlotID)
		assert.Nil(t, b.ConferenceLink)
	})

	t.Run("cannot book same slot twice", func(t *testing.T) {
		_, err := svc.CreateBooking(uuid.New(), slotID, false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "slot already booked")
	})

	t.Run("cannot book slot in the past", func(t *testing.T) {
		// создадим слот в прошлом (хак: обновим время слота напрямую)
		oldSlot := &domain.Slot{ID: uuid.New(), RoomID: uuid.New(), Start: time.Now().UTC().Add(-1 * time.Hour), End: time.Now().UTC()}
		err := testDB.Create(oldSlot).Error
		require.NoError(t, err)

		_, err = svc.CreateBooking(uuid.New(), oldSlot.ID, false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot book slot in the past")
	})
}

func TestBookingService_CancelBooking(t *testing.T) {
	cleanDB(t, testDB)
	slotRepo := repository.NewSlotRepository(testDB)
	bookingRepo := repository.NewBookingRepository(testDB)
	svc := NewBookingService(bookingRepo, slotRepo, testDB)

	userID := uuid.New()
	slotID := uuid.New()

	futureSlot := &domain.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  time.Now().Add(24 * time.Hour),
		End:    time.Now().Add(25 * time.Hour),
	}
	require.NoError(t, testDB.Create(futureSlot).Error)

	// создаём бронь
	booking, err := svc.CreateBooking(userID, slotID, false)
	require.NoError(t, err)

	t.Run("cancel booking successfully", func(t *testing.T) {
		cancelled, err := svc.CancelBooking(booking.ID, userID)
		require.NoError(t, err)
		assert.Equal(t, "cancelled", cancelled.Status)
	})

	t.Run("idempotent cancel (already cancelled)", func(t *testing.T) {
		cancelled2, err := svc.CancelBooking(booking.ID, userID)
		require.NoError(t, err)
		assert.Equal(t, "cancelled", cancelled2.Status)
	})

	t.Run("cannot cancel other's booking", func(t *testing.T) {
		otherUserID := uuid.New()
		_, err := svc.CancelBooking(booking.ID, otherUserID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not booking owner")
	})

	t.Run("cancel non-existent booking", func(t *testing.T) {
		_, err := svc.CancelBooking(uuid.New(), userID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "booking not found")
	})
}
