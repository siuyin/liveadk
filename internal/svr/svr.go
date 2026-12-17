// Package svr wires the HTTP UI and live agent WebSocket routes.
package svr

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/artifact"
	"google.golang.org/adk/v2/memory"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"

	"github.com/gorilla/websocket"
	"github.com/siuyin/liveadk/internal/cfg"
)

// Options configures a live agent server.
type Options struct {
	AppName          string
	BasePath         string
	UserID           string
	Voice            string
	Static           fs.FS
	Shared           fs.FS
	SessionService   session.Service
	MemoryService    memory.Service
	ArtifactService  artifact.Service
	PluginConfig     runner.PluginConfig
	AutoCreateSession bool
	MaxLiveSessions   int
	Agent             agent.Agent
}

// Server serves an embedded UI and the run_live WebSocket endpoint.
type Server struct {
	basePath    string
	appName     string
	userID      string
	voice       string
	index       *template.Template
	static      http.Handler
	agentA      agent.Agent
	sessionSvc  session.Service
	memorySvc   memory.Service
	artifactSvc artifact.Service
	pluginCfg   runner.PluginConfig
	autoCreate  bool
	liveSlots   chan struct{}
	upgrader    websocket.Upgrader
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

	staticFS := opts.Static
	if opts.Shared != nil {
		staticFS = mergedFS{primary: opts.Static, secondary: opts.Shared}
	}
	index, err := template.ParseFS(staticFS, "index.html")
	if err != nil {
		return nil, fmt.Errorf("parse index template: %w", err)
	}

	var liveSlots chan struct{}
	if opts.MaxLiveSessions > 0 {
		liveSlots = make(chan struct{}, opts.MaxLiveSessions)
	}

	return &Server{
		basePath:    basePath,
		appName:     opts.AppName,
		userID:      opts.UserID,
		voice:       opts.Voice,
		index:       index,
		static:      http.StripPrefix(basePath, http.FileServer(http.FS(staticFS))),
		agentA:      opts.Agent,
		sessionSvc:  opts.SessionService,
		memorySvc:   opts.MemoryService,
		artifactSvc: opts.ArtifactService,
		pluginCfg:   opts.PluginConfig,
		autoCreate:  opts.AutoCreateSession,
		liveSlots:   liveSlots,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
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
	q := req.URL.Query()
	appName := q.Get("appName")
	if appName == "" {
		appName = q.Get("app_name")
	}
	userID := q.Get("userId")
	if userID == "" {
		userID = q.Get("user_id")
	}
	sessionID := q.Get("sessionId")
	if sessionID == "" {
		sessionID = q.Get("session_id")
	}
	if appName == "" || userID == "" || sessionID == "" {
		http.Error(w, "appName, userId, and sessionId are required", http.StatusBadRequest)
		return
	}

	if s.liveSlots != nil {
		select {
		case s.liveSlots <- struct{}{}:
		default:
			http.Error(w, "live session limit reached", http.StatusServiceUnavailable)
			return
		}
		defer func() { <-s.liveSlots }()
	}

	ws, err := s.upgrader.Upgrade(w, req, nil)
	if err != nil {
		log.Printf("failed to upgrade to websocket: %v", err)
		return
	}
	defer ws.Close()

	r, err := runner.New(runner.Config{
		AppName:           appName,
		Agent:             s.agentA,
		SessionService:    s.sessionSvc,
		MemoryService:     s.memorySvc,
		ArtifactService:   s.artifactSvc,
		PluginConfig:      s.pluginCfg,
		AutoCreateSession: s.autoCreate,
	})
	if err != nil {
		log.Printf("failed to create runner: %v", err)
		ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, err.Error()))
		return
	}

	liveCfg := agent.LiveRunConfig{
		ResponseModalities:       []genai.Modality{genai.ModalityAudio},
		InputAudioTranscription:  &genai.AudioTranscriptionConfig{},
		OutputAudioTranscription: &genai.AudioTranscriptionConfig{},
		MaxLLMCalls:              100,
	}
	if s.voice != "" {
		liveCfg.SpeechConfig = &genai.SpeechConfig{
			VoiceConfig: &genai.VoiceConfig{
				PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
					VoiceName: s.voice,
				},
			},
		}
	}

	liveSession, eventIter, err := r.RunLive(req.Context(), userID, sessionID, liveCfg)
	if err != nil {
		log.Printf("RunLive failed: %v", err)
		ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, err.Error()))
		return
	}
	defer liveSession.Close()

	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		for {
			messageType, p, err := ws.ReadMessage()
			if err != nil {
				break
			}
			if messageType == websocket.BinaryMessage {
				_ = liveSession.Send(agent.LiveRequest{
					RealtimeInput: &genai.Blob{
						MIMEType: "audio/pcm;rate=16000",
						Data:     p,
					},
				})
			} else if messageType == websocket.TextMessage {
				var msg struct {
					Content *genai.Content `json:"content,omitempty"`
					Close   bool           `json:"close,omitempty"`
				}
				if err := json.Unmarshal(p, &msg); err != nil {
					log.Printf("failed to unmarshal client message: %v", err)
					continue
				}
				if msg.Close {
					_ = liveSession.Close()
					break
				}
				if msg.Content != nil {
					_ = liveSession.Send(agent.LiveRequest{Content: msg.Content})
				}
			}
		}
	}()

	for event, err := range eventIter {
		if err != nil {
			log.Printf("RunLive failed: %v", err)
			ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, err.Error()))
			break
		}
		if err := ws.WriteJSON(event); err != nil {
			if !errors.Is(err, websocket.ErrCloseSent) {
				log.Printf("WebSocket write error: %v", err)
			}
			break
		}
	}
	<-readerDone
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
