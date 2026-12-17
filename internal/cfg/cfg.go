// Package cfg loads runtime configuration from environment variables.
package cfg

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/siuyin/dflt"
)

// Config holds the environment-driven settings for a live agent server.
type Config struct {
	Port      string
	ModelName string
	BasePath  string
	UserID    string
}

// FromEnv loads configuration from environment variables with defaults.
func FromEnv() Config {
	return Config{
		Port:      dflt.EnvString("PORT", "8080"),
		ModelName: dflt.EnvString("MODEL_NAME", "gemini-4-live"),
		BasePath:  NormaliseBasePath(dflt.EnvString("BASE_PATH", "/")),
		UserID:    dflt.EnvString("USER_ID", "demo-user"),
	}
}

// NormaliseBasePath ensures a non-root base path starts and ends with a slash.
func NormaliseBasePath(p string) string {
	if p == "" || p == "/" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return p
}

// NewSessionID returns a random session identifier.
func NewSessionID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("demo-session-%d", time.Now().UnixNano())
	}
	return "demo-session-" + hex.EncodeToString(b)
}
