package main

import (
	"log"
	"net/http"
	"os"

	demoweb "dev-edge/internal/demo/web"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	logger.Printf("INFO demo-web listening addr=:3000")
	if err := http.ListenAndServe(":3000", demoweb.NewHandler(logger)); err != nil {
		logger.Printf("ERROR demo-web stopped error=%v", err)
		os.Exit(1)
	}
}
