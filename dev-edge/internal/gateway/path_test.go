package gateway

import "testing"

func TestMatchPathPrefix(t *testing.T) {
	testCases := []struct {
		name   string
		path   string
		prefix string
		want   bool
	}{
		{name: "exact match", path: "/api", prefix: "/api", want: true},
		{name: "nested path", path: "/api/users", prefix: "/api", want: true},
		{name: "segment boundary is required", path: "/apiv2/users", prefix: "/api", want: false},
		{name: "root matches everything", path: "/anything", prefix: "/", want: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := matchPathPrefix(tc.path, tc.prefix)
			if got != tc.want {
				t.Fatalf("matchPathPrefix(%q, %q) = %t, want %t", tc.path, tc.prefix, got, tc.want)
			}
		})
	}
}

func TestTrimPathPrefix(t *testing.T) {
	testCases := []struct {
		name   string
		path   string
		prefix string
		want   string
	}{
		{name: "exact match becomes root", path: "/api", prefix: "/api", want: "/"},
		{name: "nested path keeps remainder", path: "/api/users", prefix: "/api", want: "/users"},
		{name: "non match is left untouched", path: "/web", prefix: "/api", want: "/web"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := trimPathPrefix(tc.path, tc.prefix)
			if got != tc.want {
				t.Fatalf("trimPathPrefix(%q, %q) = %q, want %q", tc.path, tc.prefix, got, tc.want)
			}
		})
	}
}
