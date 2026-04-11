package runtime

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dev-edge/internal/config"
	"dev-edge/internal/supervisor"
)

func TestRouteProbeURL(t *testing.T) {
	testCases := []struct {
		name  string
		route config.Route
		want  string
	}{
		{
			name: "strip prefix keeps upstream root",
			route: config.Route{
				PathPrefix:  "/api",
				Target:      "http://localhost:3001",
				StripPrefix: true,
			},
			want: "http://localhost:3001/",
		},
		{
			name: "preserve prefix probes through same upstream path",
			route: config.Route{
				PathPrefix:  "/auth",
				Target:      "http://localhost:3002/base",
				StripPrefix: false,
			},
			want: "http://localhost:3002/base/auth",
		},
		{
			name: "root route probes root",
			route: config.Route{
				PathPrefix:  "/",
				Target:      "http://localhost:3000",
				StripPrefix: false,
			},
			want: "http://localhost:3000/",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := routeProbeURL(tc.route)
			if got != tc.want {
				t.Fatalf("routeProbeURL(%+v) = %q, want %q", tc.route, got, tc.want)
			}
		})
	}
}

func TestGatewayProbeURL(t *testing.T) {
	testCases := []struct {
		name string
		cfg  config.Config
		want string
	}{
		{
			name: "http gateway uses loopback host",
			cfg: config.Config{
				Listen: "127.0.0.1:8080",
			},
			want: "http://127.0.0.1:8080/",
		},
		{
			name: "https gateway reuses the configured loopback host",
			cfg: config.Config{
				Listen: "127.0.0.1:8443",
				TLS: config.TLSConfig{
					Enabled: true,
				},
			},
			want: "https://127.0.0.1:8443/",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := gatewayProbeURL(tc.cfg)
			if got != tc.want {
				t.Fatalf("gatewayProbeURL(%+v) = %q, want %q", tc.cfg, got, tc.want)
			}
		})
	}
}

func TestProbeRouteTreatsClientErrorsAsUpstreamReachable(t *testing.T) {
	client := &http.Client{
		Transport: statusRoundTripper{
			handlers: map[string]http.Handler{
				"api.invalid": http.HandlerFunc(httpStatusHandler(404)),
			},
		},
	}

	route := config.Route{
		PathPrefix:  "/api",
		Target:      "http://api.invalid",
		StripPrefix: true,
	}

	state := probeRoute(t.Context(), client, route)
	if state.Status != StatusUp {
		t.Fatalf("probeRoute status = %s, want %s", state.Status, StatusUp)
	}
	if state.StatusCode != 404 {
		t.Fatalf("probeRoute status code = %d, want 404", state.StatusCode)
	}
}

func TestProbeRouteTreatsServerErrorsAsDegraded(t *testing.T) {
	client := &http.Client{
		Transport: statusRoundTripper{
			handlers: map[string]http.Handler{
				"api.invalid": http.HandlerFunc(httpStatusHandler(503)),
			},
		},
	}

	route := config.Route{
		PathPrefix:  "/api",
		Target:      "http://api.invalid",
		StripPrefix: true,
	}

	state := probeRoute(t.Context(), client, route)
	if state.Status != StatusDegraded {
		t.Fatalf("probeRoute status = %s, want %s", state.Status, StatusDegraded)
	}
	if state.StatusCode != 503 {
		t.Fatalf("probeRoute status code = %d, want 503", state.StatusCode)
	}
}

func TestStackStateAllRunning(t *testing.T) {
	now := time.Now()
	processes := []supervisor.ProcessState{
		{Name: "demo-web", State: supervisor.State{Status: supervisor.StatusRunning, StartedAt: now}},
		{Name: "demo-api", State: supervisor.State{Status: supervisor.StatusRunning, StartedAt: now.Add(1 * time.Second)}},
		{Name: "demo-auth", State: supervisor.State{Status: supervisor.StatusRunning, StartedAt: now.Add(2 * time.Second)}},
		{Name: "dev-edge", State: supervisor.State{Status: supervisor.StatusRunning, StartedAt: now.Add(3 * time.Second)}},
	}

	state := stackState(processes)
	if state.Status != supervisor.StatusRunning {
		t.Fatalf("stackState status = %s, want %s", state.Status, supervisor.StatusRunning)
	}
	if !state.StartedAt.Equal(now.Add(3 * time.Second)) {
		t.Fatalf("stackState startedAt = %s, want %s", state.StartedAt, now.Add(3*time.Second))
	}
}

func TestStackStateReturnsFailedProcessImmediately(t *testing.T) {
	processes := []supervisor.ProcessState{
		{Name: "demo-web", State: supervisor.State{Status: supervisor.StatusRunning}},
		{Name: "demo-api", State: supervisor.State{Status: supervisor.StatusFailed, LastError: "boom"}},
	}

	state := stackState(processes)
	if state.Status != supervisor.StatusFailed {
		t.Fatalf("stackState status = %s, want %s", state.Status, supervisor.StatusFailed)
	}
	if state.LastError != "boom" {
		t.Fatalf("stackState lastError = %q, want %q", state.LastError, "boom")
	}
}

func httpStatusHandler(status int) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}
}

type statusRoundTripper struct {
	handlers map[string]http.Handler
}

func (t statusRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	handler, ok := t.handlers[req.URL.Host]
	if !ok {
		return nil, fmt.Errorf("unexpected upstream host %q", req.URL.Host)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req.Clone(req.Context()))
	return recorder.Result(), nil
}
