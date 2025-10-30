package repositories

import (
    "context"
    "go_giftstore2/app/db"
    "go_giftstore2/app/models"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type UserRepository interface {
	UpsertUser(ctx context.Context, user models.User) error
	GetByID(ctx context.Context, id int) (models.User, error)
}

type userRepositoryMongo struct{ store *db.MongoStore }

func NewUserRepository(store *db.MongoStore) UserRepository { return &userRepositoryMongo{store} }

func (r *userRepositoryMongo) UpsertUser(ctx context.Context, user models.User) error {
	coll := r.store.DB.Collection("users")
	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": bson.M{
		"username": user.Username,
		"avatar":   user.Avatar,
	}}
	_, err := coll.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	return err
}

func (r *userRepositoryMongo) GetByID(ctx context.Context, id int) (models.User, error) {
	coll := r.store.DB.Collection("users")
	var u models.User
	err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&u)
	return u, err
}
