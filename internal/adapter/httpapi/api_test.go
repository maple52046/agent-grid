package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/argonhash"
	"github.com/maple52046/agent-grid/internal/adapter/httpapi"
	"github.com/maple52046/agent-grid/internal/adapter/mcptools"
	"github.com/maple52046/agent-grid/internal/adapter/memstate"
	"github.com/maple52046/agent-grid/internal/adapter/secret"
	"github.com/maple52046/agent-grid/internal/adapter/serverapi"
	"github.com/maple52046/agent-grid/internal/adapter/sqlite"
	"github.com/maple52046/agent-grid/internal/adapter/watermillbus"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/accounts"
	"github.com/maple52046/agent-grid/internal/app/channels"
	"github.com/maple52046/agent-grid/internal/app/connector"
	"github.com/maple52046/agent-grid/internal/app/messaging"
	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/message"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

type harness struct {
	t      *testing.T
	srv    *httptest.Server
	db     *sqlite.DB
	hasher *argonhash.Hasher
	acc    *accounts.Service
	reg    *registry.Service
	msg    *messaging.Service
	limits message.Limits
}

// harnessOptions adjust a harness; zero fields keep the defaults.
type harnessOptions struct {
	limits      func(*message.Limits)
	allowSignup bool
	// dbPath names a database file, which lets several harnesses share data
	// as restarts of one server do; empty means a private in-memory database.
	dbPath string
}

func newHarness(t *testing.T, tune func(*message.Limits)) *harness {
	t.Helper()
	return newHarnessWith(t, harnessOptions{limits: tune})
}

func newHarnessWith(t *testing.T, opts harnessOptions) *harness {
	t.Helper()
	limits := message.DefaultLimits()
	if opts.limits != nil {
		opts.limits(&limits)
	}
	dbPath := opts.dbPath
	if dbPath == "" {
		dbPath = ":memory:"
	}
	db, err := sqlite.Open(context.Background(), dbPath, true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus, err := watermillbus.New(log)
	if err != nil {
		t.Fatalf("start bus: %v", err)
	}
	now := time.Now
	// Minimal Argon2 cost keeps the tests fast; the format is unchanged.
	hasher := argonhash.New(argonhash.Params{MemoryKiB: 64, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32})
	accCfg := accounts.DefaultConfig()
	accCfg.AllowSignup = opts.allowSignup
	acc := accounts.NewService(db, memstate.NewPairings(), hasher, secret.Source{}, now, accCfg)
	reg := registry.NewService(db, memstate.NewPresence(), secret.NewID, now, limits.OfflineAfter)
	ch := channels.NewService(db, reg, secret.NewID, now)
	msg := messaging.NewService(memstate.NewMessages(), bus, reg, ch, limits, secret.NewID, now)
	api := httpapi.New(httpapi.Config{
		Accounts: acc, Registry: reg, Channels: ch, Messaging: msg,
		Ready: db.Ping, Version: "test", SessionTTL: time.Hour, Log: log, Now: now,
		MCP: mcptools.NewHandler(acc, &mcptools.ServerBackend{Registry: reg, Channels: ch, Messaging: msg}, "test"),
	})
	srv := httptest.NewServer(api)
	t.Cleanup(func() {
		srv.Close()
		_ = bus.Close()
		_ = db.Close()
	})
	return &harness{t: t, srv: srv, db: db, hasher: hasher, acc: acc, reg: reg, msg: msg, limits: limits}
}

func password(username string) string { return "password-" + username }

func (h *harness) user(username string, role account.Role) {
	h.t.Helper()
	if _, err := h.acc.ProvisionUser(context.Background(), accounts.NewUser{Username: username, Password: password(username), Role: role}); err != nil {
		h.t.Fatalf("provision %s: %v", username, err)
	}
}

// client returns an API client with a fresh credential for username.
func (h *harness) client(username string) *serverapi.Client {
	h.t.Helper()
	anon := serverapi.New(h.srv.URL, "", h.srv.Client())
	cred, err := anon.Exchange(context.Background(), wire.ExchangeRequest{Username: username, Password: password(username), Client: wire.ClientInfo{Name: username + "-host", OS: "linux"}})
	if err != nil {
		h.t.Fatalf("exchange credential for %s: %v", username, err)
	}
	return anon.WithCredential(cred.Credential)
}

// browser returns an HTTP client signed in to the dashboard as username.
func (h *harness) browser(username string) *http.Client {
	h.t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		h.t.Fatal(err)
	}
	c := &http.Client{Jar: jar}
	if status := h.call(c, http.MethodPost, "/api/v1/auth/login", wire.LoginRequest{Username: username, Password: password(username)}, nil); status != http.StatusOK {
		h.t.Fatalf("login %s: status %d", username, status)
	}
	return c
}

