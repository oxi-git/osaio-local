package bridge

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/oxi-git/osaio-local/pkg/serverkey"
)

func TestGetFirmwareInfoSendsModelAndUUID(t *testing.T) {
	var gotPath, gotModel, gotUUID, gotUID, gotToken string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotModel, gotUUID = r.URL.Query().Get("model"), r.URL.Query().Get("uuid")
		gotUID, gotToken = r.Header.Get("uid"), r.Header.Get("api-token")
		_, _ = w.Write([]byte(`{"code":1000,"data":{
			"type":"ipc","model":"WS03_A10S14A5","version_code":"2.1.0.7",
			"currentVersionCode":"2.0.9.3","key":"firmware/ws03.bin","md5":"abc123",
			"log":"fixes","url":"https://cdn.example/fw.bin","expired":0}}`))
	}))
	defer srv.Close()

	c := NewCloud("1", "phone", serverkey.Static("synthetic-test-key-0001"))
	c.Web = srv.URL
	c.UID, c.APIToken = "u1", "t1"

	fw, err := c.GetFirmwareInfo("WS03_A10S14A5", "cam-1")
	if err != nil {
		t.Fatalf("GetFirmwareInfo: %v", err)
	}
	if gotPath != "/v2/version/hard" {
		t.Errorf("path = %q", gotPath)
	}
	if gotModel != "WS03_A10S14A5" || gotUUID != "cam-1" {
		t.Errorf("params model=%q uuid=%q", gotModel, gotUUID)
	}
	if gotUID != "u1" || gotToken != "t1" {
		t.Errorf("missing session headers: uid=%q api-token=%q", gotUID, gotToken)
	}
	if fw.VersionCode != "2.1.0.7" || fw.Key != "firmware/ws03.bin" || fw.URL != "https://cdn.example/fw.bin" {
		t.Errorf("parsed %+v", fw)
	}
	if fw.MD5 != "abc123" || fw.Log != "fixes" || fw.CurrentVersionCode != "2.0.9.3" {
		t.Errorf("parsed %+v", fw)
	}
}

func TestGetFirmwareInfoOmitUUID(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"code":1000,"data":{"model":"WS03"}}`))
	}))
	defer srv.Close()

	c := NewCloud("1", "phone", serverkey.Static("synthetic-test-key-0001"))
	c.Web = srv.URL
	c.UID, c.APIToken = "u1", "t1"
	if _, err := c.GetFirmwareInfo("WS03", ""); err != nil {
		t.Fatalf("GetFirmwareInfo: %v", err)
	}
	if query != "model=WS03" {
		t.Errorf("query = %q, want only model", query)
	}
}

func TestGetFirmwareInfoRejectsVendorError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":1003,"msg":"invalid sign"}`))
	}))
	defer srv.Close()

	c := NewCloud("1", "phone", serverkey.Static("synthetic-test-key-0001"))
	c.Web = srv.URL
	c.UID, c.APIToken = "u1", "t1"
	if _, err := c.GetFirmwareInfo("WS03", ""); err == nil {
		t.Fatal("expected an error for code 1003")
	}
}

func TestGetFirmwareInfoReportsNoPackage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":1258,"msg":"暂无可更新版本包"}`))
	}))
	defer srv.Close()

	c := NewCloud("1", "phone", serverkey.Static("synthetic-test-key-0001"))
	c.Web = srv.URL
	c.UID, c.APIToken = "u1", "t1"
	_, err := c.GetFirmwareInfo("WS03_A10S14A5", "")
	if err == nil || !strings.Contains(err.Error(), "no package published") {
		t.Fatalf("error = %v, want a no-package message", err)
	}
}
