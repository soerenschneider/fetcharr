package hooks

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/soerenschneider/fetcharr/internal/config"
)

const (
	refreshLibraryPath = "/Library/Refresh"
)

// JelllyfinClient sends library refresh requests to a Jellyfin server.
type JelllyfinClient struct {
	token      string
	baseURL    string
	httpClient *http.Client

	conf *config.JellyfinConfig
}

// ErrorResponse represents an error body returned by the Jellyfin API.
type ErrorResponse struct {
	Message string `json:"Message"`
	Code    int    `json:"Code"`
}

func (e *ErrorResponse) Error() string {
	return fmt.Sprintf("jellyfin error (code %d): %s", e.Code, e.Message)
}

// RefreshOptions controls the behaviour of the library refresh.
type RefreshOptions struct {
	// RefreshMode controls how items are scanned.
	// Valid values: "None", "ValidationOnly", "Default", "FullRefresh".
	// Defaults to "Default" when empty.
	RefreshMode string

	// MetadataRefreshMode controls metadata fetching.
	// Valid values: "None", "ValidationOnly", "Default", "FullRefresh".
	// Defaults to "Default" when empty.
	MetadataRefreshMode string

	// ImageRefreshMode controls image fetching.
	// Valid values: "None", "ValidationOnly", "Default", "FullRefresh".
	// Defaults to "Default" when empty.
	ImageRefreshMode string

	// ReplaceAllImages forces re-download of all images when true.
	ReplaceAllImages bool

	// ReplaceAllMetadata forces re-download of all metadata when true.
	ReplaceAllMetadata bool
}

// NewJellyfinClient constructs a JelllyfinClient.
//
// Parameters:
//   - token:      Jellyfin API token (MediaBrowser Token).
//   - rawBaseURL: Base URL of the Jellyfin server, e.g. "https://jellyfin.example.com".
//   - client:     *http.Client to use for requests. Must not be nil.
//
// Returns an error if any argument is invalid.
func NewJellyfinClient(conf *config.JellyfinConfig, client *http.Client) (*JelllyfinClient, error) {
	if conf == nil {
		return nil, fmt.Errorf("conf is nil")
	}

	token := conf.Token
	if conf.Token == "" {
		tokenRaw, err := os.ReadFile(conf.TokenFile)
		if err != nil {
			return nil, err
		}
		token = strings.TrimSpace(string(tokenRaw))
	}

	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("jellyfin: token must not be empty")
	}
	if strings.TrimSpace(conf.Url) == "" {
		return nil, fmt.Errorf("jellyfin: baseURL must not be empty")
	}
	if client == nil {
		return nil, fmt.Errorf("jellyfin: http.Client must not be nil")
	}

	parsed, err := url.ParseRequestURI(conf.Url)
	if err != nil {
		return nil, fmt.Errorf("jellyfin: invalid baseURL %q: %w", conf.Url, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("jellyfin: baseURL scheme must be http or https, got %q", parsed.Scheme)
	}

	baseURL := strings.TrimRight(parsed.String(), "/")

	return &JelllyfinClient{
		token:      token,
		baseURL:    baseURL,
		httpClient: client,
		conf:       conf,
	}, nil
}

// Refresh triggers a full library scan on the Jellyfin server using default options.
// It is a convenience wrapper around RefreshWithOptions.
func (u *JelllyfinClient) Run(ctx context.Context, _ *HookData) error {
	return u.RefreshWithOptions(ctx, RefreshOptions{})
}

// RefreshWithOptions triggers a library scan with fine-grained control over what
// is refreshed. The request honours ctx for cancellation and deadlines.
func (u *JelllyfinClient) RefreshWithOptions(ctx context.Context, opts RefreshOptions) error {
	endpoint, err := u.buildEndpoint(opts)
	if err != nil {
		return fmt.Errorf("jellyfin: build endpoint: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, http.NoBody)
	if err != nil {
		return fmt.Errorf("jellyfin: create request: %w", err)
	}

	u.setHeaders(req)

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("jellyfin: execute request: %w", err)
	}
	defer resp.Body.Close()

	return u.checkResponse(resp)
}

// buildEndpoint constructs the full URL including query parameters for the
// /Library/Refresh endpoint.
func (u *JelllyfinClient) buildEndpoint(opts RefreshOptions) (string, error) {
	base := u.baseURL + refreshLibraryPath

	parsed, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("parse base path: %w", err)
	}

	q := parsed.Query()

	if opts.RefreshMode != "" {
		q.Set("refreshMode", opts.RefreshMode)
	}
	if opts.MetadataRefreshMode != "" {
		q.Set("metadataRefreshMode", opts.MetadataRefreshMode)
	}
	if opts.ImageRefreshMode != "" {
		q.Set("imageRefreshMode", opts.ImageRefreshMode)
	}
	if opts.ReplaceAllImages {
		q.Set("replaceAllImages", "true")
	}
	if opts.ReplaceAllMetadata {
		q.Set("replaceAllMetadata", "true")
	}

	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}

// setHeaders attaches the required Jellyfin authentication and content headers.
func (u *JelllyfinClient) setHeaders(req *http.Request) {
	// Jellyfin expects the token via the MediaBrowser authorization header.
	req.Header.Set(
		"Authorization",
		fmt.Sprintf(`MediaBrowser Token="%s", Client="fetcharr", Device="server", DeviceId="go-jellyfin", Version="1.0.0"`, u.token),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
}

// checkResponse maps non-2xx HTTP responses to typed errors.
func (u *JelllyfinClient) checkResponse(resp *http.Response) error {
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return fmt.Errorf("jellyfin: HTTP %d (could not read body: %w)", resp.StatusCode, err)
	}

	var apiErr ErrorResponse
	if jsonErr := json.Unmarshal(body, &apiErr); jsonErr == nil && apiErr.Message != "" {
		apiErr.Code = resp.StatusCode
		return &apiErr
	}

	// Fall back to a plain status error when the body is not structured JSON.
	return fmt.Errorf("jellyfin: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

func (w *JelllyfinClient) GetType() string {
	return w.conf.GetType()
}

func (w *JelllyfinClient) GetName() string {
	return w.conf.GetName()
}

func (w *JelllyfinClient) GetStage() config.Stage {
	return w.conf.GetStage()
}

func (w *JelllyfinClient) ExitOnErr() bool {
	return w.conf.ExitOnErr()
}
