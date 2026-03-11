package gateway

import "strings"

func matchPathPrefix(path string, prefix string) bool {
	if path == "" {
		path = "/"
	}

	if prefix == "/" {
		return true
	}

	if !strings.HasPrefix(path, prefix) {
		return false
	}

	if len(path) == len(prefix) {
		return true
	}

	return path[len(prefix)] == '/'
}

func trimPathPrefix(path string, prefix string) string {
	if !matchPathPrefix(path, prefix) || prefix == "/" {
		return path
	}

	trimmed := strings.TrimPrefix(path, prefix)
	if trimmed == "" {
		return "/"
	}

	if !strings.HasPrefix(trimmed, "/") {
		return "/" + trimmed
	}

	return trimmed
}

func joinURLPath(basePath string, requestPath string) string {
	if requestPath == "" {
		requestPath = "/"
	}

	if basePath == "" {
		if strings.HasPrefix(requestPath, "/") {
			return requestPath
		}

		return "/" + requestPath
	}

	hasTrailingSlash := strings.HasSuffix(basePath, "/")
	hasLeadingSlash := strings.HasPrefix(requestPath, "/")

	switch {
	case hasTrailingSlash && hasLeadingSlash:
		return basePath + requestPath[1:]
	case !hasTrailingSlash && !hasLeadingSlash:
		return basePath + "/" + requestPath
	default:
		return basePath + requestPath
	}
}
