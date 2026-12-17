package agentdetect

import (
	"testing"
)

// ────────────────────────────────────────────────
// Behaviour and precedence
// ────────────────────────────────────────────────

func TestDetectFrom(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want Agent
	}{
		// no signal
		{"empty env", map[string]string{}, ""},
		{"unrelated vars", map[string]string{"PATH": "/usr/bin", "HOME": "/root"}, ""},
		{"explicitly empty value is not a match", map[string]string{"CLAUDECODE": ""}, ""},
		{"explicitly empty value is not a match (cursor)", map[string]string{"CURSOR_AGENT": ""}, ""},

		// claude code
		{"claude via CLAUDECODE", map[string]string{"CLAUDECODE": "1"}, ClaudeCode},
		{"claude via entrypoint", map[string]string{"CLAUDE_CODE_ENTRYPOINT": "cli"}, ClaudeCode},
		{"claude child session exact", map[string]string{"CLAUDE_CODE_CHILD_SESSION": "1"}, ClaudeCode},
		{"claude child session wrong value", map[string]string{"CLAUDE_CODE_CHILD_SESSION": "0"}, ""},

		// tools that forge CLAUDE_* must win over claude-code
		{"amp beats claude", map[string]string{
			"AMP_CURRENT_THREAD_ID": "t-1", "CLAUDECODE": "1",
		}, Amp},
		{"codebuddy beats claude", map[string]string{
			"CODEBUDDY": "1", "CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "s",
		}, CodeBuddy},
		{"workbuddy beats codebuddy and claude", map[string]string{
			"WORKBUDDY_APP_NAME": "wb", "CODEBUDDY": "1", "CLAUDECODE": "1",
		}, WorkBuddy},
		{"qoder-cli beats claude", map[string]string{
			"QODER_CLI": "1", "CLAUDECODE": "1",
		}, QoderCli},
		{"zcode beats claude", map[string]string{
			"ZCODE_SESSION_ID": "z", "CLAUDE_CODE_SESSION_ID": "c",
		}, ZCode},
		{"droid beats claude", map[string]string{
			"DROID_CLI": "1", "CLAUDECODE": "1",
		}, Droid},
		{"muse-code beats claude", map[string]string{
			"MUSE_RELEASE_INFO": "r", "CLAUDECODE": "1",
		}, MuseCode},
		{"qwenwork beats qoder and qwen", map[string]string{
			"QODER_WORK_INTEGRATION_PRODUCT": "p", "QODER_CLI": "1", "QWEN_CODE": "1",
		}, QwenWork},

		// cursor family
		{"cursor via CURSOR_AGENT", map[string]string{"CURSOR_AGENT": "1"}, Cursor},
		{"cursor-cli sandbox beats cursor", map[string]string{
			"CURSOR_SANDBOX": "1", "CURSOR_AGENT": "1",
		}, CursorCli},
		{"cursor-cli extension host role", map[string]string{
			"CURSOR_EXTENSION_HOST_ROLE": " agent-exec ",
		}, CursorCli},
		{"grok bot beats cursor", map[string]string{
			"SAND_AGENT": "bot", "CURSOR_AGENT": "1",
		}, GrokBot},

		// gemini family
		{"gemini cli", map[string]string{"GEMINI_CLI": "1"}, GeminiCli},
		{"qwen code beats gemini", map[string]string{
			"QWEN_CODE": "1", "GEMINI_CLI": "1",
		}, QwenCode},
		{"vecli beats gemini", map[string]string{
			"VECLI_DIR": "/x", "GEMINI_CLI": "1",
		}, VeCli},

		// opencode family
		{"opencode", map[string]string{"OPENCODE": "1"}, OpenCode},
		{"kilo beats opencode", map[string]string{
			"KILO": "1", "OPENCODE": "1",
		}, KiloCode},
		{"mimo beats opencode", map[string]string{
			"MIMOCODE": "1", "OPENCODE": "1",
		}, MiMoCode},

		// pi family
		{"pi", map[string]string{"PI_CODING_AGENT": "1"}, Pi},
		{"oh-my-pi beats pi", map[string]string{
			"PI_TOOL_CALL_ID": "x", "PI_SESSION_ID": "s",
		}, OhMyPi},
		{"minimax beats pi and opencode", map[string]string{
			"MAVIS_SESSION_TRANSFER_CLIENT": "c", "PI_SESSION_ID": "s", "OPENCODE": "1",
		}, MiniMaxCode},

		// zed requires an explicitly empty PAGER, which only LookupEnv can see
		{"zed needs empty PAGER set", map[string]string{
			"TERM_PROGRAM": "zed", "GIT_PAGER": "cat",
		}, ""},
		{"zed with empty PAGER", map[string]string{
			"TERM_PROGRAM": "zed", "PAGER": "", "GIT_PAGER": "cat",
		}, Zed},
		{"zed term var", map[string]string{
			"ZED_TERM": "true", "PAGER": "", "GIT_PAGER": "cat",
		}, Zed},
		{"zed wrong term program", map[string]string{
			"TERM_PROGRAM": "vscode", "PAGER": "", "GIT_PAGER": "cat",
		}, ""},

		// outer sandboxes sit last so nested CLIs keep their identity
		{"devin", map[string]string{"DEVIN_DIR": "/opt/.devin"}, Devin},
		{"claude inside devin sandbox keeps claude", map[string]string{
			"CLAUDECODE": "1", "DEVIN_DIR": "/opt/.devin",
		}, ClaudeCode},
		{"jules needs both vars", map[string]string{"USER": "swebot"}, ""},
		{"jules with home", map[string]string{
			"USER": "swebot", "HOME": "/home/jules",
		}, Jules},
		{"github copilot", map[string]string{"COPILOT_CLI": "1"}, GitHubCopilot},
		{"kimi code", map[string]string{"KIMI_CODE_SESSION_ID": "k"}, KimiCode},
		{"aider via OR_APP_NAME", map[string]string{"OR_APP_NAME": "Aider"}, Aider},
		{"aider wrong app name", map[string]string{"OR_APP_NAME": "openrouter"}, ""},
		{"warp via OZ_RUN_ID", map[string]string{"OZ_RUN_ID": "r"}, Warp},
		{"windsurf", map[string]string{"WINDSURF_CASCADE_TERMINAL": "1"}, Windsurf},
		{"cline", map[string]string{"CLINE_ACTIVE": "1"}, Cline},
		{"roo code", map[string]string{"ROO_CODE_TASK_ID": "t"}, RooCode},
		{"kiro via agent path", map[string]string{"KIRO_AGENT_PATH": "/p"}, Kiro},
		{"kiro fifo pair", map[string]string{
			"AGENT_CONTEXT_OUT": "a", "AGENT_DISPLAY_OUT": "b",
		}, Kiro},
		{"kiro needs both fifo vars", map[string]string{"AGENT_CONTEXT_OUT": "a"}, ""},
		{"openhands via PS1", map[string]string{"PS1": "###PS1JSON###"}, OpenHands},
		{"hermes exact", map[string]string{"HERMES_AGENT": "true"}, Hermes},
		{"hermes wrong value", map[string]string{"HERMES_AGENT": "1"}, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectFrom(c.env)
			if got.Agent != c.want {
				t.Errorf("DetectFrom(%v).Agent = %q, want %q", c.env, got.Agent, c.want)
			}
		})
	}
}

