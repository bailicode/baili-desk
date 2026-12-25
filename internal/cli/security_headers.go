package cli

import "net/http"

// desktopCSP defines a strict Content-Security-Policy for the Wails WebView:
//   - script-src 'self': blocks all inline scripts and remote JS (Wails injects
//     only /wails/runtime.js and /wails/ipc.js; boot-theme.js is served locally).
//   - style-src 'self' 'unsafe-inline': required by Element Plus dynamic styles.
//   - img-src: allows data: (QR codes), blob:, https:, and NetEase album covers.
//   - media-src: allows loopback audio proxy streams.
const desktopCSP = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: https: http://*.music.126.net; " +
	"media-src 'self' http://127.0.0.1:* data: blob:; " +
	"font-src 'self' data:; " +
	"connect-src 'self' ws: wss: http://127.0.0.1:* http://localhost:*; " +
	"object-src 'none'; " +
	"base-uri 'self'; " +
	"frame-ancestors 'none'; " +
	"form-action 'self'"

// securityHeadersMiddleware attaches CSP, nosniff, and referrer hardening headers
// to every response served by the Wails AssetServer.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", desktopCSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
