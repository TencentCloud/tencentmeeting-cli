package readback

import (
	"context"
	"errors"
	"testing"

	"tmeet/internal"
)

func okReader(data string) Reader {
	return func(context.Context, *internal.Tmeet) (string, error) { return data, nil }
}

func TestDo_Success_ReplacesDataAndAppendsHint(t *testing.T) {
	var got Result
	Do(context.Background(), nil, "w-trace", "ok", `{"write":true}`, []string{"write-hint"},
		okReader(`{"read":true}`),
		func(r Result) { got = r })

	if !got.Ok {
		t.Fatalf("expected Ok=true, got false (err=%v)", got.Err)
	}
	if got.ReadData != `{"read":true}` {
		t.Errorf("ReadData = %q, want read payload", got.ReadData)
	}
	if got.WriteData != `{"write":true}` {
		t.Errorf("WriteData = %q, want write payload preserved", got.WriteData)
	}
	if got.TraceID != "w-trace" || got.Message != "ok" {
		t.Errorf("trace/message must come from write call, got %q/%q", got.TraceID, got.Message)
	}
	if len(got.Hints) != 2 || got.Hints[0] != "write-hint" || got.Hints[1] != HintText {
		t.Errorf("Hints = %v, want [write-hint, HintText]", got.Hints)
	}
}

func TestDo_Failure_KeepsWriteResponseAndHints(t *testing.T) {
	var got Result
	Do(context.Background(), nil, "w-trace", "ok", `{"write":true}`, []string{"write-hint"},
		func(context.Context, *internal.Tmeet) (string, error) { return "", errors.New("boom") },
		func(r Result) { got = r })

	if got.Ok {
		t.Fatalf("expected Ok=false on reader error")
	}
	if got.WriteData != `{"write":true}` {
		t.Errorf("WriteData = %q, write response must be untouched on failure", got.WriteData)
	}
	if len(got.Hints) != 1 || got.Hints[0] != "write-hint" {
		t.Errorf("Hints = %v, failure must not append HintText", got.Hints)
	}
	if got.Err == nil {
		t.Errorf("Err should be populated for diagnostics")
	}
}

func TestDo_EmptyReadData_IsFailure(t *testing.T) {
	var got Result
	Do(context.Background(), nil, "w", "ok", `{"write":true}`, nil, okReader(""),
		func(r Result) { got = r })

	if got.Ok {
		t.Fatalf("empty read data must be treated as failure")
	}
	if len(got.Hints) != 0 {
		t.Errorf("Hints = %v, want none", got.Hints)
	}
}

func TestDo_Disabled_SkipsReader(t *testing.T) {
	called := false
	var got Result
	ctx := WithEnabled(context.Background(), false)
	Do(ctx, nil, "w", "ok", `{"write":true}`, nil,
		func(context.Context, *internal.Tmeet) (string, error) { called = true; return `{"read":true}`, nil },
		func(r Result) { got = r })

	if called {
		t.Fatalf("reader must not be called when disabled")
	}
	if got.Ok {
		t.Fatalf("expected Ok=false when disabled")
	}
	if got.WriteData != `{"write":true}` {
		t.Errorf("WriteData = %q, must stay untouched when disabled", got.WriteData)
	}
}

func TestEnabled_DefaultTrue(t *testing.T) {
	if !Enabled(context.Background()) {
		t.Fatalf("Enabled must default to true when key absent")
	}
	if Enabled(WithEnabled(context.Background(), false)) {
		t.Fatalf("Enabled must be false after WithEnabled(false)")
	}
}

func TestDoByKey_EmptyKeySkipsRead(t *testing.T) {
	called := false
	var got Result
	DoByKey(context.Background(), nil, "w", "ok", `{"write":true}`, nil,
		func() string { return "" },
		func(context.Context, *internal.Tmeet, string) (string, error) { called = true; return "x", nil },
		func(r Result) { got = r })

	if called {
		t.Fatalf("read must not be invoked for empty key")
	}
	if got.Ok {
		t.Fatalf("expected Ok=false for empty key")
	}
}

func TestDoByKey_DelegateRead(t *testing.T) {
	var got Result
	DoByKey(context.Background(), nil, "w", "ok", `{"write":true}`, nil,
		func() string { return "id-123" },
		func(_ context.Context, _ *internal.Tmeet, key string) (string, error) {
			if key != "id-123" {
				t.Errorf("key = %q, want id-123", key)
			}
			return `{"read":true}`, nil
		},
		func(r Result) { got = r })

	if !got.Ok || got.ReadData != `{"read":true}` {
		t.Fatalf("expected successful delegation, got Ok=%v ReadData=%q", got.Ok, got.ReadData)
	}
}

// ... existing code ...
