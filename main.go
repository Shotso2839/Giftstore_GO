package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go_giftstore2/db"
	"go_giftstore2/handlers"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Mongo config (урезанный, потом вынесем в env/config)
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017" // default
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("mongo connect error: %v", err)
	}
	mongoStore := db.NewMongoStore(client, "giftData")
	fmt.Println("Mongo connected!")

	r := chi.NewRouter()

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Статика: /static/* -> ./static
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Опционально: корневой ответ
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"go-giftstore2","endpoints":["/ping","/static/*","/user/*"]}`))
	})

	r.Mount("/user", handlers.UserRoutes(mongoStore))
	// TODO: по аналогии сделать giftRoutes, serviceRoutes и другие

	log.Println("Server start :8080")
	http.ListenAndServe(":8080", r)
}
