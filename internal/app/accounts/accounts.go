// Package accounts implements user management, dashboard sign-in, and the
// three ways a client obtains a credential: an approved pairing code, a
// one-time pairing token, or a username and password.
package accounts

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Store persists users, sessions, clients, and pairing tokens.
type Store interface {
	// CreateUser inserts u and claims its username in the namespace registry;
	// a taken name yields a conflict problem.
	CreateUser(ctx context.Context, u account.User) error
	UserByID(ctx context.Context, id string) (account.User, error)
	UserByUsername(ctx context.Context, username string) (account.User, error)
	ListUsers(ctx context.Context) ([]account.User, error)
	UpdateUser(ctx context.Context, u account.User) error

	CreateSession(ctx context.Context, s account.Session) error
	SessionByHash(ctx context.Context, hash string) (account.Session, error)
	TouchSession(ctx context.Context, hash string, at time.Time) error
	DeleteSession(ctx context.Context, hash string) error
	DeleteUserSessions(ctx context.Context, userID string) error

	CreateClient(ctx context.Context, c account.Client) error
	ClientBySecretHash(ctx context.Context, hash string) (account.Client, error)
	ClientByID(ctx context.Context, id string) (account.Client, error)
	ListClients(ctx context.Context, userID string) ([]account.Client, error)
	RevokeClient(ctx context.Context, id string, at time.Time) error

	CreatePairingToken(ctx context.Context, t account.PairingToken) error
	// ConsumePairingToken marks the unused, unexpired token with hash as used
	// at at and returns it; any other token yields a not-found problem.
	ConsumePairingToken(ctx context.Context, hash string, at time.Time) (account.PairingToken, error)

	// Setting returns the setting stored under key; found is false when an
	// admin never set it.
	Setting(ctx context.Context, key string) (s account.Setting, found bool, err error)
	PutSetting(ctx context.Context, s account.Setting) error
	DeleteSetting(ctx context.Context, key string) error
}

// PairingStore holds short-lived pairing-code requests in memory.
type PairingStore interface {
	PutPairing(p account.Pairing)
	PairingByID(id string) (account.Pairing, bool)
	PairingByCode(code string) (account.Pairing, bool)
	// UpdatePairing applies fn to the pairing atomically; an error from fn
	// leaves it unchanged.
	UpdatePairing(id string, fn func(*account.Pairing) error) (account.Pairing, error)
	PrunePairings(before time.Time)
}

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(encoded, password string) (bool, error)
}

// Random supplies identifiers and secrets.
type Random interface {
	ID() string
	// Secret returns a high-entropy token suitable as a bearer credential.
	Secret() (string, error)
	// UserCode returns a short code a person can read and type.
	UserCode() (string, error)
}

// Config holds lifetimes, polling intervals, and the deployment's defaults.
type Config struct {
	SessionTTL      time.Duration
	PairingTTL      time.Duration
	PairingInterval time.Duration
	PairingTokenTTL time.Duration
	// AllowSignup is the deployment's default for self sign-up; an admin's
	// choice in the dashboard takes precedence.
	AllowSignup bool
}

// DefaultConfig returns the MVP defaults.
func DefaultConfig() Config {
	return Config{
		SessionTTL:      7 * 24 * time.Hour,
		PairingTTL:      10 * time.Minute,
		PairingInterval: 3 * time.Second,
		PairingTokenTTL: time.Hour,
	}
}

// Credential prefixes make leaked secrets recognizable to secret scanners.
const (
	clientCredentialPrefix = "agc_"
	sessionPrefix          = "ags_"
	pairingTokenPrefix     = "agp_"
)

// sessionTouchInterval limits session writes from dashboard polling.
const sessionTouchInterval = time.Minute

// Service implements the account use cases. It is safe for concurrent use.
type Service struct {
	store    Store
	pairings PairingStore
	hasher   PasswordHasher
	random   Random
	now      func() time.Time
	cfg      Config
}

// NewService returns a Service.
func NewService(store Store, pairings PairingStore, hasher PasswordHasher, random Random, now func() time.Time, cfg Config) *Service {
	return &Service{store: store, pairings: pairings, hasher: hasher, random: random, now: now, cfg: cfg}
}

// hashSecret returns the stored form of a bearer secret. Secrets are random
// and high-entropy, so a fast hash suffices.
func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// NewUser describes a user to create.
type NewUser struct {
	Username    string
	Password    string
	DisplayName string
	Role        account.Role
	// SuggestPasswordChange marks a password someone else chose for the user.
	SuggestPasswordChange bool
}

