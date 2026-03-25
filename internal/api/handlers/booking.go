package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"test-backend-1-W1zzK1/internal/api/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BookingHandler struct {
	bookingService *service.BookingService
}

func NewBookingHandler(bookingService *service.BookingService) *BookingHandler {
	return &BookingHandler{bookingService: bookingService}
}

type CreateBookingRequest struct {
	SlotID               uuid.UUID `json:"slotId" binding:"required"`
	CreateConferenceLink bool      `json:"createConferenceLink"`
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	userID, _ := c.Get("userID")
	userUUID := userID.(uuid.UUID)

	var req CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": err.Error(),
			},
		})
		return
	}

	booking, err := h.bookingService.CreateBooking(userUUID, req.SlotID, req.CreateConferenceLink)
	if err != nil {
		if errors.Is(err, service.ErrSlotNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "SLOT_NOT_FOUND",
					"message": "slot not found",
				},
			})
			return
		}
		if errors.Is(err, service.ErrSlotInPast) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"code":    "INVALID_REQUEST",
					"message": "cannot book slot in the past",
				},
			})
			return
		}
		if errors.Is(err, service.ErrSlotAlreadyBooked) {
			c.JSON(http.StatusConflict, gin.H{
				"error": gin.H{
					"code":    "SLOT_ALREADY_BOOKED",
					"message": "slot is already booked",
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
		"booking": booking,
	})
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	userID, _ := c.Get("userID")
	userUUID := userID.(uuid.UUID)

	bookingIDStr := c.Param("bookingId")
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid booking id",
			},
		})
		return
	}

	booking, err := h.bookingService.CancelBooking(bookingID, userUUID)
	if err != nil {
		if errors.Is(err, service.ErrBookingNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "BOOKING_NOT_FOUND",
					"message": "booking not found",
				},
			})
			return
		}
		if errors.Is(err, service.ErrNotBookingOwner) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "FORBIDDEN",
					"message": "cannot cancel another user's booking",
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

	c.JSON(http.StatusOK, gin.H{
		"booking": booking,
	})
}

func (h *BookingHandler) GetMyBookings(c *gin.Context) {
	userID, _ := c.Get("userID")
	userUUID := userID.(uuid.UUID)

	bookings, err := h.bookingService.GetMyBookings(userUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bookings": bookings,
	})
}

func (h *BookingHandler) ListAllBookings(c *gin.Context) {
	page := 1
	pageSize := 20

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if sizeStr := c.Query("pageSize"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			pageSize = s
		}
	}

	bookings, pagination, err := h.bookingService.GetAllBookingsPaginated(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bookings":   bookings,
		"pagination": pagination,
	})
}
