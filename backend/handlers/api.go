package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	"drc-monitoring/config"
	"drc-monitoring/database"
	"drc-monitoring/models"
	"drc-monitoring/repository"
)

// APIHandler handles all HTTP requests
type APIHandler struct {
	config *config.Config
}

// NewAPIHandler creates a new API handler
func NewAPIHandler(cfg *config.Config) *APIHandler {
	return &APIHandler{
		config: cfg,
	}
}

// HealthHandler handles the /health endpoint
func (h *APIHandler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	response := models.HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// StatusHandler handles the /api/status endpoint
func (h *APIHandler) StatusHandler(w http.ResponseWriter, r *http.Request) {
	response := models.ResponseStatus{
		Timestamp: time.Now().UTC(),
	}

	// Connect to Primary Database
	primaryConn := database.NewConnection(h.config.PrimaryDSN)
	if primaryConn.Connected {
		defer primaryConn.Close()
		response.PrimaryStatus = models.DatabaseStatus{Connected: true}
	} else {
		log.Printf("Primary DB connection failed: %s", primaryConn.Error)
		response.PrimaryStatus = models.DatabaseStatus{
			Connected: false,
			Error:     primaryConn.Error,
		}
	}

	// Connect to DRC Database
	drcConn := database.NewConnection(h.config.DRCDSN)
	if drcConn.Connected {
		defer drcConn.Close()
		response.DRCStatus = models.DatabaseStatus{Connected: true}
	} else {
		log.Printf("DRC DB connection failed: %s", drcConn.Error)
		response.DRCStatus = models.DatabaseStatus{
			Connected: false,
			Error:     drcConn.Error,
		}
	}

	// Initialize repository with available connections
	var primaryDB, drcDB *sql.DB = nil, nil
	if primaryConn.Connected {
		primaryDB = primaryConn.DB
	}
	if drcConn.Connected {
		drcDB = drcConn.DB
	}

	repo := repository.NewPostgresRepository(primaryDB, drcDB)

	// Get Primary Replication Status
	if primaryConn.Connected {
		if replicationStatus, err := repo.GetReplicationStatus(); err != nil {
			log.Printf("Error querying primary replication status: %v", err)
			response.PrimaryStatus.Error = fmt.Sprintf("Replication query failed: %v", err)
		} else {
			log.Printf("DEBUG: Got %d replication records", len(replicationStatus))
			response.PrimaryReplication = replicationStatus
		}
	}

	// Get DRC Recovery Status
	if drcConn.Connected {
		if inRecovery, lastWalReceive, lastWalReplay, err := repo.GetDRCRecoveryStatus(); err != nil {
			log.Printf("DRC query error: %v", err)
			response.DRCStatus.Error = fmt.Sprintf("Recovery status query failed: %v", err)
		} else {
			response.DRCInRecovery = inRecovery
			response.DRCLastWalReceiveLSN = lastWalReceive
			response.DRCLastWalReplayLSN = lastWalReplay

			// Calculate replication lag if both databases are connected
			if primaryConn.Connected && lastWalReplay != "" {
				if lagBytes, err := repo.CalculateReplicationLag(lastWalReplay); err == nil && lagBytes != nil {
					response.ReplicationLagBytes = lagBytes
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ResyncHandler handles the /api/resync endpoint
func (h *APIHandler) ResyncHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simple bearer token auth
	auth := r.Header.Get("Authorization")
	if h.config.AdminToken == "" || auth != fmt.Sprintf("Bearer %s", h.config.AdminToken) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Check if resync command is configured
	if h.config.ResyncCmd == "" {
		response := models.ResyncResponse{
			Status: "failed",
			Error:  "resync command not configured",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	log.Printf("Starting resync with command: %s", h.config.ResyncCmd)
	cmd := exec.Command("/bin/sh", "-c", h.config.ResyncCmd)

	// Set environment variables for the script
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PRIMARY_DSN=%s", h.config.PrimaryDSN),
		fmt.Sprintf("DRC_DSN=%s", h.config.DRCDSN),
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("resync failed: %v, out: %s", err, string(out))
		response := models.ResyncResponse{
			Status: "failed",
			Error:  err.Error(),
			Output: string(out),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	log.Printf("resync completed successfully: %s", string(out))
	response := models.ResyncResponse{
		Status: "success",
		Output: string(out),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