// CreateUser creates a user on behalf of admin p. The admin chose the
// password, so the user is asked to replace it at the first sign-in.
func (s *Service) CreateUser(ctx context.Context, p account.Principal, in NewUser) (account.User, error) {
	if !p.IsAdmin() {
		return account.User{}, problem.Forbidden("only admins can create users")
	}
	in.SuggestPasswordChange = true
	return s.ProvisionUser(ctx, in)
}

// SignUp creates a regular user for a person registering themselves and
// opens a dashboard session for it. It returns the session token for the
// cookie.
func (s *Service) SignUp(ctx context.Context, in NewUser) (string, account.User, error) {
	pol, err := s.SignupPolicy(ctx)
	if err != nil {
		return "", account.User{}, err
	}
	if !pol.Enabled {
		return "", account.User{}, problem.New(problem.KindForbidden, account.CodeSignupDisabled, "self sign-up is turned off; ask an admin for an account")
	}
	in.Role = account.RoleUser
	in.SuggestPasswordChange = false
	u, err := s.ProvisionUser(ctx, in)
	if err != nil {
		return "", account.User{}, err
	}
	token, err := s.startSession(ctx, u)
	if err != nil {
		return "", account.User{}, err
	}
	return token, u, nil
}

// ProvisionUser creates a user without an acting principal. It serves the
// server's own CLI, which runs with direct access to the database.
func (s *Service) ProvisionUser(ctx context.Context, in NewUser) (account.User, error) {
	in.Username = account.NormalizeUsername(in.Username)
	if err := account.ValidateUsername(in.Username); err != nil {
		return account.User{}, err
	}
	if err := account.ValidatePassword(in.Password); err != nil {
		return account.User{}, err
	}
	if in.Role == "" {
		in.Role = account.RoleUser
	}
	if !in.Role.Valid() {
		return account.User{}, problem.Invalid(account.CodeInvalidRole, "unknown role %q", in.Role)
	}
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return account.User{}, err
	}
	now := s.now()
	u := account.User{
		ID:                      "usr_" + s.random.ID(),
		Username:                in.Username,
		DisplayName:             in.DisplayName,
		Role:                    in.Role,
		PasswordHash:            hash,
		PasswordChangeSuggested: in.SuggestPasswordChange,
		CreatedAt:               now,
		UpdatedAt:               now,
	}
	if u.DisplayName == "" {
		u.DisplayName = u.Username
	}
	if err := s.store.CreateUser(ctx, u); err != nil {
		return account.User{}, err
	}
	return u, nil
}

// checkPassword returns the enabled user whose username and password match.
// Every mismatch reports the same problem so the response does not reveal
// which usernames exist.
func (s *Service) checkPassword(ctx context.Context, username, password string) (account.User, error) {
	invalid := problem.Unauthenticated("invalid username or password")
	if len(password) > account.MaxPasswordBytes {
		return account.User{}, invalid
	}
	u, err := s.store.UserByUsername(ctx, account.NormalizeUsername(username))
	if problem.KindOf(err) == problem.KindNotFound {
		return account.User{}, invalid
	}
	if err != nil {
		return account.User{}, err
	}
	ok, err := s.hasher.Verify(u.PasswordHash, password)
	if err != nil {
		return account.User{}, err
	}
	if !ok || u.Disabled() {
		return account.User{}, invalid
	}
	return u, nil
}

// Login verifies a username and password and opens a dashboard session. It
// returns the session token for the cookie.
func (s *Service) Login(ctx context.Context, username, password string) (string, account.User, error) {
	u, err := s.checkPassword(ctx, username, password)
	if err != nil {
		return "", account.User{}, err
	}
	token, err := s.startSession(ctx, u)
	if err != nil {
		return "", account.User{}, err
	}
	return token, u, nil
}

// startSession opens a dashboard session for u and returns its token.
func (s *Service) startSession(ctx context.Context, u account.User) (string, error) {
	secret, err := s.random.Secret()
	if err != nil {
		return "", err
	}
	token := sessionPrefix + secret
	now := s.now()
	sess := account.Session{
		IDHash:     hashSecret(token),
		UserID:     u.ID,
		CreatedAt:  now,
		ExpiresAt:  now.Add(s.cfg.SessionTTL),
		LastSeenAt: now,
	}
	if err := s.store.CreateSession(ctx, sess); err != nil {
		return "", err
	}
	return token, nil
}