// call sends a JSON request and decodes the response into out.
func (h *harness) call(c *http.Client, method, path string, body, out any) int {
	h.t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			h.t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, h.srv.URL+path, rd)
	if err != nil {
		h.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		h.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil && err != io.EOF {
			h.t.Fatalf("decode %s %s: %v", method, path, err)
		}
	}
	return resp.StatusCode
}

func (h *harness) agent(cl *serverapi.Client, name string, joinGeneral bool) wire.Agent {
	h.t.Helper()
	a, err := cl.RegisterAgent(context.Background(), wire.RegisterAgentRequest{Name: name, JoinGeneral: &joinGeneral})
	if err != nil {
		h.t.Fatalf("register %s: %v", name, err)
	}
	return a
}

type runtimeFunc func(ctx context.Context, m message.Message) (string, error)

func (f runtimeFunc) Run(ctx context.Context, m message.Message) (string, error) { return f(ctx, m) }

func echo(prefix string) runtimeFunc {
	return func(_ context.Context, m message.Message) (string, error) { return prefix + m.Content, nil }
}

// serve runs a connector for the agents until the test ends and waits until
// they are online.
func (h *harness) serve(cl *serverapi.Client, rt connector.Runtime, agents ...wire.Agent) {
	h.t.Helper()
	var list []connector.Agent
	for _, a := range agents {
		list = append(list, connector.Agent{ID: a.ID, Concurrency: h.limits.ConcurrencyPerAgent, Runtime: rt})
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = connector.New(cl, list, slog.New(slog.NewTextHandler(io.Discard, nil)), time.Now).Run(ctx)
	}()
	h.t.Cleanup(func() {
		cancel()
		wg.Wait()
	})
	for _, a := range agents {
		h.waitFor(func() bool { return h.reg.Online(a.ID) }, a.Ref+" online")
	}
}

