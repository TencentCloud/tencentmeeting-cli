package utils

import (
	"encoding/json"
	"reflect"
	"testing"
)

// touchedField is the marker written by touchRewriter.
const touchedField = "touched"

// touchRewriter marks every object it visits, which makes the set of objects
// selected by a rule key observable without relying on any business rewriter.
func touchRewriter(obj map[string]interface{}) {
	obj[touchedField] = true
}

// isTouched reports whether touchRewriter visited the given object.
func isTouched(obj map[string]interface{}) bool {
	touched, _ := obj[touchedField].(bool)
	return touched
}

// rewrittenMeeting extracts data["meetings"][idx] as an object. Envelope
// decoding reuses unmarshalToMap from filter_test.go.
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

// TestRewriteFields_RootMode checks the empty key selects the root object only.
func TestRewriteFields_RootMode(t *testing.T) {
	input := `{"total_count":3,"meetings":[{"meeting_id":"1"}]}`
	rules := map[string]ObjectRewriter{"": touchRewriter}

	root := unmarshalToMap(t, RewriteFields([]byte(input), 10, rules))
	if !isTouched(root) {
		t.Error("root object must be rewritten")
	}
	if isTouched(rewrittenMeeting(t, root, 0)) {
		t.Error("root mode must not descend into nested objects")
	}
	if got := root["total_count"]; got != float64(3) {
		t.Errorf("total_count = %#v, want 3", got)
	}
}

// TestRewriteFields_PathModeExpandsArrays checks a single-segment path reaches
// every element of the array it selects.
func TestRewriteFields_PathModeExpandsArrays(t *testing.T) {
	input := `{"meetings":[{"meeting_id":"1"},{"meeting_id":"2"}]}`
	rules := map[string]ObjectRewriter{"meetings": touchRewriter}

	root := unmarshalToMap(t, RewriteFields([]byte(input), 10, rules))
	if isTouched(root) {
		t.Error("the root object is not selected by the \"meetings\" key")
	}
	for idx := 0; idx < 2; idx++ {
		meeting := rewrittenMeeting(t, root, idx)
		if !isTouched(meeting) {
			t.Errorf("meetings[%d] must be rewritten", idx)
		}
		if _, exists := meeting["meeting_id"]; !exists {
			t.Errorf("meetings[%d] lost meeting_id", idx)
		}
	}
}

// TestRewriteFields_PathModeNested checks multi-segment paths with array
// auto-expansion at an intermediate segment.
func TestRewriteFields_PathModeNested(t *testing.T) {
	input := `{"meetings":[{"records":[{"id":"r1"},{"id":"r2"}]}]}`
	rules := map[string]ObjectRewriter{"meetings.records": touchRewriter}

	root := unmarshalToMap(t, RewriteFields([]byte(input), 10, rules))
	meeting := rewrittenMeeting(t, root, 0)
	if isTouched(meeting) {
		t.Error("an intermediate segment must not be rewritten")
	}

	records, ok := meeting["records"].([]interface{})
	if !ok || len(records) != 2 {
		t.Fatalf("records missing or malformed: %#v", meeting["records"])
	}
	for idx, item := range records {
		record, ok := item.(map[string]interface{})
		if !ok {
			t.Fatalf("records[%d] is not an object: %#v", idx, item)
		}
		if !isTouched(record) {
			t.Errorf("records[%d] must be rewritten", idx)
		}
	}
}

// TestRewriteFields_MultipleRules checks every rule of one call is applied.
func TestRewriteFields_MultipleRules(t *testing.T) {
	input := `{"meetings":[{"meeting_id":"1"},{"meeting_id":"2"}]}`
	rules := map[string]ObjectRewriter{
		"":         touchRewriter,
		"meetings": touchRewriter,
	}

	root := unmarshalToMap(t, RewriteFields([]byte(input), 10, rules))
	if !isTouched(root) {
		t.Error("the root rule must be applied")
	}
	for idx := 0; idx < 2; idx++ {
		if !isTouched(rewrittenMeeting(t, root, idx)) {
			t.Errorf("meetings[%d] must be rewritten", idx)
		}
	}
}

// TestRewriteFields_Unchanged covers the inputs returned verbatim.
func TestRewriteFields_Unchanged(t *testing.T) {
	rules := map[string]ObjectRewriter{"meetings": touchRewriter}
	sample := `{"meetings":[{"meeting_id":"1"}]}`

	tests := []struct {
		name     string
		input    string
		maxDepth int
		rules    map[string]ObjectRewriter
	}{
		{name: "invalid JSON", input: `{"meetings":[`, maxDepth: 10, rules: rules},
		{name: "non positive maxDepth", input: sample, maxDepth: 0, rules: rules},
		{name: "nil rules", input: sample, maxDepth: 10, rules: nil},
		{
			name:     "nil rewriter",
			input:    `{"meetings":[{"meeting_id":"1"}]}`,
			maxDepth: 10,
			rules:    map[string]ObjectRewriter{"meetings": nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RewriteFields([]byte(tt.input), tt.maxDepth, tt.rules)
			if string(result) != tt.input {
				t.Errorf("data must be returned unchanged, got %s", string(result))
			}
		})
	}
}

// TestRewriteFields_StructuralMismatch checks that a path not resolving to an
// object leaves the payload intact.
func TestRewriteFields_StructuralMismatch(t *testing.T) {
	tests := []struct {
		name  string
		input string
		rules map[string]ObjectRewriter
	}{
		{name: "meetings missing", input: `{"total_count":0}`, rules: map[string]ObjectRewriter{"meetings": touchRewriter}},
		{name: "meetings empty", input: `{"meetings":[]}`, rules: map[string]ObjectRewriter{"meetings": touchRewriter}},
		{name: "meetings is a scalar", input: `{"meetings":"oops"}`, rules: map[string]ObjectRewriter{"meetings": touchRewriter}},
		{name: "meetings elements are scalars", input: `{"meetings":["oops",1,null]}`, rules: map[string]ObjectRewriter{"meetings": touchRewriter}},
		// records is a scalar string — traversal must stop and leave the payload intact.
		{name: "path segment is a scalar", input: `{"meetings":[{"records":"oops"}]}`, rules: map[string]ObjectRewriter{"meetings.records": touchRewriter}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var want interface{}
			if err := json.Unmarshal([]byte(tt.input), &want); err != nil {
				t.Fatalf("test input is not valid JSON: %v", err)
			}

			var got interface{}
			if err := json.Unmarshal(RewriteFields([]byte(tt.input), 10, tt.rules), &got); err != nil {
				t.Fatalf("result is not valid JSON: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("payload changed: got %#v, want %#v", got, want)
			}
		})
	}
}

// TestRewriteFields_NilRewriterIsSkipped checks a nil rule neither panics the
// output pipeline nor stops the other rules.
func TestRewriteFields_NilRewriterIsSkipped(t *testing.T) {
	input := `{"meetings":[{"meeting_id":"1"}]}`
	rules := map[string]ObjectRewriter{
		"":         nil,
		"meetings": touchRewriter,
	}

	meeting := rewrittenMeeting(t, unmarshalToMap(t, RewriteFields([]byte(input), 10, rules)), 0)
	if !isTouched(meeting) {
		t.Error("the meetings rule must still be applied despite the nil root rule")
	}
}
