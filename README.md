# WebRTC Edge Demo

記事「WebRTC完全解説｜エッジデバイス(Go)からブラウザへリアルタイム映像配信を実装する」の動作確認用コードです。

## ディレクトリ構成

```
webrtc-edge-demo/
├── signaling/   # シグナリングサーバー（Go）
├── master/      # Masterノード - 映像送信側（Go）
└── viewer/      # Viewer - ブラウザ受信側（React + TypeScript）
```

## 事前準備

### libvpx（Masterの映像エンコードに必要）

```bash
# Ubuntu / Jetson
sudo apt-get install libvpx-dev

# macOS
brew install libvpx
```

### wscat（Phase 1確認に使用）

グローバルインストール不要。`npx` で直接実行できます。

---

## Step 1: Phase 1確認（シグナリングサーバーのみ）

シグナリングサーバーを単体で起動し、Offer/Answerの転送を確認します。

```bash
cd signaling
go mod tidy
go run .
```

別ターミナルでwscatによる手動確認：

```bash
# Terminal A: Master役
npx wscat -c ws://127.0.0.1:8080/ws
> {"type":"join","role":"master"}

# Terminal B: Viewer役
npx wscat -c ws://127.0.0.1:8080/ws
> {"type":"join","role":"viewer"}
> {"type":"offer","payload":{"type":"offer","sdp":"v=0\r\n..."}}
# -> Terminal AにOfferが届く

# Terminal AからAnswer返信
> {"type":"answer","payload":{"type":"answer","sdp":"v=0\r\n..."}}
# -> Terminal BにAnswerが届く
```

**確認ポイント:**
- `Forwarding Offer -> Master` のログが出れば Phase 1 OK

---

## Step 2: Phase 2前半確認（Viewer + シグナリングサーバー）

シグナリングサーバーを起動したまま、Viewerを起動します。
**Masterはまだ起動しない。**

```bash
cd viewer
npm install
npm run dev
```

ブラウザで http://localhost:3000 を開き「接続」をクリック。

**ブラウザコンソールの確認ポイント:**

```
[Viewer] WebSocket connected
[Viewer] Offer SDP sent to master
[Viewer] ICE Candidate found: type=host  addr=192.168.x.x   <- ローカルIP
[Viewer] ICE Candidate found: type=srflx addr=xxx.xxx.xxx.x  <- STUNが機能している
[Viewer] ICE gathering complete
```

- `type=srflx` が出ればSTUNサーバーへの到達確認OK
- 出ない場合はUDP 3478番ポートのFirewallを確認

---

## Step 3: Phase 3確認（全コンポーネント起動）

Masterを起動します（Step 1・2は起動済みの状態）。

```bash
cd master
go mod tidy

# カメラなし（テストパターン: カラーバーを生成）
go run .

# 実カメラを使う場合（Linux V4L2）
CAMERA_DEVICE=/dev/video0 go run .
```

**Masterターミナルの確認ポイント:**

```
[Camera] Virtual test pattern driver registered
[Camera] Using virtual test pattern (1280x720 @ 30fps, color bars)
[Main] Joined signaling server as master
[Main] Waiting for Viewer's Offer...

[Master] Offer SDP received:          <- Phase 1
[Master] Answer SDP created:          <- Phase 1
[Master] ICE Candidate found: type=host  addr=...  <- Phase 2
[Master] ICE Candidate found: type=srflx addr=...  <- Phase 2
[Master] ICE state: checking          <- Phase 2: Connectivity Check開始
[Master] ICE state: connected         <- Phase 2: 経路確定
[Master] Connection state: connected  <- Phase 3: P2P確立
[Master] P2P connected! Streaming started.
```

**ブラウザコンソールの確認ポイント:**

```
[Viewer] ICE state: checking
[Viewer] ICE state: connected
[Viewer] Connection state: connected
[Viewer] Track received: kind=video
[Viewer] Video stream attached to <video> element
[Viewer] Video stats: { fps: 30, width: 1280, height: 720, rtt: 0.002 }
```

---

## 環境変数

| 変数 | デフォルト | 説明 |
|---|---|---|
| `CAMERA_DEVICE` | `""` | カメラデバイスパス。空文字でテストパターン |
| `SIGNALING_URL` | `ws://localhost:8080/ws` | シグナリングサーバーのURL |
