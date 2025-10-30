package handlers

import (
    "context"
    "encoding/json"
    "net/http"
    "go_giftstore2/db"
    "go_giftstore2/models"
    "go_giftstore2/repositories"
    "github.com/go-chi/chi/v5"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "time"
)

func UserRoutes(mongoStore *db.MongoStore) http.Handler {
	r := chi.NewRouter()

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

	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var user models.User
		coll := mongoStore.DB.Collection("users")
		filter := bson.M{"_id": id}
		err := coll.FindOne(ctx, filter).Decode(&user)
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
