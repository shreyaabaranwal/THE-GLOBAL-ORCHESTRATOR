package api

import (
	"log"
	"net/http"
)

type Server struct {
	addr string
}

func NewServer(addr string) *Server {
	return &Server{addr: addr}
}

func (s *Server) Start() error {
	mux := NewRouter()
	handler := withCORS(mux)
	log.Printf("control plane API listening on %s", s.addr)
	return http.ListenAndServe(s.addr, handler)
}