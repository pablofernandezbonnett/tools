package gateway

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sort"
	"strings"
	"time"

	"dev-edge/internal/config"
)

// App owns the HTTP server and routing state for a running gateway.
type App struct {
	logger         *log.Logger
	routes         []runtimeRoute
	server         *http.Server
	redirectServer *http.Server
	tls            config.TLSConfig
}

type runtimeRoute struct {
	pathPrefix string
	target     *url.URL
	proxy      *httputil.ReverseProxy
}

// New builds a gateway application from a validated config and a logger.
func New(cfg config.Config, logger *log.Logger) (*App, error) {
	routes := make([]runtimeRoute, 0, len(cfg.Routes))
	for _, route := range cfg.Routes {
		targetURL, err := url.Parse(route.Target)
		if err != nil {
			return nil, fmt.Errorf("parse target %q: %w", route.Target, err)
		}

		routes = append(routes, runtimeRoute{
			pathPrefix: route.PathPrefix,
			target:     targetURL,
			proxy:      newReverseProxy(targetURL, route.PathPrefix, route.StripPrefix, logger),
		})
	}

	// Longest prefixes first keeps the matching rules deterministic.
	sort.Slice(routes, func(i, j int) bool {
		return len(routes[i].pathPrefix) > len(routes[j].pathPrefix)
	})

	app := &App{
		logger: logger,
		routes: routes,
		tls:    cfg.TLS,
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.HandlerFunc(app.handleProxy))

	app.server = &http.Server{
		Addr:              cfg.Listen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if cfg.TLS.Enabled && cfg.TLS.RedirectHTTPListen != "" {
		redirectMux := http.NewServeMux()
		redirectMux.Handle("/", http.HandlerFunc(app.handleHTTPRedirect))

		app.redirectServer = &http.Server{
			Addr:              cfg.TLS.RedirectHTTPListen,
			Handler:           redirectMux,
			ReadHeaderTimeout: 5 * time.Second,
		}
	}

	return app, nil
}

// ListenAndServe starts the gateway HTTP server and logs its lifecycle.
func (a *App) ListenAndServe() error {
	results := make(chan serverResult, 2)
	serverCount := 1

	go func() {
		results <- serverResult{name: "gateway", err: a.listenPrimary()}
	}()

	if a.redirectServer != nil {
		serverCount++
		go func() {
			results <- serverResult{name: "http-redirect", err: a.listenRedirect()}
		}()
	}

	var serveErr error
	for i := 0; i < serverCount; i++ {
		result := <-results
		if result.err == nil || errors.Is(result.err, http.ErrServerClosed) {
			continue
		}

		a.logger.Printf("ERROR server stopped unexpectedly name=%s error=%v", result.name, result.err)
		if serveErr == nil {
			closeErr := a.closeListeners()
			if closeErr != nil {
				a.logger.Printf("ERROR could not close gateway listeners after failure error=%v", closeErr)
			} else {
				a.logger.Printf("INFO gateway listeners closed after failure")
			}
			serveErr = closeErr
		}
		serveErr = errors.Join(serveErr, fmt.Errorf("%s: %w", result.name, result.err))
	}

	if serveErr != nil {
		return serveErr
	}

	a.logger.Printf("INFO gateway stopped")
	return nil
}

// closeListeners closes both servers and prevents either from starting after a failure.
func (a *App) closeListeners() error {
	err := a.server.Close()
	if a.redirectServer != nil {
		err = errors.Join(err, a.redirectServer.Close())
	}
	return err
}

// Shutdown stops the gateway gracefully using the provided context deadline.
func (a *App) Shutdown(ctx context.Context) error {
	a.logger.Printf("INFO shutting down gateway")

	var shutdownErr error
	if a.redirectServer != nil {
		shutdownErr = errors.Join(shutdownErr, a.redirectServer.Shutdown(ctx))
	}

	shutdownErr = errors.Join(shutdownErr, a.server.Shutdown(ctx))
	return shutdownErr
}

type serverResult struct {
	name string
	err  error
}

func (a *App) listenPrimary() error {
	if a.tls.Enabled {
		a.logger.Printf("INFO gateway listening scheme=https addr=%s cert_file=%s", a.server.Addr, a.tls.CertFile)
		return a.server.ListenAndServeTLS(a.tls.CertFile, a.tls.KeyFile)
	}

	a.logger.Printf("INFO gateway listening scheme=http addr=%s", a.server.Addr)
	return a.server.ListenAndServe()
}

func (a *App) listenRedirect() error {
	a.logger.Printf("INFO redirect listening scheme=http addr=%s target_scheme=https target_addr=%s", a.redirectServer.Addr, a.server.Addr)
	return a.redirectServer.ListenAndServe()
}

func (a *App) handleProxy(w http.ResponseWriter, r *http.Request) {
	route, ok := a.findRoute(r.URL.Path)
	if !ok {
		a.logger.Printf("WARN no route matched method=%s path=%s", r.Method, r.URL.Path)
		http.NotFound(w, r)
		return
	}

	a.logger.Printf(
		"INFO proxying method=%s path=%s route=%s target=%s",
		r.Method,
		r.URL.Path,
		route.pathPrefix,
		route.target,
	)

	route.proxy.ServeHTTP(w, r)
}

func (a *App) handleHTTPRedirect(w http.ResponseWriter, r *http.Request) {
	target := &url.URL{
		Scheme:   "https",
		Host:     redirectHost(r.Host, a.server.Addr),
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
	}

	a.logger.Printf("INFO redirecting method=%s path=%s location=%s", r.Method, r.URL.Path, target.String())
	http.Redirect(w, r, target.String(), http.StatusPermanentRedirect)
}

func (a *App) findRoute(path string) (*runtimeRoute, bool) {
	for i := range a.routes {
		if matchPathPrefix(path, a.routes[i].pathPrefix) {
			return &a.routes[i], true
		}
	}

	return nil, false
}

func redirectHost(requestHost string, httpsAddr string) string {
	targetPort := listenerPort(httpsAddr)
	requestName, _ := splitHostPort(requestHost)

	if requestName == "" {
		requestName = splitListenerHost(httpsAddr)
	}

	if requestName == "" || requestName == "0.0.0.0" || requestName == "::" {
		requestName = "localhost"
	}

	if targetPort == "" || targetPort == "443" {
		return formatHost(requestName)
	}

	return net.JoinHostPort(requestName, targetPort)
}

func listenerPort(addr string) string {
	_, port := splitHostPort(addr)
	return port
}

func splitListenerHost(addr string) string {
	host, _ := splitHostPort(addr)
	return host
}

func splitHostPort(value string) (string, string) {
	host, port, err := net.SplitHostPort(value)
	if err == nil {
		return host, port
	}

	if strings.HasPrefix(value, ":") {
		return "", strings.TrimPrefix(value, ":")
	}

	if strings.Count(value, ":") == 0 {
		return value, ""
	}

	return value, ""
}

func formatHost(host string) string {
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		return "[" + host + "]"
	}

	return host
}

func newReverseProxy(target *url.URL, pathPrefix string, stripPrefix bool, logger *log.Logger) *httputil.ReverseProxy {
	targetCopy := *target

	return &httputil.ReverseProxy{
		Rewrite: func(req *httputil.ProxyRequest) {
			outgoingPath := req.In.URL.Path
			if stripPrefix {
				outgoingPath = trimPathPrefix(outgoingPath, pathPrefix)
			}

			req.SetURL(&targetCopy)
			req.SetXForwarded()
			req.Out.URL.Path = joinURLPath(targetCopy.Path, outgoingPath)
			req.Out.URL.RawPath = ""
		},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Printf(
				"ERROR proxy request failed method=%s path=%s target=%s error=%v",
				r.Method,
				r.URL.Path,
				targetCopy.String(),
				err,
			)

			http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		},
	}
}
