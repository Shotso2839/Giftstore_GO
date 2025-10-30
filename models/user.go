package models

type User struct {
    ID       int    `json:"id" bson:"_id"`
    Username string `json:"username" bson:"username"`
    Avatar   string `json:"avatar" bson:"avatar"`
}
