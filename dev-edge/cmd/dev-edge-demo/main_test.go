package main

import "testing"

func TestListenerURLUsesDefaultPortsWithoutSuffix(t *testing.T) {
	testCases := []struct {
		name   string
		scheme string
		addr   string
		host   string
		want   string
	}{
		{
			name:   "http default port",
			scheme: "http",
			addr:   "127.0.0.1:80",
			host:   "localhost",
			want:   "http://localhost",
		},
		{
			name:   "https default port",
			scheme: "https",
			addr:   "127.0.0.1:443",
			host:   "localhost",
			want:   "https://localhost",
		},
		{
			name:   "custom https port",
			scheme: "https",
			addr:   "127.0.0.1:8443",
			host:   "localhost",
			want:   "https://localhost:8443",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := listenerURL(tc.scheme, tc.addr, tc.host)
			if got != tc.want {
				t.Fatalf("listenerURL(%q, %q, %q) = %q, want %q", tc.scheme, tc.addr, tc.host, got, tc.want)
			}
		})
	}
}

func TestDetectLogLevel(t *testing.T) {
	testCases := []struct {
		name string
		line string
		want string
	}{
		{
			name: "info line",
			line: "2026/03/26 10:00:00 INFO demo-web listening addr=127.0.0.1:3000",
			want: "INFO",
		},
		{
			name: "warn line",
			line: "2026/03/26 10:00:00 WARN demo-auth missing session cookie path=/me",
			want: "WARN",
		},
		{
			name: "error line",
			line: "2026/03/26 10:00:00 ERROR demo-api encode failed error=boom",
			want: "ERROR",
		},
		{
			name: "plain line defaults to info",
			line: "listening on port 3000",
			want: "INFO",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := detectLogLevel(tc.line)
			if got != tc.want {
				t.Fatalf("detectLogLevel(%q) = %q, want %q", tc.line, got, tc.want)
			}
		})
	}
}
