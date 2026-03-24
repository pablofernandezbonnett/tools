package supervisor

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"dev-edge/internal/config"
	"dev-edge/internal/gateway"
)

// Status describes the managed gateway lifecycle from the console's perspective.
type Status string

const (
	StatusStopped  Status = "stopped"
	StatusStarting Status = "starting"
	StatusRunning  Status = "running"
	StatusStopping Status = "stopping"
	StatusFailed   Status = "failed"
)

// State is a snapshot of the managed gateway lifecycle.
type State struct {
	Status    Status
	StartedAt time.Time
	StoppedAt time.Time
	LastError string
}

// Gateway manages an in-process Dev Edge gateway instance for the TUI session.
type Gateway struct {
	configPath string
	logf       func(level string, message string)

	mu    sync.RWMutex
	app   *gateway.App
	done  chan struct{}
	state State
}

// NewGateway creates a lifecycle manager for one Dev Edge config path.
func NewGateway(configPath string, logf func(level string, message string)) *Gateway {
	return &Gateway{
		configPath: configPath,
		logf:       logf,
		state: State{
			Status: StatusStopped,
		},
	}
}

// State returns the current supervisor state.
func (g *Gateway) State() State {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return g.state
}

// Start loads the config, builds the gateway, and serves it in the current process.
func (g *Gateway) Start() error {
	g.mu.Lock()
	switch g.state.Status {
	case StatusStarting, StatusRunning, StatusStopping:
		status := g.state.Status
		g.mu.Unlock()
		err := fmt.Errorf("gateway is already %s", status)
		g.logf("WARN", err.Error())
		return err
	}

	g.state.Status = StatusStarting
	g.state.LastError = ""
	g.state.StoppedAt = time.Time{}
	g.mu.Unlock()

	cfg, err := config.Load(g.configPath)
	if err != nil {
		g.fail(err)
		g.logf("ERROR", fmt.Sprintf("managed gateway start failed path=%s error=%v", g.configPath, err))
		return err
	}

	logger := log.New(&logWriter{sink: g.logf}, "", 0)
	logger.Printf("INFO managed gateway starting path=%s listen=%s routes=%d", g.configPath, cfg.Listen, len(cfg.Routes))
	if cfg.TLS.Enabled {
		logger.Printf("INFO tls enabled cert_file=%s key_file=%s", cfg.TLS.CertFile, cfg.TLS.KeyFile)
		if cfg.TLS.RedirectHTTPListen != "" {
			logger.Printf("INFO tls redirect_http_listen=%s", cfg.TLS.RedirectHTTPListen)
		}
	}
	for _, route := range cfg.Routes {
		logger.Printf(
			"INFO route path_prefix=%s target=%s strip_prefix=%t",
			route.PathPrefix,
			route.Target,
			route.StripPrefix,
		)
	}

	app, err := gateway.New(cfg, logger)
	if err != nil {
		g.fail(err)
		logger.Printf("ERROR managed gateway build failed error=%v", err)
		return err
	}

	done := make(chan struct{})

	g.mu.Lock()
	g.app = app
	g.done = done
	g.state.Status = StatusRunning
	g.state.StartedAt = time.Now()
	g.state.StoppedAt = time.Time{}
	g.state.LastError = ""
	g.mu.Unlock()

	go g.serve(app, done)
	return nil
}

// Stop shuts the managed gateway down gracefully.
func (g *Gateway) Stop(ctx context.Context) error {
	g.mu.Lock()
	if g.app == nil {
		status := g.state.Status
		g.mu.Unlock()
		err := fmt.Errorf("gateway is not running status=%s", status)
		g.logf("WARN", err.Error())
		return err
	}

	app := g.app
	done := g.done
	g.state.Status = StatusStopping
	g.mu.Unlock()

	g.logf("INFO", "managed gateway stopping")
	if err := app.Shutdown(ctx); err != nil {
		g.fail(err)
		g.logf("ERROR", fmt.Sprintf("managed gateway shutdown failed error=%v", err))
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

// Restart stops the current gateway if needed and starts it again with the same config.
func (g *Gateway) Restart(ctx context.Context) error {
	if state := g.State(); state.Status == StatusRunning || state.Status == StatusStarting || state.Status == StatusStopping {
		if err := g.Stop(ctx); err != nil {
			return err
		}
	}

	return g.Start()
}

// Close stops the managed gateway when the console exits.
func (g *Gateway) Close(ctx context.Context) error {
	state := g.State()
	if state.Status != StatusRunning && state.Status != StatusStarting && state.Status != StatusStopping {
		return nil
	}

	return g.Stop(ctx)
}

func (g *Gateway) serve(app *gateway.App, done chan struct{}) {
	err := app.ListenAndServe()

	g.mu.Lock()
	wasStopping := g.state.Status == StatusStopping
	g.app = nil
	g.done = nil
	if err != nil && !wasStopping {
		g.state.Status = StatusFailed
		g.state.LastError = err.Error()
		g.state.StoppedAt = time.Now()
	} else {
		g.state.Status = StatusStopped
		g.state.LastError = ""
		g.state.StoppedAt = time.Now()
	}
	g.mu.Unlock()

	if err != nil && !wasStopping {
		g.logf("ERROR", fmt.Sprintf("managed gateway stopped unexpectedly error=%v", err))
	} else {
		g.logf("INFO", "managed gateway stopped")
	}

	close(done)
}

func (g *Gateway) fail(err error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.app = nil
	g.done = nil
	g.state.Status = StatusFailed
	g.state.LastError = err.Error()
	g.state.StoppedAt = time.Now()
}

type logWriter struct {
	sink func(level string, message string)

	mu      sync.Mutex
	pending string
}

func (w *logWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.pending += string(p)
	for {
		newline := strings.IndexByte(w.pending, '\n')
		if newline == -1 {
			return len(p), nil
		}

		line := strings.TrimSpace(w.pending[:newline])
		w.pending = w.pending[newline+1:]
		if line == "" {
			continue
		}

		level, message := parseLogLine(line)
		w.sink(level, message)
	}
}

func parseLogLine(line string) (string, string) {
	for _, level := range []string{"INFO", "WARN", "ERROR"} {
		if strings.HasPrefix(line, level+" ") {
			return level, strings.TrimPrefix(line, level+" ")
		}
	}

	return "INFO", line
}
