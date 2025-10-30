package handlers

import (
	"context"
	"encoding/json"
	"net/http"
    "strconv"
	"time"

	"go_giftstore2/db"
    "go_giftstore2/models"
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
    chestRepo := repositories.NewChestRepository(mongoStore)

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

    // [POST] /gift/chests  -> create chest
    r.Post("/chests", func(w http.ResponseWriter, r *http.Request) {
        var c models.Chest
        if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.ID == 0 || c.Name == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"invalid body"}`))
            return
        }
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        saved, err := chestRepo.CreateOrReplace(ctx, c)
        if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            w.Write([]byte(`{"error":"internal"}`))
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(saved)
    })

    // [GET] /gift/chests/{chest_id}
    r.Get("/chests/{chest_id}", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "chest_id")
        id, _ := strconv.Atoi(idStr)
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        chest, err := chestRepo.GetByID(ctx, id)
        if err == mongo.ErrNoDocuments {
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
        json.NewEncoder(w).Encode(chest)
    })

    // [POST] /gift/chests/{chest_id}/roll
    r.Post("/chests/{chest_id}/roll", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "chest_id")
        id, _ := strconv.Atoi(idStr)
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        g, err := chestRepo.RollItem(ctx, id)
        if err == mongo.ErrNoDocuments {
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
        json.NewEncoder(w).Encode(g)
    })

    // [GET] /gift/chests/{chest_id}/items
    r.Get("/chests/{chest_id}/items", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "chest_id")
        id, _ := strconv.Atoi(idStr)
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        items, err := chestRepo.ListItems(ctx, id)
        if err == mongo.ErrNoDocuments {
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
        json.NewEncoder(w).Encode(map[string]interface{}{"items": items})
    })

	return r
}
