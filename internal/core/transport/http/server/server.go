package core_http_server

import (
	"context"
	"net/http"
)

type HTTPServer struct {
	mux    *http.ServeMux
	config Config
}

func NewHTTPServer(config Config) *HTTPServer {
	return &HTTPServer{
		mux:    http.NewServeMux(),
		config: config,
	}
}

func (h *HTTPServer) Run(ctx context.Context) error {
	_ = &http.Server{
		Addr:    h.config.Addr,
		Handler: h.mux,
	}
	return nil
}
