import React from "react";
import "../index.css";

function valOrNA(v) {
  if (!v || v === "unknown") return "N/A";
  return v;
}
function stateBadge(state) {
  const s = (state || "").toLowerCase();
  if (s === "streaming") return <span className="badge success dot">streaming</span>;
  if (s === "syncing" || s === "catchup") return <span className="badge warn dot">{state}</span>;
  if (!s || s === "unknown") return <span className="badge">{valOrNA(state)}</span>;
  return <span className="badge danger dot">{state}</span>;
}

export default function ReplicationTable({ data = [] }) {
  return (
    <section style={{ marginTop: 18 }}>
      <div className="table-wrap">
        <table className="table">
          <thead>
            <tr>
              <th>Application</th>
              <th>Client Address</th>
              <th>State</th>
              <th>Sync State</th>
              <th>Write LSN</th>
              <th>Flush LSN</th>
              <th>Replay LSN</th>
              <th>Lag Time</th>
            </tr>
          </thead>
          <tbody>
            {data.length === 0 ? (
              <tr>
                <td colSpan={8} style={{ textAlign: "center", color: "var(--muted)", padding: 24 }}>
                  No replication rows
                </td>
              </tr>
            ) : (
              data.map((r, i) => (
                <tr key={i}>
                  <td>{valOrNA(r.application_name)}</td>
                  <td className="mono">{valOrNA(r.client_addr)}</td>
                  <td>{stateBadge(r.state)}</td>
                  <td>{valOrNA(r.sync_state)}</td>
                  <td className="mono">{valOrNA(r.write_lsn)}</td>
                  <td className="mono">{valOrNA(r.flush_lsn)}</td>
                  <td className="mono">{valOrNA(r.replay_lsn)}</td>
                  <td className="mono">
                    {r.replay_lag_sec == null ? "N/A" : `${r.replay_lag_sec}s`}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </section>
  );
}
