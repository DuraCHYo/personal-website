package web

import (
	"context"
	"embed"
	"errors"
	"fmt"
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

func Run(ctx context.Context) error {
	assets, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic(err)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(dbCtx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("init database pool: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(dbCtx); err != nil {
		slog.Error("Database is unreachable", "error", err)
	}
	gooseCtx, gooseCancel := context.WithTimeout(ctx, 60*time.Second)
	defer gooseCancel()
	if err := runMigrations(gooseCtx, pool); err != nil {
		slog.Error("Failed to run migrations", "error", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		index(w, r, pool)
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: withLogging(mux),
	}
	serveErr := make(chan error, 1)
	go func() {
		slog.Info("Starting server at port 8080")
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("start server: %w", err)
		}
		return nil
	case <-ctx.Done():
		slog.Info("Shutting down server")
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		return nil
	}
}
