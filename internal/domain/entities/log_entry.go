package entities

import "time"

// LogEntry represents a single log entry from a web server.
type LogEntry struct {
	RemoteAddr    string    // Client IP address
	RemoteUser    string    // Authenticated user, if any
	LogTime       time.Time // Timestamp of the request
	Request       Request   // HTTP request details
	Status        int       // HTTP status code
	BodyBytesSent int       // Size of the response body in bytes
	HTTPReferer   string    // Referer header
	HTTPUserAgent string    // User-Agent header
}

// Request stores details of an HTTP request.
type Request struct {
	Method   string // HTTP method (GET, POST, etc.)
	Resource string // Requested URL or path
	Protocol string // Protocol version (e.g., HTTP/1.1)
}

/*
'$remote_addr - $remote_user [$time_local] '
'"$request" $status $body_bytes_sent '
'"$http_referer" "$http_user_agent"'

example:
93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1"
304 0 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"
*/
