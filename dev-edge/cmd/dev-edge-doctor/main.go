package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"dev-edge/internal/config"
	"dev-edge/internal/doctor"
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

	report, err := doctor.Inspect(cfg, time.Now())
	if err != nil {
		return err
	}

	logger.Printf(
		"INFO certificate subject=%s issuer=%s valid_from=%s valid_to=%s",
		report.Certificate.Subject,
		report.Certificate.Issuer,
		report.Certificate.ValidFrom.Format(time.RFC3339),
		report.Certificate.ValidTo.Format(time.RFC3339),
	)
	logger.Printf(
		"INFO certificate dns_names=%s ip_addresses=%s self_signed=%t loopback_coverage=%t",
		doctor.FormatList(report.Certificate.DNSNames),
		doctor.FormatIPs(report.Certificate.IPAddresses),
		report.Certificate.SelfSigned,
		report.Certificate.CoversLoopback,
	)

	logger.Printf("INFO tls enabled cert_file=%s key_file=%s", report.CertFile, report.KeyFile)
	if report.RedirectHTTPListen != "" {
		logger.Printf("INFO tls redirect_http_listen=%s", report.RedirectHTTPListen)
	}

	for _, warning := range report.Warnings {
		logger.Printf("WARN %s", warning)
	}

	logger.Printf("INFO doctor checks completed successfully")
	return nil
}
