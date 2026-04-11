package runtime

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"dev-edge/internal/config"
	"dev-edge/internal/doctor"
	"dev-edge/internal/supervisor"
)

const maxLogEntries = 200

// Status describes the probe state for a configured route.
type Status string

const (
	StatusUnknown  Status = "unknown"
	StatusUp       Status = "up"
	StatusDegraded Status = "degraded"
	StatusDown     Status = "down"
)

// RouteState describes a route as presented in the console.
type RouteState struct {
	PathPrefix  string
	Target      string
	StripPrefix bool
	ProbeURL    string
	Status      Status
	StatusCode  int
	Latency     time.Duration
	LastChecked time.Time
	LastError   string
}

// Snapshot is the immutable state rendered by the console.
type Snapshot struct {
	ConfigPath   string
	ManageDemo   bool
	Listen       string
	GeneratedAt  time.Time
	LoadError    string
	Service      supervisor.State
	Processes    []supervisor.ProcessState
	Gateway      GatewayState
	TLS          doctor.Report
	DoctorError  string
	Routes       []RouteState
	RoutesUp     int
	RoutesWarn   int
	RoutesDown   int
	FocusedRoute int
	Logs         []LogEntry
}

// GatewayState describes the local Dev Edge entrypoint itself.
type GatewayState struct {
	URL         string
	Status      Status
	StatusCode  int
	Latency     time.Duration
	LastChecked time.Time
	LastError   string
}

// LogEntry is a console-visible runtime log record.
type LogEntry struct {
	Time    time.Time
	Level   string
	Message string
}

// Options control how the console runtime manages local services.
type Options struct {
	ManageDemo bool
}

// Runtime owns console state collection and a small in-memory log buffer.
type Runtime struct {
	configPath string
	options    Options
	httpClient *http.Client
	service    *supervisor.Gateway
	stack      *supervisor.DemoStack

	mu          sync.RWMutex
	entries     []LogEntry
	snapshot    Snapshot
	routeStatus map[string]Status
	gatewaySeen bool
	gatewayUp   Status
}

// New creates a runtime collector for one Dev Edge config path.
func New(configPath string, options Options) *Runtime {
	runtime := &Runtime{
		configPath:  configPath,
		options:     options,
		httpClient:  &http.Client{Timeout: 2 * time.Second},
		routeStatus: make(map[string]Status),
	}

	runtime.service = supervisor.NewGateway(configPath, runtime.addLog)
	if options.ManageDemo {
		runtime.stack = supervisor.NewDemoStack(configPath, runtime.addLog)
	}
	return runtime
}

// Snapshot returns the last collected snapshot.
func (r *Runtime) Snapshot() Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return cloneSnapshot(r.snapshot)
}

// Refresh updates the state and emits INFO logs on the happy path.
func (r *Runtime) Refresh(ctx context.Context) Snapshot {
	return r.refresh(ctx, true)
}

// RefreshQuiet updates the state while keeping periodic happy-path logging quiet.
func (r *Runtime) RefreshQuiet(ctx context.Context) Snapshot {
	return r.refresh(ctx, false)
}

