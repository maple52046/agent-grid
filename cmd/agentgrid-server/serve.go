package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/argonhash"
	"github.com/maple52046/agent-grid/internal/adapter/httpapi"
	"github.com/maple52046/agent-grid/internal/adapter/memstate"
	"github.com/maple52046/agent-grid/internal/adapter/secret"
	"github.com/maple52046/agent-grid/internal/adapter/sqlite"
	"github.com/maple52046/agent-grid/internal/adapter/watermillbus"
	"github.com/maple52046/agent-grid/internal/app/accounts"
	"github.com/maple52046/agent-grid/internal/app/channels"
	"github.com/maple52046/agent-grid/internal/app/messaging"
	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

type serveFlags struct {
	listenAddr    *string
	dbPath        *string
	tlsCert       *string
	tlsKey        *string
	secureCookies *bool
	logLevel      *string
	sessionTTL    *time.Duration
	allowSignup   *bool
	limitFlags    struct {
		concurrency, pending, maxRequest, maxResult, resultBudget *int
		timeout, maxTimeout, longPoll, heartbeat, offline, retain *time.Duration
	}
}

func newServeFlags(fs *flagSet) *serveFlags {
	d := message.DefaultLimits()
	f := &serveFlags{
		listenAddr:    fs.String("listen_addr", ":8080", "address to listen on"),
		dbPath:        fs.String("db_path", "agentgrid.db", "SQLite database file"),
		tlsCert:       fs.String("tls_cert_file", "", "TLS certificate (PEM); with tls_key_file, serve HTTPS"),
		tlsKey:        fs.String("tls_key_file", "", "TLS private key (PEM)"),
		secureCookies: fs.Bool("secure_cookies", false, "mark session cookies Secure (set behind an HTTPS proxy)"),
		logLevel:      fs.String("log_level", "info", "debug, info, warn, or error"),
		sessionTTL:    fs.Duration("session_ttl", accounts.DefaultConfig().SessionTTL, "dashboard session lifetime"),
		allowSignup:   fs.Bool("allow_signup", false, "default for self sign-up; an admin's choice in the dashboard overrides it"),
	}
	lf := &f.limitFlags
	lf.concurrency = fs.Int("concurrency_per_agent", d.ConcurrencyPerAgent, "messages an agent runs at once")
	lf.pending = fs.Int("pending_per_agent", d.PendingPerAgent, "queued messages an agent's inbox holds")
	lf.timeout = fs.Duration("message_timeout", d.DefaultTimeout, "default message timeout")
	lf.maxTimeout = fs.Duration("max_message_timeout", d.MaxTimeout, "largest message timeout a sender may request")
	lf.longPoll = fs.Duration("long_poll", d.LongPoll, "longest a long poll waits")
	lf.heartbeat = fs.Duration("heartbeat_interval", d.Heartbeat, "client heartbeat interval")
	lf.offline = fs.Duration("offline_after", d.OfflineAfter, "time without heartbeat after which an agent is offline")
	lf.maxRequest = fs.Int("max_request_bytes", d.MaxRequestBytes, "largest send request")
	lf.maxResult = fs.Int("max_result_bytes", d.MaxResultBytes, "largest reply")
	lf.retain = fs.Duration("result_retention", d.ResultRetention, "how long finished messages stay queryable")
	lf.resultBudget = fs.Int("result_budget_bytes", d.ResultBudgetBytes, "memory finished messages may hold")
	return f
}

func (f *serveFlags) resolve() (message.Limits, error) {
	lf := f.limitFlags
	l := message.Limits{
		ConcurrencyPerAgent: *lf.concurrency,
		PendingPerAgent:     *lf.pending,
		DefaultTimeout:      *lf.timeout,
		MaxTimeout:          *lf.maxTimeout,
		LongPoll:            *lf.longPoll,
		Heartbeat:           *lf.heartbeat,
		OfflineAfter:        *lf.offline,
		MaxRequestBytes:     *lf.maxRequest,
		MaxResultBytes:      *lf.maxResult,
		ResultRetention:     *lf.retain,
		ResultBudgetBytes:   *lf.resultBudget,
	}
	switch {
	case l.ConcurrencyPerAgent < 1:
		return l, errors.New("concurrency_per_agent must be at least 1")
	case l.PendingPerAgent < 0:
		return l, errors.New("pending_per_agent must not be negative")
	case l.DefaultTimeout <= 0 || l.DefaultTimeout > l.MaxTimeout:
		return l, errors.New("message_timeout must be positive and at most max_message_timeout")
	case l.LongPoll < time.Second || l.Heartbeat < time.Second:
		return l, errors.New("long_poll and heartbeat_interval must be at least 1s")
	case l.OfflineAfter <= l.Heartbeat:
		return l, errors.New("offline_after must exceed heartbeat_interval")
	}
	return l, nil
}

func newLogger(level string) (*slog.Logger, error) {
	var lv slog.Level
	if err := lv.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("log_level: %w", err)
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lv})), nil
}

// services is the composed application.
type services struct {
	db        *sqlite.DB
	bus       *watermillbus.Bus
	accounts  *accounts.Service
	registry  *registry.Service
	channels  *channels.Service
	messaging *messaging.Service
}

