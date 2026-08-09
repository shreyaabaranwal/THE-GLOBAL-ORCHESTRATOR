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

// StatusHandler returns a snapshot of current system state for the
// dashboard to display. Static for now — wire up to real ArgoCD/Kyverno/
// Flagger queries later if you want it fully live.
func StatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"argo": map[string]string{
			"app":        "payment-service",
			"syncStatus": "Synced",
			"health":     "Healthy",
			"revision":   "008ab73",
		},
		"canary": map[string]any{
			"service":   "payment-service",
			"phase":     "Succeeded",
			"weight":    0,
			"maxWeight": 50,
		},
		"policies": []map[string]any{
			{"name": "disallow-privileged-containers", "action": "Enforce", "ready": true},
			{"name": "require-resource-limits", "action": "Enforce", "ready": true},
		},
	})
}