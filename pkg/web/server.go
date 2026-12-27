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

	"github.com/durachyo/personal-website/internal/cache"
	"github.com/durachyo/personal-website/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed assets
var assetsFS embed.FS

//go:embed templates/index.html
var templatesFS embed.FS

var tmpl = template.Must(template.ParseFS(templatesFS, "templates/index.html"))

func index(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, skillsCache *cache.Client) {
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

	data, err := newIndexView(ctx, lang, pool, skillsCache)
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
	if os.Getenv("DEV_ENV") != "True" {
		gooseCtx, gooseCancel := context.WithTimeout(ctx, 60*time.Second)
		defer gooseCancel()
		if err := runMigrations(gooseCtx, pool); err != nil {
			slog.Error("Failed to run migrations", "error", err)
		}
	}
	valkeyCfg := config.NewValkeyConfigFromEnv()
	skillsCache := cache.NewClient(valkeyCfg.Addr, valkeyCfg.Username, valkeyCfg.Password, valkeyCfg.DBNumber)
	defer func() {
		if skillsCache != nil {
			if err := skillsCache.Close(); err != nil {
				slog.Warn("Failed to close cache client", "error", err)
			}
		}
	}()
	pingCtx, pingCancel := context.WithTimeout(ctx, 2*time.Second)
	if err := skillsCache.Ping(pingCtx); err != nil {
		slog.Warn("Cache is unreachable, disabling cache requests", "error", err)
		if err := skillsCache.Close(); err != nil {
			slog.Warn("Failed to close cache client", "error", err)
		}
		skillsCache = nil
	}
	pingCancel()

	mux := http.NewServeMux()
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		index(w, r, pool, skillsCache)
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
