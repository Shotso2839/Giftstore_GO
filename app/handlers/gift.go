package handlers

import (
	"context"
	"encoding/json"
	"net/http"
    "strconv"
	"time"

    "go_giftstore2/app/db"
    "go_giftstore2/app/models"
    "go_giftstore2/app/repositories"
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

type withdrawRequest struct {
    Username string `json:"username"`
    GiftID   string `json:"gift_id"`
    Msg      int    `json:"msg"`
}

type withdrawResponse struct {
    Status   string `json:"status"`
    GiftID   string `json:"gift_id"`
    Username string `json:"username"`
    Msg      int    `json:"msg"`
}

type upgradeRequest struct {
    UserGiftIDs   []string `json:"user_gift_ids"`
    TargetGiftID  string   `json:"target_gift_id"`
}

type upgradeResponse struct {
    Status        string   `json:"status"`
    TargetGiftID  string   `json:"target_gift_id"`
    UsedGifts     []string `json:"used_gifts"`
}

func GiftRoutes(mongoStore *db.MongoStore) http.Handler {
	r := chi.NewRouter()
	repo := repositories.NewGiftRepository(mongoStore)
    chestRepo := repositories.NewChestRepository(mongoStore)

    // [POST] /gift/assign — assign/upsert gift to user
    r.Post("/assign", func(w http.ResponseWriter, r *http.Request) {
        var g models.Gift
        if err := json.NewDecoder(r.Body).Decode(&g); err != nil || g.UserID == 0 || g.GiftID == "" || g.Name == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"invalid body"}`))
            return
        }
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        saved, err := repo.AssignGiftToUser(ctx, g)
        if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            w.Write([]byte(`{"error":"internal"}`))
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(saved)
    })

    // [POST] /gift/  — create gift from CaseItem
    r.Post("/", func(w http.ResponseWriter, r *http.Request) {
        var body models.CaseItem
        if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.GiftID == "" || body.Name == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"invalid body"}`))
            return
        }
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        created, err := repo.CreateCaseGift(ctx, body)
        if err != nil {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"create failed"}`))
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(created)
    })

    // [GET] /gift/{gift_id} — returns GiftUnique or 404
    r.Get("/{gift_id}", func(w http.ResponseWriter, r *http.Request) {
        gid := chi.URLParam(r, "gift_id")
        if gid == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"gift_id is required"}`))
            return
        }
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        gu, err := repo.GetGiftUniqueByID(ctx, gid)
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
        json.NewEncoder(w).Encode(gu)
    })

    // [GET] /gift/user/{user_id} — returns []GiftUnique
    r.Get("/user/{user_id}", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "user_id")
        uid, _ := strconv.Atoi(idStr)
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        list, err := repo.ListGiftUniquesByUserID(ctx, uid)
        if err == mongo.ErrNoDocuments {
            // treat as empty list
            list = []models.GiftUnique{}
        } else if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            w.Write([]byte(`{"error":"internal"}`))
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(list)
    })

    // [DELETE] /gift/{gift_id} — remove user's gift by id
    r.Delete("/{gift_id}", func(w http.ResponseWriter, r *http.Request) {
        gid := chi.URLParam(r, "gift_id")
        if gid == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"gift_id is required"}`))
            return
        }
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        removed, err := repo.RemoveGiftByID(ctx, gid)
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
        json.NewEncoder(w).Encode(map[string]interface{}{ "status": "deleted", "gift_id": removed.GiftID, "user_id": removed.UserID })
    })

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

    // [POST] /gift/withdraw  — placeholder over transfer_saved_gift_by_id
    r.Post("/withdraw", func(w http.ResponseWriter, r *http.Request) {
        var req withdrawRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" || req.GiftID == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"invalid body"}`))
            return
        }
        // TODO: integrate transfer_saved_gift_by_id logic (Telegram relay)
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(withdrawResponse{Status: "pending", GiftID: req.GiftID, Username: req.Username, Msg: req.Msg})
    })

    // [POST] /gift/upgrade_gift — placeholder for upgrade flow
    r.Post("/upgrade_gift", func(w http.ResponseWriter, r *http.Request) {
        var req upgradeRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TargetGiftID == "" || len(req.UserGiftIDs) == 0 {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"invalid body"}`))
            return
        }
        // TODO: implement real upgrade rules and persistence
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(upgradeResponse{Status: "pending", TargetGiftID: req.TargetGiftID, UsedGifts: req.UserGiftIDs})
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

    // [GET] /gift/{gift_id}  — return GiftUnique
    r.Get("/{gift_id}", func(w http.ResponseWriter, r *http.Request) {
        giftID := chi.URLParam(r, "gift_id")
        if giftID == "" { w.WriteHeader(http.StatusBadRequest); w.Write([]byte(`{"error":"gift_id required"}`)); return }
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        gu, err := repo.GetGiftUniqueByID(ctx, giftID)
        if err == mongo.ErrNoDocuments { w.WriteHeader(http.StatusNotFound); w.Write([]byte(`{"error":"not found"}`)); return }
        if err != nil { w.WriteHeader(http.StatusInternalServerError); w.Write([]byte(`{"error":"internal"}`)); return }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(gu)
    })

    // [GET] /gift/user/{user_id} — list of GiftUnique by user
    r.Get("/user/{user_id}", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "user_id")
        uid, _ := strconv.Atoi(idStr)
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        lst, err := repo.ListGiftUniquesByUserID(ctx, uid)
        if err != nil { w.WriteHeader(http.StatusInternalServerError); w.Write([]byte(`{"error":"internal"}`)); return }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(lst)
    })

	return r
}
