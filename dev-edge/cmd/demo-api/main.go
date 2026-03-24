package main

import (
	"log"
	"net/http"
	"os"

	demoapi "dev-edge/internal/demo/api"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	logger.Printf("INFO demo-api listening addr=:3001")
	if err := http.ListenAndServe(":3001", demoapi.NewHandler(logger)); err != nil {
		logger.Printf("ERROR demo-api stopped error=%v", err)
		os.Exit(1)
	}
}
