package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/localconfig"
	"github.com/maple52046/agent-grid/internal/adapter/serverapi"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
)

// connect pairs this machine with a server. Without flags it shows a pairing
// code that the user approves in the dashboard; --pairing_token (for
// unattended setups) and --username exchange other proofs for the credential.
func connect(ctx context.Context, args []string) error {
	fs, common := newFlags("connect")
	token := fs.String("pairing_token", os.Getenv("AGENTGRID_PAIRING_TOKEN"), "one-time pairing token from the dashboard ($AGENTGRID_PAIRING_TOKEN)")
	tokenFile := fs.String("pairing_token_file", "", "file holding a one-time pairing token")
	username := fs.String("username", "", "sign in with this username instead of a pairing code")
	passwordStdin := fs.Bool("password_stdin", false, "read the password from standard input")
	name := fs.String("name", "", "name of this client (default: the host name)")
	caFile := fs.String("ca_file", "", "PEM file of a private CA that signed the server's certificate")
	force := fs.Bool("force", false, "replace an existing connection; its local agents are forgotten")
	pos, _, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return errors.New("usage: agentgrid connect <server-url> [flags]")
	}
	server := normalizeURL(pos[0])
	dir, err := common.dir()
	if err != nil {
		return err
	}
	old, oldErr := localconfig.Load(dir)
	if oldErr == nil && old.Credential != "" && !*force {
		return fmt.Errorf("already connected to %s as %s; pass --force to replace the connection", old.Server, old.Username)
	}
	if *tokenFile != "" {
		b, err := os.ReadFile(*tokenFile)
		if err != nil {
			return err
		}
		*token = strings.TrimSpace(string(b))
	}
	hc, err := serverapi.NewHTTPClient(*caFile)
	if err != nil {
		return err
	}
	cl := serverapi.New(server, "", hc)
	if _, err := cl.ServerInfo(ctx); err != nil {
		return fmt.Errorf("cannot reach %s: %w", server, err)
	}
	info := clientInfo(*name)
	var cred wire.Credential
	switch {
	case *token != "":
		cred, err = cl.Exchange(ctx, wire.ExchangeRequest{PairingToken: *token, Client: info})
	case *username != "":
		var password string
		if password, err = readSecret("Password", *passwordStdin); err == nil {
			cred, err = cl.Exchange(ctx, wire.ExchangeRequest{Username: *username, Password: password, Client: info})
		}
	default:
		cred, err = pairWithCode(ctx, cl, info)
	}
	if err != nil {
		return err
	}
	cfg := localconfig.Config{Server: server, ClientID: cred.ClientID, Credential: cred.Credential, Username: cred.Username, CAFile: *caFile}
	if oldErr == nil && old.Credential != "" && old.Server == server && old.Username == cred.Username {
		cfg.Agents = moveAgents(ctx, cl, old, cred.Credential)
	}
	if err := localconfig.Save(dir, cfg); err != nil {
		return err
	}
	if cred.PasswordChangeSuggested {
		fmt.Fprintf(os.Stderr, "Your password was set by an admin. Consider changing it at %s/settings.\n", server)
	}
	if *common.json {
		return printJSON(map[string]string{"server": server, "username": cred.Username, "client_id": cred.ClientID, "config_dir": dir})
	}
	fmt.Printf("Connected to %s as %s (client %s).\nNext: agentgrid agent add\n", server, cred.Username, cred.ClientID)
	return nil
}

func pairWithCode(ctx context.Context, cl *serverapi.Client, info wire.ClientInfo) (wire.Credential, error) {
	start, err := cl.StartPairing(ctx, info)
	if err != nil {
		return wire.Credential{}, err
	}
	fmt.Fprintf(os.Stderr, "To connect this machine, sign in to the dashboard and approve code\n\n    %s\n\nat %s%s (expires %s).\nWaiting for approval...\n",
		start.UserCode, cl.BaseURL(), start.VerificationURL, start.ExpiresAt.Local().Format("15:04"))
	interval := time.Duration(start.IntervalSeconds) * time.Second
	if interval <= 0 {
		interval = 3 * time.Second
	}
	for {
		select {
		case <-ctx.Done():
			return wire.Credential{}, ctx.Err()
		case <-time.After(interval):
		}
		res, err := cl.PollPairing(ctx, start.PairingID, start.DeviceSecret)
		if err != nil {
			return wire.Credential{}, err
		}
		switch res.Status {
		case "pending", "approved":
			continue
		case "consumed":
			if res.Credential == nil {
				return wire.Credential{}, errors.New("this pairing was already used; run connect again")
			}
			return *res.Credential, nil
		case "denied":
			return wire.Credential{}, errors.New("the pairing was denied")
		default:
			return wire.Credential{}, fmt.Errorf("the pairing %s; run connect again", res.Status)
		}
	}
}

// moveAgents carries the agents of a replaced connection over to the new
// credential: it revokes the old credential, which nothing else holds, and
// registers each agent again, which moves it to the new client with its
// channels. Agents that cannot move are reported and dropped.
func moveAgents(ctx context.Context, cl *serverapi.Client, old localconfig.Config, credential string) []localconfig.Agent {
	if err := cl.WithCredential(old.Credential).RevokeClient(ctx, old.ClientID); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not revoke the previous credential (%v); revoke it in the dashboard\n", err)
	}
	next := cl.WithCredential(credential)
	var moved []localconfig.Agent
	for _, a := range old.Agents {
		join := true
		reg, err := next.RegisterAgent(ctx, wire.RegisterAgentRequest{Name: a.Name, Description: a.Description, JoinGeneral: &join})
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: agent %s was not moved to the new connection: %v\n", a.Name, err)
			continue
		}
		a.ID = reg.ID
		moved = append(moved, a)
	}
	return moved
}

// normalizeURL defaults the scheme to http and drops a trailing slash.
func normalizeURL(s string) string {
	s = strings.TrimRight(strings.TrimSpace(s), "/")
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	return s
}
