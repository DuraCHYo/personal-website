package web

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

// запоминает статус и количество отправленных байт чтобы access-лог мог их зафиксировать.
type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *responseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

// Unwrap позволяет http.ResponseController получать доступ к исходному writer'у.
func (w *responseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// withLogging логирует каждый входящий HTTP-запрос, кроме статики.
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Статика (стили, иконки и т.п.) не логируется, чтобы не засорять лог.
		if isStaticAsset(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()

		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = newRequestID()
		}
		w.Header().Set("X-Request-ID", requestID)

		rw := &responseWriter{ResponseWriter: w}
		next.ServeHTTP(rw, r)

		status := rw.status
		if status == 0 {
			status = http.StatusOK
		}

		attrs := []any{
			"request_id" , requestID,
			"method"     , r.Method,
			"path"       , r.URL.Path,
			"query"      , r.URL.RawQuery,
			"proto"      , r.Proto,
			"status"     , status,
			"bytes"      , rw.bytes,
			"duration_ms", float64(time.Since(start).Microseconds()) / 1000,
			"remote_ip"  , clientIP(r),
			"host"       , r.Host,
			"scheme"     , requestScheme(r),
			"user_agent" , r.UserAgent(),
			"referer"    , r.Referer(),
		}

		switch {
		case status >= http.StatusInternalServerError:
			slog.Error("http request", attrs...)
		case status >= http.StatusBadRequest:
			slog.Warn("http request", attrs...)
		default:
			slog.Info("http request", attrs...)
		}
	})
}

// isStaticAsset сообщает, относится ли путь к статическим файлам.
func isStaticAsset(path string) bool {
	return path == "/assets" || strings.HasPrefix(path, "/assets/")
}

// newRequestID генерирует короткий идентификатор запроса.
func newRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "-"
	}
	return hex.EncodeToString(b)
}

// определяет адрес клиента с учётом прокси (Traefik).
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		for _, part := range strings.Split(forwarded, ",") {
			if ip := strings.TrimSpace(part); ip != "" {
				return ip
			}
		}
	}

	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// TLS может терминироваться на прокси.
func requestScheme(r *http.Request) string {
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return proto
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}