// Logout ends the session identified by token. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, token string) error {
	return s.store.DeleteSession(ctx, hashSecret(token))
}

// AuthenticateSession returns the principal of a dashboard session token.
func (s *Service) AuthenticateSession(ctx context.Context, token string) (account.Principal, error) {
	hash := hashSecret(token)
	sess, err := s.store.SessionByHash(ctx, hash)
	if problem.KindOf(err) == problem.KindNotFound {
		return account.Principal{}, problem.Unauthenticated("session expired or signed out")
	}
	if err != nil {
		return account.Principal{}, err
	}
	now := s.now()
	if !now.Before(sess.ExpiresAt) {
		return account.Principal{}, problem.Unauthenticated("session expired")
	}
	u, err := s.enabledUser(ctx, sess.UserID)
	if err != nil {
		return account.Principal{}, err
	}
	if now.Sub(sess.LastSeenAt) > sessionTouchInterval {
		if err := s.store.TouchSession(ctx, hash, now); err != nil {
			return account.Principal{}, err
		}
	}
	return account.Principal{UserID: u.ID, Username: u.Username, Role: u.Role}, nil
}

// AuthenticateClient returns the principal of a client credential.
func (s *Service) AuthenticateClient(ctx context.Context, credential string) (account.Principal, error) {
	c, err := s.store.ClientBySecretHash(ctx, hashSecret(credential))
	if problem.KindOf(err) == problem.KindNotFound {
		return account.Principal{}, problem.Unauthenticated("unknown client credential")
	}
	if err != nil {
		return account.Principal{}, err
	}
	if c.Revoked() {
		return account.Principal{}, problem.Unauthenticated("client credential revoked")
	}
	u, err := s.enabledUser(ctx, c.UserID)
	if err != nil {
		return account.Principal{}, err
	}
	return account.Principal{UserID: u.ID, Username: u.Username, Role: u.Role, ClientID: c.ID}, nil
}

func (s *Service) enabledUser(ctx context.Context, id string) (account.User, error) {
	u, err := s.store.UserByID(ctx, id)
	if problem.KindOf(err) == problem.KindNotFound {
		return account.User{}, problem.Unauthenticated("user no longer exists")
	}
	if err != nil {
		return account.User{}, err
	}
	if u.Disabled() {
		return account.User{}, problem.Unauthenticated("user disabled")
	}
	return u, nil
}

// Me returns the principal's user record.
func (s *Service) Me(ctx context.Context, p account.Principal) (account.User, error) {
	return s.store.UserByID(ctx, p.UserID)
}

// UpdateProfile changes the principal's display name.
func (s *Service) UpdateProfile(ctx context.Context, p account.Principal, displayName string) (account.User, error) {
	u, err := s.store.UserByID(ctx, p.UserID)
	if err != nil {
		return account.User{}, err
	}
	if len(displayName) > 128 {
		return account.User{}, problem.Invalid("invalid_display_name", "display name must be at most 128 bytes")
	}
	if displayName == "" {
		displayName = u.Username
	}
	u.DisplayName = displayName
	u.UpdatedAt = s.now()
	if err := s.store.UpdateUser(ctx, u); err != nil {
		return account.User{}, err
	}
	return u, nil
}

// ChangePassword replaces the principal's password after checking the
// current one.
func (s *Service) ChangePassword(ctx context.Context, p account.Principal, current, next string) error {
	if _, err := s.checkPassword(ctx, p.Username, current); err != nil {
		return problem.Forbidden("current password is incorrect")
	}
	return s.setPassword(ctx, p.UserID, next, false, false)
}

// ResetPassword sets another user's password on behalf of admin p and signs
// that user out of every dashboard session. The user is asked to replace the
// password at the next sign-in, unless admins reset their own.
func (s *Service) ResetPassword(ctx context.Context, p account.Principal, userID, next string) error {
	if !p.IsAdmin() {
		return problem.Forbidden("only admins can reset passwords")
	}
	return s.setPassword(ctx, userID, next, true, userID != p.UserID)
}

// DismissPasswordSuggestion stops suggesting that p replace a password an
// admin chose, as when p declines at sign-in.
func (s *Service) DismissPasswordSuggestion(ctx context.Context, p account.Principal) error {
	u, err := s.store.UserByID(ctx, p.UserID)
	if err != nil || !u.PasswordChangeSuggested {
		return err
	}
	u.PasswordChangeSuggested = false
	u.UpdatedAt = s.now()
	return s.store.UpdateUser(ctx, u)
}

