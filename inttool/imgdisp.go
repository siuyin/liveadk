// Package inttool provides ADK tools used by the demo agents.
package inttool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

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

	respJSON, err := json.Marshal(imgdispResponse{Images: tavilyResp.Images})
	if err != nil {
		return "", fmt.Errorf("marshal imgdisp response: %w", err)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "imgDisp search results for %q:\n", query)
	for _, img := range tavilyResp.Images {
		if img.URL == "" {
			continue
		}
		if img.Description != "" {
			fmt.Fprintf(&sb, "- %s: %s\n", img.URL, img.Description)
		} else {
			fmt.Fprintf(&sb, "- %s\n", img.URL)
		}
	}
	fmt.Fprintf(&sb, "\n%s\n", string(respJSON))

	return sb.String(), nil
}
