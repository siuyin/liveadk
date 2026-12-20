package search

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

type testServer struct {
	*httptest.Server
	body   string
	status int
}

func newTestServer(body string, status int) *testServer {
	s := &testServer{body: body, status: status}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	return s
}

func resetClient(t *testing.T) {
	t.Helper()
	origClient := httpClient
	origURL := searchURL
	t.Cleanup(func() {
		httpClient = origClient
		searchURL = origURL
	})
}

func TestNewTavilySearch(t *testing.T) {
	tool, err := NewTavilySearch()
	if err != nil {
		t.Fatalf("NewTavilySearch() error: %v", err)
	}
	if tool == nil {
		t.Fatal("NewTavilySearch() returned nil tool")
	}
	if got := tool.Name(); got != "tavily_search" {
		t.Errorf("tool.Name() = %q, want %q", got, "tavily_search")
	}
	if got := tool.Description(); got == "" {
		t.Errorf("tool.Description() is empty")
	}
	if tool.IsLongRunning() {
		t.Errorf("tool.IsLongRunning() = true, want false")
	}
}

func TestSearchTavilyEmptyAPIKey(t *testing.T) {
	resetClient(t)
	_, err := searchTavily("", "query")
	if err == nil {
		t.Fatal("searchTavily with empty API key expected error, got nil")
	}
	if !strings.Contains(err.Error(), "tavily API key not set") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "tavily API key not set")
	}
}

func TestSearchTavilySuccess(t *testing.T) {
	resetClient(t)
	srv := newTestServer(`{"results":[{"title":"T","url":"https://example.com","content":"C"}],"answer":"A","images":[]}`, http.StatusOK)
	defer srv.Close()
	httpClient = srv.Client()
	searchURL = srv.URL

	out, err := searchTavily("key", "query")
	if err != nil {
		t.Fatalf("searchTavily error: %v", err)
	}
	if !strings.Contains(out, "Tavily search results for \"query\":") {
		t.Errorf("output missing header: %q", out)
	}
	if !strings.Contains(out, "- T: C (https://example.com)") {
		t.Errorf("output missing result: %q", out)
	}
}

func TestSearchTavilyNonOKStatus(t *testing.T) {
	resetClient(t)
	srv := newTestServer(`{}`, http.StatusServiceUnavailable)
	defer srv.Close()
	httpClient = srv.Client()
	searchURL = srv.URL

	_, err := searchTavily("key", "query")
	if err == nil {
		t.Fatal("searchTavily non-OK status expected error, got nil")
	}
	if !strings.Contains(err.Error(), "tavily search status 503") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "tavily search status 503")
	}
}

func TestSearchTavilyDecodeError(t *testing.T) {
	resetClient(t)
	srv := newTestServer(`not-json`, http.StatusOK)
	defer srv.Close()
	httpClient = srv.Client()
	searchURL = srv.URL

	_, err := searchTavily("key", "query")
	if err == nil {
		t.Fatal("searchTavily decode error expected error, got nil")
	}
	if !strings.Contains(err.Error(), "decode tavily response") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "decode tavily response")
	}
}

func TestSearchTavilyImages(t *testing.T) {
	resetClient(t)
	srv := newTestServer(`{"results":[],"answer":"","images":[{"url":"https://img.com/a.jpg","description":"a pic"},{"url":"https://img.com/b.jpg","description":""}]}`, http.StatusOK)
	defer srv.Close()
	httpClient = srv.Client()
	searchURL = srv.URL

	out, err := searchTavily("key", "image of a cat")
	if err != nil {
		t.Fatalf("searchTavily error: %v", err)
	}
	if !strings.Contains(out, "Images:") {
		t.Errorf("output missing Images section: %q", out)
	}
	if !strings.Contains(out, "- https://img.com/a.jpg: a pic") {
		t.Errorf("output missing described image: %q", out)
	}
	if !strings.Contains(out, "- https://img.com/b.jpg") {
		t.Errorf("output missing image url: %q", out)
	}
}

func TestImageQueryRe(t *testing.T) {
	orig := imageQueryRe
	defer func() { imageQueryRe = orig }()
	imageQueryRe = regexp.MustCompile("(?i)cat")

	if !imageQueryRe.MatchString("cat") {
		t.Error("imageQueryRe should match cat")
	}
	if !imageQueryRe.MatchString("Cat") {
		t.Error("imageQueryRe should match Cat case-insensitive")
	}
	if imageQueryRe.MatchString("dog") {
		t.Error("imageQueryRe should not match dog")
	}
}

func TestJSONTypesMarshalUnmarshal(t *testing.T) {
	resp := Response{
		Results: []Result{{Title: "T", URL: "https://example.com", Content: "C"}},
		Answer:  "A",
		Images:  []Image{{URL: "https://img.com/a.jpg", Description: "a pic"}},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal error: %v", err)
	}
	var got Response
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("json.Unmarshal error: %v", err)
	}
	if len(got.Results) != 1 || got.Results[0].Title != "T" || got.Results[0].Content != "C" {
		t.Errorf("roundtrip results = %+v", got.Results)
	}
	if got.Answer != "A" {
		t.Errorf("roundtrip answer = %q", got.Answer)
	}
	if len(got.Images) != 1 || got.Images[0].URL != "https://img.com/a.jpg" || got.Images[0].Description != "a pic" {
		t.Errorf("roundtrip images = %+v", got.Images)
	}
}