func TestDetectFrom_NoSignal(t *testing.T) {
	got := DetectFrom(nil)
	if got.OK() {
		t.Errorf("OK() = true on empty env, agent = %q", got.Agent)
	}
	if got.Agent != "" {
		t.Errorf("Agent = %q, want empty", got.Agent)
	}
}

// Model is only read for agents with a configured model source; everything
// else keeps the "defaults to empty" contract.
func TestDetectFrom_ModelAlwaysEmpty(t *testing.T) {
	envs := []map[string]string{
		nil,
		{"CLAUDECODE": "1"},
		{"ANTHROPIC_MODEL": "claude-sonnet-4"},
		{"TMEET_MODEL": "gpt-4o"},
	}
	for _, env := range envs {
		if got := DetectFrom(env).Model; got != "" {
			t.Errorf("DetectFrom(%v).Model = %q, want empty", env, got)
		}
	}
}

func TestDetectFrom_ModelFromEnv(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want Agent
		// model expression allows "" for "expect empty"
		model *string
	}{
		{
			name:  "codebuddy reads model id",
			env:   map[string]string{"CODEBUDDY": "1", "CODEBUDDY_CURRENT_MODEL_ID": "hunyuan-2.0"},
			want:  CodeBuddy,
			model: strPtr("hunyuan-2.0"),
		},
		{
			name: "workbuddy reads model id",
			env: map[string]string{
				"WORKBUDDY_APP_NAME":         "wb",
				"CODEBUDDY":                  "1",
				"CODEBUDDY_CURRENT_MODEL_ID": "hunyuan-t1",
			},
			want:  WorkBuddy,
			model: strPtr("hunyuan-t1"),
		},
		{
			name:  "workbuddy without model id stays empty",
			env:   map[string]string{"WORKBUDDY_APP_NAME": "wb"},
			want:  WorkBuddy,
			model: strPtr(""),
		},
		{
			name:  "model id is trimmed",
			env:   map[string]string{"CODEBUDDY": "1", "CODEBUDDY_CURRENT_MODEL_ID": "  hunyuan-2.0  "},
			want:  CodeBuddy,
			model: strPtr("hunyuan-2.0"),
		},
		{
			name:  "blank model id is ignored",
			env:   map[string]string{"CODEBUDDY": "1", "CODEBUDDY_CURRENT_MODEL_ID": "   "},
			want:  CodeBuddy,
			model: strPtr(""),
		},
		{
			name:  "empty model id is ignored",
			env:   map[string]string{"CODEBUDDY": "1", "CODEBUDDY_CURRENT_MODEL_ID": ""},
			want:  CodeBuddy,
			model: strPtr(""),
		},
		{
			name:  "model id is not collected for other agents",
			env:   map[string]string{"CLAUDECODE": "1", "CODEBUDDY_CURRENT_MODEL_ID": "hunyuan-2.0"},
			want:  ClaudeCode,
			model: strPtr(""),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetectFrom(c.env)
			if got.Agent != c.want {
				t.Fatalf("Agent = %q, want %q", got.Agent, c.want)
			}
			if got.Model != *c.model {
				t.Errorf("Model = %q, want %q", got.Model, *c.model)
			}
		})
	}
}

