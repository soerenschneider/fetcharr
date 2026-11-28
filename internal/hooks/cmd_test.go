package hooks

import (
	"context"
	"strings"
	"testing"

	"github.com/soerenschneider/fetcharr/internal/config"
)

func TestCmdHookRun(t *testing.T) {
	stopOnError := true
	tests := []struct {
		name    string
		cmds    []string
		wantErr string
	}{
		{name: "success", cmds: []string{"true"}},
		{name: "failing cmd without args", cmds: []string{"false"}, wantErr: `cmd "false"`},
		{name: "failing cmd with args", cmds: []string{"ls /does-not-exist"}, wantErr: `cmd "ls"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hook, _ := NewCmdHook(config.CmdHookConfig{Name: "test", Cmds: tt.cmds, StopOnError: &stopOnError})
			err := hook.Run(context.Background(), &HookData{})
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Run() unexpected error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Run() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