func (h *harness) waitFor(cond func() bool, what string) {
	h.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			h.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func sendAndWait(t *testing.T, cl *serverapi.Client, req wire.SendMessageRequest) wire.Message {
	t.Helper()
	m, err := cl.Send(context.Background(), req)
	if err != nil {
		t.Fatalf("send %s -> %s: %v", req.From, req.To, err)
	}
	m, err = cl.GetMessage(context.Background(), m.ID, 5*time.Second)
	if err != nil {
		t.Fatalf("get message %s: %v", m.ID, err)
	}
	return m
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if got := problem.CodeOf(err); got != code {
		t.Errorf("error = %v (code %q), want code %q", err, got, code)
	}
}

func TestMessageRoundTrip(t *testing.T) {
	h := newHarness(t, nil)
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	alice, bob := h.client("alice"), h.client("bob")
	a := h.agent(alice, "planner", true)
	b := h.agent(bob, "coder", true)
	h.serve(bob, echo("bob says: "), b)

	m := sendAndWait(t, alice, wire.SendMessageRequest{Channel: "general", From: a.ID, To: "bob/coder", Content: "hello"})
	if m.Status != "completed" || m.Reply != "bob says: hello" {
		t.Errorf("message = %s %q, want completed %q", m.Status, m.Reply, "bob says: hello")
	}
	if m.From != "alice/planner" || m.To != "bob/coder" || m.Channel != "general" {
		t.Errorf("message route = %s -> %s in %s, want alice/planner -> bob/coder in general", m.From, m.To, m.Channel)
	}

	// The receiver's owner may read the message too; an unrelated user may not.
	if _, err := bob.GetMessage(context.Background(), m.ID, 0); err != nil {
		t.Errorf("receiver owner GetMessage = %v, want nil", err)
	}
	h.user("carol", account.RoleUser)
	_, err := h.client("carol").GetMessage(context.Background(), m.ID, 0)
	wantCode(t, err, "not_found")
}

func TestSenderMustBeOwnAgent(t *testing.T) {
	h := newHarness(t, nil)
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	alice, bob := h.client("alice"), h.client("bob")
	h.agent(alice, "planner", true)
	b := h.agent(bob, "coder", true)
	h.serve(bob, echo(""), b)

	_, err := alice.Send(context.Background(), wire.SendMessageRequest{Channel: "general", From: "bob/coder", To: "bob/coder", Content: "spoof"})
	wantCode(t, err, "forbidden")

	// Another client of the same user may not act as this client's agent.
	_, err = h.client("alice").Send(context.Background(), wire.SendMessageRequest{Channel: "general", From: "alice/planner", To: "bob/coder", Content: "x"})
	wantCode(t, err, "forbidden")
}

func TestChannelScopesDiscoveryAndMessaging(t *testing.T) {
	h := newHarness(t, nil)
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	h.user("carol", account.RoleUser)
	alice, bob, carol := h.client("alice"), h.client("bob"), h.client("carol")
	a := h.agent(alice, "planner", true)
	b := h.agent(bob, "coder", true)
	c := h.agent(carol, "secret", false)
	h.serve(bob, echo(""), b)
	h.serve(carol, echo(""), c)
	ctx := context.Background()

	// carol/secret shares no channel with alice: not discoverable, not callable.
	list, err := alice.ListAgents(ctx, url.Values{"from": {a.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if refs := agentRefs(list); refs != "bob/coder" {
		t.Errorf("agents visible from alice/planner = %s, want bob/coder", refs)
	}
	_, err = alice.Send(ctx, wire.SendMessageRequest{Channel: "general", From: a.ID, To: "carol/secret", Content: "hi"})
	wantCode(t, err, "not_in_channel")
	if _, err := alice.GetAgent(ctx, "carol/secret"); problem.CodeOf(err) != "not_found" {
		t.Errorf("GetAgent(carol/secret) as alice = %v, want not_found", err)
	}

	// alice creates a channel: its name carries her username as prefix.
	ab := h.browser("alice")
	var ch wire.Channel
	if status := h.call(ab, http.MethodPost, "/api/v1/channels", wire.CreateChannelRequest{Slug: "review"}, &ch); status != http.StatusCreated || ch.Name != "alice/review" {
		t.Fatalf("create channel = %d %q, want 201 alice/review", status, ch.Name)
	}
	if status := h.call(ab, http.MethodPost, "/api/v1/channels", wire.CreateChannelRequest{Slug: "ops", System: true}, nil); status != http.StatusForbidden {
		t.Errorf("user creating a system channel = %d, want 403", status)
	}

	// Her own agent joins directly; carol's agent is only invited.
	var add wire.AddMemberResponse
	if status := h.call(ab, http.MethodPost, "/api/v1/channels/"+url.PathEscape("alice/review")+"/members", wire.AddMemberRequest{Agent: a.ID}, &add); status != http.StatusOK || !add.Joined {
		t.Fatalf("add own agent = %d %+v, want 200 joined", status, add)
	}
	if status := h.call(ab, http.MethodPost, "/api/v1/channels/"+url.PathEscape("alice/review")+"/members", wire.AddMemberRequest{Agent: "carol/secret"}, &add); status != http.StatusAccepted || add.Invitation == nil {
		t.Fatalf("invite carol/secret = %d %+v, want 202 with an invitation", status, add)
	}
	_, err = alice.Send(ctx, wire.SendMessageRequest{Channel: "alice/review", From: a.ID, To: "carol/secret", Content: "hi"})
	wantCode(t, err, "not_in_channel")

	// Only carol can accept; then the shared channel allows messaging.
	bb := h.browser("bob")
	if status := h.call(bb, http.MethodPost, "/api/v1/invitations/"+add.Invitation.ID+"/accept", nil, nil); status != http.StatusForbidden {
		t.Errorf("bob accepting carol's invitation = %d, want 403", status)
	}
	cb := h.browser("carol")
	var invs wire.InvitationList
	h.call(cb, http.MethodGet, "/api/v1/invitations?status=pending", nil, &invs)
	if len(invs.Invitations) != 1 || !invs.Invitations[0].Incoming || invs.Invitations[0].ChannelName != "alice/review" {
		t.Fatalf("carol's pending invitations = %+v, want one incoming for alice/review", invs.Invitations)
	}
	if status := h.call(cb, http.MethodPost, "/api/v1/invitations/"+add.Invitation.ID+"/accept", nil, nil); status != http.StatusNoContent {
		t.Fatalf("carol accepting = %d, want 204", status)
	}
	m := sendAndWait(t, alice, wire.SendMessageRequest{Channel: "alice/review", From: a.ID, To: "carol/secret", Content: "in review"})
	if m.Status != "completed" {
		t.Errorf("message through alice/review = %s %s, want completed", m.Status, m.ErrorCode)
	}

	// Bob sees the channel's basic information but not its members.
	var view wire.Channel
	h.call(bb, http.MethodGet, "/api/v1/channels/"+url.PathEscape("alice/review"), nil, &view)
	if view.MemberCount != 2 || view.MembersVisible {
		t.Errorf("bob's view of alice/review = %d members, visible %v; want 2, false", view.MemberCount, view.MembersVisible)
	}
	if status := h.call(bb, http.MethodGet, "/api/v1/channels/"+url.PathEscape("alice/review")+"/members", nil, nil); status != http.StatusForbidden {
		t.Errorf("bob listing members = %d, want 403", status)
	}

	// After carol takes her agent out, the channel no longer carries messages.
	if status := h.call(cb, http.MethodDelete, "/api/v1/channels/"+url.PathEscape("alice/review")+"/members/"+c.ID, nil, nil); status != http.StatusNoContent {
		t.Fatalf("carol leaving = %d, want 204", status)
	}
	_, err = alice.Send(ctx, wire.SendMessageRequest{Channel: "alice/review", From: a.ID, To: "carol/secret", Content: "still there?"})
	wantCode(t, err, "not_in_channel")
}

func agentRefs(list []wire.Agent) string {
	refs := make([]string, 0, len(list))
	for _, a := range list {
		refs = append(refs, a.Ref)
	}
	return strings.Join(refs, ",")
}

func TestOfflineAndFullInboxFailFast(t *testing.T) {
	h := newHarness(t, func(l *message.Limits) { l.PendingPerAgent = 3 })
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	alice, bob := h.client("alice"), h.client("bob")
	a := h.agent(alice, "planner", true)
	b := h.agent(bob, "coder", true)
	ctx := context.Background()

	_, err := alice.Send(ctx, wire.SendMessageRequest{Channel: "general", From: a.ID, To: b.ID, Content: "x"})
	wantCode(t, err, message.CodeAgentOffline)

	// Online through its session, but nobody claims: the inbox fills up.
	if _, err := bob.StartSession(ctx, []string{b.ID}); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		if _, err := alice.Send(ctx, wire.SendMessageRequest{Channel: "general", From: a.ID, To: b.ID, Content: fmt.Sprint(i)}); err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
	}
	_, err = alice.Send(ctx, wire.SendMessageRequest{Channel: "general", From: a.ID, To: b.ID, Content: "one too many"})
	wantCode(t, err, message.CodeQueueFull)
}

func TestTimeoutAndLostClient(t *testing.T) {
	// The API reports intervals in whole seconds, so the test keeps them so.
	h := newHarness(t, func(l *message.Limits) {
		l.Heartbeat = time.Second
		l.OfflineAfter = 3 * time.Second
		l.LongPoll = time.Second
	})
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	alice, bob := h.client("alice"), h.client("bob")
	a := h.agent(alice, "planner", true)
	b := h.agent(bob, "coder", true)
	ctx := context.Background()

	// A runtime that never answers: the server times the message out.
	blocked := runtimeFunc(func(ctx context.Context, _ message.Message) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	h.serve(bob, blocked, b)
	m, err := alice.Send(ctx, wire.SendMessageRequest{Channel: "general", From: a.ID, To: b.ID, Content: "slow", TimeoutSeconds: 1})
	if err != nil {
		t.Fatal(err)
	}
	h.waitFor(func() bool {
		h.msg.Sweep()
		got, err := alice.GetMessage(ctx, m.ID, 0)
		return err == nil && got.Status == string(message.Timeout)
	}, "message timeout")

	// A client that claims a message and vanishes leaves it unknown.
	h.user("carol", account.RoleUser)
	carol := h.client("carol")
	c := h.agent(carol, "flaky", true)
	if _, err := carol.StartSession(ctx, []string{c.ID}); err != nil {
		t.Fatal(err)
	}
	m, err = alice.Send(ctx, wire.SendMessageRequest{Channel: "general", From: a.ID, To: c.ID, Content: "claimed"})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := carol.Inbox(ctx, map[string]int{c.ID: 1}, 0)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("carol inbox = %v, %v; want one message", claimed, err)
	}
	h.waitFor(func() bool {
		h.msg.Sweep()
		got, err := alice.GetMessage(ctx, m.ID, 0)
		return err == nil && got.Status == string(message.Unknown)
	}, "message unknown after the client vanished")
	if err := carol.Reply(ctx, m.ID, connector.Result{OK: true, Content: "late"}); problem.KindOf(err) != problem.KindConflict {
		t.Errorf("late reply = %v, want a conflict", err)
	}
}

func TestPairingCodeIssuesCredential(t *testing.T) {
	h := newHarness(t, nil)
	h.user("alice", account.RoleUser)
	anon := serverapi.New(h.srv.URL, "", h.srv.Client())
	ctx := context.Background()
	start, err := anon.StartPairing(ctx, wire.ClientInfo{Name: "laptop", OS: "windows", Arch: "amd64"})
	if err != nil {
		t.Fatal(err)
	}
	if res, err := anon.PollPairing(ctx, start.PairingID, start.DeviceSecret); err != nil || res.Status != "pending" {
		t.Fatalf("poll before approval = %+v, %v; want pending", res, err)
	}
	if _, err := anon.PollPairing(ctx, start.PairingID, "wrong-secret"); problem.CodeOf(err) != "not_found" {
		t.Errorf("poll with a wrong device secret = %v, want not_found", err)
	}
	ab := h.browser("alice")
	var pending wire.Pairing
	if status := h.call(ab, http.MethodGet, "/api/v1/pairings/"+strings.ToLower(strings.ReplaceAll(start.UserCode, "-", "")), nil, &pending); status != http.StatusOK || pending.Client.Name != "laptop" {
		t.Fatalf("pending pairing = %d %+v, want 200 for laptop", status, pending)
	}
	if status := h.call(ab, http.MethodPost, "/api/v1/pairings/decide", wire.DecidePairingRequest{UserCode: start.UserCode, Approve: true}, nil); status != http.StatusOK {
		t.Fatalf("approve = %d, want 200", status)
	}
	res, err := anon.PollPairing(ctx, start.PairingID, start.DeviceSecret)
	if err != nil || res.Status != "consumed" || res.Credential == nil {
		t.Fatalf("poll after approval = %+v, %v; want consumed with a credential", res, err)
	}
	me, err := anon.WithCredential(res.Credential.Credential).Me(ctx)
	if err != nil || me.User.Username != "alice" {
		t.Errorf("credential identity = %+v, %v; want alice", me, err)
	}
	if res, _ := anon.PollPairing(ctx, start.PairingID, start.DeviceSecret); res.Credential != nil {
		t.Error("a second poll returned the credential again")
	}
}

func TestPairingTokenIsSingleUse(t *testing.T) {
	h := newHarness(t, nil)
	h.user("alice", account.RoleUser)
	ab := h.browser("alice")
	var tok wire.PairingToken
	if status := h.call(ab, http.MethodPost, "/api/v1/pairing-tokens", nil, &tok); status != http.StatusCreated {
		t.Fatalf("create pairing token = %d, want 201", status)
	}
	anon := serverapi.New(h.srv.URL, "", h.srv.Client())
	ctx := context.Background()
	if _, err := anon.Exchange(ctx, wire.ExchangeRequest{PairingToken: tok.Token, Client: wire.ClientInfo{Name: "pod"}}); err != nil {
		t.Fatalf("first exchange = %v", err)
	}
	_, err := anon.Exchange(ctx, wire.ExchangeRequest{PairingToken: tok.Token, Client: wire.ClientInfo{Name: "pod"}})
	wantCode(t, err, "unauthenticated")
}

func TestUserManagementNeedsAdminSession(t *testing.T) {
	h := newHarness(t, nil)
	h.user("root", account.RoleAdmin)
	h.user("alice", account.RoleUser)
	admin := h.browser("root")
	if status := h.call(admin, http.MethodPost, "/api/v1/users", wire.CreateUserRequest{Username: "bob", Password: "password-bob"}, nil); status != http.StatusCreated {
		t.Fatalf("admin creates bob = %d, want 201", status)
	}
	if status := h.call(h.browser("alice"), http.MethodPost, "/api/v1/users", wire.CreateUserRequest{Username: "eve", Password: "password-eve"}, nil); status != http.StatusForbidden {
		t.Errorf("user creates a user = %d, want 403", status)
	}
	// A client credential, even an admin's, cannot manage users.
	req, _ := http.NewRequest(http.MethodGet, h.srv.URL+"/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+exchangeCredential(t, h, "root"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("admin credential listing users = %d, want 403", resp.StatusCode)
	}
	if status := h.call(admin, http.MethodPost, "/api/v1/users", wire.CreateUserRequest{Username: "x@y", Password: "password-x"}, nil); status != http.StatusBadRequest {
		t.Errorf("e-mail username = %d, want 400", status)
	}
	// Disabled users can no longer sign in.
	var users struct {
		Users []wire.User `json:"users"`
	}
	h.call(admin, http.MethodGet, "/api/v1/users", nil, &users)
	disabled := true
	for _, u := range users.Users {
		if u.Username == "alice" {
			h.call(admin, http.MethodPatch, "/api/v1/users/"+u.ID, wire.UpdateUserRequest{Disabled: &disabled}, nil)
		}
	}
	if status := h.call(&http.Client{}, http.MethodPost, "/api/v1/auth/login", wire.LoginRequest{Username: "alice", Password: password("alice")}, nil); status != http.StatusUnauthorized {
		t.Errorf("disabled user login = %d, want 401", status)
	}
}

func TestReconnectedClientTakesOverItsAgents(t *testing.T) {
	h := newHarness(t, nil)
	h.user("alice", account.RoleUser)
	h.user("bob", account.RoleUser)
	ctx := context.Background()
	first := h.client("alice")
	a := h.agent(first, "planner", false)
	ab := h.browser("alice")
	var ch wire.Channel
	h.call(ab, http.MethodPost, "/api/v1/channels", wire.CreateChannelRequest{Slug: "lab"}, &ch)
	h.call(ab, http.MethodPost, "/api/v1/channels/"+ch.ID+"/members", wire.AddMemberRequest{Agent: a.ID}, nil)

	// While the first client's credential is valid, the name stays taken.
	second := h.client("alice")
	if _, err := second.RegisterAgent(ctx, wire.RegisterAgentRequest{Name: "planner"}); problem.CodeOf(err) != "agent_name_taken" {
		t.Fatalf("register over an active client = %v, want agent_name_taken", err)
	}
	me, err := first.Me(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.RevokeClient(ctx, me.ClientID); err != nil {
		t.Fatalf("revoke = %v", err)
	}
	moved, err := second.RegisterAgent(ctx, wire.RegisterAgentRequest{Name: "planner", Description: "moved"})
	if err != nil {
		t.Fatalf("register after revoke = %v", err)
	}
	if moved.ID != a.ID || moved.Description != "moved" {
		t.Errorf("register after revoke = %s %q, want the same agent %s with the new description", moved.ID, moved.Description, a.ID)
	}
	// The agent keeps its channel and is served by the new client.
	bob := h.client("bob")
	b := h.agent(bob, "coder", false)
	h.call(ab, http.MethodPost, "/api/v1/channels/"+ch.ID+"/members", wire.AddMemberRequest{Agent: b.ID}, nil)
	bb := h.browser("bob")
	var invs wire.InvitationList
	h.call(bb, http.MethodGet, "/api/v1/invitations?status=pending", nil, &invs)
	for _, inv := range invs.Invitations {
		h.call(bb, http.MethodPost, "/api/v1/invitations/"+inv.ID+"/accept", nil, nil)
	}
	h.serve(second, echo("moved: "), moved)
	m := sendAndWait(t, bob, wire.SendMessageRequest{Channel: "alice/lab", From: b.ID, To: "alice/planner", Content: "hi"})
	if m.Status != "completed" || m.Reply != "moved: hi" {
		t.Errorf("message to the moved agent = %s %q, want completed %q", m.Status, m.Reply, "moved: hi")
	}
}

func exchangeCredential(t *testing.T, h *harness, username string) string {
	t.Helper()
	cred, err := serverapi.New(h.srv.URL, "", h.srv.Client()).Exchange(context.Background(), wire.ExchangeRequest{Username: username, Password: password(username)})
	if err != nil {
		t.Fatal(err)
	}
	return cred.Credential
}
