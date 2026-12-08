package flagutil

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// WrapUnknownFlag is a cobra FlagErrorFunc that augments pflag's bare
// "unknown flag: …" / "unknown shorthand flag: …" messages with a Git-style
// "Did you mean this?" block, mirroring the layout cobra already uses for
// unknown sub-commands.
//
// Behaviour:
//   - For long-flag parse errors the typed name is extracted and fed to
//     SuggestionsFor, which draws candidates from the local+inherited flag
//     set of the resolved command.
//   - Short-flag parse errors (`unknown shorthand flag: 'o' in -o`) are left
//     untouched. Single-character suggestions are too noisy to be useful and
//     short flags rarely survive Levenshtein ranking against long flags.
//   - Any other pflag error (missing value, parse-type mismatch, …) is
//     returned verbatim so error semantics and exit codes stay unchanged.
//
// The returned error preserves the ORIGINAL pflag message as its first line,
// so existing log pipelines that match on `unknown flag:` keep working. The
// suggestion block is appended on new lines and is keyed off the same
// "Did you mean this?" marker cobra uses for unknown-command suggestions, so
// agents can use one regex for both.
func WrapUnknownFlag(cmd *cobra.Command, err error) error {
	if err == nil {
		return nil
	}

	typed, ok := extractUnknownLongFlag(err.Error())
	if !ok {
		return err
	}

	sug := SuggestionsFor(cmd, typed)
	if len(sug) == 0 {
		return err
	}

	// Format mirrors cobra's own suggestion renderer (see cobra/command.go
	// findSuggestions): a blank line, the "Did you mean this?" header, then
	// one tab-indented candidate per line.
	var b strings.Builder
	b.WriteString(err.Error())
	b.WriteString("\n\nDid you mean this?")
	for _, s := range sug {
		b.WriteString("\n\t--")
		b.WriteString(s)
	}
	return fmt.Errorf("%s", b.String())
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
