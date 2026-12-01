package webhook_server

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/soerenschneider/fetcharr/internal/history"
)

func WithTLS(certFile, keyFile string) func(w *WebhookServer) error {
	return func(w *WebhookServer) error {
		if len(certFile) == 0 {
			return errors.New("empty certfile")
		}

		if len(keyFile) == 0 {
			return errors.New("empty keyfile")
		}

		w.certFile = certFile
		w.keyFile = keyFile
		return nil
	}
}

// WithSecret requires requests to send the shared secret as bearer token.
func WithSecret(secret string) func(w *WebhookServer) error {
	return func(w *WebhookServer) error {
		if len(secret) == 0 {
			return errors.New("empty secret")
		}

		hash := sha256.Sum256([]byte(secret))
		w.secretHash = hash[:]
		return nil
	}
}

// WithBaseUrl serves the API under a path prefix, e.g. "/fetcharr" serves POST /fetcharr/api/v1/sync.
func WithBaseUrl(baseUrl string) func(w *WebhookServer) error {
	return func(w *WebhookServer) error {
		if !strings.HasPrefix(baseUrl, "/") || path.Clean(baseUrl) != baseUrl || baseUrl == "/" {
			return fmt.Errorf("invalid base url %q, must start with a slash and not end with one", baseUrl)
		}
		// characters with a meaning in URLs or http.ServeMux patterns
		if strings.ContainsAny(baseUrl, "?#{} \t") {
			return fmt.Errorf("invalid base url %q, contains a forbidden character", baseUrl)
		}

		w.baseUrl = baseUrl
		return nil
	}
}

// WithTrustedProxies honours X-Forwarded-For and X-Real-IP for requests from these IPs or CIDRs.
func WithTrustedProxies(proxies []string) func(w *WebhookServer) error {
	return func(w *WebhookServer) error {
		if len(proxies) == 0 {
			return errors.New("empty trusted proxies")
		}

		prefixes, err := parseTrustedProxies(proxies)
		if err != nil {
			return err
		}
		w.trustedProxies = prefixes
		return nil
	}
}

// WithHistory serves the sync history.
func WithHistory(reader history.Reader) func(w *WebhookServer) error {
	return func(w *WebhookServer) error {
		if reader == nil {
			return errors.New("empty history reader")
		}

		w.history = reader
		return nil
	}
}
