package models

type CatalogGift struct {
	GiftID string `json:"gift_id" bson:"gift_id"`
	Name   string `json:"name" bson:"name"`
}
