// event.go — output helpers tailored to the `tmeet event` command family.
//
// One-shot event commands (`list` / `schema` / `status` / `stop`) emit the
// same {ok, code, trace_id, message, data} envelope as the rest of the CLI,
// via output.FormatPrint.  What does NOT fit the envelope is the
// diagnostics channel: file family writes prefix-free, Agent-grep-able
// stderr lines like "[event] ready event_key=...", which would otherwise be
// wrapped by PrintErrorf's hard-coded "Error:" preamble.  EventStderr exists
// for that channel (and for `event consume`'s long-running NDJSON stream,
// whose stdout is a record-per-line log rather than a one-shot response).
//
// Naming convention: the `Event` prefix is a discoverability hint — when
// adding a new `tmeet event ...` subcommand, grep for "output.Event" and
// you find every stderr channel the family writes to.  Other command families
// should keep using FormatPrint / PrintInfof / PrintErrorf.

package output

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// EventStderr writes a single newline-terminated line to cmd's stderr stream
// without any prefix.  Use this for informational diagnostics that must
// not pollute stdout — Agent / `jq` pipelines depend on stdout being
// machine-clean.
//
// For surfaced exceptions where an "Error:" preamble is appropriate, use
// PrintErrorf instead.
func EventStderr(cmd *cobra.Command, format string, args ...interface{}) {
	var w io.Writer = os.Stderr
	if cmd != nil {
		if cw := cmd.ErrOrStderr(); cw != nil {
			w = cw
		}
	}
	_, _ = fmt.Fprintf(w, format+"\n", args...)
}
