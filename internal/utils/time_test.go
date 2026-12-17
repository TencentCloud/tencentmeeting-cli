package utils

import "testing"

// TestISO8601ToTimeStamp tests ISO8601ToTimeStamp
func TestISO8601ToTimeStamp(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantTs    int64
		wantError bool
	}{
		{
			name:   "parse UTC+8 with seconds",
			input:  "2026-03-12T14:00:00+08:00",
			wantTs: 1773295200,
		},
		{
			name:   "parse UTC+8 without seconds",
			input:  "2026-03-12T14:00+08:00",
			wantTs: 1773295200,
		},
		{
			name:   "parse UTC timezone",
			input:  "2026-03-12T06:00:00Z",
			wantTs: 1773295200,
		},
		{
			name:   "parse UTC-5 timezone",
			input:  "2026-03-12T01:00:00-05:00",
			wantTs: 1773295200,
		},
		{
			name:      "invalid format: missing timezone",
			input:     "2026-03-12T14:00:00",
			wantError: true,
		},
		{
			name:      "invalid format: wrong date format",
			input:     "2026/03/12 14:00:00",
			wantError: true,
		},
		{
			name:      "empty string",
			input:     "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ISO8601ToTimeStamp(tt.input)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error but got none, got=%d", got)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if got != tt.wantTs {
				t.Errorf("timestamp mismatch: got=%d, want=%d", got, tt.wantTs)
			}
		})
	}
}

// TestTimeStampToISO8601 tests timestamp to ISO8601 conversion
func TestTimeStampToISO8601(t *testing.T) {
	tests := []struct {
		name      string
		input     int64
		wantError bool
	}{
		{
			name:  "normal timestamp",
			input: 1773295200, // 2026-03-12T14:00:00+08:00 or 2026-03-12T06:00:00Z
		},
		{
			name:  "negative timestamp (before 1970)",
			input: -86400, // 1969-12-31T00:00:00Z
		},
		{
			name:  "large timestamp (future)",
			input: 2147483647, // 2038-01-19T03:14:07Z (max int32)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TimeStampToISO8601(tt.input)

			// verify output is not empty
			if got == "" {
				t.Errorf("returned empty string")
				return
			}

			// verify output can be parsed back to timestamp (proves format is correct)
			parsed, err := ISO8601ToTimeStamp(got)
			if err != nil {
				t.Errorf("output format invalid, cannot parse: %s, error: %v", got, err)
				return
			}

			// verify parsed timestamp matches input
			if parsed != tt.input {
				t.Errorf("timestamp mismatch: parsed=%d, input=%d", parsed, tt.input)
			}
		})
	}
}

// TestDurationSecondsToHMS tests seconds to HH:MM:SS format conversion.
//
// The output is FIXED-WIDTH and always three components, even below one hour.
// A variable MM:SS shape was ambiguous: "05:00" could be read as either five
// minutes or five o'clock, and an agent could not tell the two apart from the
// string alone.
func TestDurationSecondsToHMS(t *testing.T) {
	tests := []struct {
		name  string
		input int64
		want  string
	}{
		{
			name:  "zero seconds",
			input: 0,
			want:  "00:00:00",
		},
		{
			name:  "less than one minute",
			input: 45,
			want:  "00:00:45",
		},
		{
			name:  "exactly one minute",
			input: 60,
			want:  "00:01:00",
		},
		{
			name:  "five minutes stays unambiguous",
			input: 300,
			want:  "00:05:00",
		},
		{
			name:  "less than one hour",
			input: 3599,
			want:  "00:59:59",
		},
		{
			name:  "exactly one hour",
			input: 3600,
			want:  "01:00:00",
		},
		{
			name:  "more than one hour",
			input: 3661,
			want:  "01:01:01",
		},
		{
			name:  "multiple hours",
			input: 7322,
			want:  "02:02:02",
		},
		{
			name:  "max two-digit hour",
			input: 359999,
			want:  "99:59:59",
		},
		{
			name:  "hours widen past two digits instead of wrapping",
			input: 360000,
			want:  "100:00:00",
		},
		{
			name:  "negative seconds clamp to zero",
			input: -60,
			want:  "00:00:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := durationSecondsToHMS(tt.input)
			if got != tt.want {
				t.Errorf("durationSecondsToHMS(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestDurationToHMS locks the millisecond entry point to the same fixed-width
// shape as the seconds one: both feed the same agent-facing fields, so a
// divergence between them would reintroduce the ambiguity.
func TestDurationToHMS(t *testing.T) {
	tests := []struct {
		name  string
		input int64
		want  string
	}{
		{name: "zero milliseconds", input: 0, want: "00:00:00"},
		{name: "sub-second truncates to zero", input: 999, want: "00:00:00"},
		{name: "twelve seconds", input: 12000, want: "00:00:12"},
		{name: "one minute", input: 60000, want: "00:01:00"},
		{name: "just under one hour", input: 3599000, want: "00:59:59"},
		{name: "exactly one hour", input: 3600000, want: "01:00:00"},
		{name: "negative milliseconds clamp to zero", input: -1000, want: "00:00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DurationToHMS(tt.input)
			if got != tt.want {
				t.Errorf("DurationToHMS(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestDurationSecondsToHMSExported verifies the exported seconds helper
// matches the internal one it delegates to.
func TestDurationSecondsToHMSExported(t *testing.T) {
	tests := []struct {
		name  string
		input int64
		want  string
	}{
		{name: "zero", input: 0, want: "00:00:00"},
		{name: "five minutes", input: 300, want: "00:05:00"},
		{name: "11h28m07s", input: 41287, want: "11:28:07"},
		{name: "negative clamps to zero", input: -1, want: "00:00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DurationSecondsToHMS(tt.input)
			if got != tt.want {
				t.Errorf("DurationSecondsToHMS(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