func (r *Runtime) refresh(ctx context.Context, verbose bool) Snapshot {
	now := time.Now()

	// Each refresh rebuilds a complete snapshot from the current config and live probes.
	// That keeps the UI simple because it only renders immutable state.
	snapshot := Snapshot{
		ConfigPath:  r.configPath,
		ManageDemo:  r.options.ManageDemo,
		GeneratedAt: now,
		Logs:        r.logEntries(),
	}
	if r.stack != nil {
		snapshot.Processes = r.stack.Processes()
		snapshot.Service = stackState(snapshot.Processes)
	} else {
		snapshot.Service = r.service.State()
		snapshot.Processes = []supervisor.ProcessState{
			{Name: "dev-edge", State: snapshot.Service},
		}
	}

	cfg, err := config.Load(r.configPath)
	if err != nil {
		snapshot.LoadError = err.Error()
		r.addLog("ERROR", fmt.Sprintf("could not load config path=%s error=%v", r.configPath, err))
		snapshot.Logs = r.logEntries()
		r.storeSnapshot(snapshot)
		return snapshot
	}

	snapshot.Listen = cfg.Listen
	if verbose {
		r.addLog("INFO", fmt.Sprintf("loaded config path=%s listen=%s routes=%d", r.configPath, cfg.Listen, len(cfg.Routes)))
	}

	report, err := doctor.Inspect(cfg, now)
	if err != nil {
		snapshot.DoctorError = err.Error()
		r.addLog("WARN", fmt.Sprintf("doctor check failed path=%s error=%v", r.configPath, err))
	} else {
		snapshot.TLS = report
		if verbose {
			if report.TLSEnabled {
				r.addLog("INFO", fmt.Sprintf("tls enabled cert_file=%s key_file=%s", report.CertFile, report.KeyFile))
			} else {
				r.addLog("INFO", "tls disabled")
			}
		}
		for _, warning := range report.Warnings {
			if verbose {
				r.addLog("WARN", warning)
			}
		}
	}

	snapshot.Gateway = probeGateway(ctx, cfg)
	r.logGatewayStatus(snapshot.Gateway, verbose)

	snapshot.Routes = make([]RouteState, 0, len(cfg.Routes))
	for _, route := range cfg.Routes {
		routeState := probeRoute(ctx, r.httpClient, route)
		snapshot.Routes = append(snapshot.Routes, routeState)
		r.logRouteStatus(routeState, verbose)

		switch routeState.Status {
		case StatusUp:
			snapshot.RoutesUp++
		case StatusDegraded:
			snapshot.RoutesWarn++
		case StatusDown:
			snapshot.RoutesDown++
		default:
			snapshot.RoutesWarn++
		}
	}

	if len(snapshot.Routes) == 0 {
		snapshot.FocusedRoute = -1
	}

	if verbose {
		r.addLog(
			"INFO",
			fmt.Sprintf(
				"snapshot updated routes=%d up=%d degraded=%d down=%d",
				len(snapshot.Routes),
				snapshot.RoutesUp,
				snapshot.RoutesWarn,
				snapshot.RoutesDown,
			),
		)
	}

	snapshot.Logs = r.logEntries()
	r.storeSnapshot(snapshot)
	return snapshot
}

func (r *Runtime) storeSnapshot(snapshot Snapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot.Logs = cloneLogs(snapshot.Logs)
	r.snapshot = snapshot
}

func (r *Runtime) logEntries() []LogEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return cloneLogs(r.entries)
}

func (r *Runtime) addLog(level string, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries = append(r.entries, LogEntry{
		Time:    time.Now(),
		Level:   level,
		Message: message,
	})

	if len(r.entries) > maxLogEntries {
		r.entries = append([]LogEntry(nil), r.entries[len(r.entries)-maxLogEntries:]...)
	}
}

// StartGateway starts the managed Dev Edge gateway for the current TUI session.
func (r *Runtime) StartGateway() error {
	if r.stack != nil {
		return r.stack.Start()
	}

	return r.service.Start()
}

// StopGateway stops the managed Dev Edge gateway gracefully.
func (r *Runtime) StopGateway(ctx context.Context) error {
	if r.stack != nil {
		return r.stack.Stop(ctx)
	}

	return r.service.Stop(ctx)
}

// RestartGateway restarts the managed Dev Edge gateway.
func (r *Runtime) RestartGateway(ctx context.Context) error {
	if r.stack != nil {
		return r.stack.Restart(ctx)
	}

	return r.service.Restart(ctx)
}

// Close stops the managed gateway before the console exits.
func (r *Runtime) Close(ctx context.Context) error {
	if r.stack != nil {
		return r.stack.Close(ctx)
	}

	return r.service.Close(ctx)
}

func stackState(processes []supervisor.ProcessState) supervisor.State {
	state := supervisor.State{Status: supervisor.StatusStopped}
	if len(processes) == 0 {
		return state
	}

	allRunning := true
	anyStarting := false
	anyStopping := false
	var latestStart time.Time
	var latestStop time.Time
	for _, process := range processes {
		switch process.State.Status {
		case supervisor.StatusFailed:
			return process.State
		case supervisor.StatusStarting:
			anyStarting = true
		case supervisor.StatusStopping:
			anyStopping = true
		case supervisor.StatusRunning:
		default:
			allRunning = false
		}

		if process.State.Status != supervisor.StatusRunning {
			allRunning = false
		}
		if process.State.StartedAt.After(latestStart) {
			latestStart = process.State.StartedAt
		}
		if process.State.StoppedAt.After(latestStop) {
			latestStop = process.State.StoppedAt
		}
		if process.State.LastError != "" && state.LastError == "" {
			state.LastError = process.State.LastError
		}
	}

	switch {
	case allRunning:
		state.Status = supervisor.StatusRunning
	case anyStarting:
		state.Status = supervisor.StatusStarting
	case anyStopping:
		state.Status = supervisor.StatusStopping
	default:
		state.Status = supervisor.StatusStopped
	}

	state.StartedAt = latestStart
	state.StoppedAt = latestStop
	return state
}

