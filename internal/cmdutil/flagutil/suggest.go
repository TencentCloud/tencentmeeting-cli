// Package flagutil installs user-facing improvements on top of cobra/pflag's
// default flag error reporting.
//
// Cobra ships a "Did you mean …?" suggestion mechanism for unknown
// SUB-COMMANDS, but has no equivalent for unknown FLAGS: a mistyped flag
// surfaces a bare `unknown flag: --nam` with no hint of the intended spelling.
// This package fills that gap by hooking cobra's SetFlagErrorFunc and
// appending a Git-style "Did you mean this?" block whenever the parse error
// looks like an unknown flag.
//
// Two orthogonal recall channels are run in parallel:
//
//  1. Weighted Levenshtein (Git's help.c weights: swap=0, insert=1,
//     substitute=2, delete=4). This catches real TYPOS — mis-struck keys,
//     adjacent-character swaps, `_`/`-` confusion — where the user mostly
//     typed the right flag with a small handful of character-level edits.
//
//  2. Bidirectional prefix match with a length-ratio guard. This catches
//     GUESSES, which Levenshtein structurally cannot: a user who types
//     `--start-time` meaning `--start`, or `--join` meaning `--join-type`,
//     is not mistyping — they are proposing a reasonable alternative name
//     for the same underlying concept. The character-distance between
//     `start-time` and `start` is 20 (5 deletes × wDel=4), which no sane
//     typo threshold tolerates; but the prefix relation makes the intent
//     unambiguous.
//
// Ranking keeps the two channels in separate tiers (Lev always ranks above
// Prefix), so a high-confidence typo match is never diluted by a lower-
// confidence prefix guess. Prior art for this split: cobra's own command
// suggestion (findSuggestions + hasNameOrAliasPrefix), Git's help_unknown_cmd
// common-prefix bonus, speakeasy-api's UnknownFlagSuggestionHint.
//
// Thresholds were tuned against the full tmeet flag inventory dumped by
// `tmeet tshoot commands` (see commit history for the evaluation): the
// default `MaxDistance=4` keeps intra-command legit-flag collisions down
// to 6 pairs (vs. 18 at the Git-default 6), while still recovering all
// one-swap / one-substitution / single `_`↔`-` typos. A tighter
// `MaxDistanceForShortFlag=2` applies when the typed name is ≤
// `ShortFlagLen` characters, to stop short-flag collisions like --pid vs
// --pwd from poisoning each other.
package flagutil

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// suggestParams captures the tuning knobs. Values are package-private
// constants rather than a struct because the whole module is a singleton:
// tests drive behaviour through the public Suggest/SuggestionsFor entry
// points, and callers outside this package should not re-tune the
// algorithm per command.
const (
	// MaxDistance is the weighted-Levenshtein ceiling for a flag to be
	// treated as a candidate match. See package doc for how this number
	// was chosen.
	MaxDistance = 4

	// ShortFlagLen defines what "short" means for the typed flag name.
	// Names at or below this length switch to MaxDistanceForShortFlag.
	ShortFlagLen = 4

	// MaxDistanceForShortFlag is the ceiling applied when the typed name
	// is short. Short names are prone to spurious matches at the default
	// distance (e.g. --pid ↔ --pwd at d=2); keeping the bar tight avoids
	// steering the user in the wrong direction.
	MaxDistanceForShortFlag = 2

	// MaxSuggestions caps how many candidates are surfaced. Returning more
	// than three rarely helps and risks burying the real target; above
	// three it is almost always better to let the user `--help`.
	MaxSuggestions = 3

	// MinPrefixTypedLen is the minimum rune-length of `typed` required to
	// enable the prefix channel. 1-2 character typed names are too short
	// to prefix-match meaningfully — `--id` would pull in --meeting-id,
	// --open-id, --sub-meeting-id and so on, drowning the user in noise
	// for what might just be a typo of a different short flag.
	MinPrefixTypedLen = 3
)

// Levenshtein weights, matching Git's help.c levenshtein_weight.
const (
	wSwap = 0
	wIns  = 1
	wSub  = 2
	wDel  = 4
)

// weightedLevenshtein returns the Damerau-Levenshtein distance between a and
// b using Git's weight set. Adjacent-character transpositions are free,
// insertions are the cheapest single-character edit, and deletions are the
// most expensive — this matches the empirical shape of real-world CLI typos.
//
// The function operates on runes so multi-byte characters (CJK, accented
// Latin) are each counted as one edit unit, not as 2–4 bytes.
func weightedLevenshtein(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la := len(ra)
	lb := len(rb)

	// d[i][j] = min cost to transform ra[:i] into rb[:j].
	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
	}
	for i := 0; i <= la; i++ {
		d[i][0] = i * wDel
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j * wIns
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			sub := wSub
			if ra[i-1] == rb[j-1] {
				sub = 0
			}
			best := d[i-1][j-1] + sub            // substitute / match
			if c := d[i-1][j] + wDel; c < best { // delete from a
				best = c
			}
			if c := d[i][j-1] + wIns; c < best { // insert into a
				best = c
			}
			// Adjacent transposition: ab -> ba counts as a single edit of
			// weight wSwap (= 0 by Git's table).
			if i >= 2 && j >= 2 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				if c := d[i-2][j-2] + wSwap; c < best {
					best = c
				}
			}
			d[i][j] = best
		}
	}
	return d[la][lb]
}

