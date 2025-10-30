package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go_giftstore2/db"
	"go_giftstore2/repositories"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/mongo"
)

type sellRequest struct {
	GiftID string `json:"gift_id"`
}

type sellResponse struct {
	Status     string `json:"status"`
	SoldGiftID string `json:"sold_gift_id"`
	UserID     int    `json:"user_id"`
}

func GiftRoutes(mongoStore *db.MongoStore) http.Handler {
	r := chi.NewRouter()
	repo := repositories.NewGiftRepository(mongoStore)

    r.Post("/sell", func(w http.ResponseWriter, r *http.Request) {
        var req sellRequest
        decErr := json.NewDecoder(r.Body).Decode(&req)
        if decErr != nil {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"invalid json"}`))
            return
        }
        if req.GiftID == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"gift_id is required"}`))
            return
        }
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		soldID, userID, err := repo.SellByGiftID(ctx, req.GiftID)
		if err == mongo.ErrNoDocuments || (err == nil && soldID == "") {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found"}`))
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"internal"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(sellResponse{Status: "success", SoldGiftID: soldID, UserID: userID})
	})

	return r
}