func (r *Runtime) logRouteStatus(route RouteState, verbose bool) {
	r.mu.Lock()
	previous, seen := r.routeStatus[route.PathPrefix]
	r.routeStatus[route.PathPrefix] = route.Status
	r.mu.Unlock()

	// Periodic refreshes should surface state transitions, not spam the same line forever.
	if !verbose && seen && previous == route.Status {
		return
	}

	switch route.Status {
	case StatusUp:
		if seen && previous != StatusUp {
			r.addLog("INFO", fmt.Sprintf("route probe recovered path_prefix=%s probe_url=%s", route.PathPrefix, route.ProbeURL))
		}
	case StatusDegraded:
		r.addLog(
			"WARN",
			fmt.Sprintf(
				"route probe degraded path_prefix=%s status=%d probe_url=%s",
				route.PathPrefix,
				route.StatusCode,
				route.ProbeURL,
			),
		)
	case StatusDown:
		r.addLog(
			"ERROR",
			fmt.Sprintf(
				"route probe failed path_prefix=%s probe_url=%s error=%s",
				route.PathPrefix,
				route.ProbeURL,
				route.LastError,
			),
		)
	case StatusUnknown:
		if verbose {
			r.addLog("WARN", fmt.Sprintf("route probe is unknown path_prefix=%s probe_url=%s", route.PathPrefix, route.ProbeURL))
		}
	}
}

func (r *Runtime) logGatewayStatus(gateway GatewayState, verbose bool) {
	r.mu.Lock()
	previous := r.gatewayUp
	seen := r.gatewaySeen
	r.gatewayUp = gateway.Status
	r.gatewaySeen = true
	r.mu.Unlock()

	if !verbose && seen && previous == gateway.Status {
		return
	}

	message := fmt.Sprintf(
		"gateway probe status=%s url=%s",
		gateway.Status,
		gateway.URL,
	)
	if gateway.StatusCode != 0 {
		message = fmt.Sprintf("%s status_code=%d", message, gateway.StatusCode)
	}
	if gateway.LastError != "" {
		message = fmt.Sprintf("%s error=%s", message, gateway.LastError)
	}

	switch gateway.Status {
	case StatusUp:
		if seen && previous != StatusUp {
			r.addLog("INFO", fmt.Sprintf("gateway recovered url=%s", gateway.URL))
		} else if verbose {
			r.addLog("INFO", message)
		}
	case StatusDegraded:
		r.addLog("WARN", message)
	case StatusDown, StatusUnknown:
		r.addLog("ERROR", message)
	}
}

func probeGateway(ctx context.Context, cfg config.Config) GatewayState {
	state := GatewayState{
		URL:    gatewayProbeURL(cfg),
		Status: StatusUnknown,
	}

	client, err := gatewayHTTPClient(cfg)
	if err != nil {
		state.Status = StatusDown
		state.LastChecked = time.Now()
		state.LastError = err.Error()
		return state
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, state.URL, nil)
	if err != nil {
		state.Status = StatusDown
		state.LastChecked = time.Now()
		state.LastError = err.Error()
		return state
	}

	startedAt := time.Now()
	response, err := client.Do(request)
	if err != nil {
		state.Status = StatusDown
		state.LastChecked = time.Now()
		state.Latency = time.Since(startedAt)
		state.LastError = err.Error()
		return state
	}
	defer response.Body.Close()

	state.StatusCode = response.StatusCode
	state.LastChecked = time.Now()
	state.Latency = time.Since(startedAt)

	if response.StatusCode >= http.StatusInternalServerError {
		state.Status = StatusDegraded
		state.LastError = response.Status
		return state
	}

	state.Status = StatusUp
	return state
}

