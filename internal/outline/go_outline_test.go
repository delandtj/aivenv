package outline

import (
	"strings"
	"testing"
)

func TestGoOutline(t *testing.T) {
	src := `package server

import (
	"net/http"
	"encoding/json"
)

type Config struct {
	Host string
	Port int
	DB   string
}

type Server struct {
	config Config
	mux    *http.ServeMux
}

func NewServer(cfg Config) *Server {
	return &Server{config: cfg}
}

func (s *Server) Start() error {
	return http.ListenAndServe(s.config.Host, s.mux)
}

func (s *Server) Stop() {
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
`
	result := Generate("server.go", src)

	checks := []string{
		"server.go",
		"Config",
		"Server",
		"NewServer",
		"Start",
		"Stop",
		"handleHealth",
		"type",
		"func",
		"method",
	}
	for _, c := range checks {
		if !strings.Contains(result, c) {
			t.Errorf("outline should contain %q, got:\n%s", c, result)
		}
	}

	// Should contain struct field counts
	if !strings.Contains(result, "3 fields") {
		t.Errorf("should count Config fields (3), got:\n%s", result)
	}
}

func TestGoOutlineImports(t *testing.T) {
	src := `package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Args)
}
`
	result := Generate("main.go", src)
	if !strings.Contains(result, "imports:") {
		t.Errorf("should show imports, got:\n%s", result)
	}
	if !strings.Contains(result, "fmt") {
		t.Errorf("should list fmt import, got:\n%s", result)
	}
}
