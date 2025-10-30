package repositories

import (
	"context"
	"go_giftstore2/db"
	"go_giftstore2/models"
	"go.mongodb.org/mongo-driver/bson"
)

type GiftRepository interface {
	FindByUserID(ctx context.Context, userID string) ([]models.Gift, error)
}

type giftRepositoryMongo struct {
	store *db.MongoStore
}

func NewGiftRepository(store *db.MongoStore) GiftRepository {
	return &giftRepositoryMongo{store: store}
}

func (r *giftRepositoryMongo) FindByUserID(ctx context.Context, userID string) ([]models.Gift, error) {
	coll := r.store.DB.Collection("gifts")
	filter := bson.M{"user_id": userID}
	cur, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var gifts []models.Gift
	for cur.Next(ctx) {
		var g models.Gift
		if err := cur.Decode(&g); err != nil { return nil, err }
		gifts = append(gifts, g)
	}
	if err := cur.Err(); err != nil { return nil, err }
	return gifts, nil
}
