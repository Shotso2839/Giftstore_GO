package repositories

import (
	"context"
    "go_giftstore2/app/db"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CatalogRepository interface {
	UpsertCatalogGift(ctx context.Context, giftID string, name string) error
    List(ctx context.Context, limit, skip int64) ([]map[string]interface{}, error)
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

func (r *catalogRepositoryMongo) List(ctx context.Context, limit, skip int64) ([]map[string]interface{}, error) {
    coll := r.store.DB.Collection("gifts_catalog")
    opts := options.Find()
    if limit > 0 { opts.SetLimit(limit) }
    if skip > 0 { opts.SetSkip(skip) }
    cur, err := coll.Find(ctx, bson.M{}, opts)
    if err != nil { return nil, err }
    defer cur.Close(ctx)
    var out []map[string]interface{}
    for cur.Next(ctx) {
        var m map[string]interface{}
        if err := cur.Decode(&m); err != nil { return nil, err }
        out = append(out, m)
    }
    if err := cur.Err(); err != nil { return nil, err }
    return out, nil
}
