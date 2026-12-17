package flagutil

import (
	"errors"
	"strings"

	"tmeet/internal/exception"

	"github.com/spf13/cobra"
)

// WrapUnknownFlag is a cobra FlagErrorFunc that augments pflag's bare
// "unknown flag: …" messages with a "Did you mean this?" trailer built from
// the same marker cobra uses for unknown sub-commands, and normalizes every
// flag-parse failure to the SAME client code (ClientCodeInvalidArgs, 1000).
//
// Behaviour:
//   - For long-flag parse errors the typed name is extracted and fed to
//     SuggestionsFor, which draws candidates from the local+inherited flag
//     set of the resolved command.
//   - Short-flag parse errors (`unknown shorthand flag: 'o' in -o`) get no
//     suggestion. Single-character suggestions are too noisy to be useful and
//     short flags rarely survive Levenshtein ranking against long flags.
//   - Any other pflag error (missing value, parse-type mismatch, …) keeps its
//     message as-is.
//
// ALL THREE branches return a code-bearing error rather than the raw pflag
// error. pflag builds its errors with fmt.Errorf, so returning them verbatim
// made them fall through to ClientCodeUnknown (1008) in exception.FromError,
// while an invalid enum value (cmdutil.EnumValue.Set) already carried 1000.
// That forced an agent to branch between two codes for one class of user
// mistake (a bad command line). Errors that ALREADY carry a client code are
// passed through untouched so their code and message are not rewritten.
//
// The returned error preserves the ORIGINAL pflag message as a prefix, so
// existing log pipelines that match on `unknown flag:` keep working. The
// suggestion is appended on the SAME line:
//
//	unknown flag: --foo Did you mean this? --bar --baz
//
// (space-separated " --<name>" candidates, no newlines or tabs). Keeping it
// single-line lets callers and agents match the whole diagnostic with one
// regex and lines up with the "Did you mean this?" marker cobra emits for
// unknown-command suggestions.
func WrapUnknownFlag(cmd *cobra.Command, err error) error {
	if err == nil {
		return nil
	}

	typed, ok := extractUnknownLongFlag(err.Error())
	if !ok {
		return asInvalidArgs(err)
	}

	sug := SuggestionsFor(cmd, typed)
	if len(sug) == 0 {
		return asInvalidArgs(err)
	}

	// Format: the original pflag message, a space, the "Did you mean this?"
	// header, then each candidate as " --<name>" space-separated. Deliberately
	// single-line (unlike cobra's multi-line/tab-indented findSuggestions
	// layout) so the diagnostic survives one-line log rendering intact.
	var b strings.Builder
	b.WriteString(err.Error())
	b.WriteString(" Did you mean this?")
	for _, s := range sug {
		b.WriteString(" --")
		b.WriteString(s)
	}
	return asInvalidArgs(errors.New(b.String()))
}

// asInvalidArgs maps err to the invalid-args client code while preserving its
// message. An error that already carries a *TmeetError code is returned
// unchanged — re-wrapping it would mask the code the originating site chose.
func asInvalidArgs(err error) error {
	var coded *exception.TmeetError
	if errors.As(err, &coded) {
		return err
	}
	return exception.InvalidArgsError.With("%s", err.Error())
}

// extractUnknownLongFlag returns the typed flag name (without the leading
// "--") when msg matches pflag's unknown-long-flag shape, otherwise ok=false.
//
// pflag emits exactly:
//
//	"unknown flag: --<name>"
//
// for long-flag misuse (see pflag/flag.go parseLongArg). We match on that
// literal prefix rather than a regexp to avoid picking up unrelated error
// text that happens to contain the substring "unknown flag:".
func extractUnknownLongFlag(msg string) (string, bool) {
	const prefix = "unknown flag: --"
	if !strings.HasPrefix(msg, prefix) {
		return "", false
	}
	name := strings.TrimPrefix(msg, prefix)
	// pflag's unknown-flag error is a single line; defensively truncate at
	// the first whitespace/newline in case a future pflag version appends
	// context ("unknown flag: --foo in bar").
	if i := strings.IndexAny(name, " \t\n"); i >= 0 {
		name = name[:i]
	}
	if name == "" {
		return "", false
	}
	return name, true
}
