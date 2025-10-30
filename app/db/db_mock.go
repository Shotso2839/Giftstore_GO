package db

import "go_giftstore2/app/models"

type UserStore interface {
    GetUserByID(id int) models.User
}

type GiftStore interface {
	GetGiftByID(id string) models.Gift
}

type MockUserStore struct{}

func (m *MockUserStore) GetUserByID(id int) models.User {
	return models.User{
		ID: id,
		Username: "mockuser",
		Avatar:   "some_avatar_url",
	}
}

type MockGiftStore struct{}

func (m *MockGiftStore) GetGiftByID(id string) models.Gift {
	return models.Gift{
		GiftID: id,
		Name:   "Test Gift",
		Model:  "Basic Model",
	}
}
