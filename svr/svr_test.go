package svr

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"google.golang.org/adk/v2/session"
)

func testServer(t *testing.T, basePath string) http.Handler {
	t.Helper()
	static := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte(`<html>{{.AppName}}|{{.BasePath}}|{{.UserId}}|{{.SessionId}}</html>`)},
		"js/app.js":  &fstest.MapFile{Data: []byte("app-js")},
	}
	shared := fstest.MapFS{
		"js/config.js":        &fstest.MapFile{Data: []byte("shared-config")},
		"js/transcription.js": &fstest.MapFile{Data: []byte("shared-transcription")},
	}
	s, err := New(Options{
		AppName:        "test-app",
		BasePath:       basePath,
		UserID:         "tester",
		Static:         static,
		Shared:         shared,
		SessionService: session.InMemoryService(),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return s.Handler()
}

func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	resp := rec.Result()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, string(body)
}

func TestHandlerServesIndexStaticAndSharedJS(t *testing.T) {
	h := testServer(t, "/demo")

	status, body := get(t, h, "/demo/")
	if status != http.StatusOK {
		t.Fatalf("GET /demo/ status = %d, want 200", status)
	}
	for _, want := range []string{"test-app", "/demo/", "tester", "demo-session-"} {
		if !strings.Contains(body, want) {
			t.Errorf("index body missing %q: %s", want, body)
		}
	}

	status, body = get(t, h, "/demo/js/app.js")
	if status != http.StatusOK || body != "app-js" {
		t.Errorf("GET app.js = (%d, %q), want (200, %q)", status, body, "app-js")
	}

	status, body = get(t, h, "/demo/js/config.js")
	if status != http.StatusOK || body != "shared-config" {
		t.Errorf("GET shared config.js = (%d, %q), want (200, %q)", status, body, "shared-config")
	}
}

func TestHandlerRootBasePath(t *testing.T) {
	h := testServer(t, "/")

	status, _ := get(t, h, "/")
	if status != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", status)
	}

	status, body := get(t, h, "/js/app.js")
	if status != http.StatusOK || body != "app-js" {
		t.Errorf("GET /js/app.js = (%d, %q)", status, body)
	}

	status, body = get(t, h, "/js/transcription.js")
	if status != http.StatusOK || body != "shared-transcription" {
		t.Errorf("GET shared transcription.js = (%d, %q), want (200, %q)", status, body, "shared-transcription")
	}
}
