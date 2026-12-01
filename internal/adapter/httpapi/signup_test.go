package httpapi_test

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/serverapi"
	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/accounts"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// callCode sends a request and returns its status and, for failures, the
// problem code.
func (h *harness) callCode(c *http.Client, method, path string, body any) (int, string) {
	h.t.Helper()
	var e wire.Error
	status := h.call(c, method, path, body, &e)
	return status, e.Error.Code
}

func (h *harness) signupEnabled() bool {
	h.t.Helper()
	var info wire.ServerInfo
	if status := h.call(&http.Client{}, http.MethodGet, "/api/v1/server-info", nil, &info); status != http.StatusOK {
		h.t.Fatalf("server-info: status %d", status)
	}
	return info.SignupEnabled
}

// anon returns an API client without a credential.
func (h *harness) anon() *serverapi.Client { return serverapi.New(h.srv.URL, "", h.srv.Client()) }

func newBrowser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}
}

func TestSignupFollowsTheDeploymentDefaultUntilAnAdminChooses(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "agentgrid.db")
	h := newHarnessWith(t, harnessOptions{dbPath: dbPath})
	h.user("root", account.RoleAdmin)
	h.user("alice", account.RoleUser)
	root, alice := h.browser("root"), h.browser("alice")

	if h.signupEnabled() {
		t.Fatal("server-info signup_enabled = true, want the deployment default false")
	}
	if status, code := h.callCode(newBrowser(t), http.MethodPost, "/api/v1/auth/signup", wire.SignupRequest{Username: "carol", Password: "carol-pw1"}); status != http.StatusForbidden || code != account.CodeSignupDisabled {
		t.Fatalf("sign up while off = %d %s, want 403 %s", status, code, account.CodeSignupDisabled)
	}
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		if status, _ := h.callCode(alice, method, "/api/v1/settings/signup", wire.SetSignupRequest{Enabled: true}); status != http.StatusForbidden {
			t.Errorf("%s /settings/signup as a regular user = %d, want 403", method, status)
		}
	}
	var got wire.SignupSettings
	h.call(root, http.MethodGet, "/api/v1/settings/signup", nil, &got)
	if got.Enabled || got.Default || got.Source != "default" || got.UpdatedAt != nil {
		t.Errorf("settings before any choice = %+v, want disabled from the default", got)
	}

	h.call(root, http.MethodPut, "/api/v1/settings/signup", wire.SetSignupRequest{Enabled: true}, &got)
	if !got.Enabled || got.Default || got.Source != "admin" || got.UpdatedBy != "root" || got.UpdatedAt == nil {
		t.Errorf("settings after enabling = %+v, want enabled by root", got)
	}
	if !h.signupEnabled() {
		t.Error("server-info signup_enabled = false after an admin enabled it")
	}

	carol := newBrowser(t)
	var me wire.Me
	if status := h.call(carol, http.MethodPost, "/api/v1/auth/signup", wire.SignupRequest{Username: "Carol99", Password: "carol-pw1", DisplayName: "Carol"}, &me); status != http.StatusCreated {
		t.Fatalf("sign up = %d, want 201", status)
	}
	if me.User.Username != "carol99" || me.User.Role != "user" || me.PasswordChangeSuggested {
		t.Errorf("signed-up user = %+v, want regular user carol99 without a password suggestion", me)
	}
	// The sign-up response opened a session.
	if status := h.call(carol, http.MethodGet, "/api/v1/auth/me", nil, &me); status != http.StatusOK || me.User.Username != "carol99" {
		t.Errorf("me after sign-up = %d %q, want 200 carol99", status, me.User.Username)
	}

	// A restart with the same default keeps the admin's choice.
	restarted := newHarnessWith(t, harnessOptions{dbPath: dbPath})
	if !restarted.signupEnabled() {
		t.Error("signup_enabled after a restart = false, want the admin's choice to persist")
	}
	h.call(restarted.browser("root"), http.MethodDelete, "/api/v1/settings/signup", nil, &got)
	if got.Enabled || got.Source != "default" {
		t.Errorf("settings after reset = %+v, want the deployment default", got)
	}
	// With the choice discarded, a deployment that opens sign-up takes effect.
	if !newHarnessWith(t, harnessOptions{dbPath: dbPath, allowSignup: true}).signupEnabled() {
		t.Error("signup_enabled with --allow_signup and no admin choice = false, want true")
	}
}

