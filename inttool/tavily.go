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

type tavilySearchArgs struct {
	Query string `json:"query"`
}

type tavilyResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

type tavilyResponse struct {
	Results []tavilyResult `json:"results"`
	Answer  string         `json:"answer"`
}

// NewTavilySearch creates a web search tool backed by the Tavily API.
func NewTavilySearch() (tool.Tool, error) {
	apiKey := dflt.EnvString("TAVILY_API_KEY", "")
	return functiontool.New(functiontool.Config{
		Name:        "tavily_search",
		Description: "Search the web using Tavily to find current information.",
	}, func(ctx agent.Context, args tavilySearchArgs) (string, error) {
		log.Printf("tavily search query: %q", args.Query)
		return searchTavily(apiKey, args.Query)
	})
}

func searchTavily(apiKey, query string) (string, error) {
	if apiKey == "" {
		return "", fmt.Errorf("tavily API key not set")
	}

	reqBody, err := json.Marshal(map[string]any{
		"api_key": apiKey,
		"query":   query,
	})
	if err != nil {
		return "", fmt.Errorf("marshal tavily request: %w", err)
	}

	resp, err := http.Post("https://api.tavily.com/search", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("tavily search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("tavily search status %d", resp.StatusCode)
	}

	var tavilyResp tavilyResponse
	if err := json.NewDecoder(resp.Body).Decode(&tavilyResp); err != nil {
		return "", fmt.Errorf("decode tavily response: %w", err)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Tavily search results for %q:\n", query)
	for _, r := range tavilyResp.Results {
		fmt.Fprintf(&sb, "- %s: %s (%s)\n", r.Title, r.Content, r.URL)
	}
	return sb.String(), nil
}
