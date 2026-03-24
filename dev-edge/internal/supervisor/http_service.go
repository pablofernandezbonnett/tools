package supervisor

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// HTTPService manages one in-process HTTP server exposed through the console.
type HTTPService struct {
	name         string
	addr         string
	buildHandler func(*log.Logger) http.Handler
	logf         func(level string, message string)

	mu     sync.RWMutex
	server *http.Server
	done   chan struct{}
	state  State
}

// NewHTTPService creates a managed HTTP service with a named logger.
func NewHTTPService(name string, addr string, buildHandler func(*log.Logger) http.Handler, logf func(level string, message string)) *HTTPService {
	return &HTTPService{
		name:         name,
		addr:         addr,
		buildHandler: buildHandler,
		logf:         logf,
		state: State{
			Status: StatusStopped,
		},
	}
}

// Name returns the service name used in the TUI.
func (s *HTTPService) Name() string {
	return s.name
}

// State returns the current lifecycle state for the HTTP service.
func (s *HTTPService) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.state
}

// Start serves the HTTP handler on its configured address.
func (s *HTTPService) Start() error {
	s.mu.Lock()
	switch s.state.Status {
	case StatusStarting, StatusRunning, StatusStopping:
		status := s.state.Status
		s.mu.Unlock()
		err := fmt.Errorf("%s is already %s", s.name, status)
		s.logf("WARN", err.Error())
		return err
	}

	s.state.Status = StatusStarting
	s.state.LastError = ""
	s.state.StoppedAt = time.Time{}
	s.mu.Unlock()

	logger := log.New(&logWriter{sink: s.prefixedLogf}, "", 0)
	server := &http.Server{
		Addr:              s.addr,
		Handler:           s.buildHandler(logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	done := make(chan struct{})

	s.mu.Lock()
	s.server = server
	s.done = done
	s.state.Status = StatusRunning
	s.state.StartedAt = time.Now()
	s.state.StoppedAt = time.Time{}
	s.state.LastError = ""
	s.mu.Unlock()

	s.prefixedLogf("INFO", fmt.Sprintf("%s listening addr=%s", s.name, s.addr))
	go s.serve(server, done)
	return nil
}

// Stop gracefully shuts the HTTP service down.
func (s *HTTPService) Stop(ctx context.Context) error {
	s.mu.Lock()
	if s.server == nil {
		status := s.state.Status
		s.mu.Unlock()
		err := fmt.Errorf("%s is not running status=%s", s.name, status)
		s.logf("WARN", err.Error())
		return err
	}

	server := s.server
	done := s.done
	s.state.Status = StatusStopping
	s.mu.Unlock()

	s.prefixedLogf("INFO", fmt.Sprintf("%s stopping", s.name))
	if err := server.Shutdown(ctx); err != nil {
		s.fail(err)
		s.prefixedLogf("ERROR", fmt.Sprintf("%s shutdown failed error=%v", s.name, err))
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

func (s *HTTPService) Close(ctx context.Context) error {
	state := s.State()
	if state.Status != StatusRunning && state.Status != StatusStarting && state.Status != StatusStopping {
		return nil
	}

	return s.Stop(ctx)
}

func (s *HTTPService) serve(server *http.Server, done chan struct{}) {
	err := server.ListenAndServe()

	s.mu.Lock()
	wasStopping := s.state.Status == StatusStopping
	s.server = nil
	s.done = nil
	if err != nil && !errors.Is(err, http.ErrServerClosed) && !wasStopping {
		s.state.Status = StatusFailed
		s.state.LastError = err.Error()
		s.state.StoppedAt = time.Now()
	} else {
		s.state.Status = StatusStopped
		s.state.LastError = ""
		s.state.StoppedAt = time.Now()
	}
	s.mu.Unlock()

	if err != nil && !errors.Is(err, http.ErrServerClosed) && !wasStopping {
		s.prefixedLogf("ERROR", fmt.Sprintf("%s stopped unexpectedly error=%v", s.name, err))
	} else {
		s.prefixedLogf("INFO", fmt.Sprintf("%s stopped", s.name))
	}

	close(done)
}

func (s *HTTPService) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.server = nil
	s.done = nil
	s.state.Status = StatusFailed
	s.state.LastError = err.Error()
	s.state.StoppedAt = time.Now()
}

func (s *HTTPService) prefixedLogf(level string, message string) {
	s.logf(level, fmt.Sprintf("[%s] %s", s.name, message))
}
