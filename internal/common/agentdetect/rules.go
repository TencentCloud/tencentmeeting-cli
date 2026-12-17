package agentdetect

import "strings"

// Sourced from github.com/sdairs/is-ai-agent (src/lib.rs, RULES).
//
// Only rules with a tool-specific environment marker are copied. Upstream also
// has an AI_AGENT / AGENT generic stage and a bare-truthy Unknown fallback;
// both are intentionally omitted here, so the ~20 slugs that can only be
// declared through those variables never resolve (see slug.go).
//
// Priority order IS load-bearing and must not be reordered:
//   - grok-bot forges CURSOR_AGENT, so it precedes every cursor rule.
//   - amp / workbuddy / codebuddy / qwenwork / qoder-cli / zcode / droid /
//     muse-code forge CLAUDECODE or CLAUDE_* and precede claude-code.
//   - qwen-code / vecli reach GEMINI_CLI and precede gemini-cli.
//   - minimax-code / oh-my-pi precede pi; kilo-code / mimo-code precede
//     opencode.
//   - outer sandbox / VM / terminal fallbacks (devin, instinct, today,
//     gemini-tasks, jules, zed) sit last so a nested CLI keeps its identity.
var rules = []rule{
	// ── grok-bot: sets CURSOR_AGENT=1 in local and cloud shells ──
	nonblank(GrokBot, "SAND_AGENT"),
	nonblank(GrokBot, "SAND_BOX_BOOT_ID"),
	nonblank(GrokBot, "SAND_BOX_STORE_ID"),
	all(GrokBot,
		nonblank(GrokBot, "SAND_MANIFEST_V2"),
		nonblank(GrokBot, "CURSOR_AGENT"),
		nonblank(GrokBot, "SAND_SUPERVISOR_ENABLED"),
	),

	// ── amp: sets CLAUDECODE=1 for compatibility ──
	nonempty(Amp, "AMP_CURRENT_THREAD_ID"),

	// ── workbuddy: embeds CodeBuddy Lite, which mirrors CLAUDE_* ──
	nonblank(WorkBuddy, "WORKBUDDY_APPLICATION_NAME"),
	nonblank(WorkBuddy, "WORKBUDDY_APP_NAME"),

	// ── codebuddy: a Claude Code derivative that mirrors CLAUDE_* ──
	nonempty(CodeBuddy, "CODEBUDDY"),
	nonempty(CodeBuddy, "CODEBUDDY_SESSION_ID"),
	nonempty(CodeBuddy, "CODEBUDDY_PROJECT_DIR"),

	// ── qwenwork: builds on the Qoder Agent SDK ──
	nonblank(QwenWork, "QODER_WORK_INTEGRATION_PRODUCT"),
	nonblank(QwenWork, "QODERWORK_EXECUTION_ENV"),

	// ── qoder-cli: injects CLAUDECODE=1 ──
	nonblank(QoderCli, "QODER_CLI"),
	nonblank(QoderCli, "QODERCN_CLI"),
	nonblank(QoderCli, "QODER_AGENT"),
	nonblank(QoderCli, "QODER_PROJECT_DIR"),
	nonblank(QoderCli, "QODER_PLUGIN_ROOT"),
	nonblank(QoderCli, "QODER_PLUGIN_DATA"),

	// ── zcode: bash tool dual-writes CLAUDE_CODE_SESSION_ID ──
	nonblank(ZCode, "ZCODE_SESSION_ID"),
	nonblank(ZCode, "ZCODE_PROJECT_DIR"),
	nonblank(ZCode, "ZCODE_RUNTIME_ENV"),
	nonblank(ZCode, "ZCODE_APP_VERSION"),

	// ── droid: mirrors CLAUDE_* hook vars ──
	nonblank(Droid, "DROID_CLI"),
	nonblank(Droid, "FACTORY_PROJECT_DIR"),
	nonblank(Droid, "DROID_PROJECT_DIR"),
	nonblank(Droid, "DROID_PLUGIN_ROOT"),
	nonblank(Droid, "DROID_PLUGIN_DATA"),

	// ── muse-code: Meta coding CLI, distinct from personal agent muse ──
	nonblank(MuseCode, "MUSE_RELEASE_INFO"),

	// ── claude cowork ──
	nonempty(Cowork, "CLAUDE_CODE_IS_COWORK"),

	// ── claude code ──
	exact(ClaudeCode, "CLAUDE_CODE_CHILD_SESSION", "1"),
	nonempty(ClaudeCode, "CLAUDECODE"),
	nonempty(ClaudeCode, "CLAUDE_CODE_ENTRYPOINT"),
	nonempty(ClaudeCode, "CLAUDE_CODE_SESSION_ID"),
	nonempty(ClaudeCode, "CLAUDE_CODE_EXECPATH"),

	// ── cursor-cli markers outrank generic CURSOR_AGENT ──
	trimmedExact(CursorCli, "CURSOR_EXTENSION_HOST_ROLE", "agent-exec"),
	nonempty(CursorCli, "CURSOR_SANDBOX"),
	nonempty(Cursor, "CURSOR_AGENT"),

	// ── qwen-code and vecli are Gemini CLI forks ──
	nonempty(QwenCode, "QWEN_CODE"),
	nonempty(VeCli, "VECLI_SANDBOX"),
	nonempty(VeCli, "VECLI_DIR"),
	nonempty(GeminiCli, "GEMINI_CLI"),

	// ── codex ──
	nonempty(Codex, "CODEX_THREAD_ID"),
	nonempty(Codex, "CODEX_SANDBOX"),
	nonempty(Codex, "CODEX_SANDBOX_NETWORK_DISABLED"),
	nonempty(Codex, "CODEX_CI"),
	nonblank(Codex, "CODEX_SESSION_ID"),

	// ── antigravity / augment / cline ──
	nonempty(Antigravity, "ANTIGRAVITY_AGENT"),
	nonempty(Antigravity, "ANTIGRAVITY_PROJECT_ID"),
	nonblank(Antigravity, "ANTIGRAVITY_CLI_ALIAS"),
	nonempty(Augment, "AUGMENT_AGENT"),
	nonempty(Cline, "CLINE_ACTIVE"),
	nonempty(Cline, "CLINE_TASK_ID"),

	// ── roo-code: no dedicated marker upstream; third-party-observed ──
	nonempty(RooCode, "ROO_CODE_TASK_ID"),
	nonblank(RooCode, "ROO_ACTIVE"),
	nonblank(RooCode, "ROO_CLI_RUNTIME"),

	// ── crush / iflow / grok-build / warp ──
	nonempty(Crush, "CRUSH"),
	nonempty(IflowCli, "IFLOW_CLI"),
	nonblank(GrokBuild, "GROK_SESSION_ID"),
	nonempty(Warp, "OZ_RUN_ID"),

	// ── minimax-code vendors pi-mono and previously embedded OpenCode ──
	nonblank(MiniMaxCode, "MAVIS_SESSION_TRANSFER_CLIENT"),

	// ── oh-my-pi is a Pi fork that also exports PI_SESSION_ID ──
	nonblank(OhMyPi, "OMP_BASH_SESSION"),
	nonblank(OhMyPi, "PI_TOOL_CALL_ID"),
	nonempty(Pi, "PI_CODING_AGENT"),
	nonblank(Pi, "PI_SESSION_ID"),

	// ── kiro: explicit path precedes the un-namespaced FIFO pair ──
	nonempty(Kiro, "KIRO_AGENT_PATH"),
	all(Kiro,
		nonempty(Kiro, "AGENT_CONTEXT_OUT"),
		nonempty(Kiro, "AGENT_DISPLAY_OUT"),
	),

	nonempty(Firebender, "FIREBENDER_TERMINAL"),

	// ── amazon q cli appends itself to AWS_EXECUTION_ENV ──
	contains(AmazonQCli, "AWS_EXECUTION_ENV", "AmazonQ-For-CLI"),

	// ── openhands wraps terminal prompts in JSON metadata markers ──
	contains(OpenHands, "PS1", "###PS1JSON###"),
	contains(OpenHands, "PROMPT_COMMAND", "###PS1JSON###"),

	// ── kilo and mimo-code are OpenCode forks ──
	exact(KiloCode, "KILO", "1"),
	exact(MiMoCode, "MIMOCODE", "1"),
	nonblank(MiMoCode, "MIMOCODE_PID"),

	// ── opencode: wide net because Bun-compiled builds may not forward
	// runtime process.env mutations to spawned shells ──
	nonempty(OpenCode, "OPENCODE"),
	nonblank(OpenCode, "OPENCODE_SESSION_ID"),
	nonempty(OpenCode, "OPENCODE_PID"),
	nonempty(OpenCode, "OPENCODE_BIN_PATH"),
	nonempty(OpenCode, "OPENCODE_SERVER"),
	nonempty(OpenCode, "OPENCODE_APP_INFO"),
	nonempty(OpenCode, "OPENCODE_MODES"),
	nonempty(OpenCode, "OPENCODE_CLIENT"),

	nonempty(Trae, "TRAE_AI_SHELL_ID"),
	nonempty(Goose, "GOOSE_TERMINAL"),

	// ── github copilot: IDE terminals, CLI, and the Actions cloud agent ──
	nonempty(GitHubCopilot, "COPILOT_AGENT_SESSION_ID"),
	nonempty(GitHubCopilot, "COPILOT_AGENT"),
	nonempty(GitHubCopilot, "COPILOT_CLI"),
	nonempty(GitHubCopilot, "COPILOT_AGENT_JOB_ID"),

	exact(DeepSeekHarness, "DSH_SHELL", "1"),

	// ── hermes: exact marker, then the session fallback for older versions ──
	exact(Hermes, "HERMES_AGENT", "true"),
	nonblank(Hermes, "HERMES_SESSION_ID"),

	exact(OpenClaw, "OPENCLAW_SHELL", "exec"),
	nonblank(Junie, "JUNIE_SHIM_PATH"),
	exact(VTCode, "VTCODE", "1"),
	nonblank(KimiCode, "KIMI_CODE_SESSION_ID"),
	exact(MistralVibe, "VIBE_SESSION", "1"),
	nonblank(LettaCode, "LETTA_AGENT_ID"),
	nonblank(LettaCode, "LETTA_CONVERSATION_ID"),
	exact(Autohand, "AUTOHAND_CLI", "1"),

	// ── fx ──
	nonblank(Fx, "FX_SESSION_ID"),
	nonblank(Fx, "FX_AGENT"),
	nonblank(Fx, "FX_PARENT_SESSION_ID"),
	nonblank(Fx, "FX_BIN"),

	exact(Aider, "OR_APP_NAME", "Aider"),

	nonblank(CodeWhale, "CODEWHALE_AGENT_PROJECT"),
	nonblank(CodeWhale, "CODEWHALE_AGENT_POSTURE"),
	nonblank(CodeWhale, "CODEWHALE_AGENT_THREAD_ID"),
	nonblank(CodeWhale, "CODEWHALE_AGENT_TOOL_CALL_ID"),

	nonblank(FrontierAgent, "APODEX_SESSION_ID"),
	nonblank(Windsurf, "WINDSURF_CASCADE_TERMINAL"),
	nonblank(AstrBot, "ASTRBOT_CLI"),

	// ── muse: Meta personal agent (codename Hatch) ──
	nonblank(Muse, "JARVIS_IS_ASSIGNED"),
	nonblank(Muse, "JARVIS_TOOL_CALL_ID"),
	nonblank(Muse, "JARVIS_HATCHLING_ID"),
	nonblank(Muse, "HATCH_API_SOCKET"),

	// ── cue (Manus desktop app) precedes manus ──
	nonblank(Cue, "MANUS_LONG_DESKTOP_WORKER"),
	nonblank(Cue, "MANUS_OPERATOR_PLATFORM"),
	nonblank(Manus, "MANUS_ADDON_RUNTIME_SPEC_PATH"),
	nonblank(Manus, "MANUS_ADDON_RUNTIME_SPECS_REVISION"),

	nonblank(DoubaoWork, "DOUBAO_OFFICE_AGENT_NAME"),

	// ── legacy pre-v3.7 cursor fallback: CURSOR_TRACE_ID is set in every
	// integrated terminal, so an agent-mode PAGER is required ──
	all(Cursor,
		nonempty(Cursor, "CURSOR_TRACE_ID"),
		exact(Cursor, "PAGER", "head -n 10000 | cat"),
	),

	// ── outer sandbox / VM / terminal fallbacks: keep last ──
	nonblank(Devin, "DEVIN_DIR"),
	nonblank(Devin, "DEVIN_DISABLE_HISTEXPAND"),
	nonblank(Instinct, "INSTINCT_OUTER_TOOL_USE_ID"),
	nonblank(Instinct, "INSTINCT_OUTER_TOOL_USE_STARTED_AT"),
	nonblank(Instinct, "INSTINCT_OUTER_TOOL_USE_TIMEOUT_SECONDS"),
	nonblank(Today, "TODAY_ENV"),
	nonblank(GeminiTasks, "GEMINI_WORKSPACE_DIR"),

	// ── google jules runs as `swebot` with HOME=/home/jules ──
	all(Jules,
		exact(Jules, "USER", "swebot"),
		exact(Jules, "HOME", "/home/jules"),
	),

	// ── zed ACP terminals disable pagers with PAGER="" and GIT_PAGER="cat";
	// checked after all CLIs because external ACP agents launched by Zed also
	// receive these vars ──
	all(Zed,
		exact(Zed, "TERM_PROGRAM", "zed"),
		exact(Zed, "PAGER", ""),
		exact(Zed, "GIT_PAGER", "cat"),
	),
	all(Zed,
		exact(Zed, "ZED_TERM", "true"),
		exact(Zed, "PAGER", ""),
		exact(Zed, "GIT_PAGER", "cat"),
	),
}

