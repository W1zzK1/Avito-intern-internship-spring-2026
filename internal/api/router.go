package api

import (
	"log/slog"
	"test-backend-1-W1zzK1/internal/api/handlers"
	"test-backend-1-W1zzK1/internal/api/repository"
	"test-backend-1-W1zzK1/internal/api/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (s *Server) Init(db *gorm.DB) {
	// Инициализация репозиториев
	roomRepo := repository.NewRoomRepository(db)
	scheduleRepo := repository.NewScheduleRepository(db)
	slotRepo := repository.NewSlotRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	userRepo := repository.NewUserRepository(db)

	// Инициализация сервисов
	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(scheduleRepo, roomRepo, slotRepo)
	slotService := service.NewSlotService(slotRepo, scheduleRepo, roomRepo)
	bookingService := service.NewBookingService(bookingRepo, slotRepo, db)
	userService := service.NewUserService(userRepo)

	// Инициализация хендлеров
	s.authHandler = handlers.NewAuthHandler(userService)
	s.roomHandler = handlers.NewRoomHandler(roomService)
	s.scheduleHandler = handlers.NewScheduleHandler(scheduleService)
	s.slotHandler = handlers.NewSlotHandler(slotService)
	s.bookingHandler = handlers.NewBookingHandler(bookingService)

	slog.Info("repo, services and handlers were initialized")
}

func (s *Server) setupRouter() {
	s.router.Use(gin.Recovery())
	s.router.Use(gin.Logger())

	// Публичные ручки
	s.router.POST("/dummyLogin", s.authHandler.DummyLogin)
	s.router.GET("/_info", func(c *gin.Context) { // health check
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	s.router.POST("/register", s.authHandler.Register)
	s.router.POST("/login", s.authHandler.Login)

	// Защищенные ручки
	authorized := s.router.Group("/")
	authorized.Use(handlers.AuthMiddleware())
	{
		// Rooms (admin и user могу просматривать)
		authorized.GET("/rooms/list", s.roomHandler.ListRooms)

		// Rooms (только админ может создать)
		adminRooms := authorized.Group("/rooms")
		adminRooms.Use(handlers.RequireRole("admin"))
		{
			adminRooms.POST("/create", s.roomHandler.CreateRoom)
		}

		// Schedules (только admin)
		adminSchedules := authorized.Group("/rooms/:roomId/schedule")
		adminSchedules.Use(handlers.RequireRole("admin"))
		{
			adminSchedules.POST("/create", s.scheduleHandler.CreateSchedule)
		}

		// Slots (admin и user могут просматривать)
		authorized.GET("/rooms/:roomId/slots/list", s.slotHandler.ListAvailableSlots)

		// Bookings (только user)
		userBookings := authorized.Group("/bookings")
		userBookings.Use(handlers.RequireRole("user"))
		{
			userBookings.POST("/create", s.bookingHandler.CreateBooking)
			userBookings.POST("/:bookingId/cancel", s.bookingHandler.CancelBooking)
			userBookings.GET("/my", s.bookingHandler.GetMyBookings)
		}

		// Bookings list (только admin)
		adminBookings := authorized.Group("/bookings")
		adminBookings.Use(handlers.RequireRole("admin"))
		{
			adminBookings.GET("/list", s.bookingHandler.ListAllBookings)
		}

	}
}
