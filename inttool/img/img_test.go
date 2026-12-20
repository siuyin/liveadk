package img

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/siuyin/liveadk/inttool/search"
)

// captureServer is an httptest server whose POST response body and status
// can be set before each request, and which validates HEAD requests against
// a set of known-good image paths.
type captureServer struct {
	*httptest.Server
	postBody   string
	postStatus int
	goodPaths  map[string]bool
}

func newCaptureServer() *captureServer {
	s := &captureServer{goodPaths: make(map[string]bool)}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

func (s *captureServer) handle(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.postStatus)
		io.WriteString(w, s.postBody)
	case http.MethodHead:
		if s.goodPaths[r.URL.Path] {
			w.Header().Set("Content-Type", "image/jpeg")
			w.WriteHeader(http.StatusOK)
		} else {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusNotFound)
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func resetClients(t *testing.T) {
	t.Helper()
	origClient := httpClient
	origHeadClient := headClient
	origURL := searchURL
	t.Cleanup(func() {
		httpClient = origClient
		headClient = origHeadClient
		searchURL = origURL
	})
}

func TestNewImgDisp(t *testing.T) {
	tool, err := NewImgDisp()
	if err != nil {
		t.Fatalf("NewImgDisp() error: %v", err)
	}
	if tool == nil {
		t.Fatal("NewImgDisp() returned nil tool")
	}
	if got := tool.Name(); got != "imgDisp" {
		t.Errorf("tool.Name() = %q, want %q", got, "imgDisp")
	}
	if got := tool.Description(); got == "" {
		t.Errorf("tool.Description() is empty")
	}
	if tool.IsLongRunning() {
		t.Errorf("tool.IsLongRunning() = true, want false")
	}
}

func TestSearchImgDispEmptyAPIKey(t *testing.T) {
	resetClients(t)
	_, err := searchImgDisp("", "query")
	if err == nil {
		t.Fatal("searchImgDisp with empty API key expected error, got nil")
	}
	if !strings.Contains(err.Error(), "tavily API key not set") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "tavily API key not set")
	}
}

func TestSearchImgDispSuccess(t *testing.T) {
	resetClients(t)
	srv := newCaptureServer()
	defer srv.Close()
	srv.postBody = fmt.Sprintf(`{"results":[],"answer":"","images":[{"url":"%s/img1","description":"a"},{"url":"%s/img2","description":"b"}]}`, srv.URL, srv.URL)
	srv.postStatus = http.StatusOK
	srv.goodPaths = map[string]bool{"/img1": true, "/img2": true}

	httpClient = srv.Client()
	headClient = srv.Client()
	searchURL = srv.URL + "/search"

	out, err := searchImgDisp("key", "query")
	if err != nil {
		t.Fatalf("searchImgDisp error: %v", err)
	}
	var resp response
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if len(resp.Images) != 2 {
		t.Errorf("len(images) = %d, want 2", len(resp.Images))
	}
}

func TestSearchImgDispNonOKStatus(t *testing.T) {
	resetClients(t)
	srv := newCaptureServer()
	defer srv.Close()
	httpClient = srv.Client()
	headClient = srv.Client()
	searchURL = srv.URL + "/search"
	srv.postBody = `{}`
	srv.postStatus = http.StatusServiceUnavailable

	_, err := searchImgDisp("key", "query")
	if err == nil {
		t.Fatal("searchImgDisp non-OK status expected error, got nil")
	}
	if !strings.Contains(err.Error(), "imgdisp search status 503") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "imgdisp search status 503")
	}
}

func TestSearchImgDispDecodeError(t *testing.T) {
	resetClients(t)
	srv := newCaptureServer()
	defer srv.Close()
	httpClient = srv.Client()
	headClient = srv.Client()
	searchURL = srv.URL + "/search"
	srv.postBody = `not-json`
	srv.postStatus = http.StatusOK

	_, err := searchImgDisp("key", "query")
	if err == nil {
		t.Fatal("searchImgDisp decode error expected error, got nil")
	}
	if !strings.Contains(err.Error(), "decode imgdisp response") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "decode imgdisp response")
	}
}

func TestSearchImgDispFiltersInvalidImages(t *testing.T) {
	resetClients(t)
	srv := newCaptureServer()
	defer srv.Close()
	httpClient = srv.Client()
	headClient = srv.Client()
	searchURL = srv.URL + "/search"
	srv.postBody = fmt.Sprintf(`{"results":[],"answer":"","images":[{"url":"%s/img1","description":"a"},{"url":"%s/img2","description":"b"}]}`, srv.URL, srv.URL)
	srv.postStatus = http.StatusOK
	srv.goodPaths = map[string]bool{"/img1": true}

	out, err := searchImgDisp("key", "query")
	if err != nil {
		t.Fatalf("searchImgDisp error: %v", err)
	}
	var resp response
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if len(resp.Images) != 1 {
		t.Errorf("len(images) = %d, want 1 (invalid filtered)", len(resp.Images))
	}
	if resp.Images[0].URL != srv.URL+"/img1" {
		t.Errorf("image URL = %q, want %q", resp.Images[0].URL, srv.URL+"/img1")
	}
}

func TestImageURLValid(t *testing.T) {
	resetClients(t)
	srv := newCaptureServer()
	defer srv.Close()
	httpClient = srv.Client()
	srv.goodPaths = map[string]bool{"/good": true}

	good := imageURLValid(httpClient, srv.URL+"/good")
	if !good {
		t.Error("imageURLValid should return true for valid image")
	}

	bad := imageURLValid(httpClient, srv.URL+"/bad")
	if bad {
		t.Error("imageURLValid should return false for 404 image")
	}

	empty := imageURLValid(httpClient, "")
	if empty {
		t.Error("imageURLValid should return false for empty URL")
	}
}

func TestSearchTypesMarshalUnmarshal(t *testing.T) {
	resp := response{
		Images: []search.Image{{URL: "https://img.com/a.jpg", Description: "a pic"}},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal error: %v", err)
	}
	var got response
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("json.Unmarshal error: %v", err)
	}
	if len(got.Images) != 1 || got.Images[0].URL != "https://img.com/a.jpg" || got.Images[0].Description != "a pic" {
		t.Errorf("roundtrip images = %+v", got.Images)
	}
}
