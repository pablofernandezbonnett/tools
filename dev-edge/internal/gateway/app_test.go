package gateway

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dev-edge/internal/config"
)

func TestGatewayRoutesAPIAndCatchAll(t *testing.T) {
	apiUpstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/message"; got != want {
			t.Fatalf("unexpected api path: got %q want %q", got, want)
		}

		if got, want := r.URL.RawQuery, "via=dev-edge"; got != want {
			t.Fatalf("unexpected api query: got %q want %q", got, want)
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("api:" + r.URL.RequestURI()))
	})

	webUpstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/"; got != want {
			t.Fatalf("unexpected web path: got %q want %q", got, want)
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("web"))
	})

	app, err := New(config.Config{
		Listen: "127.0.0.1:0",
		Routes: []config.Route{
			{PathPrefix: "/", Target: "http://web.invalid", StripPrefix: false},
			{PathPrefix: "/api", Target: "http://api.invalid", StripPrefix: true},
		},
	}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	setProxyTransport(app, handlerRoundTripper{
		handlers: map[string]http.Handler{
			"api.invalid": apiUpstream,
			"web.invalid": webUpstream,
		},
	})

	apiRecorder := httptest.NewRecorder()
	apiRequest := httptest.NewRequest(http.MethodGet, "http://dev-edge.local/api/message?via=dev-edge", nil)
	app.server.Handler.ServeHTTP(apiRecorder, apiRequest)

	if got, want := apiRecorder.Code, http.StatusOK; got != want {
		t.Fatalf("unexpected api status: got %d want %d", got, want)
	}

	if got, want := strings.TrimSpace(apiRecorder.Body.String()), "api:/message?via=dev-edge"; got != want {
		t.Fatalf("unexpected api body: got %q want %q", got, want)
	}

	webRecorder := httptest.NewRecorder()
	webRequest := httptest.NewRequest(http.MethodGet, "http://dev-edge.local/", nil)
	app.server.Handler.ServeHTTP(webRecorder, webRequest)

	if got, want := webRecorder.Code, http.StatusOK; got != want {
		t.Fatalf("unexpected web status: got %d want %d", got, want)
	}

	if got, want := strings.TrimSpace(webRecorder.Body.String()), "web"; got != want {
		t.Fatalf("unexpected web body: got %q want %q", got, want)
	}
}

func TestGatewayPassesCookiesToAuthRoute(t *testing.T) {
	authUpstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login":
			http.SetCookie(w, &http.Cookie{
				Name:  "dev_edge_session",
				Value: "demo-user",
				Path:  "/",
			})
			_, _ = w.Write([]byte("logged-in"))
		case "/me":
			cookie, err := r.Cookie("dev_edge_session")
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte("missing-cookie"))
				return
			}

			_, _ = w.Write([]byte(cookie.Value))
		default:
			t.Fatalf("unexpected auth path: %s", r.URL.Path)
		}
	})

	app, err := New(config.Config{
		Listen: "127.0.0.1:0",
		Routes: []config.Route{
			{PathPrefix: "/auth", Target: "http://auth.invalid", StripPrefix: true},
		},
	}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	setProxyTransport(app, handlerRoundTripper{
		handlers: map[string]http.Handler{
			"auth.invalid": authUpstream,
		},
	})

	loginRecorder := httptest.NewRecorder()
	loginRequest := httptest.NewRequest(http.MethodPost, "http://dev-edge.local/auth/login", nil)
	app.server.Handler.ServeHTTP(loginRecorder, loginRequest)

	if got, want := loginRecorder.Code, http.StatusOK; got != want {
		t.Fatalf("unexpected login status: got %d want %d", got, want)
	}

	sessionCookie := loginRecorder.Result().Cookies()
	if len(sessionCookie) != 1 {
		t.Fatalf("expected one cookie, got %d", len(sessionCookie))
	}

	meRequest := httptest.NewRequest(http.MethodGet, "http://dev-edge.local/auth/me", nil)
	meRequest.AddCookie(sessionCookie[0])
	meRecorder := httptest.NewRecorder()
	app.server.Handler.ServeHTTP(meRecorder, meRequest)

	if got, want := meRecorder.Code, http.StatusOK; got != want {
		t.Fatalf("unexpected me status: got %d want %d", got, want)
	}

	if got, want := strings.TrimSpace(meRecorder.Body.String()), "demo-user"; got != want {
		t.Fatalf("unexpected me body: got %q want %q", got, want)
	}
}

func TestGatewayRedirectsHTTPToHTTPS(t *testing.T) {
	tempDir := t.TempDir()
	certPath := filepath.Join(tempDir, "cert.pem")
	keyPath := filepath.Join(tempDir, "key.pem")

	if err := os.WriteFile(certPath, []byte("cert"), 0o600); err != nil {
		t.Fatalf("WriteFile cert returned error: %v", err)
	}

	if err := os.WriteFile(keyPath, []byte("key"), 0o600); err != nil {
		t.Fatalf("WriteFile key returned error: %v", err)
	}

	app, err := New(config.Config{
		Listen: "127.0.0.1:8443",
		TLS: config.TLSConfig{
			Enabled:            true,
			CertFile:           certPath,
			KeyFile:            keyPath,
			RedirectHTTPListen: "127.0.0.1:8080",
		},
		Routes: []config.Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if app.redirectServer == nil {
		t.Fatal("New should configure an HTTP redirect server when redirect_http_listen is set")
	}

	if got, want := app.redirectServer.Addr, "127.0.0.1:8080"; got != want {
		t.Fatalf("unexpected redirect server addr: got %q want %q", got, want)
	}
}

func TestHandleHTTPRedirectUsesHTTPSListenerPort(t *testing.T) {
	app := &App{
		logger: log.New(io.Discard, "", 0),
		server: &http.Server{Addr: "127.0.0.1:8443"},
		redirectServer: &http.Server{
			Addr: "127.0.0.1:8080",
		},
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/api/message?via=redirect", nil)
	request.Host = "localhost:8080"

	app.handleHTTPRedirect(recorder, request)

	if got, want := recorder.Code, http.StatusPermanentRedirect; got != want {
		t.Fatalf("unexpected redirect status: got %d want %d", got, want)
	}

	if got, want := recorder.Header().Get("Location"), "https://localhost:8443/api/message?via=redirect"; got != want {
		t.Fatalf("unexpected redirect location: got %q want %q", got, want)
	}
}

func TestRedirectHostPreservesHostnameAndUsesHTTPSPort(t *testing.T) {
	got := redirectHost("app.localtest.me:8080", "127.0.0.1:8443")
	want := "app.localtest.me:8443"

	if got != want {
		t.Fatalf("unexpected redirect host: got %q want %q", got, want)
	}
}

func setProxyTransport(app *App, transport http.RoundTripper) {
	for i := range app.routes {
		app.routes[i].proxy.Transport = transport
	}
}

type handlerRoundTripper struct {
	handlers map[string]http.Handler
}

func (t handlerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	handler, ok := t.handlers[req.URL.Host]
	if !ok {
		return nil, fmt.Errorf("unexpected upstream host %q", req.URL.Host)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req.Clone(req.Context()))
	return recorder.Result(), nil
}
