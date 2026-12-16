package agents

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Harness output directories (repo-relative).
const (
	ClaudeDir      = ".claude/agents"
	OpenCodeDir    = ".opencode/agents"
	CodexDir       = ".codex/agents"
	AntigravityDir = ".agents/plugins/orc/agents"
)

// Permission actions that make an agent read-only.
func isReadOnly(perms []Permission) bool {
	for _, p := range perms {
		if p.Action == "edit" && p.Resource == "*" && p.Effect == "deny" {
			return true
		}
	}
	return false
}

// codexSandbox derives the Codex sandbox mode: a read-only agent must not write.
func codexSandbox(a *Agent) string {
	if isReadOnly(a.Permissions) {
		return "read-only"
	}
	return "workspace-write"
}

// Outputs returns the four generated files for an agent, keyed by repo-relative
// path. Rendering is deterministic.
func Outputs(a *Agent) (map[string]string, error) {
	oc, err := renderOpenCode(a)
	if err != nil {
		return nil, err
	}
	cl, err := renderClaude(a)
	if err != nil {
		return nil, err
	}
	cx, err := renderCodex(a)
	if err != nil {
		return nil, err
	}
	ag, err := renderAntigravity(a)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		filepath.ToSlash(filepath.Join(OpenCodeDir, a.Name+".md")):    oc,
		filepath.ToSlash(filepath.Join(ClaudeDir, a.Name+".md")):      cl,
		filepath.ToSlash(filepath.Join(CodexDir, a.Name+".toml")):     cx,
		filepath.ToSlash(filepath.Join(AntigravityDir, a.Name+".md")): ag,
	}, nil
}

type openCodeFrontmatter struct {
	Description string       `yaml:"description"`
	Mode        string       `yaml:"mode,omitempty"`
	Model       string       `yaml:"model,omitempty"`
	Steps       int          `yaml:"steps,omitempty"`
	Color       string       `yaml:"color,omitempty"`
	Permissions []Permission `yaml:"permissions,omitempty"`
}

func renderOpenCode(a *Agent) (string, error) {
	// OpenCode selects subagents by description alone; keep it a single line.
	fm := openCodeFrontmatter{
		Description: NormalizeDescription(a.Description),
		Mode:        modeOrDefault(a.Mode),
		Model:       a.Model,
		Steps:       a.Steps,
		Color:       a.Color,
		Permissions: a.Permissions,
	}
	y, err := marshalFrontmatter(fm)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(header, a.Source))
	b.WriteString("---\n")
	b.WriteString(y)
	b.WriteString("---\n\n")
	b.WriteString(a.Body)
	return b.String(), nil
}

type claudeFrontmatter struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Tools       []string `yaml:"tools,omitempty"`
	Model       string   `yaml:"model,omitempty"`
	Color       string   `yaml:"color,omitempty"`
}

func renderClaude(a *Agent) (string, error) {
	fm := claudeFrontmatter{
		Name:        a.Name,
		Description: claudeDescription(a),
		Tools:       a.Tools,
		Model:       a.ClaudeModel,
		Color:       a.Color,
	}
	y, err := marshalFrontmatter(fm)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(header, a.Source))
	b.WriteString("---\n")
	b.WriteString(y)
	b.WriteString("---\n\n")
	b.WriteString(a.Body)
	return b.String(), nil
}

// claudeDescription is the short description with `<example>` blocks appended,
// which is the Claude Code convention for teaching the model when to trigger.
func claudeDescription(a *Agent) string {
	desc := NormalizeDescription(a.Description)
	if len(a.Examples) == 0 {
		return desc
	}
	var b strings.Builder
	b.WriteString(desc)
	b.WriteString("\n")
	for _, ex := range a.Examples {
		b.WriteString("\n<example>\n")
		if ex.Context != "" {
			b.WriteString("Context: " + strings.TrimSpace(ex.Context) + "\n")
		}
		if ex.User != "" {
			b.WriteString("user: " + quoteExample(ex.User) + "\n")
		}
		if ex.Assistant != "" {
			b.WriteString("assistant: " + quoteExample(ex.Assistant) + "\n")
		}
		if ex.Commentary != "" {
			b.WriteString("<commentary>\n" + strings.TrimSpace(ex.Commentary) + "\n</commentary>\n")
		}
		b.WriteString("</example>\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func renderCodex(a *Agent) (string, error) {
	if strings.Contains(a.Body, "'''") {
		return "", fmt.Errorf("%s: body contains ''' which cannot be embedded in a TOML literal string", a.Source)
	}
	desc := NormalizeDescription(a.Description)
	var b strings.Builder
	b.WriteString(fmt.Sprintf(header, a.Source))
	b.WriteString("name = " + tomlString(a.Name) + "\n")
	b.WriteString("description = " + tomlString(desc) + "\n")
	b.WriteString("sandbox_mode = " + tomlString(codexSandbox(a)) + "\n")
	if a.CodexModel != "" {
		b.WriteString("model = " + tomlString(a.CodexModel) + "\n")
	}
	b.WriteString("developer_instructions = '''\n")
	b.WriteString(a.Body)
	b.WriteString("'''\n")
	return b.String(), nil
}

type antigravityFrontmatter struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Subagent    bool     `yaml:"subagent"`
	MainAgent   bool     `yaml:"mainAgent"`
	Tools       []string `yaml:"tools"`
}

var antigravityToolOrder = []string{
	"read_file",
	"edit_file",
	"write_file",
	"run_command",
	"manage_task",
	"search_web",
}

func antigravityTools(a *Agent) []string {
	readOnly := isReadOnly(a.Permissions)
	if len(a.Tools) == 0 {
		if readOnly {
			return []string{"read_file", "run_command", "manage_task", "search_web"}
		}
		return append([]string(nil), antigravityToolOrder...)
	}
	allowed := map[string]bool{}
	for _, t := range a.Tools {
		switch t {
		case "Read", "Glob", "Grep":
			allowed["read_file"] = true
		case "Edit", "MultiEdit":
			if !readOnly {
				allowed["edit_file"] = true
			}
		case "Write":
			if !readOnly {
				allowed["write_file"] = true
			}
		case "Bash":
			allowed["run_command"] = true
			allowed["manage_task"] = true
		case "WebSearch", "WebFetch":
			allowed["search_web"] = true
		}
	}
	var out []string
	for _, name := range antigravityToolOrder {
		if allowed[name] {
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return []string{"read_file"}
	}
	return out
}

func renderAntigravity(a *Agent) (string, error) {
	fm := antigravityFrontmatter{
		Name:        a.Name,
		Description: NormalizeDescription(a.Description),
		Subagent:    true,
		MainAgent:   false,
		Tools:       antigravityTools(a),
	}
	y, err := marshalFrontmatter(fm)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString(y)
	b.WriteString("---\n\n")
	b.WriteString(fmt.Sprintf("<!-- GENERATED from %s — edit that file and run `make sync:agents`; do not edit this file. -->\n\n", a.Source))
	b.WriteString(a.Body)
	return b.String(), nil
}

// tomlString renders a TOML basic string.
func tomlString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

func modeOrDefault(m string) string {
	if m == "" {
		return "subagent"
	}
	return m
}

// quoteExample renders an example utterance the way Claude Code's own examples
// do: wrapped in double quotes.
func quoteExample(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, `"`) {
		return s
	}
	return `"` + s + `"`
}
