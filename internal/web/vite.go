package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

type ViteManifest map[string]struct {
	File string `json:"file"`
}

var Manifest ViteManifest

func LoadViteManifest() error {
	path := filepath.Join("web/static/.vite/manifest.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Try fallback location
		path = filepath.Join("web/static/manifest.json")
	}

	f, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var m ViteManifest
	if err := json.Unmarshal(f, &m); err != nil {
		return err
	}
	Manifest = m

	return nil
}

func ViteAsset(file string) string {
	if entry, ok := Manifest[file]; ok {
		return "/static/" + entry.File
	}

	prefix := "assets/"
	fileWithPrefix := fmt.Sprintf("%s%s", prefix, file)

	if entry, ok := Manifest[fileWithPrefix]; ok {
		return "/static/" + entry.File
	}

	return "/static/" + file
}

func HandleJSModule(w http.ResponseWriter, r *http.Request) {
	module := r.URL.Query().Get("name")
	if module == "" {
		http.Error(w, "Module name required", http.StatusBadRequest)
		return
	}

	// Try common paths
	pathsToTry := []string{
		fmt.Sprintf("js/%s.js", module),
		fmt.Sprintf("assets/js/%s.js", module),
		fmt.Sprintf("%s.js", module),
	}

	for _, p := range pathsToTry {
		if entry, ok := Manifest[p]; ok {
			// Remove any default no-cache if set by middleware, then set ours
			w.Header().Del("Cache-Control")
			w.Header().Set("Cache-Control", "public, max-age=3600")
			http.Redirect(w, r, "/static/"+entry.File, http.StatusTemporaryRedirect)
			return
		}
	}

	// Fallback to static folder directly
	w.Header().Del("Cache-Control")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.Redirect(w, r, "/static/js/"+module+".js", http.StatusTemporaryRedirect)
}
