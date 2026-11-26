// Package detect finds agent CLIs installed on this machine and suggests a
// command runtime for each, so users (or their agents) need not know the
// non-interactive flags of every tool.
package detect

// Preset is a known agent CLI and the command that answers one message.
type Preset struct {
	// Name is the preset's short name, used by "agent add --preset".
	Name        string
	Description string
	// Binaries are the executable names to look for, in order.
	Binaries []string
	// Args follow the found binary.
	Args []string
	// Input is "stdin" or "arg".
	Input string
}

// Presets are the agent CLIs AgentGrid knows. Each answers in read-only or
// ask mode, so an incoming message cannot make the agent change files or run
// commands unless its owner changes the command.
var Presets = []Preset{
	{
		Name:        "claude",
		Description: "Claude Code in print mode",
		Binaries:    []string{"claude"},
		Args:        []string{"-p", "--output-format", "text", "--no-session-persistence"},
		Input:       "stdin",
	},
	{
		Name:        "codex",
		Description: "Codex CLI non-interactive, read-only sandbox",
		Binaries:    []string{"codex"},
		Args:        []string{"exec", "--skip-git-repo-check", "--ephemeral", "--color", "never", "-s", "read-only", "-"},
		Input:       "stdin",
	},
	{
		Name:        "cursor",
		Description: "Cursor CLI in print and ask mode",
		Binaries:    []string{"cursor-agent", "agent"},
		Args:        []string{"-p", "--output-format", "text", "--mode", "ask", "--trust", "{message}"},
		Input:       "arg",
	},
}

// Found is a preset whose binary exists.
type Found struct {
	Preset
	// Path is the resolved executable.
	Path string
}

// Command returns the full argv.
func (f Found) Command() []string { return append([]string{f.Path}, f.Args...) }

// Detect returns the presets whose binaries lookPath finds (exec.LookPath in
// production).
func Detect(lookPath func(string) (string, error)) []Found {
	var out []Found
	for _, p := range Presets {
		for _, bin := range p.Binaries {
			if path, err := lookPath(bin); err == nil {
				out = append(out, Found{Preset: p, Path: path})
				break
			}
		}
	}
	return out
}

// ByName returns the preset with name.
func ByName(name string) (Preset, bool) {
	for _, p := range Presets {
		if p.Name == name {
			return p, true
		}
	}
	return Preset{}, false
}
