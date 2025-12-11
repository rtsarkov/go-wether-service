package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type Config struct {
	Port         string        `default:"8080" yaml:"port" env:"SERVER_PORT"`
	ReadTimeout  time.Duration `default:"10s" yaml:"read_timeout" env:"SERVER_READ_TIMEOUT"`
	WriteTimeout time.Duration `default:"15s" yaml:"write_timeout" env:"SERVER_WRITE_TIMEOUT"`
	IdleTimeout  time.Duration `default:"60s" yaml:"idle_timeout" env:"SERVER_IDLE_TIMEOUT"`
}

type Server struct {
	Server *http.Server
}

func New(router http.Handler, c Config) *Server {
	port := c.Port
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  c.ReadTimeout,
		WriteTimeout: c.WriteTimeout,
		IdleTimeout:  c.IdleTimeout,
	}

	return &Server{Server: srv}
}

func (s *Server) Start() error {
	return s.Server.ListenAndServe()
}

func (s *Server) Close(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err := s.Server.Shutdown(ctx)
	slog.Info("Http server is stopped", "error", err)
}
