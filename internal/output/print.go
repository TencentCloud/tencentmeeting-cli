package output

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"tmeet/internal/exception"
	"tmeet/internal/log"
	"tmeet/internal/notice"

	"github.com/spf13/cobra"
)

// marshalNoEscape marshals v to JSON without escaping HTML special characters
// (<, >, &). The standard library's json.Marshal escapes these by default to
// be safe for HTML embedding, but for CLI output (URLs, query strings, etc.)
// we want them rendered verbatim.
func marshalNoEscape(v interface{}, indent bool) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	// json.Encoder.Encode appends a trailing newline; strip it so callers
	// can rely on "no extra whitespace at the end" the same way they used
	// to with json.Marshal.
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// marshalByFormat renders v according to the output format configured on cmd's
// root command: "json-pretty" produces indented JSON, anything else
// (including "json" and unknown values) produces compact JSON.
//
// The marshal error is ignored on purpose: v is always a locally built envelope
// of plain values, so the only realistic failure is unreachable. Callers keep
// the previous `b, _ :=` behaviour.
func marshalByFormat(cmd *cobra.Command, v interface{}) []byte {
	b, _ := marshalNoEscape(v, GetFormat(cmd) == "json-pretty")
	return b
}

// formatOutput defines the output format.
//
// Both the success and the failure path render this exact struct, so that an
// Agent consuming the CLI only needs ONE parser and ONE success check (ok).
// ok and code are deliberately NOT omitempty: code == 0 always means ok == true,
// and a failed response always carries a non-zero code.
type formatOutput struct {
	// Notice carries top-level side-channel notifications appended by the
	// CLI itself (not by the backend). Currently only "update" is populated;
	// the shape is a map to leave room for future keys (e.g. "security")
	// without a breaking Schema change. Absent via omitempty.
	Notice map[string]interface{} `json:"_notice,omitempty"`

	Ok      bool        `json:"ok"`
	Code    int         `json:"code"`
	TraceId string      `json:"trace_id,omitempty"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Hints   []string    `json:"hints,omitempty"`
}

// PrintInfof prints informational messages.
func PrintInfof(cmd *cobra.Command, format string, args ...interface{}) {
	// When there are no args, treat format as a plain string to avoid
	// stray '%' in the content being interpreted as format verbs
	// (which would produce output like "%!(MISSING)").
	var msg string
	if len(args) == 0 {
		msg = format
	} else {
		msg = fmt.Sprintf(format, args...)
	}
	if cmd == nil {
		fmt.Println(msg)
		return
	}
	_, _ = fmt.Fprintln(cmd.OutOrStdout(), msg)
}

// PrintErrorf prints error messages.
func PrintErrorf(cmd *cobra.Command, format string, args ...interface{}) {
	// Same rationale as PrintInfof: skip formatting when no args are
	// provided so that literal '%' characters are preserved.
	var msg string
	if len(args) == 0 {
		msg = format
	} else {
		msg = fmt.Sprintf(format, args...)
	}
	if cmd == nil {
		fmt.Fprintln(os.Stderr, "Error:", msg)
		return
	}
	_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Error:", msg)
}

// FormatPrint prints a successful response in the specified format.
//
// trace_id is read from cmd's context instead of being passed in: the caller
// no longer needs to plumb the server-echoed id around.
func FormatPrint(cmd *cobra.Command, message, data string, opts ...Option) {
	// get options
	optMsg := &optionsMsg{
		cmd:     cmd,
		data:    data,
		message: message,
	}
	getOptions(optMsg, opts...)

	fo := &formatOutput{
		Ok:      true,
		Code:    0,
		TraceId: log.TraceID(cmdContext(cmd)),
		Message: optMsg.message,
		Hints:   optMsg.hints,
	}
	if optMsg.dropTraceId {
		fo.TraceId = ""
	}
	// Carry the payload as raw JSON rather than decoding it into
	// map[string]interface{}:
	//   - top-level arrays / scalars (e.g. `event list` returns an array)
	//     survive intact instead of degrading into a quoted, escaped string;
	//   - numbers keep their original textual precision (no float64
	//     round-trip mangling large int64 ids);
	//   - field order matches what the caller produced.
	// A non-JSON payload keeps the historical behaviour of being emitted as a
	// plain string so a malformed upstream body is never silently dropped.
	if !json.Valid([]byte(optMsg.data)) {
		fo.Data = optMsg.data
	} else {
		fo.Data = json.RawMessage(optMsg.data)
	}

	// Append `_notice.update` when:
	//   • the caller has not explicitly opted out (WithoutUpdateNotice),
	//   • a *Tmeet has been registered via SetTmeet (done once at CLI
	//     startup in cmd/root.go's Execute), and
	//   • notice.BuildWithOutcome decides there is something to say.
	//
	// BuildWithOutcome is deliberately synchronous. Throttled commands
	// pay only a tiny stat() on the per-account sentinel; a window-
	// crossing command additionally performs the version-info fetch.
	//
	// When BuildWithOutcome signals markOnEmit=true, we immediately
	// arm the throttle gate so subsequent commands inside the same
	// notice_gap window stay silent. The one case where markOnEmit is
	// false is the feedback+never_remind re-prompt (see notice/builder.go);
	// it emits a payload but intentionally does not consume the gap
	// budget of the regular response path.
	if !optMsg.skipUpdateNotice && cmd != nil {
		if tmeet := getTmeet(); tmeet != nil {
			if info, gap, mark := notice.BuildWithOutcome(cmd.Context(), tmeet); info != nil {
				fo.Notice = map[string]interface{}{"update": info}
				if mark && tmeet.UserConfig != nil {
					notice.MarkNotified(tmeet.UserConfig.OpenId, gap)
				}
			}
		}
	}

	PrintInfof(cmd, string(marshalByFormat(cmd, fo)))
}

// FormatError renders a failed response as the same envelope FormatPrint
// produces, and writes it to stderr.
//
// This is the single failure entry point, driven by rootCmd.Execute. EVERY
// command — including the ones whose *success* output deliberately bypasses
// the envelope (auth login/status, event consume) — renders its failure this
// way. The two channels are independent: stdout is exempt from the envelope
// where a command has its own output shape, but stderr always carries the
// envelope so an agent needs exactly one parser and one success check (ok)
// for errors.
//
// When the error carries structured diagnostics (see exception.TmeetError.Data),
// they are rendered under `data`. This is what lets `event status` / `event
// stop` report an unhealthy bus on stderr with ok=false and a non-zero exit
// code while still handing the caller the full buses[] / results[] shape —
// the success/exit-code/data signals all agree, and no diagnostic is flattened
// into a message string. Errors without data render exactly as before.
//
// Failure responses never carry _notice.update and never go through the
// --compact trimming, otherwise a failed command could end up with an empty
// message and leave the Agent with nothing actionable.
func FormatError(cmd *cobra.Command, err error) {
	if err == nil {
		return
	}

	code, message := exception.FromError(err)
	fo := &formatOutput{
		Ok:      false,
		Code:    code,
		TraceId: log.TraceID(cmdContext(cmd)),
		Message: message,
		// nil keeps the historic shape: the key is omitted entirely.
		Data: exception.DataOf(err),
	}

	b := marshalByFormat(cmd, fo)

	// A nil cmd means we are outside of the cobra tree (very early init
	// failure); fall back to stderr directly.
	if cmd == nil {
		fmt.Fprintln(os.Stderr, string(b))
		return
	}
	_, _ = fmt.Fprintln(cmd.ErrOrStderr(), string(b))
}

// FormatFatal renders a catastrophic failure (panic recovery) as an envelope
// on stderr. It is exported for packages that cannot reach FormatError, most
// notably internal/crash which runs while the cobra tree may already be
// unwinding.
//
// It intentionally bypasses cmd entirely: no _notice, no compact, plain stderr.
func FormatFatal(err error, code int, traceId string) {
	message := "fatal error"
	if err != nil {
		message = err.Error()
	}
	fo := &formatOutput{
		Ok:      false,
		Code:    code,
		TraceId: traceId,
		Message: message,
	}
	b, _ := marshalNoEscape(fo, false)
	_, _ = fmt.Fprintln(os.Stderr, string(b))
}

// cmdContext returns cmd's context, tolerating a nil cmd.
func cmdContext(cmd *cobra.Command) context.Context {
	if cmd == nil {
		return nil
	}
	return cmd.Context()
}

// GetFormat gets the format.
func GetFormat(cmd *cobra.Command) string {
	if cmd == nil {
		return "json"
	}
	root := cmd.Root()
	if root == nil {
		return "json"
	}
	flag := root.PersistentFlags().Lookup("format")
	if flag == nil || flag.Value == nil {
		return "json"
	}
	if f := flag.Value.String(); f != "" {
		return f
	}
	return "json"
}
