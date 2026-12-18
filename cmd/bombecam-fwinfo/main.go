// Command bombecam-fwinfo asks the Osaio cloud which firmware a camera model
// should run, and optionally downloads it.
//
// The app never downloads firmware itself: it shows the camera a url (online
// devices) or an object key (the others) in service.StartOTA. This command
// stops one step earlier and only fetches the reply, so the file can be
// inspected before anyone points a camera at it. See
// docs/technical/FIRMWARE_OTA.md.
package main

import (
	"crypto/md5"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oxi-git/osaio-local/pkg/bridge"
	"github.com/oxi-git/osaio-local/pkg/serverkey"
)

func main() {
	account := flag.String("account", getenv("OSAIO_ACCOUNT"), "Osaio account (email or phone)")
	password := flag.String("password", getenv("OSAIO_PASSWORD"), "Osaio password (prefer OSAIO_PASSWORD)")
	model := flag.String("model", "", "camera model to ask about, e.g. WS03_A10S14A5")
	uuid := flag.String("uuid", "", "device id to send along with the model (optional)")
	list := flag.Bool("list", false, "list cameras (uuid, name, model) and exit")
	out := flag.String("out", "", "download the firmware to this file, verifying md5 when the reply carries one")
	country := flag.String("country", "IT", "country code sent to the cloud")
	phoneCode := flag.String("phone-code", "+39", "phone code sent to the cloud")
	web := flag.String("web", "", "override the web base URL (default: the client's regional host)")
	keyFile := flag.String("server-key-file", "", "file holding the Osaio server key (or BOMBECAM_SERVER_KEY)")
	keyValue := flag.String("server-key", "", "the Osaio server key itself (overrides the file and the environment)")
	appID := flag.String("app-id", "", "the Osaio app ID itself (overrides BOMBECAM_APP_ID)")
	appIDFile := flag.String("app-id-file", "", "file holding the Osaio app ID (or BOMBECAM_APP_ID_FILE)")
	flag.Parse()

	// AppID reads the environment when no store is installed, so the flags
	// map onto the same two sources the gateway uses.
	if *appID != "" {
		os.Setenv(bridge.EnvAppID, *appID)
	}
	if *appIDFile != "" {
		os.Setenv(bridge.EnvAppIDFile, *appIDFile)
	}

	if *account == "" || *password == "" {
		fail("an account and a password are required (flags or OSAIO_ACCOUNT/OSAIO_PASSWORD)")
	}
	if !*list && *model == "" {
		fail("-model is required (use -list to see the models)")
	}

	keys := serverkey.Load(serverkey.Options{FlagFile: *keyFile, BuiltIn: serverkey.LatestKnown})
	var keySource serverkey.Provider = keys
	if *keyValue != "" {
		keySource = serverkey.Static(*keyValue)
	}
	c := bridge.NewCloud(*country, *phoneCode, keySource)
	if *web != "" {
		c.Web = *web
	}
	// The regional base URL is optional: the default host works for the
	// accounts it serves, and GetBaseURL reports and continues when it cannot
	// be fetched.
	c.GetBaseURL(*account)
	if err := c.Login(*account, *password); err != nil {
		fail("sign-in: %v", err)
	}

	if *list {
		devices, err := c.DeviceList()
		if err != nil {
			fail("device list: %v", err)
		}
		for _, d := range devices {
			fmt.Printf("%s\t%s\t%s\n", d.UUID, d.Name, d.Type)
		}
		return
	}

	fw, err := c.GetFirmwareInfo(*model, *uuid)
	if err != nil {
		fail("version/hard: %v", err)
	}
	fmt.Printf("model:     %s\n", fw.Model)
	fmt.Printf("available: %s\n", fw.VersionCode)
	if fw.CurrentVersionCode != "" {
		fmt.Printf("current:   %s\n", fw.CurrentVersionCode)
	}
	if fw.MD5 != "" {
		fmt.Printf("md5:       %s\n", fw.MD5)
	}
	if fw.Expired != nil {
		fmt.Printf("expired:   %v\n", fw.Expired)
	}
	if fw.Log != "" {
		fmt.Printf("log:       %s\n", fw.Log)
	}
	if fw.URL != "" {
		fmt.Printf("url:       %s\n", fw.URL)
	}
	if fw.Key != "" {
		fmt.Printf("key:       %s\n", fw.Key)
	}

	if *out == "" {
		return
	}
	if fw.URL == "" {
		fail("the reply carries no url (only key %q): the camera resolves that server-side, so there is nothing to download here", fw.Key)
	}
	n, err := download(fw.URL, *out, fw.MD5)
	if err != nil {
		fail("download: %v", err)
	}
	fmt.Printf("downloaded %d bytes to %s\n", n, *out)
}

// download fetches url into path and checks wantMD5 when it is set. The file
// is written beside the target and renamed only after the checksum matches,
// so an interrupted or mismatched download leaves nothing half-written.
func download(rawURL, path, wantMD5 string) (int64, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "BombeCam-fwinfo")
	client := &http.Client{Timeout: 30 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".fwinfo-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())

	h := md5.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), resp.Body)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return 0, err
	}
	if wantMD5 != "" {
		got := hex.EncodeToString(h.Sum(nil))
		if !strings.EqualFold(got, wantMD5) {
			return 0, fmt.Errorf("md5 %s does not match the reply's %s", got, wantMD5)
		}
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return 0, err
	}
	return n, nil
}

func getenv(k string) string { return os.Getenv(k) }

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "bombecam-fwinfo: "+format+"\n", args...)
	os.Exit(1)
}
