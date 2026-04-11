package main

import (
	"log"
	"net/http"
	"os"

	demoauth "dev-edge/internal/demo/auth"
)

const demoAuthListenAddr = "127.0.0.1:3002"

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	logger.Printf("INFO demo-auth listening addr=%s", demoAuthListenAddr)
	if err := http.ListenAndServe(demoAuthListenAddr, demoauth.NewHandler(logger)); err != nil {
		logger.Printf("ERROR demo-auth stopped error=%v", err)
		os.Exit(1)
	}
}
