package httpapi

import (
	"net/http"
	"strings"
)

const (
	corsAllowedMethods = "GET, POST, OPTIONS"
	corsAllowedHeaders = "Content-Type, Idempotency-Key, Authorization, X-Request-ID, X-Correlation-ID, X-Claim-Invitation-Code"
)

// CORSHandler applies exact-origin CORS to public API routes only.
func CORSHandler(next http.Handler, allowedOrigins []string) http.Handler {
	allowed := exactOriginSet(allowedOrigins)
	if len(allowed) == 0 {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin == "" || !isCORSPublicPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		if _, ok := allowed[origin]; ok {
			header := w.Header()
			addVary(header, "Origin")
			header.Set("Access-Control-Allow-Origin", origin)
			methods := corsAllowedMethods
			if walletCORSPutRoute6574(r) {
				methods += ", PUT"
			}
			header.Set("Access-Control-Allow-Methods", methods)
			header.Set("Access-Control-Allow-Headers", corsAllowedHeaders)
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Only the two existing owner edit routes require cross-origin PUT. The
// native client could reach them before this RC fix, but a browser rejects
// the preflight unless PUT is advertised. Keep admin and other endpoints on
// the original method inventory. This is transport negotiation only:
// owner proofs, managed intent CAS, origin checks and SQLite guards still
// run in the actual mutation handlers. Never grant PUT to a path alias
// created by URL decoding or a ServeMux redirect.
func walletCORSPutRoute6574(r *http.Request) bool {
	path := r.URL.Path
	if r.URL.EscapedPath() != path {
		return false
	}
	for _, prefix := range []string{"/api/v1/", "/api/v1/faucet/"} {
		for _, kind := range []string{"campaigns/", "tokens/"} {
			base := prefix + "wallet/" + kind
			if !strings.HasPrefix(path, base) {
				continue
			}
			id := strings.TrimPrefix(path, base)
			return compatID6564.MatchString(id) && !(kind == "tokens/" && id == "register")
		}
	}
	return false
}

func exactOriginSet(origins []string) map[string]struct{} {
	allowed := map[string]struct{}{}
	for _, origin := range origins {
		origin = strings.TrimSpace(origin)
		if origin == "" || origin == "*" {
			continue
		}
		allowed[origin] = struct{}{}
	}
	return allowed
}

func isCORSPublicPath(path string) bool {
	// The bare admin collection path is also private. Without the exact
	// boundary check it falls through the generic /api/ public rule.
	if path == "/api/v1/admin" || strings.HasPrefix(path, "/api/v1/admin/") {
		return false
	}
	return strings.HasPrefix(path, "/api/") ||
		path == "/health" ||
		path == "/ready"
}

func addVary(header http.Header, value string) {
	for _, existing := range header.Values("Vary") {
		for _, part := range strings.Split(existing, ",") {
			if strings.EqualFold(strings.TrimSpace(part), value) {
				return
			}
		}
	}
	header.Add("Vary", value)
}
