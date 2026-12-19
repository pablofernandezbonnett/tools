package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config describes the listener address and route table for a Dev Edge process.
type Config struct {
	Listen string    `json:"listen"`
	TLS    TLSConfig `json:"tls"`
	Routes []Route   `json:"routes"`
}

// TLSConfig enables HTTPS with an explicit certificate and private key.
type TLSConfig struct {
	Enabled            bool   `json:"enabled"`
	CertFile           string `json:"cert_file"`
	KeyFile            string `json:"key_file"`
	RedirectHTTPListen string `json:"redirect_http_listen"`
}

// Route declares how a request prefix is forwarded to an upstream target.
type Route struct {
	PathPrefix  string `json:"path_prefix"`
	Target      string `json:"target"`
	StripPrefix bool   `json:"strip_prefix"`
}

// Load reads a config file from disk, decodes it, and validates the result.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}

	var trailing json.RawMessage
	switch err := decoder.Decode(&trailing); err {
	case io.EOF:
	case nil:
		return Config{}, fmt.Errorf("decode config: expected a single JSON object")
	default:
		return Config{}, fmt.Errorf("decode trailing config data: %w", err)
	}

	cfg.resolveRelativePaths(filepath.Dir(path))

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Validate normalizes the config and rejects invalid or conflicting routes.
func (c *Config) Validate() error {
	c.Listen = strings.TrimSpace(c.Listen)
	if err := validateListenerAddress("listen", c.Listen); err != nil {
		return err
	}

	c.TLS.CertFile = strings.TrimSpace(c.TLS.CertFile)
	c.TLS.KeyFile = strings.TrimSpace(c.TLS.KeyFile)
	c.TLS.RedirectHTTPListen = strings.TrimSpace(c.TLS.RedirectHTTPListen)

	if c.TLS.Enabled {
		if c.TLS.CertFile == "" {
			return fmt.Errorf("tls.cert_file must not be empty when tls.enabled is true")
		}

		if c.TLS.KeyFile == "" {
			return fmt.Errorf("tls.key_file must not be empty when tls.enabled is true")
		}

		if _, err := os.Stat(c.TLS.CertFile); err != nil {
			return fmt.Errorf("tls.cert_file is not accessible: %w", err)
		}

		if _, err := os.Stat(c.TLS.KeyFile); err != nil {
			return fmt.Errorf("tls.key_file is not accessible: %w", err)
		}
	}

	if !c.TLS.Enabled && c.TLS.RedirectHTTPListen != "" {
		return fmt.Errorf("tls.redirect_http_listen requires tls.enabled to be true")
	}

	if c.TLS.RedirectHTTPListen != "" {
		if err := validateListenerAddress("tls.redirect_http_listen", c.TLS.RedirectHTTPListen); err != nil {
			return err
		}
	}

	if c.TLS.Enabled && c.TLS.RedirectHTTPListen != "" && c.TLS.RedirectHTTPListen == c.Listen {
		return fmt.Errorf("tls.redirect_http_listen must not be the same as listen")
	}

	if len(c.Routes) == 0 {
		return fmt.Errorf("at least one route is required")
	}

	seenPrefixes := make(map[string]struct{}, len(c.Routes))
	for i := range c.Routes {
		route := &c.Routes[i]
		route.PathPrefix = normalizePathPrefix(route.PathPrefix)
		route.Target = strings.TrimSpace(route.Target)

		if route.PathPrefix == "" {
			return fmt.Errorf("route %d has an empty path_prefix", i)
		}

		if _, exists := seenPrefixes[route.PathPrefix]; exists {
			return fmt.Errorf("route %d duplicates path_prefix %q", i, route.PathPrefix)
		}
		seenPrefixes[route.PathPrefix] = struct{}{}

		targetURL, err := url.Parse(route.Target)
		if err != nil {
			return fmt.Errorf("route %d has invalid target %q: %w", i, route.Target, err)
		}

		if targetURL.Scheme == "" || targetURL.Host == "" {
			return fmt.Errorf("route %d target must include scheme and host: %q", i, route.Target)
		}

		if targetURL.Scheme != "http" && targetURL.Scheme != "https" {
			return fmt.Errorf("route %d target scheme must be http or https: %q", i, route.Target)
		}
	}

	return nil
}

func (c *Config) resolveRelativePaths(baseDir string) {
	if !c.TLS.Enabled {
		return
	}

	if c.TLS.CertFile != "" && !filepath.IsAbs(c.TLS.CertFile) {
		c.TLS.CertFile = filepath.Join(baseDir, c.TLS.CertFile)
	}

	if c.TLS.KeyFile != "" && !filepath.IsAbs(c.TLS.KeyFile) {
		c.TLS.KeyFile = filepath.Join(baseDir, c.TLS.KeyFile)
	}
}

func normalizePathPrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return ""
	}

	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}

	if len(prefix) > 1 {
		prefix = strings.TrimRight(prefix, "/")
	}

	return prefix
}

func validateListenerAddress(name string, addr string) error {
	if addr == "" {
		return fmt.Errorf("%s must not be empty", name)
	}

	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("%s must be a valid host:port listener address: %w", name, err)
	}

	if port == "" {
		return fmt.Errorf("%s must include a port", name)
	}

	if value, err := strconv.ParseUint(port, 10, 16); err != nil || value == 0 {
		return fmt.Errorf("%s port must be a number from 1 to 65535", name)
	}

	if host == "" {
		return fmt.Errorf("%s must bind to an explicit loopback host such as 127.0.0.1, localhost, or [::1]", name)
	}

	if !isLoopbackHost(host) {
		return fmt.Errorf("%s must use a loopback host and must not bind to wildcard or non-loopback interfaces: %q", name, host)
	}

	return nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
