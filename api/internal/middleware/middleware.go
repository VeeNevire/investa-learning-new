// Package middleware berisi pembungkus http.Handler yang berlaku untuk semua route.
package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"

	"api-investalearning-go/internal/httpx"
)

// Wrap memasang semua middleware: recover dan log, CORS, lalu API key.
func Wrap(next http.Handler, apiKey string) http.Handler {
	return logRequest(cors(requireAPIKey(next, apiKey)))
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, sw := time.Now(), &statusWriter{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if e := recover(); e != nil {
				slog.Error("panic", "method", r.Method, "path", r.URL.Path, "err", e)
				httpx.JSON(sw, http.StatusInternalServerError, httpx.M{"status": 500, "message": "Terjadi kesalahan pada server"})
			}
			// Query string tidak dicatat karena bisa berisi password.
			slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", sw.status, "ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(sw, r)
	})
}

// cors mengizinkan semua origin tanpa credential, sama seperti API lama.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Add("Vary", "Origin")
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			h.Set("Access-Control-Allow-Methods", "GET,PUT,PATCH,POST,DELETE")
			h.Set("Access-Control-Allow-Headers", r.Header.Get("Access-Control-Request-Headers"))
			h.Set("Access-Control-Max-Age", "90")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requireAPIKey memeriksa header X-API-Key. Key kosong berarti pemeriksaan mati;
// config.Load hanya mengizinkannya jika server mendengarkan di loopback.
func requireAPIKey(next http.Handler, key string) http.Handler {
	if key == "" {
		return next
	}
	want := sha256.Sum256([]byte(key))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := sha256.Sum256([]byte(r.Header.Get("X-API-Key")))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			httpx.JSON(w, http.StatusUnauthorized, httpx.M{"status": 401, "message": "API key tidak valid"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
