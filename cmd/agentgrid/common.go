package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"golang.org/x/term"

	"github.com/maple52046/agent-grid/internal/adapter/localconfig"
	"github.com/maple52046/agent-grid/internal/adapter/serverapi"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
)

// commonFlags are accepted by every command.
type commonFlags struct {
	configDir *string
	json      *bool
}

func newFlags(name string) (*flag.FlagSet, commonFlags) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	return fs, commonFlags{
		configDir: fs.String("config_dir", "", "configuration directory (default $AGENTGRID_CONFIG_DIR or the user config dir)"),
		json:      fs.Bool("json", false, "print machine-readable JSON"),
	}
}

// parse parses flags that may appear before, between, or after positional
// arguments, and returns the positional arguments. Arguments after "--" are
// returned as rest.
func parse(fs *flag.FlagSet, args []string) (positional, rest []string, err error) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			rest = args[i+1:]
			args = args[:i]
			break
		}
	}
	for {
		if err := fs.Parse(args); err != nil {
			return nil, nil, err
		}
		if fs.NArg() == 0 {
			return positional, rest, nil
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func (c commonFlags) dir() (string, error) {
	if *c.configDir != "" {
		return *c.configDir, nil
	}
	return localconfig.Dir()
}

// session is a loaded configuration and a client for its server.
type session struct {
	dir    string
	cfg    localconfig.Config
	client *serverapi.Client
}

func (c commonFlags) load() (*session, error) {
	dir, err := c.dir()
	if err != nil {
		return nil, err
	}
	cfg, err := localconfig.Load(dir)
	if err != nil {
		return nil, err
	}
	if cfg.Credential == "" {
		return nil, localconfig.ErrNotConnected
	}
	hc, err := serverapi.NewHTTPClient(cfg.CAFile)
	if err != nil {
		return nil, err
	}
	cl := serverapi.New(cfg.Server, cfg.Credential, hc)
	cl.Info = clientInfo("")
	return &session{dir: dir, cfg: cfg, client: cl}, nil
}

func (s *session) save() error { return localconfig.Save(s.dir, s.cfg) }

func clientInfo(name string) wire.ClientInfo {
	if name == "" {
		name, _ = os.Hostname() // an empty name falls back to "client" on the server
	}
	return wire.ClientInfo{Name: name, OS: runtime.GOOS, Arch: runtime.GOARCH, Version: version}
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func interactive() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// prompter asks questions on stderr and reads answers from stdin.
type prompter struct{ r *bufio.Reader }

func newPrompter() *prompter { return &prompter{r: bufio.NewReader(os.Stdin)} }

func (p *prompter) ask(label, def string) (string, error) {
	if def != "" {
		fmt.Fprintf(os.Stderr, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(os.Stderr, "%s: ", label)
	}
	line, err := p.r.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def, nil
	}
	return line, nil
}

func readSecret(label string, fromStdin bool) (string, error) {
	if fromStdin || !interactive() {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("read %s: %w", strings.ToLower(label), err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	fmt.Fprintf(os.Stderr, "%s: ", label)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(b), err
}
