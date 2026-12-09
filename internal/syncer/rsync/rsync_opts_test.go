package rsync

import (
	"slices"
	"testing"
)

func TestOptsArgsAreNotQuoted(t *testing.T) {
	tests := []struct {
		name string
		opt  RsyncOpt
		want string
	}{
		{name: "exclude", opt: Exclude("*.part"), want: "--exclude=*.part"},
		{name: "remote shell", opt: RemoteShell("ssh -p 2222"), want: "--rsh=ssh -p 2222"},
		{name: "bandwidth limit", opt: BandwidthLimit("10m"), want: "--bwlimit=10m"},
		{name: "chmod", opt: Chmod("Dug=rwx,Fug=rw,o=rX"), want: "--chmod=Dug=rwx,Fug=rw,o=rX"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := New("seedbox", "/downloads/", "/data/", tt.opt)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(r.args, tt.want) {
				t.Errorf("args = %q, want them to contain %q", r.args, tt.want)
			}
		})
	}
}
