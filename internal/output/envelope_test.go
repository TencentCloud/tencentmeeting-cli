package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"tmeet/internal/exception"
)

// TestFormatPrint_SetsOkAndCode guards the invariant that a successful
// response is self-describing: ok=true and code=0 are always emitted.
func TestFormatPrint_SetsOkAndCode(t *testing.T) {
	cmd, stdout, _ := newTestCmdWithTrace(t, "", "trace-ok")
	FormatPrint(cmd, "success", `{"a":1}`)

	if want := `{"ok":true,"code":0,"trace_id":"trace-ok","message":"success","data":{"a":1}}` + "\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}

	var got struct {
		Ok    *bool  `json:"ok"`
		Code  *int   `json:"code"`
		Trace string `json:"trace_id"`
	}
	raw := strings.TrimRight(stdout.String(), "\n")
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("invalid JSON: %v raw=%q", err, raw)
	}
	if got.Ok == nil || !*got.Ok {
		t.Errorf("ok should be present and true, got %v (raw=%q)", got.Ok, raw)
	}
	if got.Code == nil || *got.Code != 0 {
		t.Errorf("code should be present and 0, got %v", got.Code)
	}
	if got.Trace != "trace-ok" {
		t.Errorf("trace_id from ctx: got %q", got.Trace)
	}
}

