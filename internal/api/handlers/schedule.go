package handlers

import (
	"errors"
	"net/http"

	"test-backend-1-W1zzK1/internal/api/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ScheduleHandler struct {
	scheduleService *service.ScheduleService
}

func NewScheduleHandler(scheduleService *service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{scheduleService: scheduleService}
}

type CreateScheduleRequest struct {
	RoomID     uuid.UUID `json:"roomId" binding:"required"`
	DaysOfWeek []int     `json:"daysOfWeek" binding:"required"`
	StartTime  string    `json:"startTime" binding:"required"`
	EndTime    string    `json:"endTime" binding:"required"`
}

func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	roomIDStr := c.Param("roomId")
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid room id",
			},
		})
		return
	}

	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": err.Error(),
			},
		})
		return
	}

	schedule, err := h.scheduleService.CreateSchedule(roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "ROOM_NOT_FOUND",
					"message": "room not found",
				},
			})
			return
		}
		if errors.Is(err, service.ErrScheduleExists) {
			c.JSON(http.StatusConflict, gin.H{
				"error": gin.H{
					"code":    "SCHEDULE_EXISTS",
					"message": "schedule for this room already exists and cannot be changed",
				},
			})
			return
		}
		if errors.Is(err, service.ErrInvalidDaysOfWeek) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"code":    "INVALID_REQUEST",
					"message": "days of week must be between 1 and 7",
				},
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"schedule": schedule,
	})
}
