// Package inttool provides ADK tools used by the demo agents.
package inttool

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
)

type imgdispArgs struct {
	Query string `json:"query"`
}

type imgdispResponse struct {
	Images []tavilyImage `json:"images"`
}

// NewImgDisp creates an image search tool backed by the Tavily API.
func NewImgDisp() (tool.Tool, error) {
	apiKey := dflt.EnvString("TAVILY_API_KEY", "")
	return functiontool.New(functiontool.Config{
		Name:        "imgDisp",
		Description: "Search for images using Tavily; returns image URLs and descriptions for display.",
	}, func(ctx agent.Context, args imgdispArgs) (string, error) {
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

	resp, err := http.Post("https://api.tavily.com/search", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("imgdisp search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("imgdisp search status %d", resp.StatusCode)
	}

	var tavilyResp tavilyResponse
	if err := json.NewDecoder(resp.Body).Decode(&tavilyResp); err != nil {
		return "", fmt.Errorf("decode imgdisp response: %w", err)
	}

	timeoutStr := dflt.EnvString("IMAGE_CHECK_TIMEOUT", "5s")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		timeout = 5 * time.Second
	}
	client := &http.Client{Timeout: timeout}
	noRedirectClient := &http.Client{
		Timeout: client.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	images := tavilyResp.Images
	if len(images) > 10 {
		images = images[:10]
	}

	type checkedImage struct {
		img   tavilyImage
		valid bool
	}
	results := make([]checkedImage, len(images))

	var wg sync.WaitGroup
	for i, img := range images {
		wg.Add(1)
		go func(i int, img tavilyImage) {
			defer wg.Done()
			results[i] = checkedImage{img: img, valid: imageURLValid(noRedirectClient, img.URL)}
		}(i, img)
	}
	wg.Wait()

	var validImages []tavilyImage
	for _, r := range results {
		if r.valid {
			validImages = append(validImages, r.img)
		}
	}

	respJSON, err := json.Marshal(imgdispResponse{Images: validImages})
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
