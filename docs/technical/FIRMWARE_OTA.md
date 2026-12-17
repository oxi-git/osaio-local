# Firmware updates: what the Osaio app asks for, and what it sends

Status: **read out of the app, not exercised end to end.** Everything below comes
from decompiling `com.afar.osaio` 4.9.0 (versionCode 716). The version check and
its host were confirmed against the live server; the upgrade command was not sent
to a camera, and no firmware file was downloaded.

## Short version

- The phone never downloads firmware. It asks the cloud *which* version exists,
  then hands the camera either a `url` or an object `key`. Whoever receives it
  fetches the binary.
- Version check: `GET {web}/v2/version/hard?model=<model>&uuid=<deviceId>`.
- Update start: WebSocket `service.StartOTA`, two different payload shapes.
- Progress: polling attribute `OTAStatus` every 5 s.

## Version check

`GET version/hard?model=<model>&uuid=<deviceId>`, signed like every other cloud
call (the app's middleware calls it `requestGetSecret`, `signType "2"`,
host tag `web_baseurl`, `v2`).

Declared three times in the app, which is how it was found:

| Where | Signature |
|---|---|
| `com.nooie.sdk.api.network.setting.SettingModule` (line 35) | `@GET("version/hard") getHardVersion(@Query("model"), @Query("uuid"))` |
| `com.yrcx.yripc.repository.ApiRequest.getHardVersion` | sends `model` only |
| `com.yrcx.xplayer.ui.repository.YRPlatformApi.queryDeviceUpgradeInfo` (line 767) | sends `model` only |

The Java bean `AppVersionResult` maps `type`, `model`, `version_code`,
`currentVersionCode`, `key`, `md5`, `log`. The setting kit (React Native,
`assets/YRCameraSettingKit_v5.9.14.zip`, bundle `YRCameraSettingKit.android.jsbundle`)
reads two more fields straight off the same reply: **`url`** and **`expired`**.
It also calls the endpoint with both `model` and `uuid`.

So the reply object is (values illustrative; which fields are populated depends
on the device):

```json
{
  "code": 1000,
  "data": {
    "type": "...", "model": "WS03",
    "version_code": "1.2.3.4",
    "currentVersionCode": "...",
    "key": "firmware/<...>.bin",
    "md5": "...",
    "log": "release notes",
    "url": "https://.../firmware.bin",
    "expired": 0
  }
}
```

The app sends whichever of `url` and `key` the branch below picks; it never
builds one from the other.

A `code` other than 1000 means no usable reply. `1258` (`暂无可更新版本包`, "no
updatable version package") is the common one: the model (or the device, when
`uuid` is sent) has no published update, so the app shows no upgrade prompt.
`GetFirmwareInfo` reports it as `no package published for model ...`; a package
with `url` or `key` only comes back for models that have an update.

## Starting the update

The command goes over the existing YRCX WebSocket, not HTTP. The setting kit
builds the payload from the version reply:

```js
var t=Y.url, n=Y.version_code, o=Y.md5, s=Y.expired, l=Y.key, c=Y.model, p={};
u ? p={Url:t, version:n, CheckSum:o, Expired:s}
  : (p = 2===f ? {key:l, version_code:n, model:c, md5:o}
               : {key:l, version_code:n, model:c},
     setInterval(function(){ return fetchMultiAttr(['OTAStatus']) }, 5000));
wsservice('StartOTA', p)
```

- `u` is `deviceInfo.online_type`, `f` is `model_type`. With `online_type` set,
  the app sends the URL form; otherwise the key form (with `md5` only when
  `model_type === 2`), and starts polling `OTAStatus`.
- Command name in the app is `StartOTA`; the WS method map in the same bundle
  turns it into **`service.StartOTA`** (`WSMETHOD.STARTOTA`). Method names are
  `"service."+cmd` / `"response."+cmd`, the same convention as
  `service.SDCardFormat` already documented in [SDCARD_P2P_PLAN.md](SDCARD_P2P_PLAN.md).
- `StartOTA` is in the app's supported service list
  (`com.yrcx.yripc.middleservice.helper.YRIPCHelper`, `serviceCmdList`, line 92)
  with method list `["set"]`.
- The phone refuses to start below 20 % battery (`BatteryPercentage < 20`).
- Progress: `OTAStatus` is polled every 5 s. `UpdateStatus` 1 and 2 mean "in
  progress" (the Java player also uses this to hide the upgrade prompt),
  3 means success (the kit writes `FirmwareVer`, refetches the version and pops
  the settings view), 4 and 5 are handled separately.