func (s *Service) setPassword(ctx context.Context, userID, next string, endSessions, suggestChange bool) error {
	if err := account.ValidatePassword(next); err != nil {
		return err
	}
	u, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return err
	}
	hash, err := s.hasher.Hash(next)
	if err != nil {
		return err
	}
	u.PasswordHash = hash
	u.PasswordChangeSuggested = suggestChange
	u.UpdatedAt = s.now()
	if err := s.store.UpdateUser(ctx, u); err != nil {
		return err
	}
	if endSessions {
		return s.store.DeleteUserSessions(ctx, userID)
	}
	return nil
}

// settingSignup is the setting key of an admin's choice about self sign-up;
// its value is "on" or "off".
const settingSignup = "signup"

// SignupPolicy reports whether self sign-up is open: an admin's choice when
// one was made, the deployment's default otherwise.
func (s *Service) SignupPolicy(ctx context.Context) (account.SignupPolicy, error) {
	pol := account.SignupPolicy{Enabled: s.cfg.AllowSignup, Default: s.cfg.AllowSignup}
	set, found, err := s.store.Setting(ctx, settingSignup)
	if err != nil || !found {
		return pol, err
	}
	pol.Enabled = set.Value == "on"
	pol.Overridden = true
	pol.UpdatedBy, pol.UpdatedAt = set.UpdatedByUsername, set.UpdatedAt
	return pol, nil
}

// AdminSignupPolicy returns the sign-up policy with who chose it, for admin p.
func (s *Service) AdminSignupPolicy(ctx context.Context, p account.Principal) (account.SignupPolicy, error) {
	if !p.IsAdmin() {
		return account.SignupPolicy{}, problem.Forbidden("only admins can see sign-up settings")
	}
	return s.SignupPolicy(ctx)
}

// SetSignup records admin p's choice to open or close self sign-up. It
// replaces the deployment's default until ResetSignup.
func (s *Service) SetSignup(ctx context.Context, p account.Principal, enabled bool) (account.SignupPolicy, error) {
	if !p.IsAdmin() {
		return account.SignupPolicy{}, problem.Forbidden("only admins can change sign-up settings")
	}
	value := "off"
	if enabled {
		value = "on"
	}
	if err := s.store.PutSetting(ctx, account.Setting{Key: settingSignup, Value: value, UpdatedBy: p.UserID, UpdatedAt: s.now()}); err != nil {
		return account.SignupPolicy{}, err
	}
	return s.SignupPolicy(ctx)
}

// ResetSignup discards the admins' choice about self sign-up, so the
// deployment's default applies again.
func (s *Service) ResetSignup(ctx context.Context, p account.Principal) (account.SignupPolicy, error) {
	if !p.IsAdmin() {
		return account.SignupPolicy{}, problem.Forbidden("only admins can change sign-up settings")
	}
	if err := s.store.DeleteSetting(ctx, settingSignup); err != nil {
		return account.SignupPolicy{}, err
	}
	return s.SignupPolicy(ctx)
}

// ListUsers returns every user, for admin p.
func (s *Service) ListUsers(ctx context.Context, p account.Principal) ([]account.User, error) {
	if !p.IsAdmin() {
		return nil, problem.Forbidden("only admins can list users")
	}
	return s.store.ListUsers(ctx)
}

// UserPatch lists the user fields an admin may change; nil fields stay.
type UserPatch struct {
	DisplayName *string
	Disabled    *bool
	Role        *account.Role
}

// UpdateUser applies patch to a user on behalf of admin p. Admins cannot
// disable or demote themselves, so a deployment always keeps an admin.
func (s *Service) UpdateUser(ctx context.Context, p account.Principal, userID string, patch UserPatch) (account.User, error) {
	if !p.IsAdmin() {
		return account.User{}, problem.Forbidden("only admins can change users")
	}
	u, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return account.User{}, err
	}
	now := s.now()
	if patch.DisplayName != nil {
		u.DisplayName = *patch.DisplayName
	}
	if patch.Role != nil {
		if !patch.Role.Valid() {
			return account.User{}, problem.Invalid(account.CodeInvalidRole, "unknown role %q", *patch.Role)
		}
		if userID == p.UserID && *patch.Role != account.RoleAdmin {
			return account.User{}, problem.Forbidden("admins cannot demote themselves")
		}
		u.Role = *patch.Role
	}
	if patch.Disabled != nil {
		if userID == p.UserID && *patch.Disabled {
			return account.User{}, problem.Forbidden("admins cannot disable themselves")
		}
		switch {
		case *patch.Disabled && !u.Disabled():
			u.DisabledAt = now
		case !*patch.Disabled:
			u.DisabledAt = time.Time{}
		}
	}
	u.UpdatedAt = now
	if err := s.store.UpdateUser(ctx, u); err != nil {
		return account.User{}, err
	}
	if u.Disabled() {
		if err := s.store.DeleteUserSessions(ctx, u.ID); err != nil {
			return account.User{}, err
		}
	}
	return u, nil
}

