package webhook_server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"slices"
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/fetcharr/api"
)

type remoteAddrKey struct{}

// withRemoteAddr makes the client's address available to the strict handlers, which do not get the request.
func (s *WebhookServer) withRemoteAddr(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), remoteAddrKey{}, s.clientIP(r))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func remoteAddr(ctx context.Context) string {
	addr, _ := ctx.Value(remoteAddrKey{}).(string)
	return addr
}

// requireSecret rejects requests to operations with a security requirement in the spec, i.e. requesting a sync, if
// they lack the shared secret. Without a configured secret, everything is public. It runs before the generated
// handlers so unauthenticated requests learn nothing about parameter validation.
func (s *WebhookServer) requireSecret(next http.Handler, basePath string) (http.Handler, error) {
	if s.secretHash == nil {
		return next, nil
	}

	operations, err := api.ProtectedOperations()
	if err != nil {
		return nil, err
	}
	protected := make([]string, 0, len(operations))
	for _, op := range operations {
		protected = append(protected, op.Method+" "+basePath+op.Path)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(protected, r.Method+" "+r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		// comparing hashes keeps the comparison constant time regardless of the token's length
		tokenHash := sha256.Sum256([]byte(token))
		if !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(tokenHash[:], s.secretHash) != 1 {
			log.Warn().Str("remote", remoteAddr(r.Context())).Str("path", r.URL.Path).Msg("Rejected request with missing or wrong secret")
			writeError(w, http.StatusUnauthorized, "missing or wrong secret")
			return
		}

		next.ServeHTTP(w, r)
	}), nil
}
