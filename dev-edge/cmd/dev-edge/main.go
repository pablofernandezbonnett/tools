package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dev-edge/internal/config"
	"dev-edge/internal/gateway"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	configPath := flag.String("config", "./dev-edge.example.json", "Path to the JSON config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Printf("ERROR could not load config path=%s error=%v", *configPath, err)
		os.Exit(1)
	}

	logger.Printf("INFO loaded config path=%s listen=%s routes=%d", *configPath, cfg.Listen, len(cfg.Routes))
	if cfg.TLS.Enabled {
		logger.Printf("INFO tls enabled cert_file=%s key_file=%s", cfg.TLS.CertFile, cfg.TLS.KeyFile)
		if cfg.TLS.RedirectHTTPListen != "" {
			logger.Printf("INFO tls redirect_http_listen=%s", cfg.TLS.RedirectHTTPListen)
		}
	}

	for _, route := range cfg.Routes {
		logger.Printf(
			"INFO route path_prefix=%s target=%s strip_prefix=%t",
			route.PathPrefix,
			route.Target,
			route.StripPrefix,
		)
	}

	app, err := gateway.New(cfg, logger)
	if err != nil {
		logger.Printf("ERROR could not build gateway error=%v", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- app.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Printf("INFO shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := app.Shutdown(shutdownCtx); err != nil {
			logger.Printf("ERROR shutdown failed error=%v", err)
			os.Exit(1)
		}
	}
}
