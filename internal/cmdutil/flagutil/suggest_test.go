package flagutil

import (
	"errors"
	"strings"
	"testing"

	"tmeet/internal/exception"

	"github.com/spf13/cobra"
)

// codeOf resolves err to the client code an agent would see in the failure
// envelope, so tests can assert the flag-error contract end to end rather
// than only on message strings.
func codeOf(err error) int {
	code, _ := exception.FromError(err)
	return code
}

// buildCmd creates a parent+child pair that mirrors how the real CLI
// composes flags: the parent carries persistent flags (so the child sees
// them through InheritedFlags), and the child carries its own local flags.
func buildCmd(t *testing.T, local []string, persistent []string) *cobra.Command {
	t.Helper()
	parent := &cobra.Command{Use: "tmeet"}
	for _, n := range persistent {
		parent.PersistentFlags().String(n, "", "")
	}
	child := &cobra.Command{Use: "sub"}
	for _, n := range local {
		child.Flags().String(n, "", "")
	}
	parent.AddCommand(child)
	return child
}

// Levenshtein weight sanity: swaps are free, inserts cheapest, deletes
// most expensive. These are the three invariants the whole threshold
// calibration rests on, so lock them in.
func TestWeightedLevenshtein_WeightInvariants(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want int
	}{
		{"identical", "start", "start", 0},
		{"single-swap-is-free", "recrod", "record", 0},
		{"single-swap-is-free-start", "satrt", "start", 0}, // swap 'a'<->'t' at positions 2,3
		{"single-insert-costs-1", "start", "starts", 1},
		{"single-delete-costs-4", "starts", "start", 4},
		{"single-substitute-costs-2", "start", "stark", 2},
		{"underscore-vs-dash-is-substitute", "open_id", "open-id", 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := weightedLevenshtein(c.a, c.b); got != c.want {
				t.Fatalf("d(%q,%q)=%d, want %d", c.a, c.b, got, c.want)
			}
		})
	}
}

// Regression on the real production typos that drove the design.
func TestSuggestionsFor_RealisticTypos(t *testing.T) {
	cmd := buildCmd(t,
		[]string{"record-file-id", "share-url", "meeting-code", "pwd", "pid"},
		[]string{"format", "compact"},
	)

	cases := []struct {
		name  string
		typed string
		want  []string // ordered prefix we require to see
	}{
		{"adjacent-swap", "recrod-file-id", []string{"record-file-id"}},
		{"single-sub", "share_url", []string{"share-url"}},
		{"case-insensitive", "Record-File-Id", []string{"record-file-id"}},
		{"persistent-flag-reached", "formt", []string{"format"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := SuggestionsFor(cmd, c.typed)
			if len(got) == 0 {
				t.Fatalf("no suggestion for %q", c.typed)
			}
			if got[0] != c.want[0] {
				t.Fatalf("top suggestion for %q = %q, want %q (full=%v)",
					c.typed, got[0], c.want[0], got)
			}
		})
	}
}

// Short-flag guard: --pid and --pwd legitimately coexist (record content
// has both). A SHORT UNKNOWN flag that is equidistant from both must at
// most point at the single closest one; it must never fan out and offer
// the user the WRONG one.
//
// In practice SuggestionsFor is only ever called after pflag has already
// reported "unknown flag", so the typed name is guaranteed to NOT be in
// the flag set. We model that here by using a 3-char typo ("xid") that
// is distance 2 from --pid (one substitute) and distance 4 from --pwd
// (two substitutes). Under the short-flag threshold of 2, only --pid may
// come back.
func TestSuggestionsFor_ShortFlagGuard(t *testing.T) {
	cmd := buildCmd(t, []string{"pid", "pwd"}, nil)

	got := SuggestionsFor(cmd, "xid")
	for _, s := range got {
		if s == "pwd" {
			t.Fatalf("short-flag guard failed: typed=xid returned %v (includes pwd)", got)
		}
	}

	// A truly unrelated short typo must not pull in any long flag either:
	// d(xyz,pid)=d(xyz,pwd)=6 > 2 so the result is empty.
	if got := SuggestionsFor(cmd, "xyz"); len(got) != 0 {
		t.Fatalf("short unrelated typo should not suggest anything; got %v", got)
	}
}

// Candidate ceiling: never surface more than MaxSuggestions, and never mix
// in far-away candidates alongside a close match.
func TestSuggestionsFor_RankingAndCap(t *testing.T) {
	// All flags share the "query" prefix so several will be within range.
	cmd := buildCmd(t, []string{
		"query", "query-field", "query-filter", "query-limit", "queryset", "queer",
	}, nil)

	got := SuggestionsFor(cmd, "query")
	if len(got) > MaxSuggestions {
		t.Fatalf("returned %d > MaxSuggestions=%d candidates: %v",
			len(got), MaxSuggestions, got)
	}
	if got[0] != "query" {
		t.Fatalf("exact match should rank first, got %v", got)
	}
}

