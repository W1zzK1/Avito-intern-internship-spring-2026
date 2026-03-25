package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Email        string     `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash string     `json:"password,required" gorm:"column:password_hash"`
	Role         string     `json:"role" gorm:"not null"`
	CreatedAt    *time.Time `json:"-" gorm:"autoCreateTime"`
}

type Room struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name        string     `json:"name" gorm:"not null"`
	Description *string    `json:"description,omitempty"`
	Capacity    *int       `json:"capacity,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty" gorm:"autoCreateTime"`
}

type Schedule struct {
	ID         uuid.UUID  `json:"id,omitempty" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	RoomID     uuid.UUID  `json:"roomId" gorm:"type:uuid;not null;uniqueIndex"`
	DaysOfWeek IntArray   `json:"daysOfWeek" gorm:"type:integer[]"`
	StartTime  string     `json:"startTime" gorm:"type:varchar(8)"`
	EndTime    string     `json:"endTime"   gorm:"type:varchar(8)"`
	CreatedAt  *time.Time `json:"-" gorm:"autoCreateTime"`
}

type Slot struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	RoomID    uuid.UUID `json:"roomId" gorm:"type:uuid;not null;index"`
	Start     time.Time `json:"start" gorm:"column:start_time;not null"`
	End       time.Time `json:"end" gorm:"column:end_time;not null"`
	CreatedAt time.Time `json:"-" gorm:"autoCreateTime"`
}

type Booking struct {
	ID             uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	SlotID         uuid.UUID  `json:"slotId" gorm:"type:uuid;not null"`
	UserID         uuid.UUID  `json:"userId" gorm:"type:uuid;not null"`
	Status         string     `json:"status" gorm:"not null"`
	ConferenceLink *string    `json:"conferenceLink,omitempty"`
	CreatedAt      *time.Time `json:"createdAt,omitempty" gorm:"autoCreateTime"`
}

type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}
