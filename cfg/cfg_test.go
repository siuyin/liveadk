package cfg

import (
	"strings"
	"testing"
)

func TestNormaliseBasePath(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: "/"},
		{name: "root", in: "/", want: "/"},
		{name: "relative", in: "demo", want: "/demo/"},
		{name: "leading slash", in: "/demo", want: "/demo/"},
		{name: "trailing slash", in: "demo/", want: "/demo/"},
		{name: "both", in: "/demo/", want: "/demo/"},
		{name: "nested", in: "a/b", want: "/a/b/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormaliseBasePath(tt.in); got != tt.want {
				t.Fatalf("NormaliseBasePath(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNewSessionID(t *testing.T) {
	first := NewSessionID()
	second := NewSessionID()

	if !strings.HasPrefix(first, "demo-session-") {
		t.Fatalf("NewSessionID() = %q, want demo-session- prefix", first)
	}
	if first == second {
		t.Fatalf("NewSessionID() returned duplicate value %q", first)
	}
}
