// Package httpapi serves the AgentGrid HTTP API: dashboard and account
// routes, agent and channel management, messaging, and the client protocol
// (session, heartbeat, long-poll inbox, reply). It also mounts the MCP
// endpoint and the embedded dashboard.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/accounts"
	"github.com/maple52046/agent-grid/internal/app/channels"
	"github.com/maple52046/agent-grid/internal/app/messaging"
	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// SessionCookie is the name of the dashboard session cookie.
const SessionCookie = "agentgrid_session"

// Config wires the API to the use cases.
type Config struct {
	Accounts  *accounts.Service
	Registry  *registry.Service
	Channels  *channels.Service
	Messaging *messaging.Service
	// Ready reports whether the server can serve requests (database reachable).
	Ready func(ctx context.Context) error
	// MCP, when set, is mounted at /mcp.
	MCP http.Handler
	// Dashboard, when set, holds the built dashboard served at /.
	Dashboard fs.FS
	Version   string
	// SecureCookies marks the session cookie Secure; set it when clients reach
	// the server over HTTPS, directly or through a proxy.
	SecureCookies bool
	SessionTTL    time.Duration
	Log           *slog.Logger
	Now           func() time.Time
}

// Server is the HTTP API.
type Server struct {
	cfg    Config
	login  *limiter
	pair   *limiter
	signup *limiter
	handle http.Handler
}

// New returns a Server.
func New(cfg Config) *Server {
	s := &Server{
		cfg:    cfg,
		login:  newLimiter(10, time.Minute, cfg.Now),
		pair:   newLimiter(30, time.Minute, cfg.Now),
		signup: newLimiter(5, time.Hour, cfg.Now),
	}
	mux := http.NewServeMux()
	s.routes(mux)
	// CrossOriginProtection rejects cross-site browser requests that change
	// state, which is what CSRF on the session cookie needs; requests without
	// browser headers (the CLI, MCP clients) pass.
	s.handle = http.NewCrossOriginProtection().Handler(mux)
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handle.ServeHTTP(w, r) }

func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { writeText(w, http.StatusOK, "ok\n") })
	mux.HandleFunc("GET /readyz", s.readyz)
	mux.HandleFunc("GET /api/v1/server-info", s.serverInfo)

	mux.HandleFunc("POST /api/v1/auth/login", s.loginHandler)
	mux.HandleFunc("POST /api/v1/auth/signup", s.signupHandler)
	mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	mux.HandleFunc("GET /api/v1/auth/me", s.me)
	mux.HandleFunc("PATCH /api/v1/me", s.updateProfile)
	mux.HandleFunc("PUT /api/v1/me/password", s.changePassword)
	mux.HandleFunc("DELETE /api/v1/me/password-suggestion", s.dismissPasswordSuggestion)

	mux.HandleFunc("GET /api/v1/settings/signup", s.signupSettings)
	mux.HandleFunc("PUT /api/v1/settings/signup", s.setSignup)
	mux.HandleFunc("DELETE /api/v1/settings/signup", s.resetSignup)

	mux.HandleFunc("GET /api/v1/users", s.listUsers)
	mux.HandleFunc("POST /api/v1/users", s.createUser)
	mux.HandleFunc("PATCH /api/v1/users/{id}", s.updateUser)
	mux.HandleFunc("POST /api/v1/users/{id}/password", s.resetPassword)

	mux.HandleFunc("POST /api/v1/pairings", s.startPairing)
	mux.HandleFunc("POST /api/v1/pairings/{id}/poll", s.pollPairing)
	mux.HandleFunc("GET /api/v1/pairings/{code}", s.pendingPairing)
	mux.HandleFunc("POST /api/v1/pairings/decide", s.decidePairing)
	mux.HandleFunc("POST /api/v1/pairing-tokens", s.createPairingToken)
	mux.HandleFunc("POST /api/v1/clients", s.exchange)
	mux.HandleFunc("GET /api/v1/clients", s.listClients)
	mux.HandleFunc("DELETE /api/v1/clients/{id}", s.revokeClient)

	mux.HandleFunc("POST /api/v1/agents", s.registerAgent)
	mux.HandleFunc("GET /api/v1/agents", s.listAgents)
	mux.HandleFunc("GET /api/v1/agents/{ref}", s.getAgent)
	mux.HandleFunc("PATCH /api/v1/agents/{ref}", s.updateAgent)
	mux.HandleFunc("DELETE /api/v1/agents/{ref}", s.removeAgent)

	mux.HandleFunc("GET /api/v1/channels", s.listChannels)
	mux.HandleFunc("POST /api/v1/channels", s.createChannel)
	mux.HandleFunc("GET /api/v1/channels/{ref}", s.getChannel)
	mux.HandleFunc("PATCH /api/v1/channels/{ref}", s.updateChannel)
	mux.HandleFunc("DELETE /api/v1/channels/{ref}", s.deleteChannel)
	mux.HandleFunc("GET /api/v1/channels/{ref}/members", s.listMembers)
	mux.HandleFunc("POST /api/v1/channels/{ref}/members", s.addMember)
	mux.HandleFunc("DELETE /api/v1/channels/{ref}/members/{agent}", s.removeMember)
	mux.HandleFunc("GET /api/v1/invitations", s.listInvitations)
	mux.HandleFunc("POST /api/v1/invitations/{id}/accept", s.decideInvitation(true))
	mux.HandleFunc("POST /api/v1/invitations/{id}/decline", s.decideInvitation(false))

	mux.HandleFunc("POST /api/v1/messages", s.sendMessage)
	mux.HandleFunc("GET /api/v1/messages/{id}", s.getMessage)

	mux.HandleFunc("POST /api/v1/client/sessions", s.startSession)
	mux.HandleFunc("POST /api/v1/client/heartbeat", s.heartbeat)
	mux.HandleFunc("POST /api/v1/client/disconnect", s.disconnect)
	mux.HandleFunc("GET /api/v1/client/inbox", s.inbox)
	mux.HandleFunc("POST /api/v1/client/messages/{id}/start", s.startMessage)
	mux.HandleFunc("POST /api/v1/client/messages/{id}/reply", s.replyMessage)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeErr(w, nil, problem.New(problem.KindNotFound, "no_route", "no such API route"))
	})
	if s.cfg.MCP != nil {
		mux.Handle("/mcp", s.cfg.MCP)
	}
	mux.Handle("/", s.dashboard())
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Ready != nil {
		if err := s.cfg.Ready(r.Context()); err != nil {
			s.cfg.Log.Warn("not ready", "error", err)
			writeText(w, http.StatusServiceUnavailable, "not ready\n")
			return
		}
	}
	writeText(w, http.StatusOK, "ready\n")
}

