package record

import (
	"encoding/json"
	"strings"

	"tmeet/internal/utils"
)

// ParagraphFlattenConverter collapses the heavily-nested
// `minutes.paragraphs[]` array returned by
// `/v1/records/mcp/transcripts/details` into a token-efficient shape that
// an LLM-side agent can consume directly without any extra parsing step.
//
// For each paragraph it keeps only the fields that carry user-facing
// information and merges the per-sentence / per-word tree into a single
// `text` string:
//
//   - pid        : preserved as-is (used for continuation pagination)
//   - speaker    : flattened to the plain user_name string; user_id and
//     avatar_url are dropped
//   - start_time : formatted as fixed-width HH:MM:SS via utils.DurationToHMS
//     (the upstream value is milliseconds)
//   - end_time   : same treatment as start_time
//   - text       : concatenation of every sentences[].words[].text in
//     encounter order, with no separator inserted between
//     words or sentences. Always present; an empty string
//     is emitted when the paragraph has no words.
//
// All other keys on the paragraph (sentences, lang, sid, wid,
// speaker.user_id, speaker.avatar_url, per-sentence/per-word timings) are
// dropped simply by being absent from the typed input struct, so the
// discard list is self-documenting.
//
// Implementation note: Go's encoding/json gives us the "only keep the
// fields I declare" guarantee for free. We therefore marshal the raw
// interface{} subtree and unmarshal it into rawTranscriptParagraph; any
// shape surprise short-circuits to a pass-through so that a single bad
// element never erases the rest of the transcript.
var ParagraphFlattenConverter utils.FieldConverter = func(value interface{}) interface{} {
	// Guard against nil up front: json.Marshal(nil) succeeds and yields
	// "null", which Unmarshal would then decode as a nil slice and we
	// would end up emitting an empty `[]` in place of the original nil.
	// Preserving the caller's exact value here keeps behaviour aligned
	// with the other defensive branches below.
	if value == nil {
		return value
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return value
	}

	var in []rawTranscriptParagraph
	if err := json.Unmarshal(raw, &in); err != nil {
		return value
	}
	// Unmarshal of a JSON "null" leaves `in` as nil; treat that the same
	// as "shape not recognised" and pass the original through unchanged.
	if in == nil {
		return value
	}

	out := make([]slimTranscriptParagraph, len(in))
	for i, p := range in {
		out[i] = slimTranscriptParagraph{
			Pid:           p.Pid,
			Speaker:       p.Speaker.UserName,
			SpeakerOpenId: p.Speaker.OpenId,
			StartTime:     utils.DurationToHMS(p.StartTime),
			EndTime:       utils.DurationToHMS(p.EndTime),
			Text:          joinParagraphText(p.Sentences),
		}
	}
	return out
}

// rawTranscriptParagraph models the subset of
// /v1/records/mcp/transcripts/details minutes.paragraphs[] that we
// actually consume. Fields intentionally omitted (lang, pid-less
// metadata, etc.) are dropped by json.Unmarshal automatically.
type rawTranscriptParagraph struct {
	Pid       string                  `json:"pid"`
	StartTime int64                   `json:"start_time"` // milliseconds
	EndTime   int64                   `json:"end_time"`   // milliseconds
	Speaker   rawTranscriptSpeaker    `json:"speaker"`
	Sentences []rawTranscriptSentence `json:"sentences"`
}

// rawTranscriptSpeaker keeps only the human-readable name; user_id and
// avatar_url from the upstream payload are deliberately not declared and
// therefore discarded.
type rawTranscriptSpeaker struct {
	UserName string `json:"user_name"`
	OpenId   string `json:"open_id"`
}

// rawTranscriptSentence keeps only the word list; sid and per-sentence
// timings are discarded.
type rawTranscriptSentence struct {
	Words []rawTranscriptWord `json:"words"`
}

// rawTranscriptWord keeps only the text payload; wid and per-word
// timings are discarded.
type rawTranscriptWord struct {
	Text string `json:"text"`
}

// slimTranscriptParagraph is the output shape delivered to the LLM-side
// agent. Field order in the emitted JSON follows declaration order, so
// keep the declaration stable for readable diffs.
type slimTranscriptParagraph struct {
	Pid           string `json:"pid"`
	Speaker       string `json:"speaker"`
	SpeakerOpenId string `json:"speaker_open_id,omitempty"`
	StartTime     string `json:"start_time"` // fixed-width HH:MM:SS
	EndTime       string `json:"end_time"`   // fixed-width HH:MM:SS
	Text          string `json:"text"`
}

// joinParagraphText concatenates every word.text across every sentence
// in encounter order. No separator is inserted; whitespace that the
// backend already embeds in individual word.text values is preserved
// verbatim.
func joinParagraphText(sentences []rawTranscriptSentence) string {
	var b strings.Builder
	for _, s := range sentences {
		for _, w := range s.Words {
			b.WriteString(w.Text)
		}
	}
	return b.String()
}
