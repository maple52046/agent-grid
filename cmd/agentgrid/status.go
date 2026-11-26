package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"text/tabwriter"
)

// status reports the connection, the server, and the local agents' presence.
func status(ctx context.Context, args []string) error {
	fs, common := newFlags("status")
	if _, _, err := parse(fs, args); err != nil {
		return err
	}
	s, err := common.load()
	if err != nil {
		return err
	}
	info, infoErr := s.client.ServerInfo(ctx)
	_, meErr := s.client.Me(ctx)
	remote, listErr := s.client.ListAgents(ctx, url.Values{"mine": {"true"}})
	online := make(map[string]bool)
	for _, a := range remote {
		online[a.ID] = a.Online
	}
	if *common.json {
		out := map[string]any{"server": s.cfg.Server, "config_dir": s.dir, "client_id": s.cfg.ClientID, "username": s.cfg.Username}
		if infoErr == nil {
			out["server_version"] = info.Version
		} else {
			out["server_error"] = infoErr.Error()
		}
		if meErr != nil {
			out["auth_error"] = meErr.Error()
		}
		agents := []map[string]any{}
		for _, a := range s.cfg.Agents {
			agents = append(agents, map[string]any{"id": a.ID, "ref": s.cfg.Username + "/" + a.Name, "online": online[a.ID]})
		}
		out["agents"] = agents
		return printJSON(out)
	}
	fmt.Printf("Server:     %s", s.cfg.Server)
	if infoErr != nil {
		fmt.Printf(" (unreachable: %v)\n", infoErr)
	} else {
		fmt.Printf(" (version %s)\n", info.Version)
	}
	fmt.Printf("User:       %s\nClient:     %s\nConfig:     %s\n", s.cfg.Username, s.cfg.ClientID, s.dir)
	if meErr != nil {
		fmt.Printf("Credential: rejected (%v); run agentgrid connect --force\n", meErr)
	}
	if listErr != nil {
		fmt.Printf("Agents:     unavailable (%v)\n", listErr)
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "\nAGENT\tSTATUS")
	for _, a := range s.cfg.Agents {
		st := "offline"
		if online[a.ID] {
			st = "online"
		}
		fmt.Fprintf(w, "%s/%s\t%s\n", s.cfg.Username, a.Name, st)
	}
	return w.Flush()
}
