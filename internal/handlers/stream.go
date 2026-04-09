package handlers

import (
"log"
"net/http"
"os/exec"

"github.com/go-chi/chi/v5"
"github.com/nicolaegr/echobox/internal/db"
"github.com/nicolaegr/echobox/internal/models"
)

func StreamAudio(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		http.Error(w, "missing song id", http.StatusBadRequest)
		return
	}

	var song models.Song
	if err := db.DB.First(&song, "id = ?", idStr).Error; err != nil {
		http.Error(w, "song not found", http.StatusNotFound)
		return
	}

	cookie, err := r.Cookie("audio_quality")
	quality := "lossless"
	if err == nil {
		quality = cookie.Value
	}

	w.Header().Set("Accept-Ranges", "bytes")

	if quality == "lossless" {
		http.ServeFile(w, r, song.Path)
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")

	rate := "128k"
	if quality == "medium" {
		rate = "256k"
	}

	cmd := exec.Command("ffmpeg",
"-i", song.Path,
"-c:a", "libmp3lame",
"-b:a", rate,
"-f", "mp3",
"-",
)

	cmd.Stdout = w
	cmd.Stderr = nil

	if err := cmd.Run(); err != nil {
		log.Printf("ffmpeg error: %v", err)
	}
}
