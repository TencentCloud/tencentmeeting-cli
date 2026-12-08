package readback

import (
	"context"

	"github.com/spf13/cobra"
)

// noReadBackFlag is the name of the root-level persistent flag that disables
// read-back. It must stay in sync with the flag registered in cmd/root.go.
const noReadBackFlag = "no-read-back"

// Context returns a context carrying the --no-read-back switch read from cmd.
// Every write command should wrap cmd.Context() with it before calling Do or
// DoByKey:
//
//	readback.Do(readback.Context(cmd), o.tmeet, ...)
//
// When the flag is set, Do short-circuits (zero network calls, zero log
// noise) and the caller falls back to its plain write output.
//
// The helper lives here — rather than in each command package — so the
// read-back contract only has one implementation. A nil cmd yields a context
// with read-back enabled (the CLI default).
func Context(cmd *cobra.Command) context.Context {
	if cmd == nil {
		return context.Background()
	}
	disabled, _ := cmd.Root().PersistentFlags().GetBool(noReadBackFlag)
	return WithEnabled(cmd.Context(), !disabled)
}
