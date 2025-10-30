package repositories

import (
    "context"
    "strconv"
    "go_giftstore2/app/db"
    "go_giftstore2/app/models"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type GiftRepository interface {
	FindByUserID(ctx context.Context, userID string) ([]models.Gift, error)
    SellByGiftID(ctx context.Context, giftID string) (soldGiftID string, userID int, err error)
    CreateCaseGift(ctx context.Context, item models.CaseItem) (models.CaseItem, error)
    GetGiftUniqueByID(ctx context.Context, giftID string) (models.GiftUnique, error)
    ListGiftUniquesByUserID(ctx context.Context, userID int) ([]models.GiftUnique, error)
    AssignGiftToUser(ctx context.Context, gift models.Gift) (models.Gift, error)
    RemoveGiftByID(ctx context.Context, giftID string) (models.Gift, error)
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

func (r *giftRepositoryMongo) CreateCaseGift(ctx context.Context, item models.CaseItem) (models.CaseItem, error) {
    coll := r.store.DB.Collection("gifts")
    // upsert by gift_id to be idempotent for demo
    _, err := coll.UpdateOne(ctx, bson.M{"gift_id": item.GiftID}, bson.M{"$set": item}, options.Update().SetUpsert(true))
    if err != nil { return models.CaseItem{}, err }
    return item, nil
}

func (r *giftRepositoryMongo) GetGiftUniqueByID(ctx context.Context, giftID string) (models.GiftUnique, error) {
    coll := r.store.DB.Collection("gifts")
    var doc struct{ GiftID string `bson:"gift_id"`; Name string `bson:"name"` }
    err := coll.FindOne(ctx, bson.M{"gift_id": giftID}).Decode(&doc)
    if err != nil { return models.GiftUnique{}, err }
    return models.GiftUnique{GiftID: doc.GiftID, Name: doc.Name}, nil
}

func (r *giftRepositoryMongo) ListGiftUniquesByUserID(ctx context.Context, userID int) ([]models.GiftUnique, error) {
    coll := r.store.DB.Collection("gifts")
    cur, err := coll.Find(ctx, bson.M{"user_id": userID})
    if err != nil { return nil, err }
    defer cur.Close(ctx)
    var out []models.GiftUnique
    for cur.Next(ctx) {
        var doc struct{ GiftID string `bson:"gift_id"`; Name string `bson:"name"` }
        if err := cur.Decode(&doc); err != nil { return nil, err }
        out = append(out, models.GiftUnique{GiftID: doc.GiftID, Name: doc.Name})
    }
    if err := cur.Err(); err != nil { return nil, err }
    return out, nil
}

func (r *giftRepositoryMongo) AssignGiftToUser(ctx context.Context, gift models.Gift) (models.Gift, error) {
    coll := r.store.DB.Collection("gifts")
    filter := bson.M{"gift_id": gift.GiftID}
    update := bson.M{"$set": bson.M{
        "user_id": gift.UserID,
        "gift_id": gift.GiftID,
        "name":    gift.Name,
        "model":   gift.Model,
    }}
    _, err := coll.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
    if err != nil { return models.Gift{}, err }
    return gift, nil
}

func (r *giftRepositoryMongo) RemoveGiftByID(ctx context.Context, giftID string) (models.Gift, error) {
    coll := r.store.DB.Collection("gifts")
    var g models.Gift
    res := coll.FindOneAndDelete(ctx, bson.M{"gift_id": giftID})
    if err := res.Err(); err != nil { return models.Gift{}, err }
    if err := res.Decode(&g); err != nil { return models.Gift{}, err }
    return g, nil
}
