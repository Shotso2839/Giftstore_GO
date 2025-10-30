package models

type Chest struct {
    ID          int         `json:"chest_id" bson:"_id"`
    Name        string      `json:"name" bson:"name"`
    Image       string      `json:"image,omitempty" bson:"image,omitempty"`
    Quality     string      `json:"quality,omitempty" bson:"quality,omitempty"`
    Description string      `json:"description,omitempty" bson:"description,omitempty"`
    Items       []ChestItem `json:"items" bson:"items"`
    TotalCost   int         `json:"total_cost" bson:"total_cost"`
}

type ChestItem struct {
    GiftID string `json:"gift_id" bson:"gift_id"`
    Name   string `json:"name" bson:"name"`
    Cost   int    `json:"cost" bson:"cost"`
    Weight int    `json:"weight,omitempty" bson:"weight,omitempty"`
}

type GiftUnique struct {
    GiftID string `json:"gift_id"`
    Name   string `json:"name"`
}


