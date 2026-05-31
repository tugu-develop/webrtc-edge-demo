import React from "react";
import { useWebRTC } from "./hooks/useWebRTC";
import { VideoPlayer } from "./components/VideoPlayer";

const SIGNALING_URL =
  (import.meta as { env?: { VITE_SIGNALING_URL?: string } }).env
    ?.VITE_SIGNALING_URL ?? "ws://localhost:8080/ws";

const App: React.FC = () => {
  const { videoRef, status, stats, connect, disconnect } = useWebRTC({
    signalingUrl: SIGNALING_URL,
    iceServers: [
      { urls: "stun:stun.l.google.com:19302" },
      // TURNが必要な場合（4G/5G回線など）
      // { urls: "turn:your-turn.example.com:3478", username: "user", credential: "pass" },
    ],
  });

  const isConnecting = status === "connecting";
  const isConnected = status === "connected";

  return (
    <div
      style={{
        minHeight: "100vh",
        background: "#0a0a0a",
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "center",
        gap: "24px",
        padding: "24px",
        fontFamily: "system-ui, sans-serif",
      }}
    >
      <h1 style={{ color: "#f9fafb", margin: 0, fontSize: "20px" }}>
        エッジデバイス 遠隔監視
      </h1>
      <VideoPlayer videoRef={videoRef} status={status} stats={stats} />
      <div style={{ display: "flex", gap: "12px" }}>
        <button
          onClick={connect}
          disabled={isConnected || isConnecting}
          style={{
            padding: "10px 28px",
            borderRadius: "8px",
            border: "none",
            background: isConnected || isConnecting ? "#374151" : "#22c55e",
            color: "#fff",
            fontSize: "14px",
            fontWeight: 500,
            cursor: isConnected || isConnecting ? "not-allowed" : "pointer",
          }}
        >
          接続
        </button>
        <button
          onClick={disconnect}
          disabled={status === "idle"}
          style={{
            padding: "10px 28px",
            borderRadius: "8px",
            border: "none",
            background: status === "idle" ? "#374151" : "#ef4444",
            color: "#fff",
            fontSize: "14px",
            fontWeight: 500,
            cursor: status === "idle" ? "not-allowed" : "pointer",
          }}
        >
          切断
        </button>
      </div>
    </div>
  );
};

export default App;
