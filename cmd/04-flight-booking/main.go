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

	"github.com/siuyin/liveadk/assets"
	"github.com/siuyin/liveadk/cfg"
	"github.com/siuyin/liveadk/inttool/flight"
	"github.com/siuyin/liveadk/svr"
)

const appName = "flight-booking"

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

	flightBookingTool, err := flight.NewFlightBooking()
	if err != nil {
		log.Fatalf("create flightBooking tool: %v", err)
	}

	confirmFlightBookingTool, err := flight.NewConfirmFlightBooking()
	if err != nil {
		log.Fatalf("create confirmFlightBooking tool: %v", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        appName,
		Model:       m,
		Description: "Flight Booking Agent optimized for real-time bidirectional streaming.",
		Instruction: `
You are a real-time voice assistant with flight booking capabilities.

Use flightBookingTool when the user asks about available flights.
Use confirmFlightBookingTool when the user wishes to confirm or book a specific flight.
Before confirming, ask the user for each passenger's name and passport number.
NEVER speak tool names, parameter names, or JSON aloud.
`,
		Tools: []tool.Tool{flightBookingTool, confirmFlightBookingTool},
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
