package api

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/sathyabhat/murdermittens/agent"
)

type Server struct {
	registry *agent.Registry
	server   *http.Server
	mu       sync.RWMutex
}

func NewServer(addr string, registry *agent.Registry) *Server {
	s := &Server{
		registry: registry,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)

	s.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	return s
}

func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

func (s *Server) Stop() error {
	ctx := s.server.Shutdown(nil)
	return ctx
}

type HealthResponse struct {
	Status string              `json:"status"`
	Agents []agent.AgentHealth `json:"agents"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	health := s.registry.GetHealth()

	status := "ok"
	for _, h := range health {
		if h.Status != agent.HealthStatusHealthy {
			status = "degraded"
			break
		}
	}

	response := HealthResponse{
		Status: status,
		Agents: health,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
