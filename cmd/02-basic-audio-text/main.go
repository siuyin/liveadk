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
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/genai"

	"github.com/siuyin/liveadk/internal/assets"
	"github.com/siuyin/liveadk/internal/cfg"
	"github.com/siuyin/liveadk/internal/inttool"
	"github.com/siuyin/liveadk/internal/svr"
)

const appName = "basic-audio-text"

//go:embed web
var webFiles embed.FS

func main() {
	log.SetOutput(os.Stdout)
	ctx := context.Background()
	conf := cfg.FromEnv()

	m, err := gemini.NewModel(ctx, conf.ModelName, &genai.ClientConfig{
		APIKey: dflt.EnvString("GEMINI_API_KEY", ""),
	})
	if err != nil {
		log.Fatalf("create model: %v", err)
	}

	tavilyTool, err := inttool.NewTavilySearch()
	if err != nil {
		log.Fatalf("create tavily search tool: %v", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        appName,
		Model:       m,
		Description: "Agent optimized for real-time bidirectional streaming.",
		Instruction: "You are a real-time voice assistant.",
		Tools:       []tool.Tool{tavilyTool},
	})
	if err != nil {
		log.Fatalf("create agent: %v", err)
	}

	static, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatalf("create web sub-filesystem: %v", err)
	}

	s, err := svr.New(svr.Options{
		AppName:           appName,
		BasePath:          conf.BasePath,
		UserID:            conf.UserID,
		Voice:             dflt.EnvString("LIVEAGENT_VOICE", "Elio"),
		Static:            static,
		Shared:            assets.FS(),
		SessionService:    session.InMemoryService(),
		AutoCreateSession: true,
		Agent:             a,
	})
	if err != nil {
		log.Fatalf("create server: %v", err)
	}

	fmt.Printf("Serving UI on http://localhost:%s%s\n", conf.Port, conf.BasePath)
	log.Fatal(http.ListenAndServe(":"+conf.Port, s.Handler()))
}
