package repository

import (
	"database/sql"
	"fmt"
	"log"

	"drc-monitoring/models"
)

// PostgresRepository handles all PostgreSQL database operations
type PostgresRepository struct {
	primaryDB *sql.DB
	drcDB     *sql.DB
}

// NewPostgresRepository creates a new PostgreSQL repository
func NewPostgresRepository(primaryDB, drcDB *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		primaryDB: primaryDB,
		drcDB:     drcDB,
	}
}

// GetReplicationStatus gets replication status from the primary database
func (r *PostgresRepository) GetReplicationStatus() ([]models.ReplicationStatus, error) {
	if r.primaryDB == nil {
		return nil, fmt.Errorf("primary database not connected")
	}

	// Debug: Check current user and permissions
	var currentUser string
	err := r.primaryDB.QueryRow("SELECT current_user").Scan(&currentUser)
	if err != nil {
		log.Printf("DEBUG: Failed to get current user: %v", err)
	} else {
		log.Printf("DEBUG: Connected as user: %s", currentUser)
	}

	// Debug: Check if we can access pg_stat_replication at all
	var count int
	err = r.primaryDB.QueryRow("SELECT COUNT(*) FROM pg_stat_replication").Scan(&count)
	if err != nil {
		log.Printf("DEBUG: Cannot access pg_stat_replication: %v", err)
		return nil, fmt.Errorf("no permission to access pg_stat_replication: %w", err)
	}
	log.Printf("DEBUG: pg_stat_replication has %d rows", count)

	// Try simpler query first to see what we can actually see
	testQuery := `SELECT 
		application_name,
		client_addr,
		state,
		sync_state
	FROM pg_stat_replication LIMIT 1;`

	log.Printf("DEBUG: Testing simple query: %s", testQuery)

	testRows, err := r.primaryDB.Query(testQuery)
	if err != nil {
		log.Printf("DEBUG: Simple query failed: %v", err)
	} else {
		defer testRows.Close()
		if testRows.Next() {
			var app, addr, state, sync sql.NullString
			err := testRows.Scan(&app, &addr, &state, &sync)
			if err != nil {
				log.Printf("DEBUG: Simple scan failed: %v", err)
			} else {
				log.Printf("DEBUG: Simple scan results - app.Valid=%t app='%s', addr.Valid=%t addr='%s', state.Valid=%t state='%s', sync.Valid=%t sync='%s'",
					app.Valid, app.String, addr.Valid, addr.String, state.Valid, state.String, sync.Valid, sync.String)
			}
		}
	}

	// Original query dengan detailed casting
	query := `SELECT 
		COALESCE(application_name::text, 'unknown') as application_name,
		COALESCE(client_addr::text, 'unknown') as client_addr,
		COALESCE(state::text, 'unknown') as state, 
		COALESCE(sync_state::text, 'unknown') as sync_state, 
		COALESCE(write_lsn::text, 'unknown') as write_lsn,
		COALESCE(flush_lsn::text, 'unknown') as flush_lsn, 
		COALESCE(replay_lsn::text, 'unknown') as replay_lsn,
		COALESCE(EXTRACT(EPOCH FROM (now() - COALESCE(reply_time, now())))::bigint, 0) as replay_lag_sec
	FROM pg_stat_replication;`

	log.Printf("DEBUG: Executing main query: %s", query)

	rows, err := r.primaryDB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query replication status: %w", err)
	}
	defer rows.Close()

	var results []models.ReplicationStatus
	for rows.Next() {
		var rs models.ReplicationStatus
		var lagSec int64

		err := rows.Scan(
			&rs.ApplicationName,
			&rs.ClientAddr,
			&rs.State,
			&rs.SyncState,
			&rs.WriteLSN,
			&rs.FlushLSN,
			&rs.ReplayLSN,
			&lagSec,
		)
		if err != nil {
			log.Printf("ERROR: Failed to scan row: %v", err)
			return nil, fmt.Errorf("failed to scan replication status: %w", err)
		}

		rs.ReplayLagSec = &lagSec

		log.Printf("DEBUG: Final scan - ApplicationName='%s', ClientAddr='%s', State='%s', SyncState='%s', WriteLSN='%s', FlushLSN='%s', ReplayLSN='%s', LagSec=%d",
			rs.ApplicationName, rs.ClientAddr, rs.State, rs.SyncState, rs.WriteLSN, rs.FlushLSN, rs.ReplayLSN, lagSec)

		results = append(results, rs)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	log.Printf("DEBUG: Total results: %d", len(results))
	return results, nil
}

// GetDRCRecoveryStatus gets recovery status from the DRC database
func (r *PostgresRepository) GetDRCRecoveryStatus() (bool, string, string, error) {
	if r.drcDB == nil {
		return false, "", "", fmt.Errorf("DRC database not connected")
	}

	var inRecovery bool
	var lastWalReceive sql.NullString
	var lastWalReplay sql.NullString

	query := `SELECT 
		pg_is_in_recovery()::bool, 
		COALESCE(pg_last_wal_receive_lsn()::text, '') as last_wal_receive,
		COALESCE(pg_last_wal_replay_lsn()::text, '') as last_wal_replay`

	err := r.drcDB.QueryRow(query).Scan(&inRecovery, &lastWalReceive, &lastWalReplay)
	if err != nil {
		return false, "", "", fmt.Errorf("failed to query DRC recovery status: %w", err)
	}

	receiveVal := ""
	if lastWalReceive.Valid {
		receiveVal = lastWalReceive.String
	}

	replayVal := ""
	if lastWalReplay.Valid {
		replayVal = lastWalReplay.String
	}

	return inRecovery, receiveVal, replayVal, nil
}

// CalculateReplicationLag calculates the replication lag in bytes
func (r *PostgresRepository) CalculateReplicationLag(replayLSN string) (*int64, error) {
	if r.primaryDB == nil || replayLSN == "" {
		return nil, nil
	}

	var lagBytes sql.NullInt64
	query := "SELECT pg_wal_lsn_diff(pg_current_wal_lsn(), $1::pg_lsn)"

	err := r.primaryDB.QueryRow(query, replayLSN).Scan(&lagBytes)
	if err != nil {
		log.Printf("Failed to calculate replication lag: %v", err)
		return nil, nil
	}

	if !lagBytes.Valid {
		return nil, nil
	}

	result := lagBytes.Int64
	return &result, nil
}

func (r *PostgresRepository) TestConnection(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}
	return db.Ping()
}
