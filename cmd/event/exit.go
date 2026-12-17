// exit.go — output helper shared by the one-shot event commands.
//
// `event list` / `schema` / `status` / `stop` all emit the same
// {ok, code, trace_id, message, data} success envelope as the rest of the CLI,
// so they share one render helper here instead of each re-deriving the
// json.Marshal + FormatPrint + WithoutUpdateNotice dance.
//
// Note what this file does NOT do any more: it used to own an os.Exit-based
// path (exitWithCodeAfterJSON) for the non-zero exit codes `event status
// --fail-on-orphan` / `event stop` needed. Those commands now return an
// *exception.TmeetError carrying Data + ExitCode, and cmd/root.go turns that
// into "failure envelope on stderr + exit 2". No hard process exit, no test
// hook, no second output contract.

package event

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"tmeet/internal/exception"
	"tmeet/internal/output"
)

// emitJSON writes v as the standard success envelope on stdout.
//
// opts are applied on top of the event family's fixed render options, letting
// a command attach extras such as `hints` without re-deriving the envelope.
// Passed last so they run after the ones forced below.
//
// `_notice.update` is suppressed everywhere in the event family: these
// commands are polled in tight loops by health checks and Agents, so a version
// banner wedged into every response would be pure noise. This is not
// overridable: WithoutUpdateNotice always runs first and there is no inverse
// option, so a caller can never accidentally re-enable the banner.
func emitJSON(cmd *cobra.Command, v interface{}, opts ...output.Option) error {
	data, err := json.Marshal(v)
	if err != nil {
		return exception.EventInternalError.With("encode event output: %v", err)
	}
	all := make([]output.Option, 0, len(opts)+1)
	all = append(all, output.WithoutUpdateNotice())
	all = append(all, opts...)
	output.FormatPrint(cmd, "success", string(data), all...)
	return nil
}

// emitUnhealthy renders a non-zero-exit outcome: the command ran fine but the
// bus needs operator action.
//
// It returns (rather than prints) an *exception.TmeetError so cmd/root.go owns
// the rendering — stderr failure envelope (with the structured payload intact
// under `data`) plus the process exit code. message is the actionable one-liner
// an Agent reads first; data carries the full buses[] / results[] shape.
func emitUnhealthy(message string, data interface{}) error {
	return exception.EventBusUnhealthyError.
		WithData(data).
		WithExitCode(2).
		// With returns `error`; it is last so the chain above stays concrete.
		With("%s", message)
}
