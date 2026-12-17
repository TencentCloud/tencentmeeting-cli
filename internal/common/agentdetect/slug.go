package agentdetect

// Agent is a canonical agent slug, matching is-ai-agent's `AgentId::as_str()`.
//
// Slugs are stable, URL-safe lowercase identifiers (e.g. "claude-code"), which
// makes them safe to use as grouping keys on the server side.
type Agent string

// String returns the slug itself.
func (a Agent) String() string { return string(a) }

// Canonical agent slugs. The set mirrors is-ai-agent's catalog so that values
// stay comparable across tools.
//
// Some slugs have no dedicated environment marker in rules.go and therefore can
// never be produced by Detect (they are declared only via AI_AGENT upstream,
// which this package deliberately ignores). They are kept here so that adding a
// rule later does not require touching this file.
const (
	Aider           Agent = "aider"
	AmazonQCli      Agent = "amazon-q-cli"
	Amp             Agent = "amp"
	Antigravity     Agent = "antigravity"
	AstrBot         Agent = "astrbot"
	Augment         Agent = "augment"
	Autohand        Agent = "autohand"
	ClaudeCode      Agent = "claude-code"
	ClawCode        Agent = "claw-code"
	Cline           Agent = "cline"
	CodeBuddy       Agent = "codebuddy"
	Codebuff        Agent = "codebuff"
	CodeWhale       Agent = "codewhale"
	Codex           Agent = "codex"
	Cowork          Agent = "cowork"
	Crush           Agent = "crush"
	Cue             Agent = "cue"
	Cursor          Agent = "cursor"
	CursorCli       Agent = "cursor-cli"
	DeepAgents      Agent = "deepagents"
	DeepSeekHarness Agent = "deepseek-harness"
	Devin           Agent = "devin"
	DoubaoWork      Agent = "doubao-work"
	Droid           Agent = "droid"
	Firebender      Agent = "firebender"
	FrontierAgent   Agent = "frontier-agent"
	Fx              Agent = "fx"
	GeminiCli       Agent = "gemini-cli"
	GeminiTasks     Agent = "gemini-tasks"
	GitHubCopilot   Agent = "github-copilot"
	Goose           Agent = "goose"
	GrokBot         Agent = "grok-bot"
	GrokBuild       Agent = "grok-build"
	GrokCli         Agent = "grok-cli"
	Hermes          Agent = "hermes-agent"
	Hi              Agent = "hi"
	IflowCli        Agent = "iflow-cli"
	Instinct        Agent = "instinct"
	IronClaw        Agent = "ironclaw"
	Jcode           Agent = "jcode"
	Jules           Agent = "jules"
	Junie           Agent = "junie"
	KiloCode        Agent = "kilo-code"
	KimiCode        Agent = "kimi-code"
	Kiro            Agent = "kiro"
	LettaCode       Agent = "letta-code"
	Manus           Agent = "manus"
	MiMoCode        Agent = "mimo-code"
	MiniMaxCode     Agent = "minimax-code"
	MistralVibe     Agent = "mistral-vibe"
	Muse            Agent = "muse"
	MuseCode        Agent = "muse-code"
	Nanobot         Agent = "nanobot"
	NanoClaw        Agent = "nanoclaw"
	OhMyPi          Agent = "oh-my-pi"
	OpenClaw        Agent = "openclaw"
	OpenCode        Agent = "opencode"
	OpenHands       Agent = "openhands"
	Pi              Agent = "pi"
	PicoClaw        Agent = "picoclaw"
	PrimeAgent      Agent = "prime-agent"
	QoderCli        Agent = "qoder-cli"
	QwenCode        Agent = "qwen-code"
	QwenWork        Agent = "qwenwork"
	Reasonix        Agent = "reasonix"
	Replit          Agent = "replit"
	RooCode         Agent = "roo-code"
	SandBaseHarness Agent = "sandbase-harness"
	Today           Agent = "today"
	Trae            Agent = "trae"
	V0              Agent = "v0"
	VeCli           Agent = "vecli"
	VTCode          Agent = "vtcode"
	Warp            Agent = "warp"
	Windsurf        Agent = "windsurf"
	WorkBuddy       Agent = "workbuddy"
	ZCode           Agent = "zcode"
	Zed             Agent = "zed"
	ZeroClaw        Agent = "zeroclaw"
)

// allAgents holds every canonical slug.
var allAgents = []Agent{
	Aider, AmazonQCli, Amp, Antigravity, AstrBot, Augment, Autohand,
	ClaudeCode, ClawCode, Cline, CodeBuddy, Codebuff, CodeWhale, Codex,
	Cowork, Crush, Cue, Cursor, CursorCli, DeepAgents, DeepSeekHarness,
	Devin, DoubaoWork, Droid, Firebender, FrontierAgent, Fx, GeminiCli,
	GeminiTasks, GitHubCopilot, Goose, GrokBot, GrokBuild, GrokCli, Hermes,
	Hi, IflowCli, Instinct, IronClaw, Jcode, Jules, Junie, KiloCode,
	KimiCode, Kiro, LettaCode, Manus, MiMoCode, MiniMaxCode, MistralVibe,
	Muse, MuseCode, Nanobot, NanoClaw, OhMyPi, OpenClaw, OpenCode,
	OpenHands, Pi, PicoClaw, PrimeAgent, QoderCli, QwenCode, QwenWork,
	Reasonix, Replit, RooCode, SandBaseHarness, Today, Trae, V0, VeCli,
	VTCode, Warp, Windsurf, WorkBuddy, ZCode, Zed, ZeroClaw,
}

// All returns every known slug. Slugs without a dedicated environment marker
// are included but are never produced by Detect.
func All() []Agent {
	out := make([]Agent, len(allAgents))
	copy(out, allAgents)
	return out
}