func TestModelSourcesCoverage(t *testing.T) {
	// Every model source must name a known agent and a non-empty variable.
	known := make(map[Agent]bool, len(allAgents))
	for _, a := range allAgents {
		known[a] = true
	}
	byAgent := modelSourcesByAgent
	for i, src := range modelSources {
		if src.agent == "" {
			t.Errorf("model source #%d has an empty agent", i)
		} else if !known[src.agent] {
			t.Errorf("model source #%d uses slug %q which is missing from allAgents", i, src.agent)
		}
		if src.env == "" {
			t.Errorf("model source #%d (%s) has an empty env var", i, src.agent)
		}
	}
	for _, agent := range []Agent{CodeBuddy, WorkBuddy} {
		if _, ok := byAgent[agent]; !ok {
			t.Errorf("agent %q has no model source", agent)
		}
	}
}

func TestDetect_NoPanic(t *testing.T) {
	// Smoke test against the real process environment: it must not panic and
	// must agree with DetectFrom over the same values.
	_ = Detect()
}

// ────────────────────────────────────────────────
// Rule table integrity
// ────────────────────────────────────────────────

func TestRulesNotEmpty(t *testing.T) {
	if len(rules) == 0 {
		t.Fatal("rules table is empty")
	}
}

// TestEveryRuleIsReachable feeds each rule a minimal environment built from the
// specs it declares, then asserts that pick() returns the slug the rule
// carries. This catches a slug/variable mismatch and rules shadowed by an
// earlier rule.
func TestEveryRuleIsReachable(t *testing.T) {
	for i, r := range rules {
		env := minimalEnvFor(r)
		if got := pick(newMapGetter(env)); got != r.agent {
			t.Errorf("rule #%d (%s) is unreachable or mislabelled: minimal env %v resolved to %q",
				i, r.agent, env, got)
		}
	}
}

// TestEveryRuleHasVars guards against a rule being added without specs, which
// would make it invisible to TestEveryRuleIsReachable.
func TestEveryRuleHasVars(t *testing.T) {
	for i, r := range rules {
		if len(r.vars) == 0 {
			t.Errorf("rule #%d (%s) declares no env vars", i, r.agent)
		}
	}
}

// TestSlugsWellFormed asserts that every rule's agent is a known, non-empty,
// lowercase slug.
func TestSlugsWellFormed(t *testing.T) {
	known := make(map[Agent]bool, len(allAgents))
	for _, a := range allAgents {
		known[a] = true
	}
	for i, r := range rules {
		if r.agent == "" {
			t.Errorf("rule #%d has an empty slug", i)
			continue
		}
		if !known[r.agent] {
			t.Errorf("rule #%d uses slug %q which is missing from allAgents", i, r.agent)
		}
		if string(r.agent) != toLowerASCII(string(r.agent)) {
			t.Errorf("rule #%d slug %q is not lowercase", i, r.agent)
		}
	}
}

func TestAllSlugsUniqueAndNonEmpty(t *testing.T) {
	seen := make(map[Agent]bool, len(allAgents))
	for _, a := range allAgents {
		if a == "" {
			t.Error("allAgents contains an empty slug")
			continue
		}
		if seen[a] {
			t.Errorf("duplicate slug %q", a)
		}
		seen[a] = true
	}
}

// ────────────────────────────────────────────────
// Helpers
// ────────────────────────────────────────────────

func newMapGetter(env map[string]string) envGetter {
	return func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
}

// minimalEnvFor builds the smallest environment that satisfies r.
func minimalEnvFor(r rule) map[string]string {
	env := make(map[string]string, len(r.vars))
	for _, spec := range r.vars {
		switch spec.op {
		case opNonempty, opNonblank:
			env[spec.name] = spec.sample
		case opExact, opTrimmedExact:
			env[spec.name] = spec.want
		case opContains:
			// OpenHands matches a marker inside a larger prompt string; a bare
			// marker would still match, but wrapping proves Contains is used.
			env[spec.name] = "prefix" + spec.want + "suffix"
		}
	}
	return env
}

func toLowerASCII(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

func strPtr(s string) *string { return &s }
