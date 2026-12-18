package bridge

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/oxi-git/osaio-local/pkg/osaiovalue"
)

// The videocall answer can carry a call token beside the SessionId. Nothing
// sends it yet, so it is only read, and a malformed answer is an error rather
// than a viewer with an empty SessionId.
func TestVideoCallReadsTheCallToken(t *testing.T) {
	store := osaiovalue.Load(AppIDKind, osaiovalue.Options{
		DefaultFile: filepath.Join(t.TempDir(), AppIDFileName),
		Getenv:      func(string) string { return "" },
	})
	if err := store.Save("test-app-id"); err != nil {
		t.Fatal(err)
	}
	UseAppIDs(store)
	t.Cleanup(func() { UseAppIDs(nil) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/webrtcsession/user/videocall" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"code":1000,"data":{"session_id":"s1","token":"tok","expired":1,` +
			`"user_ices":[{"iceurl":"turn:example.invalid","username":"u","password":"p"}]}}`))
	}))
	defer srv.Close()

	c := NewCloud("1", "phone", testServerKey)
	c.Web, c.GlobalBase = srv.URL, srv.URL
	c.UID, c.APIToken = "u1", "t1"
	vc, err := c.VideoCall("cam")
	if err != nil {
		t.Fatal(err)
	}
	if vc.SessionID != "s1" || !vc.HasToken() {
		t.Fatalf("session %q, token present %v", vc.SessionID, vc.HasToken())
	}
	if len(vc.UserICEs) != 1 || vc.UserICEs[0].Username != "u" {
		t.Fatalf("the ICE offers were lost: %+v", vc.UserICEs)
	}
}