func TestSignupIsRateLimitedPerAddress(t *testing.T) {
	h := newHarnessWith(t, harnessOptions{allowSignup: true})
	for i := range 5 {
		req := wire.SignupRequest{Username: "user" + string(rune('a'+i)), Password: "pass-word1"}
		if status, code := h.callCode(newBrowser(t), http.MethodPost, "/api/v1/auth/signup", req); status != http.StatusCreated {
			t.Fatalf("sign up %d = %d %s, want 201", i, status, code)
		}
	}
	status, code := h.callCode(newBrowser(t), http.MethodPost, "/api/v1/auth/signup", wire.SignupRequest{Username: "userf", Password: "pass-word1"})
	if status != http.StatusTooManyRequests || code != "too_many_attempts" {
		t.Errorf("sixth sign-up = %d %s, want 429 too_many_attempts", status, code)
	}
}

func TestSignupValidatesTheAccount(t *testing.T) {
	h := newHarnessWith(t, harnessOptions{allowSignup: true})
	h.user("alice", account.RoleUser)
	tests := []struct {
		name     string
		username string
		password string
		wantCode string
	}{
		{name: "taken_in_another_case", username: "Alice", password: "pass-word1", wantCode: account.CodeUsernameTaken},
		{name: "reserved", username: "General", password: "pass-word1", wantCode: account.CodeReservedName},
		{name: "hyphen", username: "bob-1", password: "pass-word1", wantCode: account.CodeInvalidUsername},
		{name: "too_short", username: "b", password: "pass-word1", wantCode: account.CodeInvalidUsername},
		{name: "too_long", username: "bobbobbobbobb", password: "pass-word1", wantCode: account.CodeInvalidUsername},
		{name: "one_kind_of_character", username: "bob", password: "password", wantCode: account.CodeWeakPassword},
		{name: "five_characters", username: "bob", password: "pw-12", wantCode: account.CodeWeakPassword},
		{name: "thirty_seven_characters", username: "bob", password: strings.Repeat("a1", 18) + "a", wantCode: account.CodeWeakPassword},
		{name: "ok", username: " Bob ", password: "Bob123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, u, err := h.acc.SignUp(context.Background(), accounts.NewUser{Username: tt.username, Password: tt.password})
			if got := problem.CodeOf(err); got != tt.wantCode {
				t.Errorf("SignUp(%q, %q) code = %q, want %q (err %v)", tt.username, tt.password, got, tt.wantCode, err)
			}
			if tt.wantCode == "" && u.Username != "bob" {
				t.Errorf("SignUp(%q) username = %q, want bob", tt.username, u.Username)
			}
		})
	}
}

func TestAdminChosenPasswordsSuggestAChange(t *testing.T) {
	h := newHarness(t, nil)
	h.user("root", account.RoleAdmin)
	root := h.browser("root")
	var created wire.User
	if status := h.call(root, http.MethodPost, "/api/v1/users", wire.CreateUserRequest{Username: "Dave", Password: password("dave")}, &created); status != http.StatusCreated {
		t.Fatalf("create user = %d, want 201", status)
	}
	suggested := func(c *http.Client) bool {
		t.Helper()
		var me wire.Me
		h.call(c, http.MethodGet, "/api/v1/auth/me", nil, &me)
		return me.PasswordChangeSuggested
	}

	var me wire.Me
	dave := newBrowser(t)
	h.call(dave, http.MethodPost, "/api/v1/auth/login", wire.LoginRequest{Username: "dave", Password: password("dave")}, &me)
	if !me.PasswordChangeSuggested || !suggested(dave) {
		t.Fatal("password change not suggested after an admin created the account")
	}
	if status := h.call(dave, http.MethodDelete, "/api/v1/me/password-suggestion", nil, nil); status != http.StatusNoContent {
		t.Fatalf("dismiss = %d, want 204", status)
	}
	if suggested(dave) {
		t.Error("password change still suggested after dismissing it")
	}

	if status := h.call(root, http.MethodPost, "/api/v1/users/"+created.ID+"/password", wire.SetPasswordRequest{Password: "Reset-1"}, nil); status != http.StatusNoContent {
		t.Fatalf("reset = %d, want 204", status)
	}
	dave = newBrowser(t)
	h.call(dave, http.MethodPost, "/api/v1/auth/login", wire.LoginRequest{Username: "dave", Password: "Reset-1"}, &me)
	if !me.PasswordChangeSuggested {
		t.Error("password change not suggested after an admin reset the password")
	}
	cred, err := h.anon().Exchange(context.Background(), wire.ExchangeRequest{Username: "dave", Password: "Reset-1", Client: wire.ClientInfo{Name: "laptop"}})
	if err != nil || !cred.PasswordChangeSuggested {
		t.Errorf("exchange with the reset password = %+v, %v; want the suggestion", cred, err)
	}
	if status := h.call(dave, http.MethodPut, "/api/v1/me/password", wire.ChangePasswordRequest{CurrentPassword: "Reset-1", NewPassword: "Mine-123"}, nil); status != http.StatusNoContent {
		t.Fatalf("change password = %d, want 204", status)
	}
	if suggested(dave) {
		t.Error("password change still suggested after changing the password")
	}

	// Admins resetting their own password chose it themselves.
	var rootMe wire.Me
	h.call(root, http.MethodGet, "/api/v1/auth/me", nil, &rootMe)
	h.call(root, http.MethodPost, "/api/v1/users/"+rootMe.User.ID+"/password", wire.SetPasswordRequest{Password: "Root-123"}, nil)
	root = newBrowser(t)
	h.call(root, http.MethodPost, "/api/v1/auth/login", wire.LoginRequest{Username: "root", Password: "Root-123"}, &rootMe)
	if rootMe.PasswordChangeSuggested {
		t.Error("password change suggested after admins reset their own password")
	}
}

