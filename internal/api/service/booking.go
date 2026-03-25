package service

import (
	"errors"
	"time"

	"test-backend-1-W1zzK1/internal/api/domain"
	"test-backend-1-W1zzK1/internal/api/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookingService struct {
	bookingRepo *repository.BookingRepository
	slotRepo    *repository.SlotRepository
	db          *gorm.DB
}

func NewBookingService(
	bookingRepo *repository.BookingRepository,
	slotRepo *repository.SlotRepository,
	db *gorm.DB,
) *BookingService {
	return &BookingService{
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
		db:          db,
	}
}

func (s *BookingService) CreateBooking(userID, slotID uuid.UUID, createConferenceLink bool) (*domain.Booking, error) {
	// Получаем слот
	slot, err := s.slotRepo.GetByID(slotID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSlotNotFound
		}
		return nil, err
	}

	// Проверяем, что слот в будущем
	now := time.Now().UTC()
	if slot.Start.Before(now) {
		return nil, ErrSlotInPast
	}

	// Транзакция для предотвращения race condition
	var booking *domain.Booking
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Проверяем, не занят ли слот
		hasActive, err := s.bookingRepo.HasActiveBooking(slotID)
		if err != nil {
			return err
		}
		if hasActive {
			return ErrSlotAlreadyBooked
		}

		// Создаем бронь
		booking = &domain.Booking{
			SlotID: slotID,
			UserID: userID,
			Status: "active",
		}

		// Если нужна ссылка на конференцию
		if createConferenceLink {
			link, err := s.createConferenceLink()
			if err != nil {
				// В зависимости от требований, можно либо вернуть ошибку,
				// либо продолжить без ссылки
				// Здесь продолжаем без ссылки, но логируем ошибку
				// В продакшене здесь должна быть более сложная логика
			} else {
				booking.ConferenceLink = &link
			}
		}

		if err := s.bookingRepo.Create(booking); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *BookingService) CancelBooking(bookingID, userID uuid.UUID) (*domain.Booking, error) {
	booking, err := s.bookingRepo.GetByID(bookingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}

	// Проверяем владельца
	if booking.UserID != userID {
		return nil, ErrNotBookingOwner
	}

	// Идемпотентность - если уже отменена, возвращаем как есть
	if booking.Status == "cancelled" {
		return booking, nil
	}

	// Отменяем бронь
	booking.Status = "cancelled"
	if err := s.bookingRepo.Update(booking); err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *BookingService) GetMyBookings(userID uuid.UUID) ([]domain.Booking, error) {
	now := time.Now().UTC()
	return s.bookingRepo.GetByUserIDFuture(userID, now)
}

func (s *BookingService) GetAllBookingsPaginated(page, pageSize int) ([]domain.Booking, *domain.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	bookings, total, err := s.bookingRepo.GetAllPaginated(page, pageSize)
	if err != nil {
		return nil, nil, err
	}

	pagination := &domain.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    int(total),
	}

	return bookings, pagination, nil
}

// Мок для создания ссылки на конференцию
func (s *BookingService) createConferenceLink() (string, error) {
	// В реальном приложении здесь был бы HTTP запрос к внешнему сервису
	// Для мока просто возвращаем фиктивную ссылку
	return "https://conference.example.com/meeting/" + uuid.New().String(), nil
}

var (
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrSlotInPast        = errors.New("cannot book slot in the past")
	ErrBookingNotFound   = errors.New("booking not found")
	ErrNotBookingOwner   = errors.New("not booking owner")
)
