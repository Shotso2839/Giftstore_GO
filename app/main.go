package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"
    "time"

    "go_giftstore2/app/db"
    "go_giftstore2/app/handlers"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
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
    // Redirect /path/ -> /path to avoid 404 on trailing slash
    r.Use(middleware.RedirectSlashes)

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
	r.Mount("/gift", handlers.GiftRoutes(mongoStore))
	r.Mount("/admin", handlers.AdminRoutes(mongoStore))
	r.Mount("/catalog", handlers.CatalogRoutes(mongoStore))
	// TODO: по аналогии сделать giftRoutes, serviceRoutes и другие

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    log.Println("Server start :" + port)
    http.ListenAndServe(":"+port, r)
}