// Hidden/deprecated flags must stay hidden: suggesting them would mislead
// the user toward surface area --help intentionally conceals.
func TestSuggestionsFor_SkipHiddenAndDeprecated(t *testing.T) {
	parent := &cobra.Command{Use: "tmeet"}
	child := &cobra.Command{Use: "sub"}
	child.Flags().String("visible-flag", "", "")
	child.Flags().String("hidden-flag", "", "")
	_ = child.Flags().MarkHidden("hidden-flag")
	child.Flags().String("old-flag", "", "")
	_ = child.Flags().MarkDeprecated("old-flag", "use --visible-flag instead")
	parent.AddCommand(child)

	// Typed name is close to BOTH the hidden and the deprecated flag; the
	// only candidate we expect to see is the visible one.
	got := SuggestionsFor(child, "hiden-flag")
	for _, s := range got {
		if s == "hidden-flag" || s == "old-flag" {
			t.Fatalf("hidden/deprecated flag leaked into suggestions: %v", got)
		}
	}
	got = SuggestionsFor(child, "old-flg")
	for _, s := range got {
		if s == "old-flag" {
			t.Fatalf("deprecated flag leaked into suggestions: %v", got)
		}
	}
}

// Cross-command isolation: suggestions must not include flags from sibling
// commands, because cobra calls FlagErrorFunc with the RESOLVED leaf cmd
// and the user can only legally pass flags from that command's visible set.
func TestSuggestionsFor_CrossCommandIsolation(t *testing.T) {
	root := &cobra.Command{Use: "tmeet"}
	siblingA := &cobra.Command{Use: "a"}
	siblingA.Flags().String("alpha-only-flag", "", "")
	siblingB := &cobra.Command{Use: "b"}
	siblingB.Flags().String("alpha-only-flog", "", "") // close typo to siblingA's flag
	root.AddCommand(siblingA, siblingB)

	// Ask B for suggestions; it must only see its own flag, not A's.
	got := SuggestionsFor(siblingB, "alpha-only-flig")
	for _, s := range got {
		if s == "alpha-only-flag" {
			t.Fatalf("suggestion leaked across sibling commands: %v", got)
		}
	}
}

// WrapUnknownFlag end-to-end: given a pflag-shaped unknown-flag error, the
// returned error must retain the original message and append the "Did you
// mean this?" header plus each candidate as " --<name>", all on ONE line
// separated by single spaces (the renderer was changed from cobra's
// multi-line/tab-indented layout to a compact single-line form).
func TestWrapUnknownFlag_AppendsSuggestion(t *testing.T) {
	cmd := buildCmd(t, []string{"record-file-id", "share-url"}, nil)

	orig := errors.New("unknown flag: --recrod-file-id")
	out := WrapUnknownFlag(cmd, orig)
	if out == nil {
		t.Fatal("expected wrapped error, got nil")
	}
	msg := out.Error()
	if !strings.HasPrefix(msg, "unknown flag: --recrod-file-id") {
		t.Fatalf("original pflag message not preserved as prefix: %q", msg)
	}
	if code := codeOf(out); code != exception.ClientCodeInvalidArgs {
		t.Fatalf("code = %d, want %d", code, exception.ClientCodeInvalidArgs)
	}
	if !strings.Contains(msg, "Did you mean this?") {
		t.Fatalf("missing Did-you-mean header: %q", msg)
	}
	if !strings.Contains(msg, " --record-file-id") {
		t.Fatalf("expected space-prefixed --record-file-id candidate, got: %q", msg)
	}
	// The new renderer must stay single-line: no newline or tab separators.
	if strings.ContainsAny(msg, "\n\t") {
		t.Fatalf("expected single-line output, got newline/tab in: %q", msg)
	}
}

// Multiple candidates must each be emitted as " --<name>" on the same line,
// space-separated, with no newlines or tabs between them.
func TestWrapUnknownFlag_MultipleCandidatesSingleLine(t *testing.T) {
	cmd := buildCmd(t, []string{"query", "query-field", "query-filter"}, nil)

	out := WrapUnknownFlag(cmd, errors.New("unknown flag: --query"))
	if out == nil {
		t.Fatal("expected wrapped error, got nil")
	}
	msg := out.Error()

	if strings.ContainsAny(msg, "\n\t") {
		t.Fatalf("expected single-line output, got newline/tab in: %q", msg)
	}

	sug := SuggestionsFor(cmd, "query")
	if len(sug) == 0 {
		t.Fatal("precondition failed: no suggestions for --query")
	}
	// Rebuild the expected tail from the same source of truth and require an
	// exact match: "<original> Did you mean this? --a --b ..."
	var want strings.Builder
	want.WriteString("unknown flag: --query")
	want.WriteString(" Did you mean this?")
	for _, s := range sug {
		want.WriteString(" --")
		want.WriteString(s)
	}
	if msg != want.String() {
		t.Fatalf("format mismatch:\n got: %q\nwant: %q", msg, want.String())
	}
	if code := codeOf(out); code != exception.ClientCodeInvalidArgs {
		t.Fatalf("code = %d, want %d", code, exception.ClientCodeInvalidArgs)
	}
}