// modelSource declares where an agent publishes the LLM selected for the
// current conversation. Sources are looked up only after an agent has been
// identified, so an env var set by an unrelated tool can never leak a model
// into another agent's Detection.
//
// Extending support for a new platform is a one-line append to modelSources:
//
//	{agent: SomeAgent, env: "SOME_AGENT_MODEL_ID"},
//
// Multiple sources may be listed for the same agent; the first present,
// non-blank value wins, which allows a forward-compatible chain when a tool
// renames its variable across versions.
type modelSource struct {
	agent Agent
	env   string
}

var modelSources = []modelSource{
	// ── codebuddy: also inherited by workbuddy, which embeds CodeBuddy Lite ──
	{agent: CodeBuddy, env: "CODEBUDDY_CURRENT_MODEL_ID"},
	{agent: WorkBuddy, env: "CODEBUDDY_CURRENT_MODEL_ID"},
}

// modelSourcesByAgent indexes modelSources by agent while preserving order. It
// is built once at init so modelFor allocates nothing per call.
var modelSourcesByAgent = func() map[Agent][]string {
	out := make(map[Agent][]string, len(modelSources))
	for _, src := range modelSources {
		out[src.agent] = append(out[src.agent], src.env)
	}
	return out
}()

// modelFor returns the first non-blank model variable declared for agent,
// trimmed. It returns "" when the agent has no source or nothing is set.
func modelFor(agent Agent, get envGetter) string {
	for _, env := range modelSourcesByAgent[agent] {
		if v, ok := get(env); ok {
			if v = strings.TrimSpace(v); v != "" {
				return v
			}
		}
	}
	return ""
}
