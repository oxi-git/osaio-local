package bridge

import (
	"errors"
	"fmt"
	"net/url"
)

// FirmwareInfo is the part of a version/hard reply the update paths use.
// URL is what an online-type device is given, Key what the others are given;
// a reply normally fills one of them. Expired is passed through untouched
// because the vendor does not promise a type: the app treats it as opaque.
type FirmwareInfo struct {
	Type               string
	Model              string
	VersionCode        string
	CurrentVersionCode string
	Key                string
	MD5                string
	Log                string
	URL                string
	Expired            any
}

// GetFirmwareInfo asks the vendor cloud which firmware a model should run.
// deviceID may be empty; the Osaio app sends both model and uuid.
//
// The reply names the firmware but does not contain it: the camera downloads
// the file from URL or Key. See docs/technical/FIRMWARE_OTA.md.
func (c *Cloud) GetFirmwareInfo(model, deviceID string) (*FirmwareInfo, error) {
	if model == "" {
		return nil, errors.New("firmware: model is required")
	}
	h, err := c.h2()
	if err != nil {
		return nil, err
	}
	q := url.Values{"model": {model}}
	if deviceID != "" {
		q.Set("uuid", deviceID)
	}
	j, err := c.do("GET", c.Web+"/v2/version/hard?"+q.Encode(), h, nil)
	if err != nil {
		return nil, err
	}
	if code, _ := j["code"].(float64); code != 1000 {
		// 1258 is the vendor's "暂无可更新版本包": the model exists but no
		// firmware package is published for it, so the app offers no update.
		if code == 1258 {
			return nil, fmt.Errorf("firmware: no package published for model %q (vendor code 1258, no update available)", model)
		}
		return nil, fmt.Errorf("firmware: vendor code=%v msg=%v", j["code"], j["msg"])
	}
	data, _ := j["data"].(map[string]any)
	if data == nil {
		return nil, fmt.Errorf("%w: version/hard had no data", ErrUpstreamMalformedData)
	}
	str := func(k string) string { s, _ := data[k].(string); return s }
	return &FirmwareInfo{
		Type:               str("type"),
		Model:              str("model"),
		VersionCode:        str("version_code"),
		CurrentVersionCode: str("currentVersionCode"),
		Key:                str("key"),
		MD5:                str("md5"),
		Log:                str("log"),
		URL:                str("url"),
		Expired:            data["expired"],
	}, nil
}
