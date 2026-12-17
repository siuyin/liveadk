// Package agt builds Gemini models and live ADK agents.
package agt

import (
	"context"

	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/genai"
)

// Options configures a live agent.
type Options struct {
	Name        string
	Description string
	Instruction string
	Tools       []tool.Tool
}

// NewModel creates a Gemini model using GEMINI_API_KEY.
func NewModel(ctx context.Context, name string) (model.LLM, error) {
	return gemini.NewModel(ctx, name, &genai.ClientConfig{
		APIKey: dflt.EnvString("GEMINI_API_KEY", ""),
	})
}

// NewLiveAgent creates an LLM agent tuned for real-time streaming.
func NewLiveAgent(m model.LLM, opts Options) (agent.Agent, error) {
	return llmagent.New(llmagent.Config{
		Name:        opts.Name,
		Model:       m,
		Description: opts.Description,
		Instruction: opts.Instruction,
		Tools:       opts.Tools,
	})
}
