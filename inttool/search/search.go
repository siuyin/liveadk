// Package search provides ADK tools for web search via the Tavily API.
package search

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

// httpClient is the injectable HTTP client; tests override it with a test server.
var httpClient = http.DefaultClient

// searchURL is the injectable Tavily endpoint; tests override it with a test server.
var searchURL = "https://api.tavily.com/search"

var imageQueryRe = regexp.MustCompile("(?i)" + dflt.EnvString("TAVILY_IMAGE_QUERY_PATTERN", `image|picture|photo|pic|screenshot|diagram|chart`))

type tavilySearchArgs struct {
	Query string `json:"query"`
}

// Image is a Tavily image result.
type Image struct {
	URL         string `json:"url"`
	Description string `json:"description"`
}

// Response is the Tavily search API response.
type Response struct {
	Results []Result `json:"results"`
	Answer  string   `json:"answer"`
	Images  []Image  `json:"images"`
}

// Result is a single Tavily search result.
type Result struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

// NewTavilySearch creates a web search tool backed by the Tavily API.
func NewTavilySearch() (tool.Tool, error) {
	apiKey := dflt.EnvString("TAVILY_API_KEY", "")
	return functiontool.New(functiontool.Config{
		Name:        "tavily_search",
		Description: "Search the web using Tavily; returns image links for image-related queries.",
	}, func(ctx agent.Context, args tavilySearchArgs) (string, error) {
		log.Printf("tavily search query: %q", args.Query)
		return searchTavily(apiKey, args.Query)
	})
}

func searchTavily(apiKey, query string) (string, error) {
	if apiKey == "" {
		return "", fmt.Errorf("tavily API key not set")
	}

	wantImages := imageQueryRe.MatchString(query)

	reqBody := map[string]any{
		"api_key": apiKey,
		"query":   query,
	}
	if wantImages {
		reqBody["include_images"] = true
		reqBody["include_image_descriptions"] = true
	}
	reqBodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal tavily request: %w", err)
	}

	resp, err := httpClient.Post(searchURL, "application/json", bytes.NewReader(reqBodyBytes))
	if err != nil {
		return "", fmt.Errorf("tavily search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("tavily search status %d", resp.StatusCode)
	}

	var tavilyResp Response
	if err := json.NewDecoder(resp.Body).Decode(&tavilyResp); err != nil {
		return "", fmt.Errorf("decode tavily response: %w", err)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Tavily search results for %q:\n", query)
	for _, r := range tavilyResp.Results {
		fmt.Fprintf(&sb, "- %s: %s (%s)\n", r.Title, r.Content, r.URL)
	}

	if wantImages && len(tavilyResp.Images) > 0 {
		fmt.Fprintf(&sb, "\nImages:\n")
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
	}
	return sb.String(), nil
}
