package handlers

import (
"encoding/json"
"net/http"

"github.com/nicolaegr/echobox/internal/sync"
"github.com/nicolaegr/echobox/internal/web"
)

func SyncPrompt(w http.ResponseWriter, r *http.Request) {
	if sync.IsSyncing {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := web.RenderPage(w, r, templates, "sync_prompt.html", map[string]any{
"Title":       "Sync Library",
"IsSyncing":   true,
"InitialData": "{}",
}); err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
		}
		return
	}

	missing, newSongs, newPaths, err := sync.CalculateDiff(".music")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	pathsJSON, _ := json.Marshal(newPaths)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "sync_prompt.html", map[string]any{
"Title":       "Sync Library",
"IsSyncing":   false,
"Missing":     missing,
"NewSongs":    newSongs,
"InitialData": string(pathsJSON),
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func StartSync(w http.ResponseWriter, r *http.Request) {
	var paths []string
	json.NewDecoder(r.Body).Decode(&paths)
	sync.StartSync(paths)
	w.Write([]byte("started"))
}
