package httpapi

import (
	"net/http"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

// RequestLoggingMiddleware emits one production-safe access log entry per request.
func RequestLoggingMiddleware(next http.Handler, logger *observability.Logger, trustedProxy string) http.Handler {
	if logger == nil {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}

		logger.Info("http request", map[string]any{
			"request_id":     RequestID(r),
			"correlation_id": CorrelationID(r),
			"method":         r.Method,
			"path":           redactAccessLogPath(r.URL.EscapedPath()),
			"status":         status,
			"duration":       time.Since(start).String(),
			"remote_ip":      iputil.RealIP(r, trustedProxy),
		})
	})
}

func redactAccessLogPath(path string) string {
	for _, prefix := range []string{"/api/v1/wallet/", "/api/v1/faucet/wallet/"} {
		if strings.HasPrefix(path, prefix) {
			p := strings.Split(strings.TrimPrefix(path, prefix), "/")
			if len(p) == 2 && p[0] == "operations" {
				return prefix + "operations/:key"
			}
			if len(p) >= 2 && (p[0] == "tokens" || p[0] == "campaigns") && p[1] != "register" {
				p[1] = ":id"
				if len(p) == 5 && p[2] == "funding" && p[3] == "deposits" {
					p[4] = ":hash"
				}
				return prefix + strings.Join(p, "/")
			}
		}
	}
	if strings.HasPrefix(path, "/api/v1/admin/owner-lifecycle/") {
		p := strings.Split(strings.TrimPrefix(path, "/api/v1/admin/owner-lifecycle/"), "/")
		if len(p) == 2 && (p[0] == "token" || p[0] == "campaign") {
			return "/api/v1/admin/owner-lifecycle/" + p[0] + "/:id"
		}
	}

	for _, prefix := range []string{"/api/v1/wallet/token-registrations/", "/api/v1/faucet/wallet/token-registrations/"} {
		if _, ok := reverifyRegistrationID6571(path, prefix); ok {
			return prefix + ":id/reverify"
		}
	}
	if _, ok := pathMiddle(path, "/api/v1/address/", "/status"); ok {
		return "/api/v1/address/:address/status"
	}
	if _, ok := pathMiddle(path, "/api/v1/address/", "/history"); ok {
		return "/api/v1/address/:address/history"
	}
	if _, ok := pathMiddle(path, "/api/v1/faucet/address/", "/eligibility"); ok {
		return "/api/v1/faucet/address/:address/eligibility"
	}
	if _, ok := pathMiddle(path, "/api/v1/faucet/address/", "/history"); ok {
		return "/api/v1/faucet/address/:address/history"
	}
	return path
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(statusCode int) {
	if r.status != 0 {
		return
	}
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

// Unwrap lets net/http ResponseController reach the actual writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
