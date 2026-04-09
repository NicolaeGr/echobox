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

	r.Group(func(r chi.Router) {
		r.Use(web.LayoutMiddleware(web.WebLayout))

		r.Get("/", handlers.Home)
		r.Get("/about", handlers.About)
	})

	r.Route("/dashboard", func(r chi.Router) {
		r.Use(web.LayoutMiddleware(web.DashboardLayout))

		r.Get("/", handlers.DashboardMain)
		r.Get("/playlists", handlers.Playlists)
		r.Get("/albums", handlers.AlbumsList)
		r.Get("/albums/{id}", handlers.AlbumDetail)
		r.Get("/artists", handlers.ArtistsList)
		r.Get("/artists/{id}", handlers.ArtistDetail)
		r.Get("/settings", handlers.Settings)
		r.Get("/sync-prompt", handlers.SyncPrompt)
		r.Post("/sync", handlers.StartSync)
	})

	r.Get("/ws/sync", handlers.SyncWS)
	r.Get("/api/js-module", web.HandleJSModule)
	r.Get("/api/stream/{id}", handlers.StreamAudio)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
