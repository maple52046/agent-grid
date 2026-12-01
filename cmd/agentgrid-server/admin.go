package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/maple52046/agent-grid/internal/adapter/argonhash"
	"github.com/maple52046/agent-grid/internal/adapter/memstate"
	"github.com/maple52046/agent-grid/internal/adapter/secret"
	"github.com/maple52046/agent-grid/internal/adapter/sqlite"
	"github.com/maple52046/agent-grid/internal/app/accounts"
	"github.com/maple52046/agent-grid/internal/domain/account"
)

// admin implements "admin create", which runs on the server host with
// direct access to the database, as the proposal requires for the first admin.
func admin(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] != "create" {
		return errors.New("usage: agentgrid-server admin create --username NAME [--password_stdin] [--display_name NAME]")
	}
	fs := newFlagSet("admin create")
	dbPath := fs.String("db_path", "agentgrid.db", "SQLite database file")
	username := fs.FlagSet.String("username", "", "username of the new admin: 2 to 12 letters or digits, stored lowercase; it prefixes the admin's agents and channels and cannot be changed later")
	display := fs.FlagSet.String("display_name", "", "display name")
	fromStdin := fs.FlagSet.Bool("password_stdin", false, "read the password from standard input instead of prompting")
	if err := fs.parse(args[1:]); err != nil {
		return err
	}
	if *username == "" {
		return errors.New("--username is required")
	}
	password, err := readPassword(*fromStdin)
	if err != nil {
		return err
	}
	db, err := sqlite.Open(ctx, *dbPath, true)
	if err != nil {
		return err
	}
	svc := accounts.NewService(db, memstate.NewPairings(), argonhash.New(argonhash.DefaultParams()), secret.Source{}, time.Now, accounts.DefaultConfig())
	u, err := svc.ProvisionUser(ctx, accounts.NewUser{Username: *username, Password: password, DisplayName: *display, Role: account.RoleAdmin})
	if err != nil {
		_ = db.Close() // the provisioning error is the one worth reporting
		return err
	}
	if err := db.Close(); err != nil {
		return err
	}
	fmt.Printf("created admin %s (%s)\n", u.Username, u.ID)
	return nil
}

func readPassword(fromStdin bool) (string, error) {
	if fromStdin || !term.IsTerminal(int(os.Stdin.Fd())) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("read password: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	fmt.Fprint(os.Stderr, "Password: ")
	first, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, "Repeat password: ")
	second, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if string(first) != string(second) {
		return "", errors.New("passwords do not match")
	}
	return string(first), nil
}

func migrate(ctx context.Context, args []string) error {
	fs := newFlagSet("migrate")
	dbPath := fs.String("db_path", "agentgrid.db", "SQLite database file")
	if err := fs.parse(args); err != nil {
		return err
	}
	db, err := sqlite.Open(ctx, *dbPath, true)
	if err != nil {
		return err
	}
	fmt.Println("migrations applied to", *dbPath)
	return db.Close()
}

func backup(ctx context.Context, args []string) error {
	fs := newFlagSet("backup")
	dbPath := fs.String("db_path", "agentgrid.db", "SQLite database file")
	out := fs.FlagSet.String("out", "", "file to write the snapshot to")
	if err := fs.parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("--out is required")
	}
	db, err := sqlite.Open(ctx, *dbPath, false)
	if err != nil {
		return err
	}
	if err := db.Backup(ctx, *out); err != nil {
		_ = db.Close() // the backup error is the one worth reporting
		return err
	}
	if err := db.Close(); err != nil {
		return err
	}
	fmt.Println("wrote", *out)
	return nil
}

// healthcheck probes /healthz; container images without a shell use it as
// their health command.
func healthcheck(ctx context.Context, args []string) error {
	fs := newFlagSet("healthcheck")
	listen := fs.String("listen_addr", ":8080", "address the server listens on")
	url := fs.FlagSet.String("url", "", "health URL (default: derived from listen_addr)")
	if err := fs.parse(args); err != nil {
		return err
	}
	target := *url
	if target == "" {
		scheme := "http"
		if envString("tls_cert_file", "") != "" {
			scheme = "https"
		}
		target = scheme + "://" + hostPort(*listen) + "/healthz"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned %s", target, resp.Status)
	}
	return nil
}
