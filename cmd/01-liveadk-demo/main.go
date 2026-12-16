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

// Package provides a quickstart ADK agent.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/siuyin/dflt"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/server/adkrest/controllers"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

func main() {
	log.SetOutput(os.Stdout)
	ctx := context.Background()

	modelName := dflt.EnvString("MODEL_NAME", "gemini-4-live")

	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey: os.Getenv("GEMINI_API_KEY"),
	})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	type EmptyArgs struct{}
	type MessageResult struct {
		Message string `json:"message"`
	}

	type TavilySearchArgs struct {
		Query string `json:"query"`
	}

	type TavilyResult struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Content string `json:"content"`
	}

	type TavilyResponse struct {
		Results []TavilyResult `json:"results"`
		Answer  string         `json:"answer"`
	}

	cameraTool, err := functiontool.New(functiontool.Config{
		Name:        "camera_toggle",
		Description: "Turns the camera on or off.",
	}, func(ctx agent.Context, args EmptyArgs) (MessageResult, error) {
		fmt.Println("Camera tool was called!")
		return MessageResult{Message: "Camera tool called successfully!"}, nil
	})
	if err != nil {
		log.Fatalf("Failed to create camera tool: %v", err)
	}

	tavilyTool, err := functiontool.New(functiontool.Config{
		Name:        "tavily_search",
		Description: "Search the web using Tavily to find current information.",
	}, func(ctx agent.Context, args TavilySearchArgs) (string, error) {
		apiKey := os.Getenv("TAVILY_API_KEY")
		if apiKey == "" {
			return "", fmt.Errorf("TAVILY_API_KEY not set")
		}

		reqBody, err := json.Marshal(map[string]any{
			"api_key": apiKey,
			"query":   args.Query,
		})
		if err != nil {
			return "", fmt.Errorf("failed to marshal request: %w", err)
		}

		resp, err := http.Post("https://api.tavily.com/search", "application/json", bytes.NewReader(reqBody))
		if err != nil {
			return "", fmt.Errorf("tavily search request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("tavily search failed with status %d", resp.StatusCode)
		}

		var tavilyResp TavilyResponse
		if err := json.NewDecoder(resp.Body).Decode(&tavilyResp); err != nil {
			return "", fmt.Errorf("failed to decode tavily response: %w", err)
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Tavily search results for %q:\n", args.Query))
		for _, r := range tavilyResp.Results {
			sb.WriteString(fmt.Sprintf("- %s: %s (%s)\n", r.Title, r.Content, r.URL))
		}
		return sb.String(), nil
	})
	if err != nil {
		log.Fatalf("Failed to create tavily search tool: %v", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        "bidi-demo",
		Model:       model,
		Description: "Agent optimized for real-time bidirectional streaming.",
		Instruction: "You are a real-time voice assistant.",
		Tools: []tool.Tool{
			cameraTool,
			tavilyTool,
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	// Create runner
	ss := session.InMemoryService()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("No caller information")
	}
	staticDir := filepath.Join(filepath.Dir(filename), "static")
	fs := http.FileServer(http.Dir(staticDir))
	http.Handle("/", fs)
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	controller := controllers.NewRuntimeAPIController(ss, nil, agent.NewSingleLoader(a), nil, 0, runner.PluginConfig{}, true)

	http.HandleFunc("/run_live", func(w http.ResponseWriter, req *http.Request) {
		err := controller.RunLiveHandler(w, req)
		if err != nil {
			log.Printf("RunLiveHandler failed: %v", err)
		}
	})

	port := getPort()

	fmt.Printf("Serving UI on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// getPort returns the HTTP listen port from the PORT env var, defaulting to 8080.
func getPort() string {
	return dflt.EnvString("PORT", "8080")
}