package api

import (
	"log/slog"
	"test-backend-1-W1zzK1/internal/api/handlers"
	"test-backend-1-W1zzK1/internal/config"
	"test-backend-1-W1zzK1/pkg/database"
	"test-backend-1-W1zzK1/pkg/jwt"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router          *gin.Engine
	cfg             *config.Config
	authHandler     *handlers.AuthHandler
	roomHandler     *handlers.RoomHandler
	scheduleHandler *handlers.ScheduleHandler
	slotHandler     *handlers.SlotHandler
	bookingHandler  *handlers.BookingHandler
}

func NewServer() *Server {
	s := &Server{
		router: gin.Default(),
		cfg:    config.Load(),
	}
	jwt.Init(s.cfg.JWTSecret)

	db, err := database.NewPostgresDB(s.cfg)
	if err != nil {
		slog.Error("Failed to connect to database: %v", err)
	}
	slog.Info("Connected to database")
	s.Init(db)
	s.setupRouter()
	return s
}

func (s *Server) Start() {
	slog.Info("Starting server")
	err := s.router.Run(s.cfg.Port)
	if err != nil {
		slog.Error("Failed to start server", err)
	}
}
