// Package svr wires the HTTP UI and live agent WebSocket routes.
package svr

import (
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/server/adkrest/controllers"
	"google.golang.org/adk/v2/session"

	"github.com/siuyin/liveadk/internal/cfg"
	"github.com/siuyin/liveadk/internal/webui"
)

// Options configures a live agent server.
type Options struct {
	AppName        string
	BasePath       string
	UserID         string
	Static         fs.FS
	SessionService session.Service
	Agent          agent.Agent
}

// Server serves an embedded UI and the run_live WebSocket endpoint.
type Server struct {
	basePath   string
	appName    string
	userID     string
	index      *template.Template
	static     http.Handler
	controller *controllers.RuntimeAPIController
}

type pageConfig struct {
	AppName   string
	BasePath  string
	UserId    string
	SessionId string
}

// New builds a Server from the given options.
func New(opts Options) (*Server, error) {
	basePath := cfg.NormaliseBasePath(opts.BasePath)

	shared, err := fs.Sub(webui.Assets, "assets")
	if err != nil {
		return nil, fmt.Errorf("webui assets: %w", err)
	}

	merged := mergedFS{primary: opts.Static, secondary: shared}
	index, err := template.ParseFS(merged, "index.html")
	if err != nil {
		return nil, fmt.Errorf("parse index template: %w", err)
	}

	controller := controllers.NewRuntimeAPIControllerWithConfig(controllers.RuntimeAPIControllerConfig{
		SessionService:    opts.SessionService,
		MemoryService:     nil,
		AgentLoader:       agent.NewSingleLoader(opts.Agent),
		ArtifactService:   nil,
		SSETimeout:        0,
		PluginConfig:      runner.PluginConfig{},
		AutoCreateSession: true,
	})

	return &Server{
		basePath:   basePath,
		appName:    opts.AppName,
		userID:     opts.UserID,
		index:      index,
		static:     http.StripPrefix(basePath, http.FileServer(http.FS(merged))),
		controller: controller,
	}, nil
}

// Handler returns the HTTP handler for the UI and run_live route.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(s.basePath, s.serveUI)
	mux.HandleFunc(s.basePath+"run_live", s.serveRunLive)
	return mux
}

func (s *Server) serveUI(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == s.basePath || req.URL.Path == s.basePath+"index.html" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		pc := pageConfig{
			AppName:   s.appName,
			BasePath:  s.basePath,
			UserId:    s.userID,
			SessionId: cfg.NewSessionID(),
		}
		if err := s.index.Execute(w, pc); err != nil {
			log.Printf("render index: %v", err)
		}
		return
	}
	s.static.ServeHTTP(w, req)
}

func (s *Server) serveRunLive(w http.ResponseWriter, req *http.Request) {
	if err := s.controller.RunLiveHandler(w, req); err != nil {
		log.Printf("run live handler: %v", err)
	}
}

type mergedFS struct {
	primary   fs.FS
	secondary fs.FS
}

func (m mergedFS) Open(name string) (fs.File, error) {
	f, err := m.primary.Open(name)
	if err == nil {
		return f, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return m.secondary.Open(name)
}
