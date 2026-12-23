package exception

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestHintsOf 验证只有服务端额度错误及其包装错误会返回提示。
func TestHintsOf(t *testing.T) {
	quota := &ServerBusinessError{Code: 500246, Message: "quota exceeded"}
	tests := []struct {
		name     string
		err      error
		wantHint bool
	}{
		{"quota", quota, true},
		{"wrapped quota", fmt.Errorf("request: %w", quota), true},
		{"other server code", &ServerBusinessError{Code: 101009003, Message: "permission denied"}, false},
		{"same client code", NewTmeetError(500246, quota.Message), false},
		{"client error", TokenExpiredError, false},
		{"bare error", errors.New(quota.Message), false},
		{"nil", nil, false},
		{"nil server error", (*ServerBusinessError)(nil), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HintsOf(tt.err)
			if !tt.wantHint {
				if got != nil {
					t.Errorf("HintsOf = %#v, want nil", got)
				}
				return
			}
			if len(got) == 0 || strings.TrimSpace(got[0]) == "" {
				t.Errorf("expected a non-empty quota hint, got %#v", got)
			}
			if exit := ExitCodeOf(tt.err); exit != 1 {
				t.Errorf("ExitCodeOf = %d, want 1", exit)
			}
		})
	}
}
