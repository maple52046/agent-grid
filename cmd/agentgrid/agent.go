package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/maple52046/agent-grid/internal/adapter/localconfig"
	"github.com/maple52046/agent-grid/internal/adapter/runtime/cmdruntime"
	"github.com/maple52046/agent-grid/internal/adapter/runtime/detect"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
)

func agentCmd(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: agentgrid agent add|list|remove")
	}
	switch args[0] {
	case "add":
		return agentAdd(ctx, args[1:])
	case "list", "ls":
		return agentList(ctx, args[1:])
	case "remove", "rm":
		return agentRemove(ctx, args[1:])
	default:
		return fmt.Errorf("unknown agent command %q; use add, list, or remove", args[0])
	}
}

// agentAdd registers an agent and stores its runtime locally. Without flags
// on a terminal it asks for the details and offers the detected agent CLIs.
func agentAdd(ctx context.Context, args []string) error {
	fs, common := newFlags("agent add")
	name := fs.String("name", "", "agent name (lowercase letters, digits, and dashes)")
	description := fs.String("description", "", "what the agent does")
	preset := fs.String("preset", "", "use a detected agent CLI: claude, codex, or cursor")
	runtimeType := fs.String("runtime", "", "command or http (default: command)")
	endpoint := fs.String("url", "", "endpoint of an http runtime")
	input := fs.String("input", "", "how a command receives the message: stdin or arg ({message} in the command)")
	dir := fs.String("dir", "", "working directory of a command runtime")
	concurrency := fs.Int("concurrency", 0, "messages the agent runs at once (default: the server's limit)")
	noGeneral := fs.Bool("no_general", false, "do not join the general channel")
	_, command, err := parse(fs, args)
	if err != nil {
		return err
	}
	s, err := common.load()
	if err != nil {
		return err
	}
	rt := localconfig.Runtime{Type: *runtimeType, Command: command, Input: *input, Dir: *dir, URL: *endpoint}
	if *preset != "" {
		if rt, err = presetRuntime(*preset); err != nil {
			return err
		}
		rt.Dir = *dir
	}
	if *name == "" || (rt.Type == "" && len(rt.Command) == 0 && rt.URL == "") {
		if !interactive() {
			return errors.New("--name and a runtime (--preset, --url, or -- <command>) are required when not on a terminal")
		}
		if err := askAgent(name, description, &rt); err != nil {
			return err
		}
	}
	if rt.Type == "" {
		rt.Type = "command"
		if rt.URL != "" {
			rt.Type = "http"
		}
	}
	if err := validateRuntime(rt); err != nil {
		return err
	}
	if _, _, dup := s.cfg.AgentByName(*name); dup {
		return fmt.Errorf("agent %s is already configured on this machine; remove it first", *name)
	}
	join := !*noGeneral
	a, err := s.client.RegisterAgent(ctx, wire.RegisterAgentRequest{Name: *name, Description: *description, JoinGeneral: &join})
	if err != nil {
		return err
	}
	s.cfg.Agents = append(s.cfg.Agents, localconfig.Agent{ID: a.ID, Name: a.Name, Description: a.Description, Concurrency: *concurrency, Runtime: rt})
	if err := s.save(); err != nil {
		return fmt.Errorf("agent %s is registered but the local configuration could not be saved: %w", a.Ref, err)
	}
	if *common.json {
		return printJSON(a)
	}
	fmt.Printf("Registered %s (%s).", a.Ref, a.ID)
	if join {
		fmt.Print(" It joined the general channel.")
	}
	fmt.Println("\nRun `agentgrid run` to bring it online.")
	return nil
}

func presetRuntime(name string) (localconfig.Runtime, error) {
	p, ok := detect.ByName(name)
	if !ok {
		return localconfig.Runtime{}, fmt.Errorf("unknown preset %q; use claude, codex, or cursor", name)
	}
	found := detect.Detect(exec.LookPath)
	for _, f := range found {
		if f.Name == p.Name {
			return localconfig.Runtime{Type: "command", Command: f.Command(), Input: f.Input, Preset: f.Name}, nil
		}
	}
	return localconfig.Runtime{}, fmt.Errorf("%s is not installed (looked for %s on PATH)", p.Name, strings.Join(p.Binaries, ", "))
}

