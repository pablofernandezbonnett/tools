package main

import (
	"log"
	"net/http"
	"os"

	demoauth "dev-edge/internal/demo/auth"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	logger.Printf("INFO demo-auth listening addr=:3002")
	if err := http.ListenAndServe(":3002", demoauth.NewHandler(logger)); err != nil {
		logger.Printf("ERROR demo-auth stopped error=%v", err)
		os.Exit(1)
	}
}
