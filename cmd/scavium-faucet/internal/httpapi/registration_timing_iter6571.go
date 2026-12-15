package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

// The deployed reverse proxy template allows 30s without response data.
// Keep the handler budget and socket deadline below that boundary. Other
// routes keep the server's original 10s write deadline. Apply this wrapper
// at the server boundary, before any ResponseWriter wrappers.
const (
	registrationOperationBudget6571 = 25 * time.Second
	registrationWriteBudget6571     = 28 * time.Second
	challengeOperationBudget6571    = 12 * time.Second
	challengeWriteBudget6571        = 15 * time.Second
)

func reverifyRegistrationID6571(path, prefix string) (string, bool) {
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, "/reverify") {
		return "", false
	}
	id := strings.TrimSuffix(strings.TrimPrefix(path, prefix), "/reverify")
	return id, compatID6564.MatchString(id)
}

func RegistrationTiming6571(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		operation, write := ownerLifecycleBudget6572(r.Method, r.URL.Path)
		if r.Method == http.MethodPost && operation == 0 {
			switch r.URL.Path {
			case "/api/v1/wallet/challenge", "/api/v1/faucet/wallet/challenge":
				operation, write = challengeOperationBudget6571, challengeWriteBudget6571
			case "/api/v1/wallet/tokens/register", "/api/v1/faucet/wallet/tokens/register":
				operation, write = registrationOperationBudget6571, registrationWriteBudget6571
			default:
				_, a := reverifyRegistrationID6571(r.URL.Path, "/api/v1/wallet/token-registrations/")
				_, b := reverifyRegistrationID6571(r.URL.Path, "/api/v1/faucet/wallet/token-registrations/")
				if a || b {
					operation, write = registrationOperationBudget6571, registrationWriteBudget6571
				}
			}
		}
		if operation == 0 {
			next.ServeHTTP(w, r)
			return
		}
		if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(write)); err != nil {
			// Do not dispatch a durable mutation if its transport budget cannot
			// be installed. The actual net/http server supports this capability.
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_transport_unavailable", "wallet transport unavailable", nil)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), operation)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Encoder success can just mean buffering. On a real socket, explicitly flush
// to improve the diagnosis of lost replies. Even flush success is not a
// proof that the client observed the response; the owner read is authoritative.
func flushRegistrationResponse6571(w http.ResponseWriter) error {
	err := http.NewResponseController(w).Flush()
	if errors.Is(err, http.ErrNotSupported) {
		return nil // in-memory/custom response writers; no transport to flush
	}
	return err
}
