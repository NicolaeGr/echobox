package web

import (
	"context"
	"html/template"
	"net/http"
	"strings"
)

type Layout struct {
	Name     string
	Template string
}

var (
	BaseLayout      = Layout{Name: "base", Template: "base.html"}
	WebLayout       = Layout{Name: "web", Template: "web.html"}
	DashboardLayout = Layout{Name: "dashboard", Template: "dashboard.html"}
	ModalLayout     = Layout{Name: "modal", Template: "modal.html"}
)

type contextKey string

const (
	layoutsKey contextKey = "layouts"
)

func LayoutMiddleware(layout Layout) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			layouts := GetLayouts(r)
			layouts = append(layouts, layout)
			ctx := context.WithValue(r.Context(), layoutsKey, layouts)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetLayouts(r *http.Request) []Layout {
	if layouts, ok := r.Context().Value(layoutsKey).([]Layout); ok {
		return layouts
	}
	return []Layout{BaseLayout}
}

func GetLayoutNames(r *http.Request) []string {
	layouts := GetLayouts(r)
	names := make([]string, len(layouts))
	for i, layout := range layouts {
		names[i] = layout.Name
	}
	return names
}

func IsHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func GetCurrentLayout(r *http.Request) string {
	currentURL := r.Header.Get("HX-Current-URL")
	if currentURL == "" {
		currentURL = r.Header.Get("Referer")
	}

	if strings.Contains(currentURL, "/dashboard") {
		return "dashboard"
	}
	return "web"
}

func IsLayoutChange(r *http.Request) bool {
	if !IsHTMXRequest(r) {
		return false
	}

	currentLayout := GetCurrentLayout(r)
	targetLayouts := GetLayoutNames(r)

	// Check if the innermost layout (excluding base) matches
	if len(targetLayouts) > 1 {
		targetLayout := targetLayouts[len(targetLayouts)-1]
		return currentLayout != targetLayout
	}

	return false
}

func RenderPage(w http.ResponseWriter, r *http.Request, tmpl *template.Template, pageName string, data map[string]any) error {
	// If HTMX and ?view=modal or ?view=popup, we inject ModalLayout into layouts
	viewType := r.URL.Query().Get("view")
	isModal := (viewType == "modal" || viewType == "popup") && IsHTMXRequest(r)

	// Check if layout changed - render full layout for HTMX to swap
	isLayoutChange := IsLayoutChange(r)

	if data == nil {
		data = make(map[string]any)
	}
	data["Layouts"] = GetLayoutNames(r)
	data["ViewType"] = viewType

	if title, ok := data["Title"].(string); ok {
		w.Header().Set("X-Page-Title", title)
	}

	// HTMX request with same layout AND not a modal request - render fragment only
	if IsHTMXRequest(r) && !isLayoutChange && !isModal {
		return tmpl.ExecuteTemplate(w, pageName, data)
	}

	// Full page render - wrap in layouts
	layouts := GetLayouts(r)

	var layoutName string
	if isModal {
		layoutName = ModalLayout.Template
	} else if len(layouts) > 1 {
		layoutName = layouts[len(layouts)-1].Template
	} else {
		layoutName = BaseLayout.Template
	}

	var pageBuffer strings.Builder
	if err := tmpl.ExecuteTemplate(&pageBuffer, pageName, data); err != nil {
		return err
	}

	data["PageContent"] = template.HTML(pageBuffer.String())

	return tmpl.ExecuteTemplate(w, layoutName, data)
}
