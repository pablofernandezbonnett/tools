package main

import (
	"log"
	"net/http"
	"os"

	demoapi "dev-edge/internal/demo/api"
)

const demoAPIListenAddr = "127.0.0.1:3001"

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	logger.Printf("INFO demo-api listening addr=%s", demoAPIListenAddr)
	if err := http.ListenAndServe(demoAPIListenAddr, demoapi.NewHandler(logger)); err != nil {
		logger.Printf("ERROR demo-api stopped error=%v", err)
		os.Exit(1)
	}
}
