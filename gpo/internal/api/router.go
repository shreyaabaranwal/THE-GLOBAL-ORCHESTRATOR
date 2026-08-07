package api

import (
	"net/http"

	"github.com/shreyaabaranwal/gpo/internal/api/handlers"
)

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/deploy", handlers.DeployHandler)
	mux.HandleFunc("/healthz", handlers.HealthHandler)
	return mux
}