func (s *Server) serverInfo(w http.ResponseWriter, r *http.Request) {
	pol, err := s.cfg.Accounts.SignupPolicy(r.Context())
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, wire.ServerInfo{Version: s.cfg.Version, Time: s.cfg.Now().UTC(), Limits: limitsWire(s.cfg.Messaging.Limits()), SignupEnabled: pol.Enabled})
}

// authenticate returns the request's principal from a client credential
// (Authorization: Bearer) or a dashboard session cookie.
func (s *Server) authenticate(r *http.Request) (account.Principal, error) {
	if h := r.Header.Get("Authorization"); h != "" {
		scheme, token, ok := strings.Cut(h, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			return account.Principal{}, problem.Unauthenticated("malformed Authorization header")
		}
		return s.cfg.Accounts.AuthenticateClient(r.Context(), strings.TrimSpace(token))
	}
	if c, err := r.Cookie(SessionCookie); err == nil && c.Value != "" {
		return s.cfg.Accounts.AuthenticateSession(r.Context(), c.Value)
	}
	return account.Principal{}, problem.Unauthenticated("sign in or present a client credential")
}

// auth authenticates the request or writes the error and returns false.
func (s *Server) auth(w http.ResponseWriter, r *http.Request) (account.Principal, bool) {
	p, err := s.authenticate(r)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return account.Principal{}, false
	}
	return p, true
}

// sessionAuth is auth restricted to dashboard sessions: user and credential
// management is not available to client credentials.
func (s *Server) sessionAuth(w http.ResponseWriter, r *http.Request) (account.Principal, bool) {
	p, ok := s.auth(w, r)
	if ok && p.ClientID != "" {
		writeErr(w, s.cfg.Log, problem.Forbidden("this action requires a dashboard session"))
		return account.Principal{}, false
	}
	return p, ok
}

// clientAuth is auth restricted to client credentials.
func (s *Server) clientAuth(w http.ResponseWriter, r *http.Request) (account.Principal, bool) {
	p, ok := s.auth(w, r)
	if ok && p.ClientID == "" {
		writeErr(w, s.cfg.Log, problem.Forbidden("this action requires a client credential"))
		return account.Principal{}, false
	}
	return p, ok
}

// defaultBodyLimit bounds request bodies other than message replies.
const defaultBodyLimit = 64 << 10

// decode reads a JSON body of at most limit bytes into v, or writes the
// error and returns false.
func decode(w http.ResponseWriter, r *http.Request, limit int64, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			writeErr(w, nil, problem.New(problem.KindTooLarge, "payload_too_large", "request body exceeds %d bytes", limit))
		case errors.Is(err, io.EOF):
			writeErr(w, nil, problem.Invalid("invalid_json", "request body is empty"))
		default:
			writeErr(w, nil, problem.Invalid("invalid_json", "request body is not valid JSON: %v", err))
		}
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	// The status line is already sent; a failed write means the client left.
	_ = json.NewEncoder(w).Encode(v)
}

func writeText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	// The status line is already sent; a failed write means the client left.
	_, _ = io.WriteString(w, body)
}

// statusOf maps a problem category to an HTTP status.
func statusOf(k problem.Kind) int {
	switch k {
	case problem.KindInvalid:
		return http.StatusBadRequest
	case problem.KindUnauthenticated:
		return http.StatusUnauthorized
	case problem.KindForbidden:
		return http.StatusForbidden
	case problem.KindNotFound:
		return http.StatusNotFound
	case problem.KindConflict, problem.KindUnavailable:
		return http.StatusConflict
	case problem.KindBusy:
		return http.StatusTooManyRequests
	case problem.KindTooLarge:
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}

// writeErr writes err as a JSON error. Errors that are not problems are
// internal: they are logged and their detail is not sent.
func writeErr(w http.ResponseWriter, log *slog.Logger, err error) {
	p, ok := problem.As(err)
	if !ok {
		if log != nil {
			log.Error("internal error", "error", err)
		}
		p = &problem.Error{Kind: "internal", Code: "internal_error", Message: "internal server error"}
	}
	writeJSON(w, statusOf(p.Kind), wire.Error{Error: wire.ErrorBody{Kind: string(p.Kind), Code: p.Code, Message: p.Message}})
}

// clientIP returns the request's remote address without the port, for rate
// limiting.
func clientIP(r *http.Request) string {
	host := r.RemoteAddr
	if i := strings.LastIndexByte(host, ':'); i > 0 {
		host = host[:i]
	}
	return host
}
