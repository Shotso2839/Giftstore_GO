package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

    "go_giftstore2/app/db"
    "go_giftstore2/app/repositories"
	"github.com/go-chi/chi/v5"
)

func CatalogRoutes(mongoStore *db.MongoStore) http.Handler {
	r := chi.NewRouter()
	repo := repositories.NewCatalogRepository(mongoStore)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		limitStr := r.URL.Query().Get("limit")
		skipStr := r.URL.Query().Get("skip")
		var (
			limit int64
			skip  int64
		)
		if limitStr != "" { if v, err := strconv.Atoi(limitStr); err == nil { limit = int64(v) } }
		if skipStr  != "" { if v, err := strconv.Atoi(skipStr);  err == nil { skip  = int64(v) } }
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		items, err := repo.List(ctx, limit, skip)
		if err != nil { w.WriteHeader(http.StatusInternalServerError); w.Write([]byte(`{"error":"internal"}`)); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
	})

	return r
}
