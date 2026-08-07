package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/shreyaabaranwal/gpo/internal/deploy"
	"github.com/shreyaabaranwal/gpo/pkg/models"
)

func DeployHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.DeployRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Service == "" {
		http.Error(w, "service name is required", http.StatusBadRequest)
		return
	}

	log.Printf("received deploy request: service=%s region=%s version=%s replicas=%d",
		req.Service, req.Region, req.Version, req.Replicas)

	w.Header().Set("Content-Type", "application/json")

	if err := deploy.StartDeploy(r.Context(), req); err != nil {
		log.Printf("deploy workflow failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "failed", "service": req.Service, "error": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status": "accepted", "service": req.Service,
	})
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}