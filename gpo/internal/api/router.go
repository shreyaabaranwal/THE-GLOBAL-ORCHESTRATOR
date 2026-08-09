package api

import (
	"net/http"

	"github.com/shreyaabaranwal/gpo/internal/api/handlers"
)

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/deploy", handlers.DeployHandler)
	mux.HandleFunc("/status", handlers.StatusHandler)
	mux.HandleFunc("/healthz", handlers.HealthHandler)
	return mux
}

// withCORS wraps a handler so browser-based clients (like the Vercel
// dashboard) hosted on a different origin can call this API.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, ngrok-skip-browser-warning")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}