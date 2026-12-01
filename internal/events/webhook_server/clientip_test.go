package webhook_server

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	trusted := []string{"10.0.0.1", "192.168.0.0/16", "fd00::/8"}

	tests := []struct {
		name       string
		trusted    []string
		remoteAddr string
		xff        []string
		realIP     string
		want       string
	}{
		{
			name:       "no proxies configured, headers are ignored",
			remoteAddr: "203.0.113.7:1234",
			xff:        []string{"1.2.3.4"},
			realIP:     "5.6.7.8",
			want:       "203.0.113.7",
		},
		{
			name:       "untrusted peer can not spoof",
			trusted:    trusted,
			remoteAddr: "203.0.113.7:1234",
			xff:        []string{"1.2.3.4"},
			want:       "203.0.113.7",
		},
		{
			name:       "trusted proxy",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			xff:        []string{"1.2.3.4"},
			want:       "1.2.3.4",
		},
		{
			name:       "spoofed leftmost entry is skipped",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			xff:        []string{"6.6.6.6, 1.2.3.4"},
			want:       "1.2.3.4",
		},
		{
			name:       "chain of trusted proxies",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			xff:        []string{"6.6.6.6, 1.2.3.4, 192.168.1.1"},
			want:       "1.2.3.4",
		},
		{
			name:       "multiple headers are one list",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			xff:        []string{"6.6.6.6", "1.2.3.4", "192.168.1.1"},
			want:       "1.2.3.4",
		},
		{
			name:       "all hops trusted",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			xff:        []string{"192.168.1.2, 192.168.1.1"},
			want:       "192.168.1.2",
		},
		{
			name:       "garbage stops the walk at the last valid address",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			xff:        []string{"1.2.3.4, garbage, 192.168.1.1"},
			want:       "192.168.1.1",
		},
		{
			name:       "x-real-ip from trusted proxy",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			realIP:     "1.2.3.4",
			want:       "1.2.3.4",
		},
		{
			name:       "invalid x-real-ip",
			trusted:    trusted,
			remoteAddr: "10.0.0.1:1234",
			realIP:     "nope",
			want:       "10.0.0.1",
		},
		{
			name:       "ipv6",
			trusted:    trusted,
			remoteAddr: "[fd00::1]:1234",
			xff:        []string{"2001:db8::1"},
			want:       "2001:db8::1",
		},
		{
			name:       "ipv4 mapped ipv6 peer",
			trusted:    trusted,
			remoteAddr: "[::ffff:10.0.0.1]:1234",
			xff:        []string{"1.2.3.4"},
			want:       "1.2.3.4",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts []WebhookServerOpts
			if len(tt.trusted) > 0 {
				opts = append(opts, WithTrustedProxies(tt.trusted))
			}
			server, err := New(":0", opts...)
			if err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest("POST", "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for _, xff := range tt.xff {
				req.Header.Add("X-Forwarded-For", xff)
			}
			if tt.realIP != "" {
				req.Header.Set("X-Real-IP", tt.realIP)
			}

			if got := server.clientIP(req); got != tt.want {
				t.Errorf("clientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWithTrustedProxies(t *testing.T) {
	for _, tt := range []struct {
		proxies []string
		wantErr bool
	}{
		{proxies: []string{"10.0.0.1", "192.168.0.0/16", "::1", "fd00::/8"}},
		{proxies: nil, wantErr: true},
		{proxies: []string{"nope"}, wantErr: true},
		{proxies: []string{"10.0.0.0/33"}, wantErr: true},
	} {
		if _, err := New(":0", WithTrustedProxies(tt.proxies)); (err != nil) != tt.wantErr {
			t.Errorf("WithTrustedProxies(%v) error = %v, wantErr %v", tt.proxies, err, tt.wantErr)
		}
	}
}
