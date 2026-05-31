import React from "react";
import type { ConnectionStatus, VideoStats } from "../hooks/useWebRTC";

interface Props {
  status: ConnectionStatus;
  stats: VideoStats | null;
}

const STATUS_CONFIG: Record<
  ConnectionStatus,
  { label: string; color: string; pulse: boolean }
> = {
  idle:         { label: "未接続",          color: "#6b7280", pulse: false },
  connecting:   { label: "接続中...",        color: "#f59e0b", pulse: true  },
  connected:    { label: "ストリーミング中",  color: "#22c55e", pulse: true  },
  disconnected: { label: "切断",            color: "#ef4444", pulse: false },
  failed:       { label: "接続失敗",         color: "#ef4444", pulse: false },
};

export const ConnectionStatusBadge: React.FC<Props> = ({ status, stats }) => {
  const config = STATUS_CONFIG[status];
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "4px" }}>
      <div
        style={{
          display: "inline-flex",
          alignItems: "center",
          gap: "6px",
          background: "rgba(0,0,0,0.7)",
          padding: "4px 12px",
          borderRadius: "99px",
          width: "fit-content",
        }}
      >
        <div
          style={{
            width: "8px",
            height: "8px",
            borderRadius: "50%",
            backgroundColor: config.color,
            animation: config.pulse ? "pulse 1.5s infinite" : "none",
          }}
        />
        <span style={{ color: "#fff", fontSize: "12px", fontWeight: 500 }}>
          {config.label}
        </span>
      </div>
      {stats && status === "connected" && (
        <div
          style={{
            background: "rgba(0,0,0,0.6)",
            padding: "4px 8px",
            borderRadius: "4px",
            fontSize: "10px",
            color: "#9ca3af",
            fontFamily: "monospace",
          }}
        >
          {stats.width}x{stats.height} @ {stats.fps}fps
          {" | "}RTT: {(stats.rtt * 1000).toFixed(0)}ms
          {" | "}Loss: {stats.packetsLost}
        </div>
      )}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:0.4}}`}</style>
    </div>
  );
};
