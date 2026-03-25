package repository

import (
	"test-backend-1-W1zzK1/internal/api/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (repo *UserRepository) Create(user *domain.User) error {
	return repo.db.Create(user).Error
}

func (repo *UserRepository) GetByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := repo.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *UserRepository) GetByID(id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := repo.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *UserRepository) EmailExists(email string) (bool, error) {
	var count int64
	err := repo.db.Model(&domain.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}
