package service

import (
	"context"
	"log"
	"os"
	"test-backend-1-W1zzK1/internal/api/domain"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	postgresdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	// 1. Запускаем ОДИН контейнер для всех тестов
	pgContainer, err := postgrescontainer.Run(ctx,
		"postgres:15-alpine",
		postgrescontainer.WithDatabase("testdb"),
		postgrescontainer.WithUsername("testuser"),
		postgrescontainer.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForAll(
				wait.ForLog("database system is ready to accept connections"),
				wait.ForListeningPort("5432/tcp"),
			).WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}

	// 2. Получаем строку подключения
	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("failed to get connection string: %s", err)
	}

	// 3. Открываем соединение с БД
	testDB, err = gorm.Open(postgresdriver.Open(connStr), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %s", err)
	}

	// 4. Запускаем миграции один раз
	err = testDB.AutoMigrate(&domain.User{}, &domain.Room{}, &domain.Schedule{}, &domain.Booking{}, &domain.Slot{})
	if err != nil {
		log.Fatalf("failed to migrate database: %s", err)
	}

	// 5. Запускаем все тесты пакета
	code := m.Run()

	// 6. Чистим контейнер после завершения всех тестов
	if err := pgContainer.Terminate(ctx); err != nil {
		log.Fatalf("failed to terminate container: %s", err)
	}

	os.Exit(code)
}

func cleanDB(t *testing.T, db *gorm.DB) {
	tables := []string{"bookings", "schedules", "rooms", "users"}
	for _, table := range tables {
		if err := db.Exec("TRUNCATE TABLE " + table + " RESTART IDENTITY CASCADE").Error; err != nil {
			t.Fatalf("failed to truncate table %s: %v", table, err)
		}
	}
}
