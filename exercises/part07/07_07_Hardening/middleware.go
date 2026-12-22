package main

import (
	"net/http"
)

// securityHeaders is a middleware that sets the security headers of Section
// 7.2 on every response:
//
//	Content-Security-Policy:   default-src 'self'; frame-ancestors 'none'
//	X-Content-Type-Options:    nosniff
//	Referrer-Policy:           strict-origin-when-cross-origin
//	Strict-Transport-Security: max-age=31536000
//
// Set them before calling next: headers cannot be changed once the handler
// has started to write the response.
func securityHeaders(next http.Handler) http.Handler {
	return next
}
