package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/binn/defi-portfolio-tracker/internal/portfolio"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/gorilla/websocket"
)

type Server struct {
	r   *chi.Mux
	svc *portfolio.Service
	up  websocket.Upgrader
}

func New(svc *portfolio.Service) *Server {
	s := &Server{
		r:   chi.NewRouter(),
		svc: svc,
		up:  websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
	}
	s.r.Use(middleware.Logger, middleware.Recoverer, middleware.Timeout(15*time.Second))
	s.r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
	}))
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.r.ServeHTTP(w, r) }

func (s *Server) routes() {
	s.r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	s.r.Get("/api/portfolio/{addr}", s.handlePortfolio)
	s.r.Get("/api/stream", s.handleStream)
}

func (s *Server) handlePortfolio(w http.ResponseWriter, r *http.Request) {
	addr := chi.URLParam(r, "addr")
	p, err := s.svc.Get(r.Context(), addr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	if addr == "" {
		http.Error(w, "address required", http.StatusBadRequest)
		return
	}
	conn, err := s.up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-t.C:
			p, err := s.svc.Get(r.Context(), addr)
			if err != nil {
				continue
			}
			if err := conn.WriteJSON(p); err != nil {
				return
			}
		}
	}
}
