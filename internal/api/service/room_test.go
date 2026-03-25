package service

import (
	"test-backend-1-W1zzK1/internal/api/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoomService_CreateAndList(t *testing.T) {
	cleanDB(t, testDB)

	repo := repository.NewRoomRepository(testDB)
	svc := NewRoomService(repo)

	t.Run("create room successfully", func(t *testing.T) {
		desc := "Test room description"
		cap := 10
		room, err := svc.CreateRoom("Test Room", &desc, &cap)
		require.NoError(t, err)
		assert.NotEmpty(t, room.ID)
		assert.Equal(t, "Test Room", room.Name)
		assert.Equal(t, desc, *room.Description)
		assert.Equal(t, cap, *room.Capacity)
	})

	t.Run("list rooms returns created", func(t *testing.T) {
		rooms, err := svc.GetAllRooms()
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(rooms), 1)
		assert.Equal(t, "Test Room", rooms[0].Name)
	})
}
