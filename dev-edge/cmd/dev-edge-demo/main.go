package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"dev-edge/internal/config"
)

const defaultReadyTimeout = 20 * time.Second

type serviceSpec struct {
	name         string
	buildTarget  string
	args         []string
	readyCheck   readyCheck
	startMessage string
	readyMessage string
}

type readyCheck struct {
	url            string
	client         *http.Client
	acceptStatuses map[int]struct{}
}

type serviceProcess struct {
	spec serviceSpec
	cmd  *exec.Cmd
}

func main() {
	configPath := flag.String("config", "./dev-edge.example.json", "Path to the demo config file")
	readyTimeout := flag.Duration("ready-timeout", defaultReadyTimeout, "Maximum time to wait for each service to become ready")
	flag.Parse()

	if err := run(*configPath, *readyTimeout); err != nil {
		errorf("runner failed error=%v", err)
		os.Exit(1)
	}
}

func run(configPath string, readyTimeout time.Duration) error {
	moduleRoot, err := findModuleRoot()
	if err != nil {
		return err
	}

	absoluteConfigPath, err := filepath.Abs(configPath)
	if err != nil {
		return fmt.Errorf("resolve config path: %w", err)
	}

	cfg, err := config.Load(absoluteConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	buildDir, err := os.MkdirTemp("", "dev-edge-demo-*")
	if err != nil {
		return fmt.Errorf("create temp build directory: %w", err)
	}
	defer os.RemoveAll(buildDir)

	infof("building demo binaries temp_dir=%s", buildDir)
	binaries, err := buildBinaries(ctx, moduleRoot, buildDir)
	if err != nil {
		return err
	}

	specs, err := makeServiceSpecs(cfg, absoluteConfigPath, binaries)
	if err != nil {
		return err
	}

	processes := make([]serviceProcess, 0, len(specs))
	exitResults := make(chan error, len(specs))

	for _, spec := range specs {
		infof("%s", spec.startMessage)

		process, err := startService(ctx, moduleRoot, spec, exitResults)
		if err != nil {
			stopProcesses(processes)
			return err
		}

		if process.cmd != nil {
			processes = append(processes, process)
		}

		if err := waitForReady(ctx, spec.readyCheck, readyTimeout); err != nil {
			stopProcesses(processes)
			return fmt.Errorf("wait for %s: %w", spec.name, err)
		}

		infof("%s", spec.readyMessage)
	}

	printReadySummary(cfg)
	infof("press Ctrl+C to stop all services")

	waitErr := waitForExit(ctx, exitResults, len(processes))
	stopProcesses(processes)

	if waitErr != nil && !errors.Is(waitErr, context.Canceled) {
		return waitErr
	}

	return nil
}

func buildBinaries(ctx context.Context, moduleRoot string, buildDir string) (map[string]string, error) {
	targets := []string{
		"demo-web",
		"demo-api",
		"demo-auth",
		"dev-edge",
	}

	binaries := make(map[string]string, len(targets))
	for _, target := range targets {
		outputPath := filepath.Join(buildDir, target)
		command := exec.CommandContext(ctx, "go", "build", "-o", outputPath, "./cmd/"+target)
		command.Dir = moduleRoot
		command.Env = os.Environ()

		output, err := command.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("build %s: %w\n%s", target, err, strings.TrimSpace(string(output)))
		}

		binaries[target] = outputPath
		infof("built binary name=%s path=%s", target, outputPath)
	}

	return binaries, nil
}

