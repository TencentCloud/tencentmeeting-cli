// list_test.go — stdout contract for `tmeet event list` and `event schema`.
//
// Both are one-shot commands and therefore emit the SAME
// {ok, code, trace_id, message, data} envelope as every other CLI family.
// The tests below pin that down so a future refactor cannot quietly revert
// them to bare JSON:
//   - `list`  → data is a top-level JSON ARRAY (not a quoted string),
//   - `schema` → data is a JSON OBJECT,
//   - neither carries `_notice` (WithoutUpdateNotice is applied).

package event

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/spf13/cobra"

	"tmeet/internal"
)

// runEventCmd executes a freshly built command with captured stdout/stderr.
func runEventCmd(t *testing.T, build func() *cobra.Command, argv ...string) []byte {
	t.Helper()
	out, _ := runEventCmdBoth(t, build, argv...)
	return out
}

// runEventCmdBoth is runEventCmd but also hands back stderr, for tests that
// pin down which channel a command writes to.
func runEventCmdBoth(t *testing.T, build func() *cobra.Command, argv ...string) ([]byte, string) {
	t.Helper()
	c := build()
	var out, errOut bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&errOut)
	c.SetContext(context.Background())
	c.SilenceUsage = true
	c.SilenceErrors = true
	c.SetArgs(argv)
	if err := c.Execute(); err != nil {
		t.Fatalf("execute: %v (stderr=%q)", err, errOut.String())
	}
	return out.Bytes(), errOut.String()
}

// assertEnvelope decodes the standard envelope and returns its raw `data`.
func assertEnvelope(t *testing.T, raw []byte) json.RawMessage {
	t.Helper()
	var env struct {
		Ok     bool            `json:"ok"`
		Code   int             `json:"code"`
		Notice json.RawMessage `json:"_notice"`
		Data   json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("stdout is not a JSON envelope: %v\nraw=%q", err, raw)
	}
	if !env.Ok || env.Code != 0 {
		t.Errorf("want ok=true code=0, got ok=%v code=%d", env.Ok, env.Code)
	}
	if len(env.Notice) > 0 {
		t.Errorf("event commands must not carry _notice.update, got %s", env.Notice)
	}
	if len(env.Data) == 0 {
		t.Fatalf("envelope carries no data: %s", raw)
	}
	return env.Data
}

// listSchemaHint is the only hint `event list` is expected to carry. It lives
// in the envelope (not on stderr) so an Agent needs one parser, one channel.
const listSchemaHint = "Use 'tmeet event schema <key>' for details."

func TestList_EmitsEnvelopeWithArrayData(t *testing.T) {
	stdout, stderr := runEventCmdBoth(t, func() *cobra.Command { return newListCmd(&internal.Tmeet{}) })

	data := assertEnvelope(t, stdout)

	var env struct {
		Hints []string `json:"hints"`
	}
	if err := json.Unmarshal(stdout, &env); err != nil {
		t.Fatalf("stdout is not a JSON envelope: %v", err)
	}
	if len(env.Hints) != 1 || env.Hints[0] != listSchemaHint {
		t.Errorf("hints = %v, want exactly [%q]", env.Hints, listSchemaHint)
	}
	if stderr != "" {
		t.Errorf("event list must not write stderr on success, got %q", stderr)
	}

	var items []map[string]interface{}
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatalf("data must be a JSON array, got %T (%s): %v", items, data, err)
	}
	if len(items) == 0 {
		t.Fatalf("expected at least one built-in EventKey, got empty array")
	}
	for _, it := range items {
		if _, ok := it["key"]; !ok {
			t.Errorf("entry missing key: %v", it)
		}
	}
}

func TestList_UnknownDomainErrorsWithoutStdout(t *testing.T) {
	c := newListCmd(&internal.Tmeet{})
	var out, errOut bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&errOut)
	c.SetContext(context.Background())
	c.SilenceUsage = true
	c.SilenceErrors = true
	c.SetArgs([]string{"--domain", "no-such-domain"})
	if err := c.Execute(); err == nil {
		t.Fatal("expected error for unknown --domain, got nil")
	}
	if out.Len() != 0 {
		t.Errorf("failed list must not write stdout, got %q", out.String())
	}
}

func TestSchema_EmitsEnvelopeWithObjectData(t *testing.T) {
	// meeting.started is a built-in key shipped with every build.
	stdout := runEventCmd(t, func() *cobra.Command { return newSchemaCmd(&internal.Tmeet{}) },
		"meeting.started")

	data := assertEnvelope(t, stdout)

	var view map[string]interface{}
	if err := json.Unmarshal(data, &view); err != nil {
		t.Fatalf("data must be a JSON object, got %s: %v", data, err)
	}
	if view["key"] != "meeting.started" {
		t.Errorf("data.key = %v, want meeting.started", view["key"])
	}
	if _, ok := view["jq_root_path"]; !ok {
		t.Errorf("data missing jq_root_path: %v", view)
	}
}
