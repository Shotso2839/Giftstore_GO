package models

type CaseItem struct {
    GiftID       string  `json:"gift_id" bson:"gift_id"`
    Name         string  `json:"name" bson:"name"`
    ModelName    string  `json:"model_name" bson:"model_name"`
    PatternName  string  `json:"pattern_name" bson:"pattern_name"`
    BackdropName string  `json:"backdrop_name" bson:"backdrop_name"`
    DropChance   float64 `json:"drop_chance" bson:"drop_chance"`
    Price        int     `json:"price" bson:"price"`
}