func probeRoute(ctx context.Context, client *http.Client, route config.Route) RouteState {
	probeURL := routeProbeURL(route)
	state := RouteState{
		PathPrefix:  route.PathPrefix,
		Target:      route.Target,
		StripPrefix: route.StripPrefix,
		ProbeURL:    probeURL,
		Status:      StatusUnknown,
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL, nil)
	if err != nil {
		state.Status = StatusDown
		state.LastChecked = time.Now()
		state.LastError = err.Error()
		return state
	}

	startedAt := time.Now()
	response, err := client.Do(request)
	if err != nil {
		state.Status = StatusDown
		state.LastChecked = time.Now()
		state.Latency = time.Since(startedAt)
		state.LastError = err.Error()
		return state
	}
	defer response.Body.Close()

	state.StatusCode = response.StatusCode
	state.LastChecked = time.Now()
	state.Latency = time.Since(startedAt)

	if response.StatusCode >= http.StatusInternalServerError {
		state.Status = StatusDegraded
		state.LastError = response.Status
		return state
	}

	state.Status = StatusUp
	return state
}

func gatewayProbeURL(cfg config.Config) string {
	scheme := "http"
	host := listenerHost(cfg.Listen, "127.0.0.1")
	if cfg.TLS.Enabled {
		scheme = "https"
	}

	return listenerURL(scheme, cfg.Listen, host) + "/"
}

func routeProbeURL(route config.Route) string {
	targetURL, err := url.Parse(route.Target)
	if err != nil {
		return route.Target
	}

	// The route probe follows the same path-shape that the proxy would send upstream.
	// When strip_prefix is true we probe the upstream root/path directly; otherwise we include the route prefix.
	probePath := targetURL.Path
	if probePath == "" {
		probePath = "/"
	}

	if !route.StripPrefix && route.PathPrefix != "/" {
		probePath = joinURLPath(targetURL.Path, route.PathPrefix)
	}

	targetCopy := *targetURL
	targetCopy.Path = probePath
	targetCopy.RawPath = ""
	return targetCopy.String()
}

func gatewayHTTPClient(cfg config.Config) (*http.Client, error) {
	if !cfg.TLS.Enabled {
		return http.DefaultClient, nil
	}

	certificatePEM, err := os.ReadFile(cfg.TLS.CertFile)
	if err != nil {
		return nil, fmt.Errorf("read tls certificate: %w", err)
	}

	rootCAs := x509.NewCertPool()
	if !rootCAs.AppendCertsFromPEM(certificatePEM) {
		return nil, fmt.Errorf("append tls certificate to root pool")
	}

	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs: rootCAs,
			},
		},
		Timeout: 2 * time.Second,
	}, nil
}

func listenerURL(scheme string, addr string, host string) string {
	listenPort := listenerPort(addr)
	if listenPort == "" {
		return scheme + "://" + host
	}

	if (scheme == "http" && listenPort == "80") || (scheme == "https" && listenPort == "443") {
		return scheme + "://" + host
	}

	return scheme + "://" + net.JoinHostPort(host, listenPort)
}

func listenerHost(addr string, fallback string) string {
	host, _, err := net.SplitHostPort(addr)
	if err == nil && host != "" {
		return host
	}

	return fallback
}

func listenerPort(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err == nil {
		return port
	}

	if strings.HasPrefix(addr, ":") {
		return strings.TrimPrefix(addr, ":")
	}

	return ""
}

func joinURLPath(basePath string, requestPath string) string {
	if requestPath == "" {
		requestPath = "/"
	}

	if basePath == "" {
		if strings.HasPrefix(requestPath, "/") {
			return requestPath
		}

		return "/" + requestPath
	}

	hasTrailingSlash := strings.HasSuffix(basePath, "/")
	hasLeadingSlash := strings.HasPrefix(requestPath, "/")

	switch {
	case hasTrailingSlash && hasLeadingSlash:
		return basePath + requestPath[1:]
	case !hasTrailingSlash && !hasLeadingSlash:
		return basePath + "/" + requestPath
	default:
		return basePath + requestPath
	}
}

func cloneSnapshot(snapshot Snapshot) Snapshot {
	clone := snapshot
	clone.Routes = append([]RouteState(nil), snapshot.Routes...)
	clone.Logs = cloneLogs(snapshot.Logs)
	return clone
}

func cloneLogs(entries []LogEntry) []LogEntry {
	return append([]LogEntry(nil), entries...)
}
