package user

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CREATE USER DTOs
type CreateInput struct {
	Fullname    string
	Password    string // already hashed by caller
	Phone       string // E.164 format
	Gender      string
	DateOfBirth time.Time
	NationalID  *string
	Country     *primitive.ObjectID
	Verified    bool
	FcmToken    *string
}

// CreateRequest is the incoming HTTP request body for registration.
type CreateRequest struct {
	Fullname    string              `json:"fullname"`
	Password    string              `json:"password"`
	Phone       string              `json:"phone"`
	Gender      string              `json:"gender"`
	DateOfBirth time.Time           `json:"dateOfBirth"`
	NationalID  *string             `json:"nationalId,omitempty"`
	Country     *primitive.ObjectID `json:"country,omitempty"`
	FcmToken    *string             `json:"fcmToken,omitempty"`
}

// UpdateLoggedInput is the service-level update payload.
type UpdateLoggedInput struct {
	Fullname    *string
	NationalID  *string
	Gender      *string
	DateOfBirth *time.Time
	Language    *string
	FcmToken    *string
}

// UpdateLoggedRequest is the HTTP PATCH request body.
type UpdateLoggedRequest struct {
	Fullname    *string    `json:"fullname,omitempty"`
	NationalID  *string    `json:"nationalId,omitempty"`
	Gender      *string    `json:"gender,omitempty"`
	DateOfBirth *time.Time `json:"dateOfBirth,omitempty"`
	Language    *string    `json:"language,omitempty"`
	FcmToken    *string    `json:"fcmToken,omitempty"`
}

// UserResponse is the safe public user representation.
type UserResponse struct {
	ID            primitive.ObjectID  `json:"_id"`
	Fullname      string              `json:"fullname"`
	Phone         string              `json:"phone"`
	NationalID    *string             `json:"nationalId,omitempty"`
	Gender        string              `json:"gender"`
	DateOfBirth   time.Time           `json:"dateOfBirth"`
	Avatar        string              `json:"avatar"`
	Country       *primitive.ObjectID `json:"country,omitempty"`
	Blocked       bool                `json:"blocked"`
	BlockedReason *string             `json:"blockedReason,omitempty"`
	Verified      bool                `json:"verified"`
	Activated     bool                `json:"activated"`
	LastSeen      time.Time           `json:"lastSeen"`
	Language      string              `json:"language"`
	CreatedAt     time.Time           `json:"createdAt"`
	UpdatedAt     time.Time           `json:"updatedAt"`
}

// ToResponse converts User model into safe API response.
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:            u.ID,
		Fullname:      u.Fullname,
		Phone:         u.Phone,
		NationalID:    u.NationalID,
		Gender:        u.Gender,
		DateOfBirth:   u.DateOfBirth,
		Avatar:        u.Avatar,
		Country:       u.Country,
		Blocked:       u.Blocked,
		BlockedReason: u.BlockedReason,
		Verified:      u.Verified,
		Activated:     u.Activated,
		LastSeen:      u.LastSeen,
		Language:      u.Language,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}
