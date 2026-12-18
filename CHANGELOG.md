# Changelog

## 1.3.11 — 2026-12-18

**Add-on: upgrading from BombeCam**
- The add-on adopts a saved profile left in `/share/osaio-local-migrate` on start, so the move from the old **BombeCam** add-on does not need a hand copy into `/data`. It runs only when the new `/data` has no profile, needs `profile.enc` and `profile.key` together, and moves what it used to `adopted/` so a restart does not repeat it. The add-on now maps `share:rw` for this.
- The upgrade note no longer says the old add-on's `/data` survives. The Supervisor keys `/data` on the slug and deletes it with the add-on, so removing **BombeCam** loses the profile, its key, the operator tokens and the firewall's saved cameras unless they are copied across first. `docs/technical/UPGRADING_FROM_BOMBECAM.md` has the exact steps, and the add-on's own documentation says the same.

## 1.3.10 — 2026-12-18

**Rename: the source tree follows Osaio Local**
- The Go module is now `github.com/oxi-git/osaio-local`, with every import updated, so the source and the repository it lives in agree again. Nothing visible changes: the executables, the `BOMBECAM_*` environment variables, the state directories and the `bombecam` nftables tables keep their names, so existing installs and router scripts keep working.
- Every link to the project points at `github.com/oxi-git/osaio-local`; the old `Fever-r/osaio-local` address was never a live repository. The Docker image references name `ghcr.io/oxi-git/osaio-local-gateway`, which is what the release workflow publishes, so `docker compose pull` finds the image instead of a "denied" error.
- The key-watch workflow derives the image owner from the repository instead of naming it, so it keeps tracking the upstream gateway after a move.

**Web UI**
- The Firewall tab calls the local daemon "the local firewall" and "This computer" instead of showing its internal service name, so the tab matches the product name. The service itself is unchanged, and so is the name you type on a Linux machine.
- The two tests that need FFmpeg skip with "ffmpeg not installed" when it is absent, like every other FFmpeg-dependent test in the package, instead of failing the suite on a machine that does not have it.

**Add-on / camera firewall**
- The router script accepts the window verb however the SSH client delivers it: `windowclose`, `window close` or `window  close`. Osaio Local now sends the one-word form, because a command string with a space in it does not survive every SSH client; the spaced form is kept for anything that already sends it.
- The router script only reports vendor hardware accelerators and loads the two modules its own cap needs (`xt_mark`, `xt_hashlimit`) when a firmware lacks them. Reporting `xt_hashlimit` as acceleration was wrong: with it loaded the kernel's own forwarder stands aside and every packet passes the cap, so that router is slower, not leakier.
- The router script has one acceleration check instead of two, and its "Block cloud video" text no longer names the old product.
- The router test now asks the key to close the window with `windowclose` instead of `windowclosed`, a verb the script never accepted. The script and the gateway were already correct; the test was sending the closed state where the close verb belongs, and had failed on every run since the one-word form went in.

## 1.3.9 — 2026-12-18

**Rename: BombeCam is now Osaio Local**
- The project is called **Osaio Local** on every surface you see: README, the Home Assistant add-on (**Osaio Local**, slug `osaio_local`), the Home Assistant integration (folder and domain `custom_components/osaio_local`) and the published images (`ghcr.io/oxi-git/osaio-local-addon`, `ghcr.io/<owner>/osaio-local-gateway`). The integration is the product now: the README opens with the two buttons that add this repository to the add-on store and start the integration's sign-in, the same way other Home Assistant integrations are installed.
- **Upgrading from BombeCam.** The add-on has a new slug, so the Supervisor sees a new add-on with its own `/data`. The Supervisor keys `/data` on the slug, so removing **BombeCam** deletes `/data/bombecam` with it: the saved Osaio profile (`profile.enc`), its key (`profile.key`), the operator tokens and the local firewall's saved cameras. Back up first, or copy that folder out, and restore it into the new add-on. `docs/technical/UPGRADING_FROM_BOMBECAM.md` has the exact steps. Recordings under `/recordings` and the integration in `custom_components/osaio_local` are unaffected. Once the profile is carried over, cameras and the sign-in are unchanged; the add-on removes the old `custom_components/bombecam` folder itself when it was the one that installed it, and a manual or HACS copy is yours to delete.
- What did not change: the executables (`bombecam-gateway`, `bombecam-net`, `bombecam.exe`), the `BOMBECAM_*` environment variables, the state directories, the `bombecam` nftables tables and the local build tag `bombecam-gateway:local`. A router set up with an older script keeps working with the new gateway and vice versa.
- Integration version `0.5.0`.

