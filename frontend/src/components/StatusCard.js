import React from 'react';

export default function StatusCard({ title, status, metrics = [] }) {
  return (
    <div className="card">
      <div style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 12 }}>
        <strong>{title}</strong>
        <span className={`badge dot ${status === "Connected" ? "success" : "danger"}`}>
          {status}
        </span>
      </div>
      <div className="kpi">
        {metrics.map((metric, i) => (
          <div className="row" key={i}>
            <span>{metric.label}</span>
            <span className="val">{metric.value}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
