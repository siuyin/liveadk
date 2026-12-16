package main

import (
	"os"
	"testing"
)

func TestGetPortDefault(t *testing.T) {
	os.Unsetenv("PORT")
	got := getPort()
	want := "8080"
	if got != want {
		t.Errorf("getPort() = %q, want %q", got, want)
	}
}

func TestGetPortEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	defer os.Unsetenv("PORT")
	got := getPort()
	want := "9090"
	if got != want {
		t.Errorf("getPort() = %q, want %q", got, want)
	}
}
