package meeting

import "tmeet/internal/utils"

// Field names carried by meeting objects returned from the search API.
// A meeting's state may be reported in either of two disjoint enum spaces:
// meeting_status carries the MEETING_STATE_* values while status carries the
// search-specific ones — only status is meant to reach the output.
const (
	statusField        = "status"
	meetingStatusField = "meeting_status"
)

// MeetingsRewriter reshapes a single meeting object and is the one place where
// meeting-level rewrites are collected. It can be passed directly to
// utils.RewriteFields as a utils.ObjectRewriter.
func MeetingsRewriter(obj map[string]interface{}) {
	meetingStatusRewriter(obj)
}

// meetingStatusRewriter collapses the two status fields a meeting may carry
// into status alone: meeting_status wins whenever it holds a non-empty string,
// otherwise the existing status is kept as the fallback. meeting_status is
// dropped either way, so it never reaches the output.
func meetingStatusRewriter(obj map[string]interface{}) {
	// Prefer meeting_status and fall back to status when it is unusable.
	if status, hit := utils.NonEmptyString(obj[meetingStatusField]); hit {
		obj[statusField] = status
	}
	delete(obj, meetingStatusField)
}
