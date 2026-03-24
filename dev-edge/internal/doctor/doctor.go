package doctor

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"strings"
	"time"

	"dev-edge/internal/config"
)

// Report describes the TLS-related diagnostics for a validated Dev Edge config.
type Report struct {
	TLSEnabled         bool
	CertFile           string
	KeyFile            string
	RedirectHTTPListen string
	Certificate        *Certificate
	Warnings           []string
}

// Certificate describes the active certificate details when TLS is enabled.
type Certificate struct {
	Subject        string
	Issuer         string
	ValidFrom      time.Time
	ValidTo        time.Time
	DNSNames       []string
	IPAddresses    []net.IP
	SelfSigned     bool
	CoversLoopback bool
}

// Inspect reports certificate details and warnings for a validated config.
func Inspect(cfg config.Config, now time.Time) (Report, error) {
	report := Report{
		TLSEnabled:         cfg.TLS.Enabled,
		CertFile:           cfg.TLS.CertFile,
		KeyFile:            cfg.TLS.KeyFile,
		RedirectHTTPListen: cfg.TLS.RedirectHTTPListen,
	}

	if !cfg.TLS.Enabled {
		return report, nil
	}

	cert, err := loadCertificate(cfg.TLS.CertFile, cfg.TLS.KeyFile)
	if err != nil {
		return Report{}, fmt.Errorf("inspect certificate: %w", err)
	}

	if now.Before(cert.NotBefore) {
		return Report{}, fmt.Errorf("certificate is not valid yet valid_from=%s", cert.NotBefore.Format(time.RFC3339))
	}

	if now.After(cert.NotAfter) {
		return Report{}, fmt.Errorf("certificate expired valid_to=%s", cert.NotAfter.Format(time.RFC3339))
	}

	report.Certificate = &Certificate{
		Subject:        cert.Subject.String(),
		Issuer:         cert.Issuer.String(),
		ValidFrom:      cert.NotBefore,
		ValidTo:        cert.NotAfter,
		DNSNames:       append([]string(nil), cert.DNSNames...),
		IPAddresses:    append([]net.IP(nil), cert.IPAddresses...),
		SelfSigned:     isSelfSigned(cert),
		CoversLoopback: coversLoopback(cert),
	}

	if report.Certificate.SelfSigned {
		report.Warnings = append(report.Warnings, "certificate is self-signed; browsers will require local trust before they stop warning")
	}

	if !report.Certificate.CoversLoopback {
		report.Warnings = append(report.Warnings, "certificate does not cover localhost or loopback IPs")
	}

	return report, nil
}

// FormatList joins values for terminal-friendly output.
func FormatList(values []string) string {
	if len(values) == 0 {
		return "-"
	}

	return strings.Join(values, ",")
}

// FormatIPs joins IP values for terminal-friendly output.
func FormatIPs(values []net.IP) string {
	if len(values) == 0 {
		return "-"
	}

	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, value.String())
	}

	return strings.Join(parts, ",")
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