func makeServiceSpecs(cfg config.Config, configPath string, binaries map[string]string) ([]serviceSpec, error) {
	gatewayScheme := "http"
	if cfg.TLS.Enabled {
		gatewayScheme = "https"
	}

	gatewayURL := listenerURL(gatewayScheme, cfg.Listen, gatewayHealthHost(cfg))
	gatewayClient, err := newHTTPClient(cfg)
	if err != nil {
		return nil, err
	}

	specs := []serviceSpec{
		{
			name:         "demo-web",
			buildTarget:  binaries["demo-web"],
			startMessage: "starting demo-web upstream",
			readyMessage: "demo-web ready url=http://127.0.0.1:3000/",
			readyCheck: readyCheck{
				url:            "http://127.0.0.1:3000/",
				client:         http.DefaultClient,
				acceptStatuses: acceptStatuses(http.StatusOK),
			},
		},
		{
			name:         "demo-api",
			buildTarget:  binaries["demo-api"],
			startMessage: "starting demo-api upstream",
			readyMessage: "demo-api ready url=http://127.0.0.1:3001/message?via=demo-runner",
			readyCheck: readyCheck{
				url:            "http://127.0.0.1:3001/message?via=demo-runner",
				client:         http.DefaultClient,
				acceptStatuses: acceptStatuses(http.StatusOK),
			},
		},
		{
			name:         "demo-auth",
			buildTarget:  binaries["demo-auth"],
			startMessage: "starting demo-auth upstream",
			readyMessage: "demo-auth ready url=http://127.0.0.1:3002/me",
			readyCheck: readyCheck{
				url:            "http://127.0.0.1:3002/me",
				client:         http.DefaultClient,
				acceptStatuses: acceptStatuses(http.StatusOK, http.StatusUnauthorized),
			},
		},
		{
			name:         "dev-edge",
			buildTarget:  binaries["dev-edge"],
			args:         []string{"-config", configPath},
			startMessage: fmt.Sprintf("starting gateway config=%s", configPath),
			readyMessage: fmt.Sprintf("gateway ready url=%s", gatewayURL),
			readyCheck: readyCheck{
				url:            gatewayURL,
				client:         gatewayClient,
				acceptStatuses: acceptStatuses(http.StatusOK),
			},
		},
	}

	if cfg.TLS.Enabled && cfg.TLS.RedirectHTTPListen != "" {
		redirectURL := listenerURL("http", cfg.TLS.RedirectHTTPListen, "127.0.0.1") + "/"
		specs = append(specs, serviceSpec{
			name:         "dev-edge-redirect",
			startMessage: "waiting for HTTP redirect entrypoint",
			readyMessage: fmt.Sprintf("redirect ready url=%s", redirectURL),
			readyCheck: readyCheck{
				url:            redirectURL,
				client:         redirectClient(),
				acceptStatuses: acceptStatuses(http.StatusMovedPermanently, http.StatusPermanentRedirect, http.StatusFound, http.StatusTemporaryRedirect),
			},
		})
	}

	return specs, nil
}

func startService(ctx context.Context, moduleRoot string, spec serviceSpec, exitResults chan<- error) (serviceProcess, error) {
	if spec.buildTarget == "" {
		return serviceProcess{spec: spec}, nil
	}

	command := exec.CommandContext(ctx, spec.buildTarget, spec.args...)
	command.Dir = moduleRoot

	stdout, err := command.StdoutPipe()
	if err != nil {
		return serviceProcess{}, fmt.Errorf("stdout pipe for %s: %w", spec.name, err)
	}

	stderr, err := command.StderrPipe()
	if err != nil {
		return serviceProcess{}, fmt.Errorf("stderr pipe for %s: %w", spec.name, err)
	}

	if err := command.Start(); err != nil {
		return serviceProcess{}, fmt.Errorf("start %s: %w", spec.name, err)
	}

	go streamOutput(spec.name, stdout)
	go streamOutput(spec.name, stderr)
	go func() {
		exitResults <- command.Wait()
	}()

	return serviceProcess{spec: spec, cmd: command}, nil
}

func waitForReady(ctx context.Context, check readyCheck, timeout time.Duration) error {
	if check.url == "" {
		return nil
	}

	deadlineCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		request, err := http.NewRequestWithContext(deadlineCtx, http.MethodGet, check.url, nil)
		if err != nil {
			return fmt.Errorf("build readiness request: %w", err)
		}

		response, err := check.client.Do(request)
		if err == nil {
			_, _ = io.Copy(io.Discard, response.Body)
			response.Body.Close()

			if _, ok := check.acceptStatuses[response.StatusCode]; ok {
				return nil
			}
		}

		select {
		case <-deadlineCtx.Done():
			if err != nil {
				return fmt.Errorf("readiness probe failed for %s: %w", check.url, err)
			}

			return fmt.Errorf("readiness probe failed for %s: last_status=%d", check.url, response.StatusCode)
		case <-ticker.C:
		}
	}
}

func waitForExit(ctx context.Context, exitResults <-chan error, running int) error {
	for i := 0; i < running; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-exitResults:
			if err == nil {
				return nil
			}

			if errors.Is(err, context.Canceled) {
				return nil
			}

			if exitErr, ok := err.(*exec.ExitError); ok && exitErr.Success() {
				return nil
			}

			return fmt.Errorf("service exited unexpectedly: %w", err)
		}
	}

	return nil
}

