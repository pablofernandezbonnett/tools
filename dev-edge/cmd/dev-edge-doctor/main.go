package main

import (
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"dev-edge/internal/config"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	configPath := flag.String("config", "./dev-edge.example.json", "Path to the JSON config file")
	flag.Parse()

	if err := run(*configPath, logger); err != nil {
		logger.Printf("ERROR doctor failed error=%v", err)
		os.Exit(1)
	}
}

func run(configPath string, logger *log.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger.Printf("INFO config loaded path=%s listen=%s routes=%d", configPath, cfg.Listen, len(cfg.Routes))
	for _, route := range cfg.Routes {
		logger.Printf(
			"INFO route path_prefix=%s target=%s strip_prefix=%t",
			route.PathPrefix,
			route.Target,
			route.StripPrefix,
		)
	}

	if !cfg.TLS.Enabled {
		logger.Printf("INFO tls disabled")
		return nil
	}

	logger.Printf("INFO tls enabled cert_file=%s key_file=%s", cfg.TLS.CertFile, cfg.TLS.KeyFile)
	if cfg.TLS.RedirectHTTPListen != "" {
		logger.Printf("INFO tls redirect_http_listen=%s", cfg.TLS.RedirectHTTPListen)
	}

	certificate, err := loadCertificate(cfg.TLS.CertFile, cfg.TLS.KeyFile)
	if err != nil {
		return fmt.Errorf("inspect certificate: %w", err)
	}

	now := time.Now()
	if now.Before(certificate.NotBefore) {
		return fmt.Errorf("certificate is not valid yet valid_from=%s", certificate.NotBefore.Format(time.RFC3339))
	}

	if now.After(certificate.NotAfter) {
		return fmt.Errorf("certificate expired valid_to=%s", certificate.NotAfter.Format(time.RFC3339))
	}

	logger.Printf(
		"INFO certificate subject=%s issuer=%s valid_from=%s valid_to=%s",
		certificate.Subject.String(),
		certificate.Issuer.String(),
		certificate.NotBefore.Format(time.RFC3339),
		certificate.NotAfter.Format(time.RFC3339),
	)
	logger.Printf(
		"INFO certificate dns_names=%s ip_addresses=%s self_signed=%t loopback_coverage=%t",
		formatList(certificate.DNSNames),
		formatIPs(certificate.IPAddresses),
		isSelfSigned(certificate),
		coversLoopback(certificate),
	)

	if isSelfSigned(certificate) {
		logger.Printf("WARN certificate is self-signed; browsers will require local trust before they stop warning")
	}

	if !coversLoopback(certificate) {
		logger.Printf("WARN certificate does not cover localhost or loopback IPs")
	}

	logger.Printf("INFO doctor checks completed successfully")
	return nil
}

func loadCertificate(certFile string, keyFile string) (*x509.Certificate, error) {
	keyPair, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("load key pair: %w", err)
	}

	if len(keyPair.Certificate) == 0 {
		return nil, fmt.Errorf("certificate chain is empty")
	}

	certificate, err := x509.ParseCertificate(keyPair.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("parse certificate: %w", err)
	}

	return certificate, nil
}

func coversLoopback(certificate *x509.Certificate) bool {
	for _, name := range certificate.DNSNames {
		if strings.EqualFold(name, "localhost") {
			return true
		}
	}

	for _, ip := range certificate.IPAddresses {
		if ip.IsLoopback() {
			return true
		}
	}

	return false
}

func isSelfSigned(certificate *x509.Certificate) bool {
	return certificate.Subject.String() == certificate.Issuer.String()
}

func formatList(values []string) string {
	if len(values) == 0 {
		return "-"
	}

	return strings.Join(values, ",")
}

func formatIPs(values []net.IP) string {
	if len(values) == 0 {
		return "-"
	}

	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, value.String())
	}

	return strings.Join(parts, ",")
}
