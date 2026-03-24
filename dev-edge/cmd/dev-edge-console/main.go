package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"dev-edge/internal/console"
	"dev-edge/internal/runtime"
)

const defaultRefreshInterval = 3 * time.Second

func main() {
	configPath := flag.String("config", "./dev-edge.example.json", "Path to the JSON config file")
	manageDemo := flag.Bool("demo", false, "Manage the bundled demo upstreams together with the gateway")
	refreshInterval := flag.Duration("refresh-interval", defaultRefreshInterval, "How often the console refreshes route health")
	flag.Parse()

	if err := run(*configPath, *manageDemo, *refreshInterval); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR console failed error=%v\n", err)
		os.Exit(1)
	}
}

func run(configPath string, manageDemo bool, refreshInterval time.Duration) error {
	app := console.New(
		runtime.New(configPath, runtime.Options{ManageDemo: manageDemo}),
		refreshInterval,
	)
	return app.Run()
}
