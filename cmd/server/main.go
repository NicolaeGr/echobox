package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/nicolaegr/echobox/internal/db"
	"github.com/nicolaegr/echobox/internal/handlers"
	"github.com/nicolaegr/echobox/internal/web"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, continuing")
	}
	if err := db.Connect(); err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}

	if err := web.LoadViteManifest(); err != nil {
		log.Fatalf("Failed to load Vite manifest: %v", err)
	}

	r := chi.NewRouter()

	fs := http.FileServer(http.Dir("./web/static"))
	r.Handle("/static/*", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		fs.ServeHTTP(w, r)
	})))

	r.Get("/", handlers.Home)
	r.Get("/users", handlers.ListUsers)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