On the receiving side, `com.yrcx.yripc.greendao.processor.DeviceCmdApi.firmwareUpgrade`
parses exactly these fields (`key`, `model`, `version_code`, `md5`) and picks a
native call by device `cmdType`: 1 → `upgrade`, 2/6/8/9/10 → `camUpgrade`,
3 → `hubUpgrade`. Those end in
`DeviceCmdService.camUpgrade(...)` → `NooieNative.nativeCamUpgrade(uuid, model,
version, pkt, md5, listener)`, where the server's `key` is passed as `pkt`. No
Java code builds a firmware URL or writes a file: the native layer (or the
camera) does the transfer. `libthingcamera.so` is not in this APK, so that part
cannot be read here.

## Hosts and signing

The base host is not compiled in. The login reply carries it: `web` becomes
`web_baseurl`, `s3` becomes `s3_baseurl` (both get a trailing `/`), and
`UserCompatible` also derives a v3 variant. `version/hard` and
`device/upgrade-status` use `web_baseurl`; `s3_baseurl` is only used for
presigned file URLs (`fileget_presignurl`, playback segments, event files).

Probed live: `https://app-osaio.nooie.cn/v2/version/hard?model=WS03` answers
HTTP 200 with `code 1003` and names the headers it wants —
`TokenHeader.Uid`, `.Appid`, `.Timestamp`, `.ApiToken`, `.Sign`. Without the
`/v2` prefix the same path is 404, so the vendor's production web base for these
accounts is `https://app-osaio.nooie.cn/v2`. BombeCam reaches the same API
through its own regional web host (`app-eu.osaio.net`, header
`BaseUrlName: web`), so the equivalent call for an account on that host is
`https://app-eu.osaio.net/v2/version/hard`.

Sign-in and regional bootstrap (`account/get-baseurl`, `server/baseurls`) live on
a different host and were not reachable from the production web base.

## Related endpoints, for completeness

| Path | Used for |
|---|---|
| `device/upgrade-status?uuid=` | returns only `{type int}`; read before prompting |
| `device/upgrade?uuid=&type=` | starts a Dana-device update (no URL/key in the reply) |
| `device/dana-inquire?uuid=&version=`, `device/dana-version?model=` | Dana version lookup, reply `{type, model, vcode, log}` |
| `version/gateway-child?gateway=&child=` | gateway + child version pair |
| `version/soft`, `version/up-num` | the app's own APK update (`YRUpgradeManager`) |

## Asking for the file from BombeCam

The version check is implemented: `Cloud.GetFirmwareInfo(model, deviceID)` in
`pkg/bridge/firmware.go` does the signed GET and returns the reply, and
`cmd/bombecam-fwinfo` wraps it:

```sh
bombecam-fwinfo -list                                    # uuid, name, model
bombecam-fwinfo -model WS03_A10S14A5 -uuid <id> -out fw.bin
```

It signs in with the account (`-account`/`-password` or `OSAIO_ACCOUNT` /
`OSAIO_PASSWORD`), prints version, md5, log, url and key, and — only when the
reply carries a `url` — downloads it beside the target and renames it into place
only if the `md5` matches. A reply that carries only `key` cannot be turned into
a download here, because the app never builds one either. The server key and app
ID come from the same sources as the gateway (`-server-key-file`,
`BOMBECAM_SERVER_KEY`, `BOMBECAM_APP_ID`, ...).

Sending `service.StartOTA` is not implemented and should not be until someone
can test it on a camera with a known-good image. The socket already sends
`service.SDCardFormat` and can correlate a reply (`Signaling.QueryCommand`,
`pkg/bridge/signaling.go`); that is the shape a first version would take.
Everything the app does around the command — battery below 20 %, polling
`OTAStatus`, `expired` — is client-side only, and a wrong `key`, `md5` or model
is the one mistake that can brick a camera.

## Unknowns

- Whether `url` is a plain CDN link or a signed, short-lived one. `expired`
  suggests the latter, but no sample reply was captured.
- Whether `key` is an S3 object key under `s3_baseurl` or a vendor-internal
  reference resolved server-side. The app never builds a URL from it.
- What `cmdType` 8/9/10 are, and whether a WS03 takes the `camUpgrade` path.
- Whether the camera validates `md5` itself, and what it reports while
  downloading (`OTAStatus` values beyond 1–5 were not mapped).

## Evidence and how to reproduce

APK `com.afar.osaio` 4.9.0 (716), sha256 `e015dc96…`, JADX 1.5.1, `-r -j 8` per
`classesN.dex`. The interesting classes are in `classes6.dex` (Nooie SDK),
`classes16.dex` (xplayer) and `classes17.dex` (yripc). The OTA UI is not in the
dex at all: it ships as `assets/YRCameraSettingKit_v5.9.14.zip`, a React Native
bundle that can be unzipped and searched as text.
