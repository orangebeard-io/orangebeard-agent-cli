package orangebeard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// A personal access token is an opaque string: it has to survive the config
// round-trip and reach both the bulk import and the attachment upload as-is.
func TestPersonalAccessToken_IsSentOnReportAndAttachmentUpload(t *testing.T) {
	const token = "obp_Test_Token-1"
	got := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got[r.URL.Path] = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusCreated)
		if r.URL.Path == "/listener/v3/proj/test-run/bulk" {
			w.Write([]byte(`{"testRunUUID":"run","attachments":[{"attachmentRef":"a","testRunUUID":"run","testUUID":"t","logUUID":"l"}]}`))
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := SaveConfig(dir, Config{Endpoint: srv.URL, Token: token, Project: "proj"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(dir, "shot.png")
	if err := os.WriteFile(file, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := BulkTestRun{Suites: []Suite{{Name: "s", Tests: []Test{{TestName: "t", Logs: []Log{{
		Message:     "m",
		Attachments: []AttachmentRef{{AttachmentRef: "a", FileName: "shot.png", Path: file}},
	}}}}}}}

	client := &Client{Endpoint: cfg.Endpoint, Token: cfg.Token, Project: cfg.Project}
	resp, err := client.Report(context.Background(), run)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.UploadAttachments(context.Background(), run, resp); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/listener/v3/proj/test-run/bulk", "/listener/v3/proj/attachment"} {
		if got[path] != "Bearer "+token {
			t.Errorf("%s: Authorization = %q, want %q", path, got[path], "Bearer "+token)
		}
	}
}
