package repositories

import (
	"context"
	"go_giftstore2/db"
	"go_giftstore2/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CatalogRepository interface {
	UpsertCatalogGift(ctx context.Context, giftID string, name string) error
}

type catalogRepositoryMongo struct{ store *db.MongoStore }

func NewCatalogRepository(store *db.MongoStore) CatalogRepository { return &catalogRepositoryMongo{store} }

func (r *catalogRepositoryMongo) UpsertCatalogGift(ctx context.Context, giftID string, name string) error {
	coll := r.store.DB.Collection("gifts_catalog")
	filter := bson.M{"gift_id": giftID}
	update := bson.M{"$set": bson.M{"gift_id": giftID, "name": name}}
	_, err := coll.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	return err
}
