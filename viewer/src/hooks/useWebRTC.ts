import { useEffect, useRef, useState, useCallback } from "react";

export type ConnectionStatus =
  | "idle"
  | "connecting"
  | "connected"
  | "disconnected"
  | "failed";

interface SignalingMessage {
  type: "join" | "offer" | "answer" | "candidate";
  role?: "master" | "viewer";
  payload?: RTCSessionDescriptionInit | RTCIceCandidateInit;
}

export interface VideoStats {
  fps: number;
  width: number;
  height: number;
  packetsLost: number;
  rtt: number;
}

interface UseWebRTCOptions {
  signalingUrl: string;
  iceServers?: RTCIceServer[];
}

export const useWebRTC = ({
  signalingUrl,
  iceServers = [{ urls: "stun:stun.l.google.com:19302" }],
}: UseWebRTCOptions) => {
  const videoRef = useRef<HTMLVideoElement>(null);
  const pcRef = useRef<RTCPeerConnection | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const [status, setStatus] = useState<ConnectionStatus>("idle");
  const [stats, setStats] = useState<VideoStats | null>(null);
  const candidateQueue = useRef<RTCIceCandidateInit[]>([]);
  const remoteDescSet = useRef(false);

  const sendMessage = useCallback((msg: SignalingMessage) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(msg));
    }
  }, []);

  const flushCandidateQueue = useCallback(async (pc: RTCPeerConnection) => {
    for (const candidate of candidateQueue.current) {
      await pc.addIceCandidate(new RTCIceCandidate(candidate));
      console.log("[Viewer] Flushed queued ICE Candidate");
    }
    candidateQueue.current = [];
  }, []);

  const startStatsCollection = useCallback((pc: RTCPeerConnection) => {
    const interval = setInterval(async () => {
      if (pc.connectionState !== "connected") {
        clearInterval(interval);
        return;
      }
      const reports = await pc.getStats();
      const videoStats: Partial<VideoStats> = {};
      reports.forEach((report) => {
        if (report.type === "inbound-rtp" && report.kind === "video") {
          videoStats.fps = Math.round(report.framesPerSecond ?? 0);
          videoStats.width = report.frameWidth ?? 0;
          videoStats.height = report.frameHeight ?? 0;
          videoStats.packetsLost = report.packetsLost ?? 0;
        }
        if (report.type === "candidate-pair" && report.state === "succeeded") {
          videoStats.rtt = report.currentRoundTripTime ?? 0;
        }
      });
      if (videoStats.fps !== undefined) setStats(videoStats as VideoStats);
    }, 2000);
    return () => clearInterval(interval);
  }, []);

  const connect = useCallback(() => {
    if (wsRef.current || pcRef.current) return;
    setStatus("connecting");
    remoteDescSet.current = false;
    candidateQueue.current = [];

    const ws = new WebSocket(signalingUrl);
    wsRef.current = ws;
    const pc = new RTCPeerConnection({ iceServers });
    pcRef.current = pc;

    // Phase 3: 映像トラック受信
    pc.ontrack = (event) => {
      console.log(`[Viewer] Track received: kind=${event.track.kind} id=${event.track.id}`);
      if (videoRef.current && event.streams[0]) {
        videoRef.current.srcObject = event.streams[0];
        console.log("[Viewer] Video stream attached to <video> element");
      }
    };

    // Phase 3: 接続状態の監視
    pc.onconnectionstatechange = () => {
      console.log(`[Viewer] Connection state: ${pc.connectionState}`);
      switch (pc.connectionState) {
        case "connected":
          setStatus("connected");
          startStatsCollection(pc);
          break;
        case "disconnected":
          setStatus("disconnected");
          break;
        case "failed":
          setStatus("failed");
          break;
        case "closed":
          setStatus("idle");
          break;
      }
    };

    // Phase 2: ICE Candidate送信（Trickle ICE）
    pc.onicecandidate = (event) => {
      if (event.candidate) {
        console.log(
          `[Viewer] ICE Candidate found: type=${event.candidate.type} addr=${event.candidate.address}`
        );
        sendMessage({ type: "candidate", payload: event.candidate.toJSON() });
      } else {
        console.log("[Viewer] ICE gathering complete");
      }
    };

    // Phase 2: ICE接続状態の監視
    pc.oniceconnectionstatechange = () => {
      console.log(`[Viewer] ICE state: ${pc.iceConnectionState}`);
    };

    ws.onopen = () => {
      console.log("[Viewer] WebSocket connected");
      sendMessage({ type: "join", role: "viewer" });

      // Phase 1: Offerを生成してMasterに送信
      pc.addTransceiver("video", { direction: "recvonly" });
      pc.createOffer()
        .then((offer) => pc.setLocalDescription(offer).then(() => offer))
        .then((offer) => {
          sendMessage({ type: "offer", payload: offer });
          console.log("[Viewer] Offer SDP sent to master");
        })
        .catch((err) => console.error("[Viewer] CreateOffer error:", err));
    };

    ws.onmessage = async (event) => {
      const msg: SignalingMessage = JSON.parse(event.data);
      switch (msg.type) {
        case "answer": {
          // Phase 1: MasterのAnswerをRemoteDescriptionにセット
          const answer = msg.payload as RTCSessionDescriptionInit;
          await pc.setRemoteDescription(new RTCSessionDescription(answer));
          remoteDescSet.current = true;
          console.log("[Viewer] Remote Description (Answer) set");
          await flushCandidateQueue(pc);
          break;
        }
        case "candidate": {
          // Phase 2: MasterのICE Candidateを追加
          const candidate = msg.payload as RTCIceCandidateInit;
          console.log(
            `[Viewer] ICE Candidate received from master: ${candidate.candidate}`
          );
          if (remoteDescSet.current) {
            await pc.addIceCandidate(new RTCIceCandidate(candidate));
            console.log("[Viewer] ICE Candidate added");
          } else {
            // Answerがまだの場合はキューに積む（Race Condition対策）
            candidateQueue.current.push(candidate);
            console.log("[Viewer] ICE Candidate queued (waiting for Answer)");
          }
          break;
        }
      }
    };

    ws.onerror = (e) => {
      console.error("[Viewer] WebSocket error:", e);
      setStatus("failed");
    };
    ws.onclose = () => console.log("[Viewer] WebSocket closed");
  }, [signalingUrl, iceServers, sendMessage, flushCandidateQueue, startStatsCollection]);

  const disconnect = useCallback(() => {
    pcRef.current?.close();
    wsRef.current?.close();
    pcRef.current = null;
    wsRef.current = null;
    remoteDescSet.current = false;
    candidateQueue.current = [];
    if (videoRef.current) videoRef.current.srcObject = null;
    setStatus("idle");
    setStats(null);
  }, []);

  useEffect(() => () => { disconnect(); }, [disconnect]);

  return { videoRef, status, stats, connect, disconnect };
};
