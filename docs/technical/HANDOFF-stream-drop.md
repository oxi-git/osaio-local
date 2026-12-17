> **Date and scope.** Written in 2026-11, during the incident described below.
> Facts marked verified describe the live add-on deployment at that time
> (`bombecam-gateway` on HA OS, 2026-11-30). They are a snapshot, not a
> statement about the code or the camera today.

# Handoff — BombeCam stream drop (webcam disconnects, LED blinks)

Entry point for another agent continuing this investigation. Everything below is
verified unless marked **hypothesis**.

## Symptom

- Osaio/Anticore webcam (`WS03_A10S14A5`, MAC `a0:ca:4a:01:d2:75`, region `eu`,
  stream name `Ingresso`) sometimes drops the stream; the camera LED blinks as if
  it were reconnecting.
- On the live deployment it is currently **permanently broken**, not intermittent.

## Live environment

- BombeCam runs as a Home Assistant add-on on `192.168.1.12` (HA OS).
- SSH: `hassio@192.168.1.12`, password `admin`, docker needs `sudo docker`.
- Expect wrapper that works (do not pass untrusted quoting into it):
  `/private/var/folders/q1/_gc3lk4n0zjg71skg34myv2w0000gn/T/opencode/hass_ssh.exp "<command>"`
  Usage: `expect /path/hass_ssh.exp "sudo docker ps"`
- Containers: `bombecam-gateway`, `bombecam-mediamtx`, `bombecam-firewall`,
  `homeassistant`, `app_core_mosquitto`. Host networking.

## Evidence collected (facts, not guesses)

1. `sudo docker logs bombecam-gateway --since 24h | grep -cE 'SdpAnswer|answer OK|track '`
   → **0**. The camera's SDP answer has never arrived in 24 h; no media track has
   ever opened.
2. Every attempt dies identically: `offer sent` → 60 s of silence → `stream ended:
   video stream stalled (no packets)`. Recovery budget 3, then `[LOCKOUT]` with
   cooldowns 30 s / 1 m / 2 m, then resume and die again 60 s later.
3. A full clean cycle window (`--since 2026-11-30T22:12:00Z --until 2026-11-30T22:13:10Z`)
   shows inbound WS traffic consisting ONLY of:
   - ACKs of the gateway's own outbound commands (`service.SdpOffer`,
     `service.IceCandidate`, `service.Switch` with `data=<nil>` — the `...` suffix
     is readLoop's truncation marker for methods containing "Sdp", not data),
   - camera attribute pushes `atr.get data=map[IrLedMode:1 LedOnOff:1 MotionDetectSW:1 SoundDetectSW:1]`.
   **No inbound message from the camera toward the gateway at all**: no
   `SdpAnswer`, no camera `IceCandidate`, no `ice`/`pc`/`track` log lines. The
   pion `pc` never leaves `HaveLocalOffer`.
4. Firewall state (`/var/lib/bombecam-net/state.json` in `bombecam-firewall`):
   ```json
   {"block_cloud_video": true, "region": "eu",
    "cameras": ["a0:ca:4a:01:d2:75"], "config_saved": true,
    "status": "RULES_LOADED_ENFORCEMENT_UNVERIFIED",
    "ruleset_hash": "7b82f6c8...", "last_transition": "2026-11-26T21:57:57Z",
    "enforcement_point": "nftables"}
   ```
   No `block_stream_setup` key → the `stream_setup` allow rule is present.
5. Control path is healthy in both directions: the camera answers `service.Switch`
   every 20 s and pushes attributes; new SessionIds are minted per attempt
   (e.g. `eul7q3q4w2r6l0q7:6b1:ODU1NDU4ODY`).

## Code map (repo `/Users/damiano/Development/BombeCam`)

- `cmd/bombecam-gateway/stream_manager.go`
  - `streamOnce`: `c.VideoCall(dev.UUID)` → `bridge.Connect(c.WsURL, APIToken, UID, phoneCode)`
    → `bridge.NewViewer(...)` → `sig.SetOnMsg(v.OnMessage)` (line ~1590) →
    `SetStreamActive`. Retry ladder `videoCallRetry=3s`, `videoCallRetry2=5s`, then re-login.
  - Recovery budget lives here (`budget 3`, `[LOCKOUT]`, `Unlock` resets it).
  - **No end-call / hangup is sent on teardown.** `cloud.go` has no such API.
- `pkg/bridge/cloud.go:341`:
  ```go
  type VideoCall struct {
      SessionID  string `json:"session_id"`
      Expired    int64  `json:"expired"`
      DeviceICEs []ICE  `json:"device_ices"`
      UserICEs   []ICE  `json:"user_ices"`
  }
  ```
  The e2e mock of `POST /v2/webrtcsession/user/videocall` also returns
  `"token": "mock-videocall-tok-1"` (`tests/e2e/harness.go:515-521`) which this
  struct does not decode.
- `pkg/bridge/signaling.go`: `readLoop` order = `answerCmdLocked` → `[ws recv]` log →
  `deliverAttributesLocked` → `cb(m.Method, m.Data)` (i.e. `Viewer.OnMessage`).
  WS `wss://ali-wss-eu.osaio.net/ws`, reconnect backoff 1 s→10 s.