// TestFormatError_QuotaHints 逐字节核对错误输出，确保仅服务端额度错误新增提示。
func TestFormatError_QuotaHints(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			"wrapped quota",
			fmt.Errorf("request: %w", &exception.ServerBusinessError{Code: 500246, Message: "今日额度已用完"}),
			`{"ok":false,"code":500246,"message":"今日额度已用完","hints":["Your account has reached its quota for this feature. Check your account entitlements or retry after the quota resets."]}`,
		},
		{
			"other server code",
			&exception.ServerBusinessError{Code: 101009003, Message: "permission denied"},
			`{"ok":false,"code":101009003,"message":"permission denied"}`,
		},
		{
			"same client code with data",
			exception.NewTmeetError(500246, "client error").WithData(map[string]int{"id": 42}),
			`{"ok":false,"code":500246,"message":"client error","data":{"id":42}}`,
		},
		{
			"bare error",
			errors.New("quota exceeded"),
			`{"ok":false,"code":1008,"message":"quota exceeded"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, stdout, stderr := newTestCmd(t, "")
			FormatError(cmd, tt.err)
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
			if got := stderr.String(); got != tt.want+"\n" {
				t.Errorf("stderr = %q, want %q", got, tt.want+"\n")
			}
		})
	}
}

// TestFormatError_ServerBusinessError verifies the server's new_error_code is
// passed through verbatim, with no data payload tacked on.
func TestFormatError_ServerBusinessError(t *testing.T) {
	cmd, stdout, stderr := newTestCmdWithTrace(t, "", "trace-err")
	FormatError(cmd, &exception.ServerBusinessError{Code: 101009003, Message: "meeting not found"})

	if stdout.Len() != 0 {
		t.Errorf("failure must not write to stdout, got %q", stdout.String())
	}

	var got map[string]interface{}
	if err := json.Unmarshal(stderr.Bytes(), &got); err != nil {
		t.Fatalf("stderr is not valid JSON: %v raw=%q", err, stderr.String())
	}
	if got["ok"] != false {
		t.Errorf("ok: want false, got %v", got["ok"])
	}
	if code, _ := got["code"].(float64); int(code) != 101009003 {
		t.Errorf("code: want 101009003, got %v", got["code"])
	}
	if got["message"] != "meeting not found" {
		t.Errorf("message: got %v", got["message"])
	}
	if _, has := got["data"]; has {
		t.Errorf("server business failure must not carry data, got %v", got["data"])
	}
}

// TestFormatError_ClientCode covers a coded client-side error.
func TestFormatError_ClientCode(t *testing.T) {
	cmd, _, stderr := newTestCmd(t, "")
	FormatError(cmd, exception.GetUserConfigEmptyError)

	var got map[string]interface{}
	if err := json.Unmarshal(stderr.Bytes(), &got); err != nil {
		t.Fatalf("stderr is not valid JSON: %v raw=%q", err, stderr.String())
	}
	if code, _ := got["code"].(float64); int(code) != exception.ClientCodeGetUserConfigEmpty {
		t.Errorf("code: want %d, got %v", exception.ClientCodeGetUserConfigEmpty, got["code"])
	}
}

// TestFormatError_BareErrorFallsBackToUnknown pins the 1008 fallback: an
// uncoded error must never masquerade as a business code.
func TestFormatError_BareErrorFallsBackToUnknown(t *testing.T) {
	cmd, _, stderr := newTestCmd(t, "")
	FormatError(cmd, errors.New("something broke"))

	var got map[string]interface{}
	if err := json.Unmarshal(stderr.Bytes(), &got); err != nil {
		t.Fatalf("stderr is not valid JSON: %v raw=%q", err, stderr.String())
	}
	if code, _ := got["code"].(float64); int(code) != exception.ClientCodeUnknown {
		t.Errorf("code: want %d, got %v", exception.ClientCodeUnknown, got["code"])
	}
	if got["message"] != "something broke" {
		t.Errorf("message: got %v", got["message"])
	}
}

// TestFormatError_IgnoresCompactAndNotice makes sure a failure keeps a usable
// message even under --compact, where success output drops it.
func TestFormatError_IgnoresCompactAndNotice(t *testing.T) {
	cmd, _, stderr := newTestCmd(t, "")
	FormatError(cmd, exception.TokenExpiredError)

	var got map[string]interface{}
	if err := json.Unmarshal(stderr.Bytes(), &got); err != nil {
		t.Fatalf("stderr is not valid JSON: %v raw=%q", err, stderr.String())
	}
	msg, _ := got["message"].(string)
	if msg == "" {
		t.Error("failure envelope must always carry a message")
	}
	if _, has := got["_notice"]; has {
		t.Error("failure envelope must never carry _notice")
	}
}

// TestFormatFatal_WritesEnvelopeOnStderr covers the panic path, which cannot
// reach FormatError because the cobra tree may be unwinding.
func TestFormatFatal_WritesEnvelopeOnStderr(t *testing.T) {
	got := captureStdStream(t, "stderr", func() {
		FormatFatal(errors.New("tmeet crashed: boom"), exception.ClientCodePanic, "trace-crash")
	})

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimRight(got, "\n")), &parsed); err != nil {
		t.Fatalf("stderr is not valid JSON: %v raw=%q", err, got)
	}
	if parsed["ok"] != false {
		t.Errorf("ok: want false, got %v", parsed["ok"])
	}
	if code, _ := parsed["code"].(float64); int(code) != exception.ClientCodePanic {
		t.Errorf("code: want %d, got %v", exception.ClientCodePanic, parsed["code"])
	}
	if parsed["trace_id"] != "trace-crash" {
		t.Errorf("trace_id: got %v", parsed["trace_id"])
	}
}

// TestFormatError_RendersDataWhenErrorCarriesIt pins the contract that lets
// `event status` / `event stop` report an unhealthy state on stderr without
// losing their structured payload: the failure envelope must reproduce the
// error's Data under `data`, alongside ok:false and a non-zero code.
func TestFormatError_RendersDataWhenErrorCarriesIt(t *testing.T) {
	cmd, stdout, stderr := newTestCmd(t, "")

	payload := map[string]interface{}{
		"results": []map[string]interface{}{
			{"state": "refused", "pid": 4242, "consumer_count": 2},
		},
	}
	err := exception.EventBusUnhealthyError.
		WithData(payload).
		WithExitCode(2).
		With("active consumers attached")

	FormatError(cmd, err)

	if stdout.Len() != 0 {
		t.Errorf("failure envelope must never write stdout, got %q", stdout.String())
	}

	var got struct {
		Ok      bool            `json:"ok"`
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	raw := strings.TrimRight(stderr.String(), "\n")
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("stderr is not valid JSON: %v raw=%q", err, raw)
	}
	if got.Ok {
		t.Error("ok: want false")
	}
	if got.Code != exception.ClientCodeEventBusUnhealthy {
		t.Errorf("code = %d, want %d", got.Code, exception.ClientCodeEventBusUnhealthy)
	}
	if got.Message != "active consumers attached" {
		t.Errorf("message = %q", got.Message)
	}
	if len(got.Data) == 0 {
		t.Fatalf("data must be present when the error carries it, raw=%q", raw)
	}

	var data struct {
		Results []struct {
			State         string `json:"state"`
			PID           int    `json:"pid"`
			ConsumerCount int    `json:"consumer_count"`
		} `json:"results"`
	}
	if err := json.Unmarshal(got.Data, &data); err != nil {
		t.Fatalf("data is not the expected shape: %v (%s)", err, got.Data)
	}
	if len(data.Results) != 1 || data.Results[0].State != "refused" ||
		data.Results[0].PID != 4242 || data.Results[0].ConsumerCount != 2 {
		t.Errorf("data round-trip lost information: %+v", data.Results)
	}
}

// TestFormatError_OmitsDataWhenErrorCarriesNone guards backward compatibility:
// every pre-existing error has no Data, and the envelope must keep its old
// shape — no "data" key at all.
func TestFormatError_OmitsDataWhenErrorCarriesNone(t *testing.T) {
	cmd, _, stderr := newTestCmd(t, "")
	FormatError(cmd, exception.TokenExpiredError)

	var got map[string]interface{}
	if err := json.Unmarshal(stderr.Bytes(), &got); err != nil {
		t.Fatalf("stderr is not valid JSON: %v raw=%q", err, stderr.String())
	}
	if _, has := got["data"]; has {
		t.Errorf("data must be omitted when the error carries none, got %v", got["data"])
	}
}

// TestTmeetError_DerivationsPreserveFields locks the With* helpers' copy
// semantics: building an unhealthy error must not silently drop the payload or
// the exit code along the chain.
func TestTmeetError_DerivationsPreserveFields(t *testing.T) {
	payload := map[string]string{"state": "orphan"}
	base := exception.EventBusUnhealthyError.WithData(payload).WithExitCode(2)
	// With returns `error` (it is the shared formatting entry point), so the
	// final chain result is typed as error.
	var err error = base.With("orphan state on disk")

	if got := exception.ExitCodeOf(err); got != 2 {
		t.Errorf("ExitCodeOf = %d, want 2", got)
	}
	if got, ok := exception.DataOf(err).(map[string]string); !ok || got["state"] != "orphan" {
		t.Errorf("DataOf lost the payload: %v", exception.DataOf(err))
	}
	if err.Error() != "orphan state on disk" {
		t.Errorf("message = %q", err.Error())
	}
	// Field preservation must not mutate the shared package-level sentinel.
	if exception.EventBusUnhealthyError.ExitCode != 0 || exception.EventBusUnhealthyError.Data != nil {
		t.Errorf("package-level sentinel was mutated: %+v", exception.EventBusUnhealthyError)
	}
}

// TestExitCodeOf covers the mapping root relies on: 1 for ordinary failures,
// the explicit ExitCode only when it is greater than 1.
func TestExitCodeOf(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"plain error", errors.New("boom"), 1},
		{"coded error without exit code", exception.TokenExpiredError, 1},
		{"explicit exit 1 is the same as unset", exception.TokenExpiredError.WithExitCode(1), 1},
		{"explicit exit 2 is honoured", exception.EventBusUnhealthyError.WithExitCode(2), 2},
		{"server business error", &exception.ServerBusinessError{Code: 101009003, Message: "x"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exception.ExitCodeOf(tt.err); got != tt.want {
				t.Errorf("ExitCodeOf = %d, want %d", got, tt.want)
			}
		})
	}
}
