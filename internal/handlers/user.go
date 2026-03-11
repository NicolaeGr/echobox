package handlers

import (
	"html/template"
	"net/http"

	"github.com/nicolaegr/echobox/internal/web"
)

var templates *template.Template

func init() {
	funcs := template.FuncMap{
		"ViteAsset": web.ViteAsset,
	}

	templates = template.Must(template.New("").Funcs(funcs).ParseGlob("web/templates/*.html"))
}

func Home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := templates.ExecuteTemplate(w, "base.html", map[string]interface{}{
		"Content": template.HTML("<h1>Welcome!</h1><a hx-get='/users' hx-target='#app'>Load Users</a>"),
	}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func ListUsers(w http.ResponseWriter, r *http.Request) {
	users := []string{"Alice", "Bob", "Charlie"}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := templates.ExecuteTemplate(w, "users.html", map[string]interface{}{
		"Users": users,
	}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