**Gateway**
- Video now plays from cameras that mark keyframes differently from the WS03: the P5 (`GP5_T6S8A3`) is recognised directly, and for other unfamiliar cameras keyframes are recognised from the video itself instead of being treated as P-slices. If no keyframe arrives within 10 seconds, the log names what the camera sent.
- Pan/tilt: when the stop at the end of a move fails to reach the camera, the log now says so and warns that the camera may still be moving, instead of dropping the error.
- Shutdown: the router sync and stream-name loops now stop with the gateway instead of outliving the streams they work on. Home Assistant MQTT commands are handled at most 32 at a time; extra messages during a flood are dropped and logged.
- `bombecam-net daemon --ntp-responder` (`BOMBECAM_NTP_RESPONDER=1`) also answers the cameras' NTP requests, so a camera network with no other time source can still sync. Off by default, because it wants port 123. A port already in use is logged and the daemon keeps filtering.
- `docs/linux-router.md`: what that flag is for and what `--gateway-ip` means to it.

**Docs**
- README: how an automation or a `rest_command` moves a camera from Home Assistant over `POST /api/v1/cameras/{id}/ptz` with an API token, next to the integration that already offers the same buttons. The API is plain HTTP on the LAN, so the recipe says to keep port 8654 off the internet.
- README: "Extra hostnames" gained the environment variable's name. `BOMBECAM_ALLOWED_HOSTS` is the only way to set it (the add-on option feeds it); there is no `-allowed-hosts` flag.

## 1.3.8 — 2026-12-17

**Tests**
- The end-to-end router tests let a router update take as long as it really can. The harness used a 5-second timeout for every request, so on a slow CI runner connecting or toggling a camera sometimes timed out mid-SSH and failed the run; privacy changes now wait up to 90 seconds, the same bound the gateway itself uses. 1.3.7's behaviour is unchanged.

## 1.3.7 — 2026-12-17

**Add-on / camera firewall**
- The cloud video path now closes itself once a stream starts. The camera still reaches the Osaio servers long enough to be initialised — the setup, ingress and API endpoints, plus the media server, accept traffic in a timed window the kernel enforces — and the window closes the moment local media is confirmed, so the feed no longer keeps leaving for the internet while you watch it on the LAN. If BombeCam never confirms the stream (or stops while the window is open), the kernel's 120-second timeout closes it anyway; a stopped add-on cannot leave the path open. Controls, DNS and time sync are unaffected and stay allowed.
- The window is a new add-on/gateway setting, on by default. Routers set up with `--no-bootstrap-window` keep the older standing allowlist.
- Router script 1.2.0: the same timed window for the router backend, driven by the new `window close` gate verb, so a router refuses the camera's video path just as soon as the add-on does.

## 1.3.6 — 2026-12-07

