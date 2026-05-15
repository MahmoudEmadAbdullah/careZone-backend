package user

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CollectionName is the Mongo collection users are stored in.
const CollectionName = "users"

// User mirrors the schema in users.schema.ts. Password is `json:"-"` so it
// never leaks into responses; bson tags map directly to the document layout.
type User struct {
	ID            primitive.ObjectID  `bson:"_id,omitempty"        json:"_id"`
	Fullname      string              `bson:"fullname"             json:"fullname"`
	Password      string              `bson:"password"             json:"-"`
	Phone         string              `bson:"phone"                json:"phone"`
	NationalID    *string             `bson:"nationalId,omitempty" json:"nationalId,omitempty"`
	Gender        string              `bson:"gender"               json:"gender"`
	DateOfBirth   time.Time           `bson:"dateOfBirth"          json:"dateOfBirth"`
	Avatar        string              `bson:"avatar"               json:"avatar"`
	Country       *primitive.ObjectID `bson:"country,omitempty"    json:"country,omitempty"`
	Blocked       bool                `bson:"blocked"              json:"blocked"`
	BlockedReason *string             `bson:"blockedReason,omitempty" json:"blockedReason,omitempty"`
	Verified      bool                `bson:"verified"             json:"verified"`
	Activated     bool                `bson:"activated"            json:"activated"`
	Deleted       bool                `bson:"deleted"              json:"deleted"`
	FcmToken      *string             `bson:"fcmToken,omitempty"   json:"fcmToken,omitempty"`
	LastSeen      time.Time           `bson:"lastSeen"             json:"lastSeen"`
	Language      string              `bson:"language"             json:"language"`
	AdminRole     *primitive.ObjectID `bson:"adminRole,omitempty"  json:"adminRole,omitempty"`
	CreatedAt     time.Time           `bson:"createdAt,omitempty"  json:"createdAt,omitempty"`
	UpdatedAt     time.Time           `bson:"updatedAt,omitempty"  json:"updatedAt,omitempty"`
}

// Defaults applies what Mongoose would default on insert.
func (u *User) Defaults() {
	if u.Avatar == "" {
		u.Avatar = "1727086271520-274630372.webp"
	}
	if u.Language == "" {
		u.Language = "ar"
	}
	now := time.Now()
	if u.LastSeen.IsZero() {
		u.LastSeen = now
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now
}
