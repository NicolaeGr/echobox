package sync

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nicolaegr/echobox/internal/api/musicbrainz"
	"github.com/nicolaegr/echobox/internal/db"
	"github.com/nicolaegr/echobox/internal/models"
)

var (
	IsSyncing bool
	clients   []chan []byte
	mu        sync.Mutex
	mbClient  *musicbrainz.Client = musicbrainz.NewClient()
)

type ProgressMsg struct {
	Status    string   `json:"status"`
	Total     int      `json:"total"`
	Processed int      `json:"processed"`
	Current   string   `json:"current"`
	NotFound  []string `json:"not_found,omitempty"`
}

func AddClient(ch chan []byte) {
	mu.Lock()
	defer mu.Unlock()
	clients = append(clients, ch)
}

func broadcast(msg ProgressMsg) {
	data, _ := json.Marshal(msg)
	mu.Lock()
	defer mu.Unlock()
	for _, ch := range clients {
		select {
		case ch <- data:
		default:
		}
	}
}

func CalculateDiff(dirPath string) (int, int, []string, error) {
	var paths []string
	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // ignore errors
		}

		isAudio := strings.HasSuffix(strings.ToLower(path), ".mp3") ||
			strings.HasSuffix(strings.ToLower(path), ".m4a") ||
			strings.HasSuffix(strings.ToLower(path), ".flac")

		if !d.IsDir() && isAudio {
			paths = append(paths, path)
		}
		return nil
	})

	if err != nil {
		return 0, 0, nil, err
	}

	var existing []string
	if db.DB != nil {
		db.DB.Model(&models.Song{}).Pluck("path", &existing)
	}

	existingMap := make(map[string]bool)
	for _, p := range existing {
		existingMap[p] = true
	}

	var newPaths []string
	for _, p := range paths {
		if !existingMap[p] {
			newPaths = append(newPaths, p)
		}
	}

	missing := 0 // Mock missing calculation for now
	return missing, len(newPaths), newPaths, nil
}

func StartSync(paths []string) {
	if IsSyncing {
		return
	}
	IsSyncing = true

	go func() {
		defer func() {
			IsSyncing = false
		}()

		var notFound []string
		total := len(paths)

		for i, path := range paths {
			// Extract title and artist from filename
			filename := filepath.Base(path)
			filename = strings.TrimSuffix(filename, filepath.Ext(filename))

			// Format is: Artist_Album_TrackNum_Title
			parts := strings.SplitN(filename, "_", 4)

			var artistName, albumName, title string
			if len(parts) >= 4 {
				artistName = strings.TrimSpace(parts[0])
				albumName = strings.TrimSpace(parts[1])
				// part 2 is track num (ignored for now)
				title = strings.TrimSpace(parts[3])
			} else {
				artistName = "Unknown Artist"
				title = strings.TrimSpace(filename)
			}

			broadcast(ProgressMsg{
				Status:    "syncing",
				Total:     total,
				Processed: i,
				Current:   fmt.Sprintf("Processing %s...", filename),
			})

			// Attempt MusicBrainz match if title is not overly generic
			var mbid string
			if artistName != "Unknown Artist" {
				rec, err := mbClient.SearchRecording(title, artistName, albumName)
				if err == nil && rec != nil {
					mbid = rec.ID
					title = rec.Title
					if len(rec.ArtistCredit) > 0 {
						artistName = rec.ArtistCredit[0].Artist.Name
					}
				} else {
					notFound = append(notFound, filename)
				}
			}

			// Add to DB
			if db.DB != nil {
				var artist models.Artist
				db.DB.Where(&models.Artist{Name: artistName}).FirstOrCreate(&artist)

				var album models.Album
				if albumName != "" {
					db.DB.Where(&models.Album{Title: albumName, ArtistID: artist.ID}).FirstOrCreate(&album)
				}

				song := models.Song{
					Title:    title,
					Path:     path,
					ArtistID: artist.ID,
					MBID:     mbid,
				}

				if album.ID != 0 {
					song.AlbumID = &album.ID
				}

				db.DB.Create(&song)
			}

			// Sleep to avoid ratelimiting MusicBrainz
			time.Sleep(1 * time.Second)
		}

		broadcast(ProgressMsg{
			Status:    "done",
			Total:     total,
			Processed: total,
			Current:   "Finished",
			NotFound:  notFound,
		})

		log.Println("Sync completed")
	}()
}
