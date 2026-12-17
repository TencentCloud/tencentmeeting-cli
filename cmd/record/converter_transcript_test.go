package record

import (
	"encoding/json"
	"reflect"
	"testing"

	"tmeet/internal/utils"
)

func TestParagraphFlattenConverter(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "typical paragraph with sentences and words",
			input: `[
				{
					"pid": "p1",
					"lang": "zh",
					"start_time": 12000,
					"end_time": 28000,
					"speaker": {
						"user_id": "u-xxx",
						"user_name": "张三",
						"avatar_url": "https://example/avatar.png"
					},
					"sentences": [
						{
							"sid": "s1",
							"start_time": 12000,
							"end_time": 20000,
							"words": [
								{"wid": "w1", "start_time": 12000, "end_time": 13000, "text": "大家好,"},
								{"wid": "w2", "start_time": 13000, "end_time": 20000, "text": "今天我们"}
							]
						},
						{
							"sid": "s2",
							"start_time": 20000,
							"end_time": 28000,
							"words": [
								{"wid": "w3", "start_time": 20000, "end_time": 28000, "text": "讨论Q4预算。"}
							]
						}
					]
				}
			]`,
			// 12000 ms = 12 s → "00:00:12"; 28000 ms = 28 s → "00:00:28"
			want: `[{"pid":"p1","speaker":"张三","start_time":"00:00:12","end_time":"00:00:28","text":"大家好,今天我们讨论Q4预算。"}]`,
		},
		{
			name: "missing speaker and empty sentences keeps HH:MM:SS from zero",
			input: `[
				{"pid": "p2", "start_time": 60000, "end_time": 65000, "sentences": []}
			]`,
			want: `[{"pid":"p2","speaker":"","start_time":"00:01:00","end_time":"00:01:05","text":""}]`,
		},
		{
			name: "zero timings and missing fields emit stable defaults",
			input: `[
				{"pid": "p3", "speaker": {"user_id": "u"}, "sentences": [{"words": [{"text": "hi"}]}]}
			]`,
			want: `[{"pid":"p3","speaker":"","start_time":"00:00:00","end_time":"00:00:00","text":"hi"}]`,
		},
		{
			name: "sentence missing words field is skipped silently",
			input: `[
				{"pid": "p4", "sentences": [{"sid": "s"}, {"words": [{"text": "ok"}]}]}
			]`,
			want: `[{"pid":"p4","speaker":"","start_time":"00:00:00","end_time":"00:00:00","text":"ok"}]`,
		},
		{
			name: "cross-hour duration renders as HH:MM:SS",
			input: `[
				{"pid": "p5", "start_time": 3661000, "end_time": 3720000,
				 "speaker": {"user_name": "李四"},
				 "sentences": [{"words": [{"text": "小时级"}]}]}
			]`,
			// 3661 s → 01:01:01, 3720 s → 01:02:00
			want: `[{"pid":"p5","speaker":"李四","start_time":"01:01:01","end_time":"01:02:00","text":"小时级"}]`,
		},
		{
			name:  "empty array",
			input: `[]`,
			want:  `[]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var in interface{}
			if err := json.Unmarshal([]byte(tt.input), &in); err != nil {
				t.Fatalf("unmarshal input: %v", err)
			}
			got := ParagraphFlattenConverter(in)
			gotBytes, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal got: %v", err)
			}
			if !jsonEqual(t, string(gotBytes), tt.want) {
				t.Errorf("mismatch\n got : %s\nwant: %s", string(gotBytes), tt.want)
			}
		})
	}
}

func TestParagraphFlattenConverter_NonSliceInputPassesThrough(t *testing.T) {
	// A non-slice JSON value must be returned unchanged so that a schema
	// surprise upstream never corrupts the output. A bare map is also
	// invalid for `minutes.paragraphs`, so it should pass through too.
	cases := []interface{}{
		"not an array",
		42.0,
		map[string]interface{}{"foo": "bar"},
		nil,
	}
	for _, c := range cases {
		got := ParagraphFlattenConverter(c)
		if !reflect.DeepEqual(got, c) {
			t.Errorf("expected passthrough for %#v, got %#v", c, got)
		}
	}
}

// TestParagraphFlattenConverter_MalformedArrayPreservesTheRest confirms that
// when a single entry inside the paragraphs array cannot be decoded into
// rawTranscriptParagraph, the converter falls back to returning the raw
// input unchanged rather than silently emitting an empty slot. The intent
// here is "never lose data": agents will see the original payload and can
// retry, rather than having one bad element wipe out neighbouring valid
// paragraphs.
func TestParagraphFlattenConverter_MalformedArrayPreservesTheRest(t *testing.T) {
	// "garbage" is a string, not an object, so json.Unmarshal into
	// []rawTranscriptParagraph will fail and the converter will
	// short-circuit to pass-through. That contract matches what the
	// docstring promises.
	in := []interface{}{
		"garbage",
		map[string]interface{}{
			"pid": "p1",
			"sentences": []interface{}{
				map[string]interface{}{
					"words": []interface{}{
						map[string]interface{}{"text": "ok"},
					},
				},
			},
		},
	}
	got := ParagraphFlattenConverter(in)
	// Pass-through: same underlying slice reference, unchanged content.
	if !reflect.DeepEqual(got, in) {
		t.Errorf("expected malformed array to pass through unchanged\n got : %#v\nwant: %#v", got, in)
	}
}

// TestParagraphFlattenConverter_ViaConvertFields exercises the full
// pipeline exactly how runTranscriptGet composes its convertMap: a single
// path-mode entry for minutes.paragraphs, with no name-mode converters.
// HH:MM:SS formatting must be fully handled inside the converter itself.
func TestParagraphFlattenConverter_ViaConvertFields(t *testing.T) {
	input := []byte(`{
		"minutes": {
			"lang": "zh",
			"audio_detect": 1,
			"paragraphs": [
				{
					"pid": "p1",
					"start_time": 12000,
					"end_time": 28000,
					"speaker": {"user_name": "张三", "user_id": "u", "avatar_url": "a"},
					"sentences": [
						{"words": [{"text": "你好"}, {"text": "世界"}]}
					]
				}
			]
		},
		"more": false
	}`)

	fields := map[string]utils.FieldConverter{
		"minutes.paragraphs": ParagraphFlattenConverter,
	}
	out := utils.ConvertFields(input, 10, fields)

	var decoded map[string]interface{}
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}

	minutes, _ := decoded["minutes"].(map[string]interface{})
	// Outer scalar fields must survive untouched.
	if minutes["lang"] != "zh" {
		t.Errorf("minutes.lang should be preserved, got %v", minutes["lang"])
	}
	if decoded["more"] != false {
		t.Errorf("top-level more should be preserved, got %v", decoded["more"])
	}

	paragraphs, _ := minutes["paragraphs"].([]interface{})
	if len(paragraphs) != 1 {
		t.Fatalf("expected 1 paragraph, got %d", len(paragraphs))
	}
	p := paragraphs[0].(map[string]interface{})

	if p["speaker"] != "张三" {
		t.Errorf("speaker not flattened: %v", p["speaker"])
	}
	if p["start_time"] != "00:00:12" {
		t.Errorf("start_time not HH:MM:SS formatted: %v", p["start_time"])
	}
	if p["end_time"] != "00:00:28" {
		t.Errorf("end_time not HH:MM:SS formatted: %v", p["end_time"])
	}
	if p["text"] != "你好世界" {
		t.Errorf("text not concatenated: %v", p["text"])
	}
	if _, has := p["sentences"]; has {
		t.Error("sentences should have been stripped")
	}
	if _, has := p["lang"]; has {
		t.Error("paragraph-level lang should have been stripped")
	}
	if _, has := p["avatar_url"]; has {
		t.Error("speaker.avatar_url should have been stripped")
	}
}

// jsonEqual compares two JSON strings semantically (ignoring key order).
func jsonEqual(t *testing.T, a, b string) bool {
	t.Helper()
	var av, bv interface{}
	if err := json.Unmarshal([]byte(a), &av); err != nil {
		t.Fatalf("unmarshal a: %v", err)
	}
	if err := json.Unmarshal([]byte(b), &bv); err != nil {
		t.Fatalf("unmarshal b: %v", err)
	}
	return reflect.DeepEqual(av, bv)
}
