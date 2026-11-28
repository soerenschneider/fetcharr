package hooks

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/soerenschneider/fetcharr/internal/config"
)

func writeTokenFile(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestNewJellyfinClientTokenFile(t *testing.T) {
	conf := &config.JellyfinConfig{Name: "jellyfin", Url: "http://jellyfin:8096", TokenFile: writeTokenFile(t)}

	client, err := NewJellyfinClient(conf, http.DefaultClient)
	if err != nil {
		t.Fatalf("NewJellyfinClient() error = %v", err)
	}

	if client.token != "secret" {
		t.Errorf("token = %q, want %q", client.token, "secret")
	}
}
