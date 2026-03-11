package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const sessionCookieName = "dev_edge_session"

type authResponse struct {
	Authenticated bool   `json:"authenticated"`
	User          string `json:"user,omitempty"`
	Message       string `json:"message"`
}

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	mux := http.NewServeMux()
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		logger.Printf("INFO demo-auth request method=%s path=%s", r.Method, r.URL.Path)

		if r.Method != http.MethodPost {
			logger.Printf("WARN demo-auth rejected method path=%s method=%s expected=%s", r.URL.Path, r.Method, http.MethodPost)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookieName,
			Value:    "demo-user",
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   requestUsesHTTPS(r),
			MaxAge:   3600,
		})

		writeJSON(logger, w, http.StatusOK, authResponse{
			Authenticated: true,
			User:          "demo-user",
			Message:       "Session cookie issued by demo-auth",
		})
	})

	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		logger.Printf("INFO demo-auth request method=%s path=%s", r.Method, r.URL.Path)

		cookie, err := r.Cookie(sessionCookieName)
		if err != nil || cookie.Value == "" {
			logger.Printf("WARN demo-auth missing session cookie path=%s", r.URL.Path)
			writeJSON(logger, w, http.StatusUnauthorized, authResponse{
				Authenticated: false,
				Message:       "No active session",
			})
			return
		}

		writeJSON(logger, w, http.StatusOK, authResponse{
			Authenticated: true,
			User:          cookie.Value,
			Message:       "Session restored from cookie",
		})
	})

	mux.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		logger.Printf("INFO demo-auth request method=%s path=%s", r.Method, r.URL.Path)

		if r.Method != http.MethodPost {
			logger.Printf("WARN demo-auth rejected method path=%s method=%s expected=%s", r.URL.Path, r.Method, http.MethodPost)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookieName,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   requestUsesHTTPS(r),
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
		})

		writeJSON(logger, w, http.StatusOK, authResponse{
			Authenticated: false,
			Message:       "Session cleared",
		})
	})

	logger.Printf("INFO demo-auth listening addr=:3002")
	if err := http.ListenAndServe(":3002", mux); err != nil {
		logger.Printf("ERROR demo-auth stopped error=%v", err)
		os.Exit(1)
	}
}

func writeJSON(logger *log.Logger, w http.ResponseWriter, status int, response authResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Printf("ERROR demo-auth encode failed error=%v", err)
	}
}

func requestUsesHTTPS(r *http.Request) bool {
	for _, value := range strings.Split(r.Header.Get("X-Forwarded-Proto"), ",") {
		if strings.EqualFold(strings.TrimSpace(value), "https") {
			return true
		}
	}

	return r.TLS != nil
}
