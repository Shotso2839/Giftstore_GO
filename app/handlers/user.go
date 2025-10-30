package handlers

import (
    "context"
    "encoding/json"
    "net/http"
    "strconv"
    "go_giftstore2/app/db"
    "go_giftstore2/app/models"
    "go_giftstore2/app/repositories"
    "github.com/go-chi/chi/v5"
    "go.mongodb.org/mongo-driver/mongo"
    "time"
)

func UserRoutes(mongoStore *db.MongoStore) http.Handler {
	r := chi.NewRouter()
    userRepo := repositories.NewUserRepository(mongoStore)

    // [GET] /user/?user_id=...
    r.Get("/", func(w http.ResponseWriter, r *http.Request) {
        userID := r.URL.Query().Get("user_id")
        if userID == "" {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"user_id is required"}`))
            return
        }
        repo := repositories.NewGiftRepository(mongoStore)
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        gifts, err := repo.FindByUserID(ctx, userID)
        if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            w.Write([]byte(`{"error":"internal"}`))
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(gifts)
    })

    // [POST] /user/register  { id:int, username:string, avatar:string }
    r.Post("/register", func(w http.ResponseWriter, r *http.Request) {
        var body struct{
            ID int `json:"id"`
            Username string `json:"username"`
            Avatar string `json:"avatar"`
        }
        if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == 0 {
            w.WriteHeader(http.StatusBadRequest)
            w.Write([]byte(`{"error":"invalid body"}`))
            return
        }
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        if err := userRepo.UpsertUser(ctx, models.User{ID: body.ID, Username: body.Username, Avatar: body.Avatar}); err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            w.Write([]byte(`{"error":"internal"}`))
            return
        }
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status":"ok"}`))
    })

	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
        idStr := chi.URLParam(r, "id")
        id, _ := strconv.Atoi(idStr)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
        user, err := userRepo.GetByID(ctx, id)
		if err == mongo.ErrNoDocuments {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found"}`))
			return
		} else if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"db error"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)
	})

	return r
}