// PairingStart is what a client shows its user after starting a pairing.
type PairingStart struct {
	ID           string
	UserCode     string
	DeviceSecret string
	ExpiresAt    time.Time
	Interval     time.Duration
}

// StartPairing registers a pairing-code request from an unauthenticated
// client. The device secret proves, when polling, that the poller started it.
func (s *Service) StartPairing(_ context.Context, info account.ClientInfo) (PairingStart, error) {
	now := s.now()
	s.pairings.PrunePairings(now)
	code, err := s.random.UserCode()
	if err != nil {
		return PairingStart{}, err
	}
	deviceSecret, err := s.random.Secret()
	if err != nil {
		return PairingStart{}, err
	}
	p := account.Pairing{
		ID:               "pr_" + s.random.ID(),
		UserCode:         code,
		DeviceSecretHash: hashSecret(deviceSecret),
		Info:             info,
		Status:           account.PairingPending,
		CreatedAt:        now,
		ExpiresAt:        now.Add(s.cfg.PairingTTL),
	}
	s.pairings.PutPairing(p)
	return PairingStart{ID: p.ID, UserCode: code, DeviceSecret: deviceSecret, ExpiresAt: p.ExpiresAt, Interval: s.cfg.PairingInterval}, nil
}

// ClientCredential is a newly issued credential, shown to the client once.
type ClientCredential struct {
	ClientID   string
	Credential string
	Username   string
	// PasswordChangeSuggested tells a client that signed in with a password
	// an admin chose to suggest replacing it.
	PasswordChangeSuggested bool
}

// PairingResult is the state a polling client sees.
type PairingResult struct {
	Status     account.PairingStatus
	Credential ClientCredential
}

// PollPairing reports a pairing's state to the client that started it. The
// first poll after approval issues the credential and consumes the pairing.
func (s *Service) PollPairing(ctx context.Context, id, deviceSecret string) (PairingResult, error) {
	now := s.now()
	p, ok := s.pairings.PairingByID(id)
	if !ok || subtle.ConstantTimeCompare([]byte(p.DeviceSecretHash), []byte(hashSecret(deviceSecret))) != 1 {
		return PairingResult{}, problem.NotFound("pairing")
	}
	if p.Status == account.PairingPending && !now.Before(p.ExpiresAt) {
		return PairingResult{Status: account.PairingExpired}, nil
	}
	if p.Status != account.PairingApproved {
		return PairingResult{Status: p.Status}, nil
	}
	u, err := s.enabledUser(ctx, p.UserID)
	if err != nil {
		return PairingResult{}, err
	}
	var issued ClientCredential
	_, err = s.pairings.UpdatePairing(id, func(cur *account.Pairing) error {
		if cur.Status != account.PairingApproved {
			return problem.New(problem.KindConflict, "pairing_consumed", "pairing was already used")
		}
		c, err := s.issueClient(ctx, u, cur.Info)
		if err != nil {
			return err
		}
		issued = c
		cur.Status = account.PairingConsumed
		cur.ClientID = c.ClientID
		return nil
	})
	if err != nil {
		return PairingResult{}, err
	}
	return PairingResult{Status: account.PairingConsumed, Credential: issued}, nil
}

// PendingPairing returns the pending, unexpired pairing with code, so the
// dashboard can show which machine asks to be approved.
func (s *Service) PendingPairing(_ context.Context, _ account.Principal, code string) (account.Pairing, error) {
	p, ok := s.pairings.PairingByCode(normalizeCode(code))
	if !ok || p.Status != account.PairingPending || !s.now().Before(p.ExpiresAt) {
		return account.Pairing{}, problem.NotFound("pairing code")
	}
	return p, nil
}

