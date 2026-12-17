package agentdetect

import (
	"os"
	"strings"
)

// Detection is the result of probing the process environment.
//
// Agent is populated whenever a signal matches and left empty otherwise. Model
// is the LLM selected for the current conversation, read only for agents that
// declare a source in modelSources (see rules.go); it is empty when the agent
// is unknown or publishes no model variable.
type Detection struct {
	Agent Agent  // canonical slug; "" when nothing matched
	Model string // selected LLM; "" when unknown or not published
}

// OK reports whether an agent was identified.
func (d Detection) OK() bool { return d.Agent != "" }

// envGetter looks up an environment variable and reports whether it is present.
//
// It must distinguish "unset" from "set to an empty string": several rules
// (notably Zed's PAGER) match on an explicitly empty value.
type envGetter func(name string) (string, bool)

// predicate reports whether a rule matches for the given environment.
type predicate func(get envGetter) bool

// varSpec describes one environment variable a predicate reads: how it is
// compared, against what, and a sample value that satisfies the comparison.
//
// Specs exist only so tests can synthesise a minimal matching environment for
// every rule. They carry no runtime cost and are never inspected by Detect.
type varSpec struct {
	name   string
	op     varOp
	want   string // literal for exact / trimmedExact / contains
	sample string // value that satisfies op
}

type varOp int

const (
	opNonempty varOp = iota
	opNonblank
	opExact
	opTrimmedExact
	opContains
)

// rule binds a predicate to the agent it identifies.
type rule struct {
	agent Agent
	match predicate
	vars  []varSpec
}

// nonempty matches when the variable is set and not the empty string.
func nonempty(agent Agent, name string) rule {
	return rule{
		agent: agent,
		match: func(get envGetter) bool {
			v, ok := get(name)
			return ok && v != ""
		},
		vars: []varSpec{{name: name, op: opNonempty, sample: "1"}},
	}
}

// nonblank matches when the variable is set and contains at least one
// non-whitespace character. The original value is preserved.
func nonblank(agent Agent, name string) rule {
	return rule{
		agent: agent,
		match: func(get envGetter) bool {
			v, ok := get(name)
			return ok && strings.TrimSpace(v) != ""
		},
		vars: []varSpec{{name: name, op: opNonblank, sample: "1"}},
	}
}

// exact matches when the variable equals want, byte for byte.
func exact(agent Agent, name, want string) rule {
	return rule{
		agent: agent,
		match: func(get envGetter) bool {
			v, ok := get(name)
			return ok && v == want
		},
		vars: []varSpec{{name: name, op: opExact, want: want, sample: want}},
	}
}

// trimmedExact matches when the trimmed variable equals want.
func trimmedExact(agent Agent, name, want string) rule {
	return rule{
		agent: agent,
		match: func(get envGetter) bool {
			v, ok := get(name)
			return ok && strings.TrimSpace(v) == want
		},
		vars: []varSpec{{name: name, op: opTrimmedExact, want: want, sample: want}},
	}
}

// contains matches when the variable is nonempty and contains sub.
func contains(agent Agent, name, sub string) rule {
	return rule{
		agent: agent,
		match: func(get envGetter) bool {
			v, ok := get(name)
			return ok && v != "" && strings.Contains(v, sub)
		},
		vars: []varSpec{{name: name, op: opContains, want: sub, sample: sub}},
	}
}

// all matches when every predicate matches.
func all(agent Agent, rs ...rule) rule {
	out := rule{
		agent: agent,
		match: func(get envGetter) bool {
			for _, r := range rs {
				if !r.match(get) {
					return false
				}
			}
			return true
		},
	}
	for _, r := range rs {
		out.vars = append(out.vars, r.vars...)
	}
	return out
}

// pick returns the first agent whose rule matches, or "" when none does.
func pick(get envGetter) Agent {
	for _, r := range rules {
		if r.match(get) {
			return r.agent
		}
	}
	return ""
}

// detect builds a Detection from the first matching rule and, when that rule
// names an agent with a configured model source, reads the selected model.
func detect(get envGetter) Detection {
	agent := pick(get)
	if agent == "" {
		return Detection{}
	}
	return Detection{Agent: agent, Model: modelFor(agent, get)}
}

// Detect probes the current process environment.
//
// Detection is cooperative attribution only: environment markers are inherited
// by child processes, so a match does not prove that a model initiated this
// command, and no match does not prove a human caller.
func Detect() Detection {
	return detect(os.LookupEnv)
}

// DetectFrom probes an injected environment. It is the test seam for Detect.
func DetectFrom(env map[string]string) Detection {
	return detect(func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	})
}
