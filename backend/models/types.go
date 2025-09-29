package models

import "time"

// ReplicationStatus represents the status of a PostgreSQL replication connection
type ReplicationStatus struct {
	ApplicationName string `json:"application_name"`
	ClientAddr      string `json:"client_addr"`
	State           string `json:"state"`
	SyncState       string `json:"sync_state"`
	WriteLSN        string `json:"write_lsn"`
	FlushLSN        string `json:"flush_lsn"`
	ReplayLSN       string `json:"replay_lsn"`
	ReplayLagSec    *int64 `json:"replay_lag_sec,omitempty"`
}

// DatabaseStatus represents the connection status of a database
type DatabaseStatus struct {
	Connected bool   `json:"connected"`
	Error     string `json:"error,omitempty"`
}

// ResponseStatus is the main response structure for the /api/status endpoint
type ResponseStatus struct {
	PrimaryReplication   []ReplicationStatus `json:"primary_replication"`
	DRCInRecovery        bool                `json:"drc_in_recovery"`
	DRCLastWalReceiveLSN string              `json:"drc_last_wal_receive_lsn"`
	DRCLastWalReplayLSN  string              `json:"drc_last_wal_replay_lsn"`
	PrimaryStatus        DatabaseStatus      `json:"primary_status"`
	DRCStatus            DatabaseStatus      `json:"drc_status"`
	Timestamp            time.Time           `json:"timestamp"`
	ReplicationLagBytes  *int64              `json:"replication_lag_bytes,omitempty"`
}

// HealthResponse represents the response for the /health endpoint
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

// ResyncResponse represents the response for the /api/resync endpoint
type ResyncResponse struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Output string `json:"output,omitempty"`
}
