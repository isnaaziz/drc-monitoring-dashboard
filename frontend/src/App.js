import React, { useEffect, useMemo, useState, useCallback } from "react";
import "./index.css";
import StatusCard from "./components/StatusCard";
import ReplicationTable from "./components/ReplicationTable";

export default function App() {
  // Theme
  const getInitialTheme = () => {
    const saved = localStorage.getItem("theme");
    if (saved === "dark" || saved === "light") return saved;
    return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches
      ? "dark"
      : "light";
  };
  const [theme, setTheme] = useState(getInitialTheme);

  useEffect(() => {
    const root = document.documentElement;
    if (theme === "dark") root.classList.add("dark");
    else root.classList.remove("dark");
    localStorage.setItem("theme", theme);
  }, [theme]);

  const toggleTheme = () => setTheme((t) => (t === "dark" ? "light" : "dark"));

  const [status, setStatus] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);
  const [lastUpdate, setLastUpdate] = useState(null);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [showRawData, setShowRawData] = useState(false);

  const API_BASE = process.env.REACT_APP_API_BASE || '';

  const fetchStatus = useCallback(async () => {
    try {
      setError(null);
      const res = await fetch(`${API_BASE}/api/status`);
      if (!res.ok) {
        throw new Error(`HTTP ${res.status}: ${res.statusText}`);
      }
      const data = await res.json();
      setStatus(data);
      setLastUpdate(new Date());
    } catch (e) {
      console.error('Fetch error:', e);
      setError(e.message);
      setStatus(null);
    }
  }, [API_BASE]);

  useEffect(() => {
    fetchStatus();

    if (autoRefresh) {
      const interval = setInterval(fetchStatus, 5000);
      return () => clearInterval(interval);
    }
  }, [fetchStatus, autoRefresh]);

  const doResync = async () => {
    const token = prompt('Admin token:');
    if (!token) return;

    const confirmed = window.confirm(
      'Are you sure you want to resync the DRC? This will:\n' +
      '1. Stop PostgreSQL service\n' +
      '2. Remove current data directory\n' +
      '3. Perform pg_basebackup from primary\n' +
      '4. Restart PostgreSQL service\n\n' +
      'This operation may take several minutes.'
    );

    if (!confirmed) return;

    setLoading(true);
    try {
      const res = await fetch(`${API_BASE}/api/resync`, {
        method: 'POST',
        headers: { 'Authorization': `Bearer ${token}` }
      });

      const result = await res.json();

      if (res.ok) {
        alert(`Resync successful!\n\nOutput:\n${result.output}`);
        fetchStatus(); // Refresh status after resync
      } else {
        throw new Error(result.error || result.output || 'Resync failed');
      }
    } catch (e) {
      alert(`Resync failed: ${e.message}`);
    } finally {
      setLoading(false);
    }
  };

  const formatBytes = (bytes) => {
    if (!bytes) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(Math.abs(bytes)) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  };

  const formatTimestamp = (timestamp) => {
    return new Date(timestamp).toLocaleString();
  };

  return (
    <div className="container">
      <header className="header">
        <div>
          <h1 className="header-title">DRC Monitoring Dashboard</h1>
          <p className="header-sub">PostgreSQL Primary &amp; DRC Replication Status</p>
        </div>

        <div className="header-actions">
          <button
            className="btn btn-primary"
            onClick={fetchStatus}
            disabled={loading}
          >
            {loading ? <span className="loading-spinner"></span> : ''} Refresh
          </button>

          <button
            className="btn btn-danger"
            onClick={doResync}
            disabled={loading}
          >
            {loading ? <span className="loading-spinner"></span> : ''} Manual Resync
          </button>

          <label style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <input
              type="checkbox"
              checked={autoRefresh}
              onChange={(e) => setAutoRefresh(e.target.checked)}
            />
            Auto-refresh (5s)
          </label>

          <label style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <input
              type="checkbox"
              checked={showRawData}
              onChange={(e) => setShowRawData(e.target.checked)}
            />
            Show raw data
          </label>

          <button className="theme-toggle" onClick={toggleTheme} aria-label="Toggle theme">
            {theme === "dark" ? "🌙 Dark" : "☀️ Light"}
          </button>
        </div>
      </header>

      <div className="content">
        {error && (
          <div className="alert alert-danger">
            <strong>Connection Error:</strong> {error}
          </div>
        )}

        {!status && !error && (
          <div className="alert alert-info">
            Loading status data...
          </div>
        )}

        {status && (
          <>
            <div className="status-grid">
              <StatusCard
                title="Primary Database"
                status={status.primary_status.connected ? 'Connected' : 'Disconnected'}
                metrics={[
                  { label: 'Connected', value: status.primary_status.connected ? 'Yes' : 'No' },
                  { label: 'Replicas', value: status.primary_replication?.length || 0 },
                  ...(status.primary_status.error ? [{ label: 'Error', value: status.primary_status.error }] : [])
                ]}
              />

              <StatusCard
                title="DRC Database Offline"
                status={status.drc_status.connected ? 'Connected' : 'Disconnected'}
                metrics={[
                  { label: 'Connected', value: status.drc_status.connected ? 'Yes' : 'No' },
                  { label: 'In Recovery', value: status.drc_in_recovery ? 'Yes' : 'No' },
                  { label: 'Last WAL Receive', value: status.drc_last_wal_receive_lsn || 'N/A' },
                  { label: 'Last WAL Replay', value: status.drc_last_wal_replay_lsn || 'N/A' },
                  ...(status.replication_lag_bytes ? [{
                    label: 'Replication Lag',
                    value: formatBytes(status.replication_lag_bytes)
                  }] : []),
                  ...(status.drc_status.error ? [{ label: 'Error', value: status.drc_status.error }] : [])
                ]}
              />
            </div>

            {status.primary_replication && status.primary_replication.length > 0 && (
              <div className="status-card">
                <h3>Active Replications</h3>
                <ReplicationTable data={status.primary_replication} />
              </div>
            )}

            {(!status.primary_replication || status.primary_replication.length === 0) &&
              status.primary_status.connected && (
                <div className="alert alert-warning">
                  <strong>No active replications found.</strong> The primary database is connected but no replication slots are active.
                </div>
              )}

            {showRawData && (
              <div className="raw-data">
                <h3>Raw Data</h3>
                <pre>{JSON.stringify(status, null, 2)}</pre>
              </div>
            )}
          </>
        )}

        {lastUpdate && (
          <div className="timestamp">
            Last updated: {formatTimestamp(lastUpdate)}
            {status && (
              <> | Server time: {formatTimestamp(status.timestamp)}</>
            )}
          </div>
        )}
      </div>

      <div className="footer">
        <div className="notes-card">
          <h4 className="notes-title">📋 Notes</h4>
          <ul className="notes-list">
            <li>Auto-refresh polls the API every 5 seconds when enabled</li>
            <li>Manual resync performs a complete pg_basebackup from primary</li>
            <li>Ensure proper authentication and network access before using resync</li>
            <li>Replication lag is calculated based on WAL LSN differences</li>
          </ul>
        </div>
      </div>
    </div>
  );
}