// Non-matching errors keep their original message but are normalized to the
// invalid-args code. This is what makes every pflag failure mode (missing
// value, bad type, unknown shorthand, …) report ONE code — 1000 — instead of
// some falling through to ClientCodeUnknown (1008) purely because pflag
// happened to build the error with fmt.Errorf rather than exception.*.
func TestWrapUnknownFlag_NormalizesOthersToInvalidArgs(t *testing.T) {
	cmd := buildCmd(t, []string{"name"}, nil)

	cases := []error{
		errors.New("flag needs an argument: --name"),
		errors.New("invalid argument \"x\" for \"--count\" flag: strconv.Atoi"),
		errors.New("unknown shorthand flag: 'o' in -o"),
	}
	for _, orig := range cases {
		t.Run(orig.Error(), func(t *testing.T) {
			out := WrapUnknownFlag(cmd, orig)
			if out == nil {
				t.Fatal("expected wrapped error, got nil")
			}
			if out.Error() != orig.Error() {
				t.Fatalf("original message not preserved: %q", out.Error())
			}
			if code := codeOf(out); code != exception.ClientCodeInvalidArgs {
				t.Fatalf("code = %d, want %d", code, exception.ClientCodeInvalidArgs)
			}
		})
	}

	if got := WrapUnknownFlag(cmd, nil); got != nil {
		t.Fatalf("nil error should stay nil, got %v", got)
	}
}

// When no candidate is close enough, WrapUnknownFlag must not fabricate
// a suggestion block; returning a misleading "did you mean" is strictly
// worse than the plain pflag message. It still reports the invalid-args code
// so an agent sees the same code as every other flag typo.
func TestWrapUnknownFlag_NoCandidateNoSuggestionStillInvalidArgs(t *testing.T) {
	cmd := buildCmd(t, []string{"name", "limit"}, nil)

	orig := errors.New("unknown flag: --completely-unrelated-token")
	out := WrapUnknownFlag(cmd, orig)
	if out.Error() != orig.Error() {
		t.Fatalf("expected message unchanged, got %q", out.Error())
	}
	if strings.Contains(out.Error(), "Did you mean this?") {
		t.Fatalf("must not fabricate a suggestion block: %q", out.Error())
	}
	if code := codeOf(out); code != exception.ClientCodeInvalidArgs {
		t.Fatalf("code = %d, want %d", code, exception.ClientCodeInvalidArgs)
	}
}

// An error that ALREADY carries a client code (the enum-validation path —
// --format yaml) must keep that code rather than being flattened into a
// fresh 1000. Both happen to be 1000 today, but the test locks in that
// already-coded errors are passed through, not rewritten.
func TestWrapUnknownFlag_PreservesAlreadyCodedError(t *testing.T) {
	cmd := buildCmd(t, []string{"format"}, nil)

	orig := exception.InvalidArgsError.With(
		"invalid value %q, allowed values: %s", "yaml", "json, json-pretty")
	out := WrapUnknownFlag(cmd, orig)
	if out == nil {
		t.Fatal("expected wrapped error, got nil")
	}
	if out.Error() != orig.Error() {
		t.Fatalf("message changed: %q", out.Error())
	}
	if code := codeOf(out); code != exception.ClientCodeInvalidArgs {
		t.Fatalf("code = %d, want %d", code, exception.ClientCodeInvalidArgs)
	}
}

// Prefix channel: a user who types the WRONG name but a sensible one must
// still land on the intended flag. These are real production misses that
// Levenshtein alone cannot recover (|start-time| vs |start| differs by 5
// deletes = d=20, far beyond any sane typo threshold):
//
//	--start-time → --start      (typed has the short flag as a prefix)
//	--join       → --join-type  (typed is a prefix of the short flag)
//
// The suggestion must rank the single prefix-match above any marginal
// Lev-channel noise.
func TestSuggestionsFor_PrefixChannelGuesses(t *testing.T) {
	// Mirror the real meeting create flag surface for the start-time case,
	// plus a join / join-type pair to exercise the other direction.
	cmd := buildCmd(t, []string{
		"start", "end", "subject", "password",
		"join-type", "meeting-type",
	}, nil)

	cases := []struct {
		name  string
		typed string
		want  string
	}{
		{"typed-is-longer-same-prefix", "start-time", "start"},
		{"typed-is-shorter-same-prefix", "join", "join-type"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := SuggestionsFor(cmd, c.typed)
			if len(got) == 0 {
				t.Fatalf("no suggestion for %q (expected %q)", c.typed, c.want)
			}
			if got[0] != c.want {
				t.Fatalf("top suggestion for %q = %q, want %q (full=%v)",
					c.typed, got[0], c.want, got)
			}
		})
	}
}

