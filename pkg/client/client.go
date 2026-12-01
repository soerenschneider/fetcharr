// Package client is a client for fetcharr's HTTP API, the request and response types are in pkg/models. The client
// itself is generated from api/openapi.yaml, this file only adds conveniences.
//
//	c, err := client.New("http://fileserver:9999", client.WithSecret("s3cr3t"))
//	resp, err := c.RequestSyncWithResponse(ctx)
package client

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// BasePath is the path all operations are served under, it matches the server url in api/openapi.yaml.
const BasePath = "/api/v1"

// New returns a client for the fetcharr instance at address, e.g. "http://fileserver:9999". If fetcharr is configured
// with a base url, include it: "https://proxy.tld/fetcharr".
func New(address string, opts ...ClientOption) (*ClientWithResponses, error) {
	if address == "" {
		return nil, errors.New("empty address")
	}
	return NewClientWithResponses(strings.TrimSuffix(address, "/")+BasePath, opts...)
}

// WithSecret authenticates requests with the shared secret configured in webhook_server.secret. Only requesting a sync
// requires it.
func WithSecret(secret string) ClientOption {
	return WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+secret)
		return nil
	})
}
