package meeting

import (
	"encoding/json"
	"testing"

	"tmeet/internal/utils"
)

// unmarshalToMap is a test helper that unmarshals JSON into a map.
func unmarshalToMap(t *testing.T, data []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	return m
}

// rewrittenMeeting extracts data["meetings"][idx] as an object.
func rewrittenMeeting(t *testing.T, m map[string]interface{}, idx int) map[string]interface{} {
	t.Helper()
	list, ok := m["meetings"].([]interface{})
	if !ok {
		t.Fatalf("meetings is not an array: %#v", m["meetings"])
	}
	if idx >= len(list) {
		t.Fatalf("meetings has %d elements, want index %d", len(list), idx)
	}
	obj, ok := list[idx].(map[string]interface{})
	if !ok {
		t.Fatalf("meetings[%d] is not an object: %#v", idx, list[idx])
	}
	return obj
}

// TestMeetingsRewriter covers the status collapsing rules applied to a single
// meeting object.
func TestMeetingsRewriter(t *testing.T) {
	tests := []struct {
		name  string
		input map[string]interface{}
		want  interface{}
	}{
		{
			name:  "meeting_status wins",
			input: map[string]interface{}{statusField: "已结束", meetingStatusField: "已取消"},
			want:  "已取消",
		},
		{
			name:  "missing meeting_status falls back to status",
			input: map[string]interface{}{statusField: "进行中"},
			want:  "进行中",
		},
		{
			name:  "empty meeting_status falls back to status",
			input: map[string]interface{}{statusField: "待开始", meetingStatusField: ""},
			want:  "待开始",
		},
		{
			name:  "null meeting_status falls back to status",
			input: map[string]interface{}{statusField: "待开始", meetingStatusField: nil},
			want:  "待开始",
		},
		{
			name:  "non string meeting_status falls back to status",
			input: map[string]interface{}{statusField: "待开始", meetingStatusField: float64(2)},
			want:  "待开始",
		},
		{
			name:  "meeting_status without any status creates the field",
			input: map[string]interface{}{meetingStatusField: "已取消"},
			want:  "已取消",
		},
		{
			name:  "neither field present leaves nothing behind",
			input: map[string]interface{}{"meeting_id": "1"},
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := make(map[string]interface{}, len(tt.input))
			for k, v := range tt.input {
				obj[k] = v
			}

			MeetingsRewriter(obj)

			if got := obj[statusField]; got != tt.want {
				t.Errorf("status = %#v, want %#v", got, tt.want)
			}
			if _, exists := obj[meetingStatusField]; exists {
				t.Errorf("meeting_status must never survive, got %#v", obj[meetingStatusField])
			}
		})
	}
}

// TestMeetingsRewriter_Idempotent checks a second pass keeps the folded value.
func TestMeetingsRewriter_Idempotent(t *testing.T) {
	obj := map[string]interface{}{statusField: "已结束", meetingStatusField: "已取消"}

	MeetingsRewriter(obj)
	MeetingsRewriter(obj)

	if got := obj[statusField]; got != "已取消" {
		t.Errorf("status = %#v, want %q", got, "已取消")
	}
}

// TestMeetingsRewriter_ViaRewriteFields covers the `meeting search` use case
// end to end: each meeting collapses independently and keeps its other fields.
func TestMeetingsRewriter_ViaRewriteFields(t *testing.T) {
	input := `{"meetings":[
		{"meeting_id":"1","status":"已结束","meeting_status":"已取消"},
		{"meeting_id":"2","status":"进行中"},
		{"meeting_id":"3","status":"待开始","meeting_status":""}
	]}`
	rules := map[string]utils.ObjectRewriter{"meetings": MeetingsRewriter}

	root := unmarshalToMap(t, utils.RewriteFields([]byte(input), 10, rules))
	for idx, want := range []string{"已取消", "进行中", "待开始"} {
		meeting := rewrittenMeeting(t, root, idx)
		if got := meeting[statusField]; got != want {
			t.Errorf("meetings[%d].status = %#v, want %q", idx, got, want)
		}
		if _, exists := meeting[meetingStatusField]; exists {
			t.Errorf("meetings[%d] still carries meeting_status", idx)
		}
		if _, exists := meeting["meeting_id"]; !exists {
			t.Errorf("meetings[%d] lost meeting_id", idx)
		}
	}
}
