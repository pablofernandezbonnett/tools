package api

import (
	"encoding/json"
	"log"
	"net/http"
)

type messageResponse struct {
	Message     string `json:"message"`
	Upstream    string `json:"upstream"`
	ReceivedURL string `json:"received_url"`
}

// NewHandler builds the bundled demo API handler.
func NewHandler(logger *log.Logger) http.Handler {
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

	return mux
}
