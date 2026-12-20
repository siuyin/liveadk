// Package img provides ADK tools for image search via the Tavily API.
package img

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"

	"github.com/siuyin/liveadk/inttool/search"
)

// httpClient is the injectable HTTP client; tests override it with a test server.
var httpClient = http.DefaultClient

// headClient is the injectable client for HEAD image validation.
var headClient = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// searchURL is the injectable Tavily endpoint; tests override it with a test server.
var searchURL = "https://api.tavily.com/search"

type args struct {
	Query string `json:"query"`
}

type response struct {
	Images []search.Image `json:"images"`
}

// NewImgDisp creates an image search tool backed by the Tavily API.
func NewImgDisp() (tool.Tool, error) {
	apiKey := dflt.EnvString("TAVILY_API_KEY", "")
	return functiontool.New(functiontool.Config{
		Name:        "imgDisp",
		Description: "Search for images using Tavily; returns image URLs and descriptions for display.",
	}, func(ctx agent.Context, args args) (string, error) {
		log.Printf("imgdisp search query: %q", args.Query)
		return searchImgDisp(apiKey, args.Query)
	})
}

func searchImgDisp(apiKey, query string) (string, error) {
	if apiKey == "" {
		return "", fmt.Errorf("tavily API key not set")
	}

	reqBody, err := json.Marshal(map[string]any{
		"api_key":                   apiKey,
		"query":                     query,
		"include_images":            true,
		"include_image_descriptions": true,
	})
	if err != nil {
		return "", fmt.Errorf("marshal imgdisp request: %w", err)
	}

	resp, err := httpClient.Post(searchURL, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("imgdisp search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("imgdisp search status %d", resp.StatusCode)
	}

	var tavilyResp search.Response
	if err := json.NewDecoder(resp.Body).Decode(&tavilyResp); err != nil {
		return "", fmt.Errorf("decode imgdisp response: %w", err)
	}

	timeoutStr := dflt.EnvString("IMAGE_CHECK_TIMEOUT", "5s")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		timeout = 5 * time.Second
	}
	headClient.Timeout = timeout

	images := tavilyResp.Images
	if len(images) > 10 {
		images = images[:10]
	}

	type checkedImage struct {
		img   search.Image
		valid bool
	}
	results := make([]checkedImage, len(images))

	var wg sync.WaitGroup
	for i, img := range images {
		wg.Add(1)
		go func(i int, img search.Image) {
			defer wg.Done()
			results[i] = checkedImage{img: img, valid: imageURLValid(headClient, img.URL)}
		}(i, img)
	}
	wg.Wait()

	var validImages []search.Image
	for _, r := range results {
		if r.valid {
			validImages = append(validImages, r.img)
		}
	}

	respJSON, err := json.Marshal(response{Images: validImages})
	if err != nil {
		return "", fmt.Errorf("marshal imgdisp response: %w", err)
	}

	return string(respJSON), nil
}

func imageURLValid(client *http.Client, url string) bool {
	req, err := http.NewRequest(http.MethodHead, url, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		return false
	}
	return strings.HasPrefix(ct, "image/")
}
