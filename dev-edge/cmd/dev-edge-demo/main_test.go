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
			addr:   ":80",
			host:   "localhost",
			want:   "http://localhost",
		},
		{
			name:   "https default port",
			scheme: "https",
			addr:   ":443",
			host:   "localhost",
			want:   "https://localhost",
		},
		{
			name:   "custom https port",
			scheme: "https",
			addr:   ":8443",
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