- `pkg/bridge/media.go`:
  - `OnMessage` returns immediately when `data == nil` — any method shape that
    arrives with nil `Data` is silently ignored.
  - SDP answer handler requires `method` in {`response.SdpAnswer`, `event.SdpAnswer`},
    `SignalingStateHaveLocalOffer`, non-empty `WebrtcSdp`, then
    `decodeAnswer` → `SetRemoteDescription` → drain `pendingICE` → `cmdSwitch`.
  - Foreign-session filter (`SessionId != v.vc.SessionID`) rejects answers for a
    different session and prints `noteForeignSession` / "the Osaio app is watching…".
  - `sendOffer` params: `Action:2 CodecMode:1 DtlsWaitTime:5000 EnableMic:false
    EnableSpeaker:false Quality:1 TrickleICE:false`.
- `pkg/bridge/compactsdp.go`: `encodeOffer` / `decodeAnswer` for the compact
  Osaio `WebrtcSdp` format.
- `pkg/policy/policy.go`: EU region → `ControlHosts = [mqtts-eu.osaio.net,
  mqtts01-eu.osaio.net]:8883`, `StreamSetupHost = wss-eu.osaio.net:443`.
  Per-camera cap `CapBytesPerSecond = 4096`, `CapBurstBytes = 8192`, shared across
  control + stream setup + DNS + NTP. `Options.BlockStreamSetup` removes the
  `stream_setup` allow rule (currently NOT set).
- `pkg/netstack/ntp_server.go`: NTP responder exists to defeat the camera's
  ~180 s firmware watchdog. Started only by `bombecam-net ntp`; **`bombecam-net
  daemon` (the `bombecam-firewall` entrypoint) does not start it.**
- `pkg/renderer/nftables`: camera UDP/123 is allowed but goes into the shared
  4 KB/s `capped` chain.

## Hypotheses — ranked

**H1 (leading). Camera wedged in a "session busy" state.** Every `VideoCall`
mints a new session and nothing ever tears one down; the camera likely keeps a
single live-viewer slot. After enough dead sessions it accepts new intros but
never answers them. Requires a camera power-cycle to test:
- Power-cycle the camera, then immediately watch
  `sudo docker logs -f bombecam-gateway | grep -E 'SdpAnswer|track |offer sent|port 0'`.
- If the answer arrives right after a reboot and then stops again after N hours,
  H1 is confirmed and the fix is an explicit session close/end-call on teardown.

**H2. Firewall cap starves the answer.** The SDP answer (compact SDP + many TURN
relay candidates) bursts well past `CapBurstBytes = 8192`; the shared 4 KB/s
bucket spanning control + DNS + NTP + stream setup may shed it. Test counters in
the firewall container (`nft -v list ruleset`, look at `capped` counters) and try
`block_cloud_video: false` for 5 minutes — if the answer appears with the cap off,
H2 is the cause.

**H3. Silent nil-data drop.** If the camera delivers the answer in a shape whose
`data` decodes to nil (or a nested `Data` wrapper), `OnMessage`'s first line drops
it without a trace. Cheap instrumented test: log every inbound `method` at
`readLoop` (already done, `[ws recv]`) — evidence says **no** such method arrives
at all, so H3 only matters once H1/H2 are excluded and inbound frames exist.
*Caveat:* `readLoop` logs before invoking `OnMessage`, so H3 is only compatible
with an inbound `SdpAnswer` line that appears in the log and produces no `track`
line. That combination has not been observed; keep looking for it when testing.

**H4. Missing `token` from the videocall response.** The response token may be
required for the camera/stream-setup to accept the intro. Check a live response:
`sudo docker logs bombecam-gateway | grep -i videocall` around an attempt, or add
temporary logging of the raw `VideoCall` JSON.

## Debugging rules learned

- `docker logs --since` without a trailing `Z` is parsed as host-local time and
  returns the wrong window. Always use RFC3339 with `Z`.
- Full-log greps over the WS-firehose hang for >90 s; always bound with
  `--since`/`--until` and keep the output small (`grep -c`, `tail`).
- Never background an `expect`/ssh command: it stalls on the password prompt and
  returns `Shell.NotFoundError`. Run bounded commands in the foreground.

## Suggested next actions (in order)

1. Power-cycle the camera and watch one attempt with the bounded grep above.
   Record whether `SdpAnswer` appears within 30 s.
2. If not, disable `block_cloud_video` for 5 minutes and repeat. Compare.
3. Whichever path yields an answer, implement the matching fix:
   - H1 → add an explicit end-call/close on `Viewer.Close()` (needs the real
     Osaio API endpoint; the e2e harness is the place to model it).
   - H2 → exempt `stream_setup` traffic from the shared cap, or raise
     `CapBurstBytes` for the answer burst.
   - H3 → never drop nil-data messages silently; log method + reason.
   - H4 → decode `token` in `VideoCall` and thread it through the offer if the
     real API returns it.
4. Also consider starting the NTP responder from `bombecam-net daemon` so the
   camera's 180 s watchdog has a clock source in the add-on deployment.
