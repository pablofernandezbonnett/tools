package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	outDir := flag.String("out-dir", "./certs", "Directory where the generated certificate and key will be written")
	hostsFlag := flag.String("hosts", "localhost,127.0.0.1,::1", "Comma-separated hostnames and IPs to include in the certificate")
	validFor := flag.Duration("valid-for", 365*24*time.Hour, "Certificate validity duration")
	flag.Parse()

	certPath := filepath.Join(*outDir, "localhost-cert.pem")
	keyPath := filepath.Join(*outDir, "localhost-key.pem")

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		logger.Printf("ERROR could not create output directory path=%s error=%v", *outDir, err)
		os.Exit(1)
	}

	hosts := parseHosts(*hostsFlag)
	if len(hosts) == 0 {
		logger.Printf("ERROR at least one host is required")
		os.Exit(1)
	}

	if *validFor <= 0 {
		logger.Printf("ERROR valid-for must be greater than zero")
		os.Exit(1)
	}

	certificatePEM, privateKeyPEM, err := generateCertificate(hosts, *validFor)
	if err != nil {
		logger.Printf("ERROR could not generate certificate error=%v", err)
		os.Exit(1)
	}

	if err := os.WriteFile(certPath, certificatePEM, 0o644); err != nil {
		logger.Printf("ERROR could not write certificate path=%s error=%v", certPath, err)
		os.Exit(1)
	}

	if err := os.WriteFile(keyPath, privateKeyPEM, 0o600); err != nil {
		logger.Printf("ERROR could not write private key path=%s error=%v", keyPath, err)
		os.Exit(1)
	}

	logger.Printf("INFO generated local certificate cert_file=%s key_file=%s hosts=%s", certPath, keyPath, strings.Join(hosts, ","))
}

func generateCertificate(hosts []string, validFor time.Duration) ([]byte, []byte, error) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generate private key: %w", err)
	}

	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return nil, nil, fmt.Errorf("generate serial number: %w", err)
	}

	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: hosts[0],
		},
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(validFor),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	for _, host := range hosts {
		if ip := net.ParseIP(host); ip != nil {
			template.IPAddresses = append(template.IPAddresses, ip)
			continue
		}

		template.DNSNames = append(template.DNSNames, host)
	}

	certificateDER, err := x509.CreateCertificate(rand.Reader, template, template, privateKey.Public(), privateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("create certificate: %w", err)
	}

	privateKeyDER, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal private key: %w", err)
	}

	certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificateDER})
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: privateKeyDER})

	return certificatePEM, privateKeyPEM, nil
}

func parseHosts(hostsFlag string) []string {
	rawHosts := strings.Split(hostsFlag, ",")
	hosts := make([]string, 0, len(rawHosts))

	for _, host := range rawHosts {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}

		hosts = append(hosts, host)
	}

	return hosts
}
