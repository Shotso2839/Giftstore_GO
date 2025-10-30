package db

import (
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoStore struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func NewMongoStore(client *mongo.Client, dbName string) *MongoStore {
	return &MongoStore{
		Client: client,
		DB:     client.Database(dbName),
	}
}

// В перспективе — здесь методы обертки под коллекции (users, gifts...)
