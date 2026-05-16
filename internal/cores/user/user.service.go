package user

import (
	"careZone-backend/internal/infrastructure/httpx"
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Service struct {
	collection *mongo.Collection
}

func NewService(db *mongo.Database) *Service {
	return &Service{
		collection: db.Collection(CollectionName),
	}
}

// FindLogged returns the authenticated user's record.
func (s *Service) FindLoggedUser(ctx context.Context, userID string) (*User, error) {
	var user User

	id, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, httpx.NotFound("المستخدم غير موجود")
	}

	if err := s.collection.FindOne(ctx, bson.M{"_id": id, "deleted": false}).Decode(&user); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httpx.NotFound("المستخدم غير موجود")
		}
		return nil, err
	}

	return &user, nil
}
