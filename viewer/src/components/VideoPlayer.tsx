import React from "react";
import { ConnectionStatusBadge } from "./ConnectionStatus";
import type { ConnectionStatus, VideoStats } from "../hooks/useWebRTC";

interface Props {
  videoRef: React.RefObject<HTMLVideoElement>;
  status: ConnectionStatus;
  stats: VideoStats | null;
}

export const VideoPlayer: React.FC<Props> = ({ videoRef, status, stats }) => (
  <div
    style={{
      position: "relative",
      width: "100%",
      maxWidth: "960px",
      borderRadius: "12px",
      overflow: "hidden",
      background: "#111",
      aspectRatio: "16/9",
    }}
  >
    <video
      ref={videoRef}
      autoPlay
      playsInline
      muted // autoplay policy のため muted は必須
      style={{
        width: "100%",
        height: "100%",
        objectFit: "contain",
        display: "block",
      }}
    />
    {status !== "connected" && (
      <div
        style={{
          position: "absolute",
          inset: 0,
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          justifyContent: "center",
          color: "#6b7280",
        }}
      >
        <span style={{ fontSize: "14px" }}>
          {status === "idle"         && "接続待機中"}
          {status === "connecting"   && "エッジデバイスに接続中..."}
          {status === "disconnected" && "エッジデバイスが切断されました"}
          {status === "failed"       && "接続に失敗しました"}
        </span>
      </div>
    )}
    <div style={{ position: "absolute", top: "12px", left: "12px" }}>
      <ConnectionStatusBadge status={status} stats={stats} />
    </div>
  </div>
);