func TestUsernamesMatchInAnyCase(t *testing.T) {
	h := newHarness(t, nil)
	h.user("Erin", account.RoleUser)
	erin := newBrowser(t)
	if status := h.call(erin, http.MethodPost, "/api/v1/auth/login", wire.LoginRequest{Username: "ERIN", Password: password("Erin")}, nil); status != http.StatusOK {
		t.Fatalf("sign in as ERIN = %d, want 200", status)
	}
	cred, err := h.anon().Exchange(context.Background(), wire.ExchangeRequest{Username: "eRiN", Password: password("Erin"), Client: wire.ClientInfo{Name: "laptop"}})
	if err != nil {
		t.Fatalf("exchange as eRiN = %v", err)
	}
	h.agent(h.anon().WithCredential(cred.Credential), "planner", false)
	var ch wire.Channel
	h.call(erin, http.MethodPost, "/api/v1/channels", wire.CreateChannelRequest{Slug: "lab"}, &ch)

	var a wire.Agent
	if status := h.call(erin, http.MethodGet, "/api/v1/agents/"+url.PathEscape("Erin/planner"), nil, &a); status != http.StatusOK || a.Ref != "erin/planner" {
		t.Errorf("agent Erin/planner = %d %q, want 200 erin/planner", status, a.Ref)
	}
	var got wire.Channel
	if status := h.call(erin, http.MethodGet, "/api/v1/channels/"+url.PathEscape("ERIN/lab"), nil, &got); status != http.StatusOK || got.Name != "erin/lab" {
		t.Errorf("channel ERIN/lab = %d %q, want 200 erin/lab", status, got.Name)
	}
}

func TestPasswordsFromAnEarlierPolicyStillSignIn(t *testing.T) {
	h := newHarness(t, nil)
	for i, pw := range []string{strings.Repeat("long", 10), "lowercaseonly"} {
		if err := account.ValidatePassword(pw); err == nil {
			t.Fatalf("%q meets the current policy; the test needs one that does not", pw)
		}
		hash, err := h.hasher.Hash(pw)
		if err != nil {
			t.Fatal(err)
		}
		name := "old" + string(rune('a'+i))
		now := time.Now()
		u := account.User{ID: "usr_" + name, Username: name, DisplayName: name, Role: account.RoleUser, PasswordHash: hash, CreatedAt: now, UpdatedAt: now}
		if err := h.db.CreateUser(context.Background(), u); err != nil {
			t.Fatal(err)
		}
		if status := h.call(newBrowser(t), http.MethodPost, "/api/v1/auth/login", wire.LoginRequest{Username: name, Password: pw}, nil); status != http.StatusOK {
			t.Errorf("sign in with an earlier-policy password %q = %d, want 200", pw, status)
		}
	}
}
