package handlers

import (
"fmt"
"net/http"

"github.com/go-chi/chi/v5"
"github.com/nicolaegr/echobox/internal/db"
"github.com/nicolaegr/echobox/internal/models"
"github.com/nicolaegr/echobox/internal/web"
)

type SongDTO struct {
	ID         string
	Title      string
	ArtistID   string
	ArtistName string
}

type PlaylistDTO struct {
	ID         string
	Name       string
	AuthorID   string
	AuthorName string
	Songs      []SongDTO
}

type ArtistDTO struct {
	ID    string
	Name  string
	Songs []SongDTO
}

type AlbumDTO struct {
	ID         string
	Title      string
	ArtistID   string
	ArtistName string
	Songs      []SongDTO
}

func Playlists(w http.ResponseWriter, r *http.Request) {
	var playlists []PlaylistDTO
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "playlists.html", map[string]any{
"Title":     "Playlists - Dashboard",
"Playlists": playlists,
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		fmt.Println("template error:", err)
	}
}

func ArtistsList(w http.ResponseWriter, r *http.Request) {
	var dbArtists []models.Artist
	if db.DB != nil {
		db.DB.Preload("Songs").Find(&dbArtists)
	}
	var artists []ArtistDTO
	for _, a := range dbArtists {
		var songDTOs []SongDTO
		for _, s := range a.Songs {
			songDTOs = append(songDTOs, SongDTO{
ID:       fmt.Sprintf("%d", s.ID),
Title:    s.Title,
ArtistID: fmt.Sprintf("%d", a.ID),
})
		}
		artists = append(artists, ArtistDTO{
ID:    fmt.Sprintf("%d", a.ID),
Name:  a.Name,
Songs: songDTOs,
})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "artists.html", map[string]any{
"Title":   "Artists - Dashboard",
"Artists": artists,
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func ArtistDetail(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	var dbArtist models.Artist
	if db.DB == nil {
		http.Error(w, "Database not available", http.StatusInternalServerError)
		return
	}
	if err := db.DB.Preload("Songs").Where("id = ?", idStr).First(&dbArtist).Error; err != nil {
		http.Error(w, "Artist not found", http.StatusNotFound)
		return
	}
	artist := ArtistDTO{
		ID:   fmt.Sprintf("%d", dbArtist.ID),
		Name: dbArtist.Name,
	}
	for _, s := range dbArtist.Songs {
		artist.Songs = append(artist.Songs, SongDTO{
ID:         fmt.Sprintf("%d", s.ID),
Title:      s.Title,
ArtistID:   fmt.Sprintf("%d", dbArtist.ID),
ArtistName: dbArtist.Name,
})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "artist_detail.html", map[string]any{
"Title":  artist.Name + " - Dashboard",
"Artist": artist,
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func AlbumsList(w http.ResponseWriter, r *http.Request) {
	var dbAlbums []models.Album
	if db.DB != nil {
		db.DB.Preload("Artist").Preload("Songs").Find(&dbAlbums)
	}
	var albums []AlbumDTO
	for _, a := range dbAlbums {
		albums = append(albums, AlbumDTO{
ID:         fmt.Sprintf("%d", a.ID),
Title:      a.Title,
ArtistID:   fmt.Sprintf("%d", a.ArtistID),
ArtistName: a.Artist.Name,
Songs:      make([]SongDTO, len(a.Songs)),
})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "albums.html", map[string]any{
"Title":  "Albums - Dashboard",
"Albums": albums,
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func AlbumDetail(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	var dbAlbum models.Album
	if db.DB == nil {
		http.Error(w, "Database not available", http.StatusInternalServerError)
		return
	}
	if err := db.DB.Preload("Artist").Preload("Songs").Where("id = ?", idStr).First(&dbAlbum).Error; err != nil {
		http.Error(w, "Album not found", http.StatusNotFound)
		return
	}
	album := AlbumDTO{
		ID:         fmt.Sprintf("%d", dbAlbum.ID),
		Title:      dbAlbum.Title,
		ArtistID:   fmt.Sprintf("%d", dbAlbum.ArtistID),
		ArtistName: dbAlbum.Artist.Name,
	}
	for _, s := range dbAlbum.Songs {
		album.Songs = append(album.Songs, SongDTO{
ID:         fmt.Sprintf("%d", s.ID),
Title:      s.Title,
ArtistID:   fmt.Sprintf("%d", dbAlbum.Artist.ID),
ArtistName: dbAlbum.Artist.Name,
})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "album_detail.html", map[string]any{
"Title": album.Title + " - Dashboard",
"Album": album,
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
