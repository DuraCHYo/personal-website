package web

import (
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
)

//go:embed assets
var assetsFS embed.FS

//go:embed templates/index.html
var templatesFS embed.FS

var tmpl = template.Must(template.ParseFS(templatesFS, "templates/index.html"))

func index(w http.ResponseWriter, r *http.Request) {
	var lang string
	switch r.URL.Path {
	case "/":
		lang = langRU
	case "/en", "/en/":
		lang = langEN
	default:
		http.NotFound(w, r)
		return
	}

	data, err := newIndexView(lang)
	if err != nil {
		slog.Error("Failed to build index view", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Language", lang)
	if err := tmpl.Execute(w, data); err != nil {
		slog.Error("Failed to execute template", "error", err)
	}
}

func Run() {
	assets, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()

	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/", index)

	slog.Info("Starting server at port 8080")
	err = http.ListenAndServe(":8080", withLogging(mux))
	if err != nil {
		slog.Error("Failed to start server", "error", err)
	}
}
