package web

import (
	"context"
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed assets
var assetsFS embed.FS

//go:embed templates/index.html
var templatesFS embed.FS

var tmpl = template.Must(template.ParseFS(templatesFS, "templates/index.html"))

func index(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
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

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	data, err := newIndexView(lang, pool, ctx)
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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		slog.Error("Failed to init database pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		slog.Error("Database is unreachable", "error", err)
	}
	gooseCtx, gooseCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer gooseCancel()
	if err := runMigrations(gooseCtx, pool); err != nil {
		slog.Error("Failed to run migrations", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		index(w, r, pool)
	})

	slog.Info("Starting server at port 8080")
	err = http.ListenAndServe(":8080", withLogging(mux))
	if err != nil {
		slog.Error("Failed to start server", "error", err)
	}
}
