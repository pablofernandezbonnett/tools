package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateNormalizesPathPrefixes(t *testing.T) {
	cfg := Config{
		Listen: "127.0.0.1:8080",
		Routes: []Route{
			{
				PathPrefix:  "api/",
				Target:      "http://localhost:3001",
				StripPrefix: true,
			},
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}

	if got, want := cfg.Routes[0].PathPrefix, "/api"; got != want {
		t.Fatalf("unexpected normalized prefix: got %q want %q", got, want)
	}
}

func TestValidateRejectsDuplicatePrefixes(t *testing.T) {
	cfg := Config{
		Listen: "127.0.0.1:8080",
		Routes: []Route{
			{PathPrefix: "/api", Target: "http://localhost:3001"},
			{PathPrefix: "/api/", Target: "http://localhost:3002"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject duplicate prefixes")
	}
}

func TestValidateRejectsInvalidListenAddress(t *testing.T) {
	cfg := Config{
		Listen: "localhost",
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject a listen address without a port")
	}
}

func TestValidateRequiresTLSFilesWhenEnabled(t *testing.T) {
	cfg := Config{
		Listen: "127.0.0.1:8443",
		TLS: TLSConfig{
			Enabled: true,
		},
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject missing TLS file paths")
	}
}

func TestLoadResolvesRelativeTLSPaths(t *testing.T) {
	tempDir := t.TempDir()
	certPath := filepath.Join(tempDir, "localhost-cert.pem")
	keyPath := filepath.Join(tempDir, "localhost-key.pem")
	configPath := filepath.Join(tempDir, "dev-edge.json")

	if err := os.WriteFile(certPath, []byte("cert"), 0o600); err != nil {
		t.Fatalf("WriteFile cert returned error: %v", err)
	}

	if err := os.WriteFile(keyPath, []byte("key"), 0o600); err != nil {
		t.Fatalf("WriteFile key returned error: %v", err)
	}

	configData := `{
		"listen": "127.0.0.1:8443",
		"tls": {
			"enabled": true,
			"cert_file": "./localhost-cert.pem",
			"key_file": "./localhost-key.pem",
			"redirect_http_listen": "127.0.0.1:8080"
		},
		"routes": [
			{
				"path_prefix": "/",
				"target": "http://localhost:3000",
				"strip_prefix": false
			}
		]
	}`

	if err := os.WriteFile(configPath, []byte(configData), 0o600); err != nil {
		t.Fatalf("WriteFile config returned error: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if got, want := cfg.TLS.CertFile, certPath; got != want {
		t.Fatalf("unexpected cert path: got %q want %q", got, want)
	}

	if got, want := cfg.TLS.KeyFile, keyPath; got != want {
		t.Fatalf("unexpected key path: got %q want %q", got, want)
	}

	if got, want := cfg.TLS.RedirectHTTPListen, "127.0.0.1:8080"; got != want {
		t.Fatalf("unexpected redirect listen: got %q want %q", got, want)
	}
}

func TestValidateRejectsHTTPRedirectWithoutTLS(t *testing.T) {
	cfg := Config{
		Listen: "127.0.0.1:8080",
		TLS: TLSConfig{
			RedirectHTTPListen: "127.0.0.1:3000",
		},
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject redirect_http_listen without TLS enabled")
	}
}

func TestValidateRejectsInvalidHTTPRedirectAddress(t *testing.T) {
	tempDir := t.TempDir()
	certPath := filepath.Join(tempDir, "cert.pem")
	keyPath := filepath.Join(tempDir, "key.pem")

	if err := os.WriteFile(certPath, []byte("cert"), 0o600); err != nil {
		t.Fatalf("WriteFile cert returned error: %v", err)
	}

	if err := os.WriteFile(keyPath, []byte("key"), 0o600); err != nil {
		t.Fatalf("WriteFile key returned error: %v", err)
	}

	cfg := Config{
		Listen: "127.0.0.1:8443",
		TLS: TLSConfig{
			Enabled:            true,
			CertFile:           certPath,
			KeyFile:            keyPath,
			RedirectHTTPListen: "localhost",
		},
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject redirect_http_listen without a port")
	}
}

func TestValidateRejectsMatchingHTTPSAndRedirectListeners(t *testing.T) {
	tempDir := t.TempDir()
	certPath := filepath.Join(tempDir, "cert.pem")
	keyPath := filepath.Join(tempDir, "key.pem")

	if err := os.WriteFile(certPath, []byte("cert"), 0o600); err != nil {
		t.Fatalf("WriteFile cert returned error: %v", err)
	}

	if err := os.WriteFile(keyPath, []byte("key"), 0o600); err != nil {
		t.Fatalf("WriteFile key returned error: %v", err)
	}

	cfg := Config{
		Listen: "127.0.0.1:8443",
		TLS: TLSConfig{
			Enabled:            true,
			CertFile:           certPath,
			KeyFile:            keyPath,
			RedirectHTTPListen: "127.0.0.1:8443",
		},
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject equal HTTPS and redirect listeners")
	}
}

func TestValidateRejectsUnsupportedRouteTargetScheme(t *testing.T) {
	cfg := Config{
		Listen: "127.0.0.1:8080",
		Routes: []Route{
			{PathPrefix: "/", Target: "ftp://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject unsupported route target schemes")
	}
}

func TestValidateRejectsWildcardListenerAddress(t *testing.T) {
	cfg := Config{
		Listen: ":8080",
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject wildcard listener addresses")
	}
}

func TestValidateRejectsNonLoopbackListenerAddress(t *testing.T) {
	cfg := Config{
		Listen: "192.168.1.10:8080",
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate should reject non-loopback listener addresses")
	}
}

func TestValidateAcceptsLocalhostListenerAddress(t *testing.T) {
	cfg := Config{
		Listen: "localhost:8080",
		Routes: []Route{
			{PathPrefix: "/", Target: "http://localhost:3000"},
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate should accept localhost listener addresses: %v", err)
	}
}
