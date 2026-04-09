package handlers

import (
"fmt"
"net/http"

"github.com/nicolaegr/echobox/internal/web"
)

func Home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "home.html", map[string]any{
"Title": "Home - EchoBox Music",
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		fmt.Println("template error:", err)
	}
}

func About(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderPage(w, r, templates, "about.html", map[string]any{
"Title": "About - EchoBox Music",
}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		fmt.Println("template error:", err)
	}
}