// DecidePairing approves or denies the pairing with code on behalf of p; an
// approved client connects as p's user.
func (s *Service) DecidePairing(ctx context.Context, p account.Principal, code string, approve bool) (account.Pairing, error) {
	pending, err := s.PendingPairing(ctx, p, code)
	if err != nil {
		return account.Pairing{}, err
	}
	return s.pairings.UpdatePairing(pending.ID, func(cur *account.Pairing) error {
		if cur.Status != account.PairingPending {
			return problem.NotFound("pairing code")
		}
		if approve {
			cur.Status = account.PairingApproved
			cur.UserID = p.UserID
		} else {
			cur.Status = account.PairingDenied
		}
		return nil
	})
}

// normalizeCode lets users type codes in any case and without the dash.
func normalizeCode(code string) string {
	out := make([]byte, 0, len(code))
	for i := 0; i < len(code); i++ {
		c := code[i]
		switch {
		case c >= 'a' && c <= 'z':
			out = append(out, c-'a'+'A')
		case (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'):
			out = append(out, c)
		}
	}
	if len(out) == 8 {
		return string(out[:4]) + "-" + string(out[4:])
	}
	return string(out)
}

// CreatePairingToken issues a one-time token with which a non-interactive
// client of p's user obtains a credential.
func (s *Service) CreatePairingToken(ctx context.Context, p account.Principal) (string, time.Time, error) {
	secret, err := s.random.Secret()
	if err != nil {
		return "", time.Time{}, err
	}
	token := pairingTokenPrefix + secret
	now := s.now()
	t := account.PairingToken{
		ID:        "pt_" + s.random.ID(),
		UserID:    p.UserID,
		TokenHash: hashSecret(token),
		CreatedAt: now,
		ExpiresAt: now.Add(s.cfg.PairingTokenTTL),
	}
	if err := s.store.CreatePairingToken(ctx, t); err != nil {
		return "", time.Time{}, err
	}
	return token, t.ExpiresAt, nil
}

// Exchange describes a credential request made with a pairing token or with
// a username and password.
type Exchange struct {
	PairingToken string
	Username     string
	Password     string
	Info         account.ClientInfo
}

// ExchangeCredential issues a client credential for a valid pairing token or
// username and password.
func (s *Service) ExchangeCredential(ctx context.Context, in Exchange) (ClientCredential, error) {
	var u account.User
	switch {
	case in.PairingToken != "":
		t, err := s.store.ConsumePairingToken(ctx, hashSecret(in.PairingToken), s.now())
		if problem.KindOf(err) == problem.KindNotFound {
			return ClientCredential{}, problem.Unauthenticated("pairing token is invalid, expired, or used")
		}
		if err != nil {
			return ClientCredential{}, err
		}
		if u, err = s.enabledUser(ctx, t.UserID); err != nil {
			return ClientCredential{}, err
		}
	case in.Username != "":
		var err error
		if u, err = s.checkPassword(ctx, in.Username, in.Password); err != nil {
			return ClientCredential{}, err
		}
	default:
		return ClientCredential{}, problem.Invalid("missing_credentials", "a pairing token or a username and password is required")
	}
	return s.issueClient(ctx, u, in.Info)
}

func (s *Service) issueClient(ctx context.Context, u account.User, info account.ClientInfo) (ClientCredential, error) {
	secret, err := s.random.Secret()
	if err != nil {
		return ClientCredential{}, err
	}
	credential := clientCredentialPrefix + secret
	if info.Name == "" {
		info.Name = "client"
	}
	c := account.Client{
		ID:         "cl_" + s.random.ID(),
		UserID:     u.ID,
		Name:       info.Name,
		OS:         info.OS,
		Arch:       info.Arch,
		Version:    info.Version,
		SecretHash: hashSecret(credential),
		CreatedAt:  s.now(),
	}
	if err := s.store.CreateClient(ctx, c); err != nil {
		return ClientCredential{}, err
	}
	return ClientCredential{ClientID: c.ID, Credential: credential, Username: u.Username, PasswordChangeSuggested: u.PasswordChangeSuggested}, nil
}

// ListClients returns p's clients.
func (s *Service) ListClients(ctx context.Context, p account.Principal) ([]account.Client, error) {
	return s.store.ListClients(ctx, p.UserID)
}

// RevokeClient revokes a credential owned by p, or any credential for an admin.
func (s *Service) RevokeClient(ctx context.Context, p account.Principal, clientID string) error {
	c, err := s.store.ClientByID(ctx, clientID)
	if err != nil {
		return err
	}
	if c.UserID != p.UserID && !p.IsAdmin() {
		return problem.NotFound("client")
	}
	if c.Revoked() {
		return nil
	}
	return s.store.RevokeClient(ctx, clientID, s.now())
}