func askAgent(name, description *string, rt *localconfig.Runtime) error {
	p := newPrompter()
	var err error
	if *name == "" {
		if *name, err = p.ask("Agent name", ""); err != nil {
			return err
		}
	}
	if *description == "" {
		if *description, err = p.ask("Description", ""); err != nil {
			return err
		}
	}
	if rt.Type != "" || len(rt.Command) > 0 || rt.URL != "" {
		return nil
	}
	found := detect.Detect(exec.LookPath)
	fmt.Fprintln(os.Stderr, "Runtime:")
	for i, f := range found {
		fmt.Fprintf(os.Stderr, "  %d) %s — %s\n", i+1, f.Name, f.Description)
	}
	fmt.Fprintf(os.Stderr, "  %d) a custom command\n  %d) an HTTP endpoint\n", len(found)+1, len(found)+2)
	choice, err := p.ask("Choose", "1")
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(choice)
	switch {
	case err != nil || n < 1 || n > len(found)+2:
		return fmt.Errorf("invalid choice %q", choice)
	case n <= len(found):
		f := found[n-1]
		*rt = localconfig.Runtime{Type: "command", Command: f.Command(), Input: f.Input, Preset: f.Name}
	case n == len(found)+1:
		line, err := p.ask("Command (message on stdin; use {message} to pass it as an argument)", "")
		if err != nil {
			return err
		}
		rt.Type = "command"
		rt.Command = strings.Fields(line)
		if strings.Contains(line, cmdruntime.Placeholder) {
			rt.Input = "arg"
		}
	default:
		u, err := p.ask("Endpoint URL", "http://127.0.0.1:8000/message")
		if err != nil {
			return err
		}
		rt.Type, rt.URL = "http", u
	}
	return nil
}

func validateRuntime(rt localconfig.Runtime) error {
	switch rt.Type {
	case "command":
		if len(rt.Command) == 0 {
			return errors.New("a command runtime needs a command: agentgrid agent add --name N -- <command> [args...]")
		}
		if rt.Input != "" && rt.Input != "stdin" && rt.Input != "arg" {
			return errors.New("--input must be stdin or arg")
		}
		if rt.Input == "arg" && !strings.Contains(strings.Join(rt.Command, " "), cmdruntime.Placeholder) {
			return fmt.Errorf("--input arg needs %s in the command", cmdruntime.Placeholder)
		}
	case "http":
		u, err := url.Parse(rt.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("invalid endpoint URL %q", rt.URL)
		}
	default:
		return fmt.Errorf("unknown runtime %q; use command or http", rt.Type)
	}
	return nil
}

func agentList(ctx context.Context, args []string) error {
	fs, common := newFlags("agent list")
	if _, _, err := parse(fs, args); err != nil {
		return err
	}
	s, err := common.load()
	if err != nil {
		return err
	}
	remote, err := s.client.ListAgents(ctx, url.Values{"mine": {"true"}})
	if err != nil {
		return err
	}
	byID := make(map[string]wire.Agent, len(remote))
	for _, a := range remote {
		byID[a.ID] = a
	}
	type row struct {
		wire.Agent
		Local   bool                 `json:"local"`
		Runtime *localconfig.Runtime `json:"runtime,omitempty"`
	}
	var rows []row
	for _, la := range s.cfg.Agents {
		r := row{Agent: byID[la.ID], Local: true}
		if r.ID == "" {
			r.Agent = wire.Agent{ID: la.ID, Name: la.Name, Ref: s.cfg.Username + "/" + la.Name}
		}
		rt := la.Runtime
		r.Runtime = &rt
		rows = append(rows, r)
		delete(byID, la.ID)
	}
	for _, a := range remote {
		if _, ok := byID[a.ID]; ok {
			rows = append(rows, row{Agent: a})
		}
	}
	if *common.json {
		return printJSON(rows)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "AGENT\tSTATUS\tRUNTIME\tID")
	for _, r := range rows {
		status := "offline"
		if r.Online {
			status = "online"
		}
		runtime := "(other client)"
		if r.Runtime != nil {
			runtime = r.Runtime.Type
			if r.Runtime.Preset != "" {
				runtime += ":" + r.Runtime.Preset
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.Ref, status, runtime, r.ID)
	}
	return w.Flush()
}

func agentRemove(ctx context.Context, args []string) error {
	fs, common := newFlags("agent remove")
	pos, _, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: agentgrid agent remove <name|id>")
	}
	s, err := common.load()
	if err != nil {
		return err
	}
	ref := pos[0]
	local, i, ok := s.cfg.AgentByName(ref)
	if ok {
		ref = local.ID
	} else if !strings.Contains(ref, "/") && !strings.HasPrefix(ref, "ag_") {
		ref = s.cfg.Username + "/" + ref
	}
	if err := s.client.RemoveAgent(ctx, ref); err != nil {
		return err
	}
	if ok {
		s.cfg.Agents = append(s.cfg.Agents[:i], s.cfg.Agents[i+1:]...)
		if err := s.save(); err != nil {
			return err
		}
	}
	if *common.json {
		return printJSON(map[string]string{"removed": ref})
	}
	fmt.Println("Removed", pos[0])
	return nil
}