func stopProcesses(processes []serviceProcess) {
	var once sync.Once
	for i := len(processes) - 1; i >= 0; i-- {
		process := processes[i]
		if process.cmd == nil || process.cmd.Process == nil {
			continue
		}

		once.Do(func() {
			infof("stopping demo services")
		})

		_ = process.cmd.Process.Signal(os.Interrupt)
	}
}

func streamOutput(serviceName string, reader io.Reader) {
	buffer := make([]byte, 32*1024)
	line := strings.Builder{}

	for {
		n, err := reader.Read(buffer)
		if n > 0 {
			line.Write(buffer[:n])
			flushLines(serviceName, &line)
		}

		if err != nil {
			if line.Len() > 0 {
				relayServiceLog(serviceName, strings.TrimSpace(line.String()))
			}

			return
		}
	}
}

func flushLines(serviceName string, builder *strings.Builder) {
	content := builder.String()
	lastNewline := strings.LastIndex(content, "\n")
	if lastNewline == -1 {
		return
	}

	complete := content[:lastNewline]
	remaining := content[lastNewline+1:]
	builder.Reset()
	builder.WriteString(remaining)

	for _, line := range strings.Split(complete, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		relayServiceLog(serviceName, line)
	}
}

func relayServiceLog(serviceName string, line string) {
	logf(detectLogLevel(line), "[%s] %s", serviceName, line)
}

func printReadySummary(cfg config.Config) {
	gatewayScheme := "http"
	if cfg.TLS.Enabled {
		gatewayScheme = "https"
	}

	lines := []string{
		"Dev Edge demo is ready",
		fmt.Sprintf("Frontend: %s/", listenerURL(gatewayScheme, cfg.Listen, gatewaySummaryHost(cfg))),
		fmt.Sprintf("API:      %s/api/message?via=dev-edge-demo", listenerURL(gatewayScheme, cfg.Listen, gatewaySummaryHost(cfg))),
		fmt.Sprintf("Auth:     %s/auth/me", listenerURL(gatewayScheme, cfg.Listen, gatewaySummaryHost(cfg))),
	}

	if cfg.TLS.Enabled && cfg.TLS.RedirectHTTPListen != "" {
		lines = append(lines, fmt.Sprintf("Redirect: %s/", listenerURL("http", cfg.TLS.RedirectHTTPListen, listenerHost(cfg.TLS.RedirectHTTPListen, "127.0.0.1"))))
	}

	printBox(lines)
}

func printBox(lines []string) {
	width := 0
	for _, line := range lines {
		if len(line) > width {
			width = len(line)
		}
	}

	border := "+" + strings.Repeat("-", width+2) + "+"
	infof("%s", border)
	for _, line := range lines {
		infof("| %-*s |", width, line)
	}
	infof("%s", border)
}

func newHTTPClient(cfg config.Config) (*http.Client, error) {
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

func redirectClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: 2 * time.Second,
	}
}

func acceptStatuses(values ...int) map[int]struct{} {
	statuses := make(map[int]struct{}, len(values))
	for _, value := range values {
		statuses[value] = struct{}{}
	}

	return statuses
}

func gatewayHealthHost(cfg config.Config) string {
	return listenerHost(cfg.Listen, "127.0.0.1")
}

func gatewaySummaryHost(cfg config.Config) string {
	return listenerHost(cfg.Listen, "127.0.0.1")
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

func findModuleRoot() (string, error) {
	currentDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(currentDir, "go.mod")); err == nil {
			return currentDir, nil
		}

		parent := filepath.Dir(currentDir)
		if parent == currentDir {
			return "", fmt.Errorf("could not find go.mod from current directory")
		}

		currentDir = parent
	}
}

func detectLogLevel(line string) string {
	for _, field := range strings.Fields(line) {
		switch field {
		case "INFO", "WARN", "ERROR":
			return field
		}
	}

	return "INFO"
}

func logf(level string, format string, args ...any) {
	fmt.Printf("%s %s %s\n", time.Now().UTC().Format(time.RFC3339), level, fmt.Sprintf(format, args...))
}

func infof(format string, args ...any) {
	logf("INFO", format, args...)
}

func warnf(format string, args ...any) {
	logf("WARN", format, args...)
}

func errorf(format string, args ...any) {
	logf("ERROR", format, args...)
}
