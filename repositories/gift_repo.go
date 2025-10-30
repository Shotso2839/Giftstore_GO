package repositories

import (
    "context"
    "strconv"
    "go_giftstore2/db"
    "go_giftstore2/models"
    "go.mongodb.org/mongo-driver/bson"
)

type GiftRepository interface {
	FindByUserID(ctx context.Context, userID string) ([]models.Gift, error)
    SellByGiftID(ctx context.Context, giftID string) (soldGiftID string, userID int, err error)
}

type giftRepositoryMongo struct {
	store *db.MongoStore
}

func NewGiftRepository(store *db.MongoStore) GiftRepository {
	return &giftRepositoryMongo{store: store}
}

func (r *giftRepositoryMongo) FindByUserID(ctx context.Context, userID string) ([]models.Gift, error) {
    coll := r.store.DB.Collection("gifts")
    // user_id хранится как int в моделях, парсим query
    uid, err := strconv.Atoi(userID)
    if err != nil {
        return []models.Gift{}, nil
    }
    filter := bson.M{"user_id": uid}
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

func (r *giftRepositoryMongo) SellByGiftID(ctx context.Context, giftID string) (string, int, error) {
    coll := r.store.DB.Collection("gifts")
    filter := bson.M{"gift_id": giftID}
    var g models.Gift
    res := coll.FindOneAndDelete(ctx, filter)
    if err := res.Err(); err != nil {
        return "", 0, err
    }
    if err := res.Decode(&g); err != nil {
        return "", 0, err
    }
    return g.GiftID, g.UserID, nil
}
