package service

import (
	"test-backend-1-W1zzK1/internal/api/repository"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//func setupPostgresDB(t *testing.T) *gorm.DB {
//	ctx := context.Background()
//
//	pgContainer, err := postgrescontainer.Run(ctx,
//		"postgres:15-alpine",
//		postgrescontainer.WithDatabase("testdb"),
//		postgrescontainer.WithUsername("testuser"),
//		postgrescontainer.WithPassword("testpass"),
//		testcontainers.WithWaitStrategy(
//			wait.ForAll(
//				wait.ForLog("database system is ready to accept connections"),
//				wait.ForListeningPort("5432/tcp"),
//			).WithStartupTimeout(60*time.Second),
//		),
//	)
//	require.NoError(t, err)
//
//	t.Cleanup(func() {
//		if err := pgContainer.Terminate(ctx); err != nil {
//			t.Fatalf("failed to terminate container: %s", err)
//		}
//	})
//
//	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
//	require.NoError(t, err)
//
//	// Используем postgresdriver вместо postgres
//	db, err := gorm.Open(postgresdriver.Open(connStr), &gorm.Config{})
//	require.NoError(t, err)
//
//	// Миграции
//	err = db.AutoMigrate(&domain.User{}, &domain.Room{}, &domain.Schedule{}, &domain.Booking{})
//	require.NoError(t, err)
//
//	return db
//}

func TestUserService_Register(t *testing.T) {
	cleanDB(t, testDB)
	repo := repository.NewUserRepository(testDB)
	svc := NewUserService(repo)

	t.Run("successful registration of admin", func(t *testing.T) {
		user, err := svc.Register("admin@test.com", "securepass", "admin")
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, user.ID)
		assert.Equal(t, "admin@test.com", user.Email)
		assert.Equal(t, "admin", user.Role)
		assert.NotEmpty(t, user.PasswordHash)
	})

	t.Run("successful registration of user", func(t *testing.T) {
		user, err := svc.Register("user@test.com", "userpass", "user")
		require.NoError(t, err)
		assert.Equal(t, "user@test.com", user.Email)
		assert.Equal(t, "user", user.Role)
	})

	t.Run("duplicate email should fail", func(t *testing.T) {
		_, err := svc.Register("admin@test.com", "anotherpass", "admin")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "email already exists")
	})

	t.Run("invalid role should fail", func(t *testing.T) {
		_, err := svc.Register("invalidrole@test.com", "pass", "superadmin")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "role must be 'admin' or 'user'")
	})
}

func TestUserService_Login(t *testing.T) {
	cleanDB(t, testDB)
	repo := repository.NewUserRepository(testDB)
	svc := NewUserService(repo)

	// Готовим пользователя
	_, err := svc.Register("login@test.com", "loginpass", "user")
	require.NoError(t, err)

	t.Run("successful login", func(t *testing.T) {
		user, err := svc.Login("login@test.com", "loginpass")
		require.NoError(t, err)
		assert.Equal(t, "login@test.com", user.Email)
		assert.Equal(t, "user", user.Role)
	})

	t.Run("wrong password should fail", func(t *testing.T) {
		_, err := svc.Login("login@test.com", "badpass")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid credentials")
	})

	t.Run("non-existent email should fail", func(t *testing.T) {
		_, err := svc.Login("noone@test.com", "loginpass")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid credentials")
	})
}
