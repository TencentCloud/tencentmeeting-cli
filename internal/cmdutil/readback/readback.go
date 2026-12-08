// Package readback implements the "read after write" helper shared by write
// commands.
//
// Motivation: in agent scenarios, an agent that just issued a write command
// (create / update / ...) has no way to know whether the write really took
// effect unless it issues a second LLM round-trip to call the corresponding
// read command. That costs one extra model call and one extra CLI invocation
// per write, which is the dominant latency in the write path.
//
// This package closes the loop locally: after a successful write, the command
// calls Do with a Reader that performs the matching read (GET) call. When the
// read succeeds the caller can print the fresh entity data instead of the
// sparse write response, plus one extra hint telling the agent that the data
// is already current. When the read fails for any reason (timeout, transport
// error, empty body, key not extractable) Do reports Ok=false so the caller
// keeps the original write response untouched, guaranteeing that read-back can
// never make a write command behave worse than before.
//
// The package deliberately knows nothing about meetings, cobra, or field
// conversion: the Reader and the renderer are supplied by the caller, so each
// command keeps full control over which key to read and how to convert the
// result. That avoids the "whose convert map wins" ambiguity that a
// framework-owns-everything design would introduce.
package readback

import (
	"context"

	"tmeet/internal"
	"tmeet/internal/log"
)

// enabledKey is the context key carrying the per-invocation on/off switch.
// The switch is set by the command layer from --no-read-back (see
// WithEnabled) so this package stays free of any cobra dependency.
type enabledKey struct{}

// WithEnabled records whether read-back is enabled for this invocation. When
// enabled is false, Do is fully transparent: it never calls reader and always
// reports Ok=false, so the caller falls back to its plain write output.
func WithEnabled(ctx context.Context, enabled bool) context.Context {
	return context.WithValue(ctx, enabledKey{}, enabled)
}

// Enabled reports the read-back switch stored in ctx. The default when absent
// is true, matching the CLI default (read-back on unless --no-read-back).
func Enabled(ctx context.Context) bool {
	v, ok := ctx.Value(enabledKey{}).(bool)
	if !ok {
		return true
	}
	return v
}

// HintText is appended to the response hints when a read-back succeeds. It
// tells the agent that data already reflects the latest server state and that
// no follow-up GET is necessary.
const HintText = "`data` already reflects the latest server state " +
	"(auto read-back after write); no follow-up GET is needed."

// Reader performs one read call and returns the raw JSON data (the same shape
// that restProxy returns in Response.Data). Any error or empty data is treated
// as a failed read-back by Do; implementers do not need to special-case it.
type Reader func(ctx context.Context, tmeet *internal.Tmeet) (string, error)

// Result carries the inputs and outcome of a read-back so the caller's
// renderer can decide what to print.
type Result struct {
	// TraceID and Message always come from the write call; read-back never
	// changes them.
	TraceID string
	Message string

	// WriteData is the write response data, untouched (no Option applied).
	WriteData string

	// ReadData is the read-back data. Only meaningful when Ok is true.
	ReadData string

	// Hints are the write-side hints plus HintText on success. The caller
	// may pass them straight to output.WithHints.
	Hints []string

	// Ok reports whether the read-back succeeded and ReadData is valid.
	Ok bool

	// Err is the failure reason when Ok is false. It is populated only for
	// diagnostics and is already logged by Do.
	Err error
}

// Do runs the shared read-back workflow and always invokes render exactly
// once:
//
//  1. invoke reader;
//  2. on failure log a warning and mark Ok=false (Hints unchanged);
//  3. on success record ReadData and append HintText to Hints;
//  4. call render with the final Result.
//
// Timeout is not managed here: the Reader issues a normal HTTP request through
// the shared thttp client, which already applies the project-wide client
// timeout. Callers that need a shorter bound can pass a ctx with a deadline.
//
// When ctx carries a disabled switch (see WithEnabled), Do skips the reader
// and renders Ok=false directly, so --no-read-back costs zero network calls.
// reader may be nil, in which case Do is transparent and immediately calls
// render with Ok=false. render must be non-nil; passing nil is a programming
// error and Do will log it then return without doing anything.
func Do(
	ctx context.Context,
	tmeet *internal.Tmeet,
	traceID, message, writeData string,
	writeHints []string,
	reader Reader,
	render func(Result),
) {
	if render == nil {
		log.Errorf(ctx, "readback.Do: nil render callback, read-back skipped")
		return
	}

	res := Result{
		TraceID:   traceID,
		Message:   message,
		WriteData: writeData,
		Hints:     writeHints,
	}

	if reader == nil || !Enabled(ctx) {
		render(res)
		return
	}

	data, err := reader(ctx, tmeet)
	if err != nil {
		log.Warnf(ctx, "read-back failed: %v", err)
		res.Err = err
		render(res)
		return
	}
	if data == "" {
		render(res)
		return
	}

	res.ReadData = data
	res.Ok = true
	res.Hints = appendHints(writeHints, HintText)
	render(res)
}

// DoByKey is a convenience wrapper over Do for the common case where the read
// call needs a single string key (a meeting ID, a record ID, ...) that the
// caller can obtain either from the write response or from a flag.
//
// key returns the lookup key. An empty key is treated as "nothing to read
// back" and results in Ok=false without invoking read. read is invoked only
// when key is non-empty.
func DoByKey(
	ctx context.Context,
	tmeet *internal.Tmeet,
	traceID, message, writeData string,
	writeHints []string,
	key func() string,
	read func(ctx context.Context, tmeet *internal.Tmeet, key string) (string, error),
	render func(Result),
) {
	var reader Reader
	if key != nil && read != nil {
		reader = func(ctx context.Context, tmeet *internal.Tmeet) (string, error) {
			k := key()
			if k == "" {
				return "", nil
			}
			return read(ctx, tmeet, k)
		}
	}
	Do(ctx, tmeet, traceID, message, writeData, writeHints, reader, render)
}

// appendHints returns base plus extra, reusing base's backing array only when
// it has spare capacity so that the caller's original slice is not mutated.
func appendHints(base []string, extra ...string) []string {
	if len(extra) == 0 {
		return base
	}
	out := make([]string, 0, len(base)+len(extra))
	out = append(out, base...)
	out = append(out, extra...)
	return out
}
