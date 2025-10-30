package models

type Gift struct {
    UserID string `json:"user_id,omitempty" bson:"user_id,omitempty"`
	GiftID string `json:"gift_id"`
	Name   string `json:"name"`
	Model  string `json:"model"`
}
