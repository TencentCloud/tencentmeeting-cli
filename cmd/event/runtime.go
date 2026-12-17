// Package event hosts the `tmeet event` command group.
//
// It is intentionally thin: each subcommand is a small file (list.go, schema.go,
// status.go, ...) calling helpers in the runtime sibling package
// (tmeet/internal/event).
//
// Output contract:
//   - One-shot commands (`list`, `schema`, `status`, `stop`) emit the SAME
//     {ok, code, trace_id, message, data} envelope as the rest of the CLI, so
//     an Agent only needs one parser and one success check (`ok`).  Health
//     outcomes (`status --fail-on-orphan`, `stop` refused/errored) keep that
//     one contract too: they return an error carrying Data + ExitCode, and
//     root renders it as a stderr failure envelope with exit code 2 — the
//     structured payload still rides along under `data`.
//   - `consume` is the single deliberate exception: it is a long-running
//     stream, so stdout carries NDJSON — one {"event", "trace_id", "payload"}
//     record per line — which cannot be expressed as a one-shot envelope.
//     stderr carries `[event] ...` diagnostics that stay grep-able.
//   - `_bus` is a hidden daemon with no stdout contract at all; it logs to
//     BusDir/logs/.
//
// `_notice.update` is suppressed across the whole family (WithoutUpdateNotice):
// these commands are polled in tight loops, so a version banner on every
// response would be pure noise.
package event

import (
	"tmeet/internal/config"
	eventruntime "tmeet/internal/event"
)

// currentOpenIDHash returns the OpenIDHash of the locally-logged-in user, or
// an empty string when no user is logged in.
//
// Used by `event status` and `event stop` to compare against bus.meta's
// owner_hash — a mismatch is the signal for the "stale_owner" state:
// bus is alive but bound to a previous user identity, the new login has
// a different OpenId.
//
// The function never errors: a missing UserConfig is a legitimate state
// (status can be invoked after `auth logout`) and we treat it as "no current
// user", which downgrades stale_owner to a hint without crashing.
func currentOpenIDHash() string {
	usr, err := config.GetUserConfig()
	if err != nil || usr == nil {
		return ""
	}
	return eventruntime.OpenIDHash(usr.OpenId)
}