// prefixMatch reports whether typed and name are in a one-way prefix
// relationship tight enough to be a plausible user guess. Both arguments
// must already be lower-cased by the caller.
//
// A match requires:
//   - one is a prefix of the other (including equality, though equality
//     cannot occur in practice because SuggestionsFor is only invoked for
//     flags that failed pflag's exact lookup), AND
//   - the longer side is at most MaxPrefixLenRatio times the shorter side.
//
// The returned lenDiff is used as the ranking key within the prefix tier:
// smaller gap = tighter guess = higher priority.
func prefixMatch(typed, name string) (ok bool, lenDiff int) {
	lt := len(typed)
	ln := len(name)
	if lt == 0 || ln == 0 {
		return false, 0
	}
	// Reject when the lengths are too far apart — this is what keeps --id
	// out of --identity-file suggestions. We compute the ratio as an
	// integer cross-multiplication to avoid float rounding surprises:
	//   long / short > MaxPrefixLenRatio
	// ⇔ long * 10 > short * (MaxPrefixLenRatio * 10)
	// With MaxPrefixLenRatio = 2.5 that is: long * 10 > short * 25
	long, short := lt, ln
	if ln > lt {
		long, short = ln, lt
	}
	if long*10 > short*25 {
		return false, 0
	}
	// Directional prefix check. We don't care which side is longer, only
	// that the shorter is a leading substring of the longer.
	if strings.HasPrefix(name, typed) || strings.HasPrefix(typed, name) {
		return true, long - short
	}
	return false, 0
}

// SuggestionsFor returns up to MaxSuggestions flag names that are "close
// enough" to typed, drawn from the local + inherited flag set of cmd.
//
// Scope note: candidates come from cmd.LocalFlags() ∪ cmd.InheritedFlags()
// — the two FlagSets the user may legally pass to this specific command —
// NOT from the root. Suggesting a flag from a sibling command would be
// worse than no suggestion at all, because the user would then type a
// flag that `cmd` does not accept and get a second unknown-flag error.
//
// We iterate the two sets explicitly instead of calling cmd.Flags() because
// cmd.Flags() does NOT fold in persistent flags from parents unless cobra
// has already run mergePersistentFlags() as part of Parse. In production
// FlagErrorFunc is invoked AFTER Parse so cmd.Flags() would also work, but
// the explicit form keeps SuggestionsFor usable (and testable) without
// forcing callers through a full cobra parse cycle.
//
// Hidden and deprecated flags are intentionally excluded: they do not appear
// in --help, so recommending them would mislead the user toward surface area
// we are actively trying to hide.
//
// typed is the name without the leading "--"; the function is case-insensitive
// so `--Output-Format` still points at `--output-format`.
func SuggestionsFor(cmd *cobra.Command, typed string) []string {
	typed = strings.ToLower(strings.TrimSpace(typed))
	if typed == "" {
		return nil
	}

	threshold := MaxDistance
	if len([]rune(typed)) <= ShortFlagLen {
		threshold = MaxDistanceForShortFlag
	}
	// Prefix channel only activates for long-enough typed names. 1-2
	// character typed names would match far too many unrelated long flags.
	prefixEnabled := len([]rune(typed)) >= MinPrefixTypedLen

	// Each candidate records which channel accepted it and a tier-local
	// ranking key. We DO NOT collapse the two channels onto a single
	// distance scale: a d=4 Lev match (single deletion typo) and a
	// lenDiff=5 prefix match are qualitatively different signals, and
	// the sort step must preserve that ordering.
	type channel int
	const (
		chLev channel = iota // Levenshtein typo match (tier 0, ranked by d)
		chPfx                // Prefix guess match (tier 1, ranked by lenDiff)
	)
	type cand struct {
		name string
		ch   channel
		key  int // sort key within the channel's tier
	}
	var cands []cand

	// Dedup across LocalFlags+InheritedFlags so a flag that happens to
	// show up in both sets (shouldn't, but defensive) is scored once.
	seen := make(map[string]struct{})
	consider := func(f *pflag.Flag) {
		if f.Hidden || f.Deprecated != "" {
			return
		}
		if _, dup := seen[f.Name]; dup {
			return
		}
		seen[f.Name] = struct{}{}

		// Normalise both sides. We keep the ORIGINAL f.Name for display
		// but compare lower-cased copies so case-only typos still match.
		nameLC := strings.ToLower(f.Name)

		// Channel 1: weighted Levenshtein (typo detection).
		if d := weightedLevenshtein(typed, nameLC); d <= threshold {
			cands = append(cands, cand{name: f.Name, ch: chLev, key: d})
			return // a Lev hit always wins over a Prefix hit for the same flag
		}
		// Channel 2: bidirectional prefix (guess detection).
		if prefixEnabled {
			if ok, diff := prefixMatch(typed, nameLC); ok {
				cands = append(cands, cand{name: f.Name, ch: chPfx, key: diff})
			}
		}
	}
	cmd.LocalFlags().VisitAll(consider)
	cmd.InheritedFlags().VisitAll(consider)
	if len(cands) == 0 {
		return nil
	}

	// Rank: channel first (Lev before Pfx), then intra-channel key asc,
	// then alphabetical for a stable UX.
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].ch != cands[j].ch {
			return cands[i].ch < cands[j].ch
		}
		if cands[i].key != cands[j].key {
			return cands[i].key < cands[j].key
		}
		return cands[i].name < cands[j].name
	})

	// Within the chosen (winning) channel, keep only the best key tier
	// plus up to +2 of adjacent keys, until MaxSuggestions is reached.
	// Mixing a d=0 swap-match with a d=4 deletion dilutes the near-certain
	// one; mixing a Lev hit with a Prefix hit is even worse (different
	// confidence class entirely), so we never cross the channel boundary.
	winChannel := cands[0].ch
	minKey := cands[0].key
	out := make([]string, 0, MaxSuggestions)
	for _, c := range cands {
		if c.ch != winChannel {
			break
		}
		if c.key > minKey+2 {
			break
		}
		out = append(out, c.name)
		if len(out) >= MaxSuggestions {
			break
		}
	}
	return out
}
