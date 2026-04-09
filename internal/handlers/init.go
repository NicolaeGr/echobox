package handlers

import (
"html/template"
"path/filepath"

"github.com/nicolaegr/echobox/internal/web"
)

var templates *template.Template

func init() {
	funcs := template.FuncMap{
		"ViteAsset":  web.ViteAsset,
		"ViteScript": web.ViteAsset,
	}

	// Parse all HTML files recursively in web/templates/
	var allFiles []string
	files, err := filepath.Glob("web/templates/*.html")
	if err == nil {
		allFiles = append(allFiles, files...)
	}
	// For subdirectory levels
	dirs := []string{"layout", "pages", "dashboard", "music"}
	for _, dir := range dirs {
		files, err := filepath.Glob("web/templates/" + dir + "/*.html")
		if err == nil {
			allFiles = append(allFiles, files...)
		}
	}

	templates = template.Must(template.New("").Funcs(funcs).ParseFiles(allFiles...))
}
