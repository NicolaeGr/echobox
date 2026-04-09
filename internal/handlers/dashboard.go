package handlers

import (
"fmt"
"net/http"

"github.com/nicolaegr/echobox/internal/db"
"github.com/nicolaegr/echobox/internal/models"
"github.com/nicolaegr/echobox/internal/web"
)

func DashboardMain(w http.ResponseWriter, r *http.Request) {
	var dbSongs []models.Song
	if db.DB != nil {
		db.DB.Preload("Artist").Order("created_at desc").Limit(20).Find(&dbSongs)
	}

	var songs []SongDTO
	for _, s := range dbSongs {
		songs = append(songs, SongDTO{
ID:         fmt.Sprintf("%d", s.ID),
Title:      s.Title,
ArtistID:   fmt.Sprintf("%d", s.ArtistID),
ArtistName: s.Artist.Name,
})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "dashboard-main.html", map[string]any{
"Title": "Overview - EchoBox",
"Songs": songs,
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		fmt.Println("template error:", err)
	}
}

func Settings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "settings.html", map[string]any{
"Title": "Settings - Dashboard",
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		fmt.Println("template error:", err)
	}
}