// Length-ratio guard on the prefix channel: --id must NOT drag in every
// flag that happens to contain "id" as a prefix (--identity-file,
// --open-id, --meeting-id, …). Without the ratio cap this would be a
// recall explosion that buries the real nearest neighbour.
func TestSuggestionsFor_PrefixLenRatioGuard(t *testing.T) {
	cmd := buildCmd(t, []string{
		"identity-file", // ratio 13/2 = 6.5 — must be rejected
		"open-id",       // candidate longer; ratio 7/2 = 3.5 — must be rejected
		"meeting-id",    // ratio 10/2 = 5 — must be rejected
	}, nil)

	got := SuggestionsFor(cmd, "id")
	for _, s := range got {
		switch s {
		case "identity-file", "open-id", "meeting-id":
			t.Fatalf("len-ratio guard failed: short typed=%q pulled in %q (all=%v)",
				"id", s, got)
		}
	}
}

// 1-2 char typed names skip the prefix channel entirely. We construct a
// case where the Lev channel CANNOT help (edit distance exceeds the short
// threshold) and the Prefix channel WOULD help if it were enabled (the
// length ratio is within bounds) — then verify that no suggestion is
// returned, proving the min-length guard is what rejected the match.
//
// Shape:
//
//	typed = "ab"     (len=2, below MinPrefixTypedLen=3)
//	name  = "abcde"  (len=5, ratio 2.5 within bound)
//	d(ab, abcde) = 3 inserts × wIns(1) = 3, above short threshold 2
//
// With the guard active the Prefix channel is skipped and the Lev hit is
// rejected, so the result must be empty.
func TestSuggestionsFor_PrefixDisabledForUltraShortTyped(t *testing.T) {
	cmd := buildCmd(t, []string{"abcde"}, nil)

	got := SuggestionsFor(cmd, "ab")
	if len(got) != 0 {
		t.Fatalf("ultra-short typed should not suggest via prefix; got %v", got)
	}
}

// Channel tiering: when a flag matches via Lev AND a different flag only
// matches via Prefix, the Lev hit must be returned alone — a Prefix guess
// MUST NOT dilute a near-certain typo match.
//
// Scenario: typed "formt" is Lev-close to "format" (d=4, single deletion
// of the trailing 'a' from "formt" → "format" via a different path; here
// d=1 insertion of 'a'). At the same time, a hypothetical "form-xyz"
// would match "formt" via no channel, but "format-xyz" would match via
// prefix. We verify that in a flag set containing BOTH kinds, only the
// Lev hit surfaces.
func TestSuggestionsFor_LevBeatsPrefix(t *testing.T) {
	cmd := buildCmd(t, []string{
		"format",          // Lev target: d(formt, format)=1
		"formt-extension", // Prefix target: typed is a prefix of this
	}, nil)

	got := SuggestionsFor(cmd, "formt")
	if len(got) == 0 || got[0] != "format" {
		t.Fatalf("Lev match must rank first, got %v", got)
	}
	// Prefix hit must NOT be mixed in with the Lev hit.
	for _, s := range got {
		if s == "formt-extension" {
			t.Fatalf("prefix candidate leaked into Lev-winning tier: %v", got)
		}
	}
}

// prefixMatch unit coverage: verify the length-ratio arithmetic matches
// the ratio-2.5 contract across the interesting boundary cases.
func TestPrefixMatch_RatioBoundaries(t *testing.T) {
	cases := []struct {
		typed, name string
		want        bool
	}{
		// Equal length: ratio 1.0, always admitted if prefix.
		{"start", "start", true},
		// |join|=4, |join-type|=9, ratio 2.25 ≤ 2.5 → admit.
		{"join", "join-type", true},
		// |start-time|=10, |start|=5, ratio 2.0 → admit.
		{"start-time", "start", true},
		// |open-id|=7, |id|=2, ratio 3.5 → reject.
		{"id", "open-id", false},
		// Not a prefix at all.
		{"abc", "xyz", false},
		// Empty — defensive.
		{"", "start", false},
		{"start", "", false},
	}
	for _, c := range cases {
		got, _ := prefixMatch(c.typed, c.name)
		if got != c.want {
			t.Errorf("prefixMatch(%q, %q) = %v, want %v",
				c.typed, c.name, got, c.want)
		}
	}
}
