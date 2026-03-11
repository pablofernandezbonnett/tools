package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type messageResponse struct {
	Message     string `json:"message"`
	Upstream    string `json:"upstream"`
	ReceivedURL string `json:"received_url"`
}

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	mux := http.NewServeMux()
	mux.HandleFunc("/message", func(w http.ResponseWriter, r *http.Request) {
		logger.Printf("INFO demo-api request method=%s path=%s raw_query=%s", r.Method, r.URL.Path, r.URL.RawQuery)

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(messageResponse{
			Message:     "Hello from demo-api",
			Upstream:    "demo-api",
			ReceivedURL: r.URL.RequestURI(),
		}); err != nil {
			logger.Printf("ERROR demo-api encode failed error=%v", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	})

	logger.Printf("INFO demo-api listening addr=:3001")
	if err := http.ListenAndServe(":3001", mux); err != nil {
		logger.Printf("ERROR demo-api stopped error=%v", err)
		os.Exit(1)
	}
}
