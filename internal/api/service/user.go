package service

import (
	"errors"
	"test-backend-1-W1zzK1/internal/api/domain"
	"test-backend-1-W1zzK1/internal/api/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// Register создает нового пользователя
func (service *UserService) Register(email, password, role string) (*domain.User, error) {
	// Валидация роли
	if role != "admin" && role != "user" {
		return nil, errors.New("role must be 'admin' or 'user'")
	}

	// Проверка, существует ли email
	exists, err := service.userRepo.EmailExists(email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email already exists")
	}

	// Хеширование пароля
	hashedPassword, err := service.hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         role,
	}

	if err := service.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login проверяет учетные данные и возвращает пользователя
func (service *UserService) Login(email, password string) (*domain.User, error) {
	user, err := service.userRepo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	// Проверка пароля
	if err := service.checkPassword(password, user.PasswordHash); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (service *UserService) GetByID(id uuid.UUID) (*domain.User, error) {
	return service.userRepo.GetByID(id)
}

// hashPassword хеширует пароль
func (service *UserService) hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// checkPassword проверяет соответствие пароля хешу
func (service *UserService) checkPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