func compose(ctx context.Context, dbPath string, limits message.Limits, accCfg accounts.Config, log *slog.Logger) (*services, error) {
	db, err := sqlite.Open(ctx, dbPath, true)
	if err != nil {
		return nil, err
	}
	bus, err := watermillbus.New(log)
	if err != nil {
		_ = db.Close() // the bus error is the one worth reporting
		return nil, err
	}
	now := time.Now
	acc := accounts.NewService(db, memstate.NewPairings(), argonhash.New(argonhash.DefaultParams()), secret.Source{}, now, accCfg)
	reg := registry.NewService(db, memstate.NewPresence(), secret.NewID, now, limits.OfflineAfter)
	ch := channels.NewService(db, reg, secret.NewID, now)
	msg := messaging.NewService(memstate.NewMessages(), bus, reg, ch, limits, secret.NewID, now)
	return &services{db: db, bus: bus, accounts: acc, registry: reg, channels: ch, messaging: msg}, nil
}

func (s *services) close() {
	_ = s.bus.Close() // shutting down; nothing waits on the bus any more
	_ = s.db.Close()  // shutting down; SQLite has already committed every write
}

func serve(ctx context.Context, args []string) error {
	fs := newFlagSet("serve")
	f := newServeFlags(fs)
	if err := fs.parse(args); err != nil {
		return err
	}
	limits, err := f.resolve()
	if err != nil {
		return err
	}
	log, err := newLogger(*f.logLevel)
	if err != nil {
		return err
	}
	if (*f.tlsCert == "") != (*f.tlsKey == "") {
		return errors.New("tls_cert_file and tls_key_file must be set together")
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	accCfg := accounts.DefaultConfig()
	accCfg.SessionTTL = *f.sessionTTL
	accCfg.AllowSignup = *f.allowSignup
	svc, err := compose(ctx, *f.dbPath, limits, accCfg, log)
	if err != nil {
		return err
	}
	defer svc.close()
	if err := logSignupPolicy(ctx, svc.accounts, log); err != nil {
		return err
	}

	handler := httpapi.New(httpapi.Config{
		Accounts:      svc.accounts,
		Registry:      svc.registry,
		Channels:      svc.channels,
		Messaging:     svc.messaging,
		Ready:         svc.db.Ping,
		MCP:           newMCPHandler(svc, version, log),
		Dashboard:     dashboardFS(log),
		Version:       version,
		SecureCookies: *f.secureCookies,
		SessionTTL:    *f.sessionTTL,
		Log:           log,
		Now:           time.Now,
	})
	srv := &http.Server{
		Addr:              *f.listenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		// Long polls and waits are capped at the long-poll limit; the write
		// timeout leaves room for the response after the longest wait.
		WriteTimeout: limits.LongPoll + 45*time.Second,
		IdleTimeout:  120 * time.Second,
		ErrorLog:     slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	go sweep(ctx, svc, log)

	ln, err := net.Listen("tcp", *f.listenAddr)
	if err != nil {
		return err
	}
	tlsOn := *f.tlsCert != ""
	if !tlsOn && !loopback(ln.Addr()) {
		log.Warn("serving plain HTTP: passwords and credentials cross the network unencrypted; use only on trusted networks or behind TLS")
	}
	log.Info("agentgrid-server listening", "addr", ln.Addr().String(), "tls", tlsOn, "version", version, "db", *f.dbPath)

	errc := make(chan error, 1)
	go func() {
		if tlsOn {
			errc <- srv.ServeTLS(ln, *f.tlsCert, *f.tlsKey)
		} else {
			errc <- srv.Serve(ln)
		}
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// logSignupPolicy records whether self sign-up is open and who decided, since
// an admin's choice in the dashboard outlasts the --allow_signup flag.
func logSignupPolicy(ctx context.Context, acc *accounts.Service, log *slog.Logger) error {
	pol, err := acc.SignupPolicy(ctx)
	if err != nil {
		return err
	}
	source := "deployment default (--allow_signup)"
	if pol.Overridden {
		source = "set by admin " + pol.UpdatedBy + " in the dashboard"
	}
	log.Info("self sign-up", "enabled", pol.Enabled, "source", source)
	if pol.Enabled {
		log.Warn("self sign-up is open: anyone who reaches the server can create an account, and new users' agents join the general channel")
	}
	return nil
}

func loopback(addr net.Addr) bool {
	tcp, ok := addr.(*net.TCPAddr)
	return ok && tcp.IP.IsLoopback()
}

// sweep runs the periodic message sweeper and session cleanup until ctx ends.
func sweep(ctx context.Context, svc *services, log *slog.Logger) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	lastCleanup := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			svc.messaging.Sweep()
			if now.Sub(lastCleanup) > 10*time.Minute {
				lastCleanup = now
				if err := svc.db.DeleteExpiredSessions(ctx, now); err != nil {
					log.Warn("delete expired sessions", "error", err)
				}
			}
		}
	}
}

// hostPort is used by healthcheck to turn a listen address into a URL.
func hostPort(listen string) string {
	if strings.HasPrefix(listen, ":") {
		return "127.0.0.1" + listen
	}
	return listen
}
