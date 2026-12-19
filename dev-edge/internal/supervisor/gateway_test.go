package supervisor

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dev-edge/internal/config"
)

func TestGatewayRestartsAfterListenerFailure(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := writeTestKeyPair(t, dir)

	for _, failedListener := range []string{"gateway", "http-redirect"} {
		t.Run(failedListener, func(t *testing.T) {
			blocker := listenLoopback(t)
			available := listenLoopback(t)
			blockedAddr := blocker.Addr().String()
			availableAddr := available.Addr().String()
			if err := available.Close(); err != nil {
				t.Fatal(err)
			}

			cfg := config.Config{
				Listen: availableAddr,
				TLS: config.TLSConfig{
					Enabled:            true,
					CertFile:           certFile,
					KeyFile:            keyFile,
					RedirectHTTPListen: blockedAddr,
				},
				Routes: []config.Route{{PathPrefix: "/", Target: "http://127.0.0.1:3000"}},
			}
			if failedListener == "gateway" {
				cfg.Listen, cfg.TLS.RedirectHTTPListen = cfg.TLS.RedirectHTTPListen, cfg.Listen
			}
			data, err := json.Marshal(cfg)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, failedListener+".json")
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}

			gateway := NewGateway(path, func(string, string) {})
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if err := gateway.Close(ctx); err != nil {
					t.Error(err)
				}
			})
			if err := gateway.Start(); err != nil {
				t.Fatal(err)
			}
			waitForGatewayCondition(t, "failed gateway state", func() bool {
				return gateway.State().Status == StatusFailed
			})
			if state := gateway.State(); !strings.Contains(state.LastError, failedListener+":") ||
				!strings.Contains(state.LastError, blockedAddr) {
				t.Fatalf("unexpected startup error: %q", state.LastError)
			}

			listener, err := net.Listen("tcp4", availableAddr)
			if err != nil {
				t.Fatalf("listener %s still held after startup failure: %v", availableAddr, err)
			}
			if err := listener.Close(); err != nil {
				t.Fatal(err)
			}
			if err := blocker.Close(); err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if err := gateway.Restart(ctx); err != nil {
				t.Fatal(err)
			}
			for _, addr := range []string{cfg.Listen, cfg.TLS.RedirectHTTPListen} {
				waitForGatewayCondition(t, "listener at "+addr, func() bool {
					conn, err := net.DialTimeout("tcp4", addr, 100*time.Millisecond)
					if err != nil {
						return false
					}
					conn.Close()
					return true
				})
			}
			if state := gateway.State(); state.Status != StatusRunning {
				t.Fatalf("gateway state after restart: %+v", state)
			}
		})
	}
}

func listenLoopback(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}

func waitForGatewayCondition(t *testing.T, description string, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", description)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func writeTestKeyPair(t *testing.T, dir string) (string, string) {
	t.Helper()
	server := httptest.NewTLSServer(nil)
	pair := server.TLS.Certificates[0]
	server.Close()

	key, err := x509.MarshalPKCS8PrivateKey(pair.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	certFile := filepath.Join(dir, "cert.pem")
	keyFile := filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile
}