**Add-on / camera firewall**
- New option **Route the camera network to the LAN** (`host_lan_forwarding`, default off) for a Home Assistant OS box that routes a separate camera network: the add-on now renders, inside its own nftables transaction, the rules that let the camera network reach and be reached from the home LAN (the host's default-deny forward policy no longer blackholes it) and masquerades it out the default route. Cameras keep the Osaio-only internet access they get from the firewall; nothing else on the camera network gains a way out. The interface facing the camera network is detected from `camera_subnet`, and IPv4 forwarding is enabled automatically. The rules are re-applied on every add-on start, so they survive reboots. Requires `camera_subnet` to be set.

## 1.3.5 — 2026-12-04

**Add-on**
- Camera firewall: when `local_firewall` is on but `camera_mac` is empty, the add-on now starts bombecam-net with the camera list persisted in `/data/bombecam-net/state.json` instead of silently leaving the firewall off; it only skips when no saved cameras exist. Documented in the add-on documentation.

**Gateway**
- Talk audio: the browser-to-camera voice path now encodes AAC at 48k and applies a 2x gain before encoding, so the camera speaker output is more clearly audible.

**Web UI**
- The settings toggles (night vision, status light, motion and sound detection) keep the last highlighted state when a readback fails or comes back empty, and the readback now refreshes every 10 seconds while the page is visible, so the active segment no longer looks unselected.

## 1.3.4 — 2026-12-04

**Gateway**
- New `GET /api/v1/recordings/summary` endpoint: recordings grouped by camera and hour, with segment counts, total size and per-segment metadata. Recording downloads still go through `/api/v1/recordings/download`.

**Web UI**
- The Recordings tab now groups segments by camera and hour: one card per camera, collapsible hourly groups with segment count and total size, and a per-hour Play button that plays the hour as a continuous inline playlist. Individual segments can be played or downloaded from the expanded list.

## 1.3.3 — 2026-12-04

**Add-on**
- The add-on documentation page was rewritten as a store page: what BombeCam is, what it does with your Osaio account and cameras, requirements, installation, configuration, the cloud-video firewall, troubleshooting and support links — replacing the previous internal-style document.

## 1.3.2 — 2026-12-04

**Add-on**
- The add-on ships an icon and a clearer description in the add-on catalogue: it says in one line what the add-on does (Osaio cameras in Home Assistant: local streaming and recording, with the integration installed automatically) instead of the old internal wording. No functional change.

## 1.3.1 — 2026-12-04

**Release fix**
- The v1.3.0 tag was cut before the release tool could verify it against the source version, and the add-on image build missed the `custom_components` tree it copies into itself. No functional change; the Home Assistant integration auto-install works from 1.3.1.

## 1.3.0 — 2026-12-04

**Add-on**
- **The add-on now installs the Home Assistant integration itself.** The BombeCam custom integration (camera, PTZ, night vision, recording sensor) is part of this repository and ships inside the add-on image. On every start the integration is copied into `/config/custom_components/bombecam`, so installing the add-on is all that Home Assistant needs; restart Home Assistant to (re)load it. A copy already present in `custom_components` that the add-on did not install (for example via HACS) is left untouched, and the new **Install the Home Assistant integration** option turns the copy off. The add-on asks for `config: rw` for this; nothing else is widened.
- The integration's documentation and issue tracker now point at this repository.

**Repository**
- The integration's source and tests moved into this repository from `oxi-git/ha-bombecam`; the suite runs here (`pytest`, `tests/ha/`) and the HA validation workflow (hassfest, HACS, pytest) runs on pushes and pull requests here.

## 1.2.6 — 2026-12-01

**Gateway**
- **The log now says why Osaio refused the sign-in.** The page has always shown one combined message, because from the outside a wrong password, an outdated server key and an unknown account all look the same. The vendor's own answer — the login code and message, or the HTTP status — was thrown away, so a rejection could not be diagnosed from the add-on at all. It is now printed next to it: `[session] Osaio refused the login: ... code=1002 msg=...`. The page message is unchanged.

## 1.2.5 — 2026-12-01

**Gateway**
- **The start-up no longer gives up silently when the country option is empty.** 1.2.4 taught the add-on to drop a value that is not a calling code before starting the gateway, so an installation configured with `eu` reached the gateway with no country at all. Both start-up paths treated a missing country as a reason to return without trying the sign-in and without saying anything, which left the log ending at `successfully loaded profile` and the page reporting a rejected sign-in. The country is now resolved once, at start-up: a valid calling code is kept, and anything else is replaced by what the host can infer from the locale or `TZ`. It is logged either way, so a start that cannot sign in says why.

## 1.2.4 — 2026-12-01

**Gateway**
- **A region in the country option no longer stops the sign-in.** `OSAIO_COUNTRY` is the account's telephone calling code (`39`, `44`, `1`…), but the add-on described it as "Osaio region" and offered `us`/`eu`, so it sent `eu` to Osaio, which answered `Account country calling code is required` and refused the login before trying the account. The gateway now treats a value that is not a calling code as unknown and infers the country from the host locale, then from `TZ` (`Europe/Rome` gives `39`), instead of giving up. The option is now a free-text field with the right label, and `run.sh` passes it on only when it really is a calling code.

## 1.2.3 — 2026-12-01

**Gateway**
- **A saved profile with no login in it no longer blocks the configured credentials.** The gateway writes its encrypted profile on the very first start, before any account exists. On later starts it saw the file, loaded it, found no login inside, printed `no Osaio login saved; awaiting sign-in on the web page` and stopped there — so `OSAIO_EMAIL` and `OSAIO_PASSWORD` were read only on a machine that had never started before, and anyone who fixed their Osaio keys after the first start stayed signed out no matter what they put in the options. An empty profile is now treated as a first run: the gateway signs in from the configured credentials and saves the result.

## 1.2.2 — 2026-12-01

**Add-on**
- **The image carries the Osaio server key and app ID again.** The release workflow passed `OSAIO_SERVER_KEY` and `OSAIO_APP_ID` to the build, but neither secret existed in the repository, so both arrived empty, `tools/setup -ldflags` returned no flags, and the gateway shipped with no keys baked in. It then asked for them on the web page and would not sign in to Osaio until they were typed in, which is why the configuration options alone never brought the cameras up. With the secrets in place the keys are built into the binary and only the Osaio email and password are needed.

## 1.2.1 — 2026-12-01

**Add-on**
- **Reaching the gateway by name no longer answers `forbidden_host`.** The gateway rejects any `Host` header it does not recognise, as a DNS-rebinding guard, and of its own it only knows `localhost`, `127.0.0.1` and IP literals. The compose stack passed the extra names through `BOMBECAM_ALLOWED_HOSTS`; the add-on had no equivalent, so `http://bombecam.home.arpa/` was refused with `{"error":"forbidden_host"}`. The new **Extra hostnames** option feeds that variable. Names work with and without the port, IP literals keep working unlisted, and unknown names are still refused.

## 1.2.0 — 2026-12-01

**Add-on**
- **The Supervisor pulls the image instead of building it on the device.** The manifest had no `image` key, so the Supervisor compiled the Dockerfile on the HA box using only the `addon/` folder as build context. That folder has no `go.mod` and no `go.sum`, so the install died on the first `COPY` with `failed to compute cache key: "/go.sum": not found`. The add-on now names `ghcr.io/oxi-git/bombecam-addon` and the Supervisor pulls the tag matching `version` — the multi-arch image the release workflow already publishes. `addon/validate.py` fails if the key disappears, if the name carries a tag, or if it stops matching the package the workflow builds.

## 1.1.0 — 2026-12-01

**Add-on**
- **The firewall runs inside the add-on.** `bombecam-net` now ships in the add-on image and `run.sh` starts it as a child of the gateway, so Home Assistant OS no longer needs `nft -f` rules typed in over SSH, and the cameras' block survives an add-on restart because the rules stay in the kernel. It is off by default: turn on **Block cloud video here** and list the cameras as `NAME=MAC` under **Camera MAC addresses**. The add-on asks for `NET_ADMIN` and `NET_RAW`, which is what loading a ruleset and reading MAC addresses needs.
- **`lan_ip` for stream links.** Home Assistant and NVRs cannot reach the add-on's `127.0.0.1`, so the stream addresses handed out used to point at a host nobody else could open. Set the machine's LAN address and HLS, WebRTC and RTSP links use it; leave it empty and they stay on loopback, which is right for a single-machine install.
- Optional **Osaio region** and **also block stream setup** options, passed to the firewall through `BOMBECAM_REGION` and `BOMBECAM_BLOCK_STREAM_SETUP`. The firewall's saved setting is kept in `/data`, so it survives an update.
- `run.sh` now supervises the processes it starts: when one exits, the others are stopped and the child's exit status is reported to the Supervisor instead of the add-on staying half alive holding the ports.
- **Fixed: every option silently read its default.** The reader matched from the first key to the last, so with more than one option in `options.json` it captured nothing and fell back — a saved `recording_enabled: false` still started in recording mode. Each key is now read on its own.
- `addon/validate.py` checks that every binary `run.sh` starts is copied into the image and that `nftables` is installed, so the manifest and the image cannot drift apart again.

**Friendly stream names**

- **Named streams survive a slow camera and a reconnect.** A friendly path such as `test_camera` relays the camera-ID path through MediaMTX, which starts the relay only when someone reads it and closes it again once the last reader leaves. Those two windows were MediaMTX's defaults of 10 s. A camera that is still connecting, or a reader that reconnects after a short gap, now gets 60 s to start and the relay stays up for 60 s after the last reader, so an NVR or Home Assistant pane reconnects instead of failing. Existing paths are updated on the next sync; MediaMTX reports the values normalized (`1m0s`), and the sync compares against that form so it patches once rather than on every poll.

**Block cloud video**
- **Local streams start again under the block.** The camera needs two hosts outside the regional allowlist before it answers a stream request: Osaio's global ingress (`global.osaio.net`, ports 443 and 80) and its regional API host (`app-us.osaio.net` / `app-eu.osaio.net`, port 443). Both were blocked, so the camera acknowledged every stream offer on its control connection and never replied with an SDP answer — the stream then died after 60 s with "no packets" and the camera's LED blinked. They are now allowed as `stream_ingress`, `stream_ingress_http` and `stream_api` next to `stream_setup`, share the same per-camera cap, and are removed by `--block-stream-setup` like the rest of the stream-setup path.
- **Two firewall backends.** The Firewall tab now says where the rules run and shows the truth for that backend: **Router** (OpenWrt / GL.iNet over SSH, unchanged) or **This computer** (the `bombecam-net` daemon on a Linux router, for example Home Assistant OS). Switching backend applies the saved per-camera choices to it; `in_sync` is computed from the active backend instead of always from the router, so an applied local firewall no longer reads "not applied yet".
- `bombecam-net` reports `region`, `cameras` and `block_stream_setup` in `GET /api/v1/net/status` and accepts `POST /api/v1/net/config` to change the camera list, region and stream-setup choice at runtime; the configuration persists in `state.json` and wins over flags on restart.
- The gateway reaches the local daemon at `http://127.0.0.1:8653` (`BOMBECAM_LOCAL_FIREWALL_URL`, optional `BOMBECAM_LOCAL_FIREWALL_KEY`). Profiles without a backend keep using the router.
- The allowlist now supports the EU Osaio region as well as the US one: EU cameras keep their control channel (`mqtts-eu.osaio.net`, `mqtts01-eu.osaio.net`) and the stream-setup handshake (`wss-eu.osaio.net`). Choose the region under **Firewall → Osaio region** (it is no longer tied to connecting a router, because a local bombecam-net needs it too); US stays the default, and changing it reapplies the rules. A camera on the wrong region loses its app controls while blocked.
- `bombecam-net` and `bombecam-verify` take `-region us|eu` (or `BOMBECAM_REGION`); `bombecam-policy` takes `-region`; the Docker `isolation` profile reads `BOMBECAM_REGION`.

## 1.0.0 — first public release

**Gateway**
- Connects to cameras that use the Osaio app (sold by Yoton, GNCC, Wolfang, Surfola and others; developed and tested with the Yoton WS03, other models not yet verified) with an Osaio login and receives their video and sound directly over the local network (WebRTC).
- Publishes each camera through MediaMTX (downloaded and checksum-verified on first run) as RTSP, HLS and WebRTC without re-encoding. Stream addresses use a short camera name (`rtsp://<pc>:8554/front_door`) or the camera ID.
- Cameras from several Osaio logins; add, remove and rename cameras; stop and start all streams.
- Osaio logins form a pool, stored encrypted on this computer and used only to find and reach cameras. Every login is equal: there is no main login, and the first sign-in page is only a quick start that adds the first login. A login can be added, given a new password (checked with Osaio before it is saved, so a typo never interrupts a working login), or removed together with the cameras added through it.
- At start-up every saved login is restored the same way (its saved sign-in, else its saved password), and only the cameras that were added come back; other cameras a login can see stay out until you add them. A login whose password stops working only affects its own cameras. Profiles from earlier builds move their single login into the pool by themselves.
- Reconnects by itself after network drops, sleep, video-server restarts and expired sign-ins.

**Administrator sign-in**
- BombeCam has its own administrator, created on the PC at first start (or from `BOMBECAM_ADMIN_PASSWORD` for a machine used only from other devices). Other devices always sign in; the PC running BombeCam asks too if you choose so when creating it (changeable under Settings → Sign-in settings). Osaio logins no longer sign anyone in to BombeCam.
- Optional two-step sign-in with an authenticator app (QR code setup), with ten one-time recovery codes.
- **Delete all stored information** clears Osaio logins, cameras, router rules and settings but keeps the administrator's sign-in; the password changes only under Sign-in settings.
- Optional password hint, shown under "Forgot the password?" on the PC only. There is no password reset: after the recovery tips, the PC running BombeCam (and only it) offers **Shut down and delete saved data**, which starts BombeCam over from scratch. Saved data that can't be opened (lost key, damaged file) can be deleted from the first-start screen.
- Sign-in forms work with browser and password-manager autofill ("Remember password"); Osaio, router, server-key, app ID and stream password fields are marked so password managers (Bitwarden, 1Password, LastPass) leave them alone.

**Server key and app ID**
- The downloads ship with the latest known Osaio server key and Osaio app ID, so there is nothing to set up. Neither is in the source code: builds take them from `osaio-setup.txt` (written by `go run ./tools/setup`, which `build.cmd` runs the first time) or from `BOMBECAM_SERVER_KEY` and `BOMBECAM_APP_ID`, and keep them obscured in the binary rather than as plain text. A build without one of them asks for it on the web page, and sign-in waits until it is saved.
- The server key and app ID work the same way. **Settings → Server key** and **Settings → App ID** say where the value in use comes from (they never show it) and let you paste a new one if Osaio changes it. It takes effect at once, without a restart or a new BombeCam version, and sessions reconnect by themselves. **Use built-in key** and **Use built-in app ID** go back to the shipped one. See README → Server key and app ID.
- The key can also be pinned with `-server-key-file`, `BOMBECAM_SERVER_KEY` or `BOMBECAM_SERVER_KEY_FILE`, and the app ID with `-app-id-file`, `BOMBECAM_APP_ID` or `BOMBECAM_APP_ID_FILE`.

**Web page**
- Viewer with live view (zoom, sound, full screen) and controls: pan/tilt, push-to-talk, night vision, status light, spotlight, motion and sound detection. Shows whether video arrives directly over the LAN or through Osaio's relay.
- Pan/tilt and spotlight controls follow the camera's model, on the page and in Home Assistant. Recognized models: WS01–WS04, P1, P1 Pro, P5, P10, C1, C1 Pro, C2, GC2, GC3, K1, K1 Pro, GK1, GK1 Pro, GK2, GL1, GW1, GW30, GW40, T1, T1 Pro, GT1 and GT1 Pro; Osaio model codes with a hardware revision (such as `GC3_A3S11A3`) are recognized. README → Supported cameras lists them by brand.
- Cameras tab: every camera in one list with a search box, streaming status, stream-name editing, View and Remove. Osaio logins tab: each login with its state and camera count, Add its cameras, Update password and Remove. Settings (formerly Manage) keeps the server key and app ID, Stop cameras, Start with Windows, Shut down and Delete all stored information. Dialogs scroll instead of running off the screen.
- Streams & ports: every address with copy buttons, configurable ports, optional stream password, optional JPEG snapshots.
- Frigate and Home Assistant guide with ready-to-paste settings, and optional Home Assistant MQTT discovery for camera controls.

**Block cloud video**
- Per-camera switches and Block all cameras, applied on a GL.iNet (firmware 4.x) or OpenWrt 21.02+ router (fw3 or fw4) over SSH with a restricted key; the router password is used once and not stored.
- Allows Osaio control, stream setup, DNS and time sync under a 4 KB/s cap per camera and drops all other internet traffic from the camera, including IPv6.
- Connect router suggests the router the cameras are on (for example a travel router), not just this PC's default gateway, and remembers the router used last, also after Disconnect.
- Clears a camera's open connections when blocking starts (after confirmation), and reports an error if a connection outside the allowed list reappears.
- Linux router support with nftables (`bombecam-net`), a boot guard and a traffic-based verifier (`bombecam-verify`).

**Linux and Docker**
- Linux downloads for amd64, arm64 and 32-bit ARM (Raspberry Pi), and a published Docker image, `ghcr.io/fever-r/osaio-local-gateway`, for the same platforms. The image holds the program from the Linux download with the server key and app ID built in; `deploy/docker-compose.yml` runs it with MediaMTX. Each image is built and started on all four platforms before it is published. To run an image you built yourself, set `BOMBECAM_GATEWAY_IMAGE`.

**Windows**
- Single `bombecam.exe` with a tray icon, optional Start with Windows, logs in `%LOCALAPPDATA%\bombecam\logs`.
- The tray icon (and starting `bombecam.exe` again) brings an open BombeCam tab to the front instead of opening another; a new tab opens only when none is showing.
- **Shut down** on the page also closes the tab when the browser allows it.

**Security**
- Web page and API on `127.0.0.1` by default; LAN access requires an operator sign-in, with lockout after repeated wrong passwords.
- AES-256-GCM encrypted profile (DPAPI-protected key on Windows).
- MediaMTX downloads are verified against pinned SHA-256 checksums.

**Documentation**
- Technical documentation in `docs/technical`: configuration, troubleshooting, architecture, maintainers and the modularization plan, plus `DISCLAIMER.md`. The configuration and troubleshooting pages and the disclaimer ship in every download.
