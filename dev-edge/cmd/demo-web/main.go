package main

import (
	"log"
	"net/http"
	"os"

	demoweb "dev-edge/internal/demo/web"
)

const demoWebListenAddr = "127.0.0.1:3000"

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	logger.Printf("INFO demo-web listening addr=%s", demoWebListenAddr)
	if err := http.ListenAndServe(demoWebListenAddr, demoweb.NewHandler(logger)); err != nil {
		logger.Printf("ERROR demo-web stopped error=%v", err)
		os.Exit(1)
	}
}
