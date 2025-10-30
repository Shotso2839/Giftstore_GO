package repositories

import (
    "context"
    "time"
    "go_giftstore2/app/db"
    "go_giftstore2/app/models"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

type ChestRepository interface {
	GetByID(ctx context.Context, id int) (models.Chest, error)
    CreateOrReplace(ctx context.Context, c models.Chest) (models.Chest, error)
    ListItems(ctx context.Context, id int) ([]models.ChestItem, error)
    RollItem(ctx context.Context, id int) (models.GiftUnique, error)
}

type chestRepositoryMongo struct{ store *db.MongoStore }

func NewChestRepository(store *db.MongoStore) ChestRepository { return &chestRepositoryMongo{store} }

func (r *chestRepositoryMongo) GetByID(ctx context.Context, id int) (models.Chest, error) {
	coll := r.store.DB.Collection("chests")
	var c models.Chest
	err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&c)
	return c, err
}

func (r *chestRepositoryMongo) CreateOrReplace(ctx context.Context, c models.Chest) (models.Chest, error) {
    // compute total cost
    sum := 0
    for _, it := range c.Items { sum += it.Cost }
    c.TotalCost = sum
    coll := r.store.DB.Collection("chests")
    _, err := coll.DeleteOne(ctx, bson.M{"_id": c.ID})
    if err != nil { return models.Chest{}, err }
    _, err = coll.InsertOne(ctx, c)
    if err != nil { return models.Chest{}, err }
    return c, nil
}

func (r *chestRepositoryMongo) ListItems(ctx context.Context, id int) ([]models.ChestItem, error) {
    c, err := r.GetByID(ctx, id)
    if err != nil { return nil, err }
    return c.Items, nil
}

func (r *chestRepositoryMongo) RollItem(ctx context.Context, id int) (models.GiftUnique, error) {
    c, err := r.GetByID(ctx, id)
    if err != nil { return models.GiftUnique{}, err }
    if len(c.Items) == 0 { return models.GiftUnique{}, mongo.ErrNoDocuments }
    // simple unweighted roll; if weight present, expand accordingly
    idx := time.Now().UnixNano() % int64(len(c.Items))
    it := c.Items[idx]
    return models.GiftUnique{GiftID: it.GiftID, Name: it.Name}, nil
}
