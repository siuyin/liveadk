// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package main serves the basic audio-text demo UI with live agent capabilities.
package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/siuyin/dflt"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/server/adkrest/controllers"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

//go:embed web
var webFiles embed.FS

func main() {
	log.SetOutput(os.Stdout)
	ctx := context.Background()

	modelName := dflt.EnvString("MODEL_NAME", "gemini-4-live")
	model := newModelMust(ctx, modelName)
	tavilyTool := newTavilySearchToolMust()
	a := newAgentMust(model, tavilyTool)

	ss := session.InMemoryService()

	registerStaticRoutes()
	registerRunLiveRoute(ss, a)

	port := getPort()

	fmt.Printf("Serving UI on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// newModelMust creates the Gemini model from the given model name, exiting on failure.
func newModelMust(ctx context.Context, modelName string) model.LLM {
	m, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey: os.Getenv("GEMINI_API_KEY"),
	})
	if err != nil {
		log.Fatalf("failed to create model: %v", err)
	}
	return m
}

// tavilySearchArgs is the argument type for the tavily search tool.
type tavilySearchArgs struct {
	Query string `json:"query"`
}

// tavilyResult is a single tavily search result.
type tavilyResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

// tavilyResponse is the tavily search API response.
type tavilyResponse struct {
	Results []tavilyResult `json:"results"`
	Answer  string         `json:"answer"`
}

// newTavilySearchToolMust creates the tavily web search tool, exiting on failure.
func newTavilySearchToolMust() tool.Tool {
	t, err := functiontool.New(functiontool.Config{
		Name:        "tavily_search",
		Description: "Search the web using Tavily to find current information.",
	}, func(ctx agent.Context, args tavilySearchArgs) (string, error) {
		apiKey := os.Getenv("TAVILY_API_KEY")
		if apiKey == "" {
			return "", fmt.Errorf("tavily API key not set")
		}

		reqBody, err := json.Marshal(map[string]any{
			"api_key": apiKey,
			"query":   args.Query,
		})
		if err != nil {
			return "", fmt.Errorf("failed to marshal tavily request: %w", err)
		}

		resp, err := http.Post("https://api.tavily.com/search", "application/json", bytes.NewReader(reqBody))
		if err != nil {
			return "", fmt.Errorf("tavily search request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("tavily search failed with status %d", resp.StatusCode)
		}

		var tavilyResp tavilyResponse
		if err := json.NewDecoder(resp.Body).Decode(&tavilyResp); err != nil {
			return "", fmt.Errorf("failed to decode tavily response: %w", err)
		}

		var sb strings.Builder
		fmt.Fprintf(&sb, "Tavily search results for %q:\n", args.Query)
		for _, r := range tavilyResp.Results {
			fmt.Fprintf(&sb, "- %s: %s (%s)\n", r.Title, r.Content, r.URL)
		}
		return sb.String(), nil
	})
	if err != nil {
		log.Fatalf("failed to create tavily search tool: %v", err)
	}
	return t
}

// newAgentMust creates the LLM agent with the given model and tools, exiting on failure.
func newAgentMust(m model.LLM, tavilyTool tool.Tool) agent.Agent {
	a, err := llmagent.New(llmagent.Config{
		Name:        "basic-audio-text",
		Model:       m,
		Description: "Agent optimized for real-time bidirectional streaming.",
		Instruction: "You are a real-time voice assistant.",
		Tools: []tool.Tool{
			tavilyTool,
		},
	})
	if err != nil {
		log.Fatalf("failed to create agent: %v", err)
	}
	return a
}

// registerStaticRoutes serves the embedded static assets from the web directory.
func registerStaticRoutes() {
	staticContent, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatalf("failed to create web sub-filesystem: %v", err)
	}
	fileServer := http.FileServer(http.FS(staticContent))
	http.Handle("/", fileServer)
	http.Handle("/web/", http.StripPrefix("/web/", fileServer))
}

// registerRunLiveRoute registers the bidirectional run_live WebSocket handler.
func registerRunLiveRoute(ss session.Service, a agent.Agent) {
	controller := controllers.NewRuntimeAPIControllerWithConfig(controllers.RuntimeAPIControllerConfig{
		SessionService:    ss,
		MemoryService:     nil,
		AgentLoader:       agent.NewSingleLoader(a),
		ArtifactService:   nil,
		SSETimeout:        0,
		PluginConfig:      runner.PluginConfig{},
		AutoCreateSession: true,
	})

	http.HandleFunc("/run_live", func(w http.ResponseWriter, req *http.Request) {
		if err := controller.RunLiveHandler(w, req); err != nil {
			log.Printf("run live handler failed: %v", err)
		}
	})
}

// getPort returns the HTTP listen port from the PORT env var, defaulting to 8080.
func getPort() string {
	return dflt.EnvString("PORT", "8080")
}
