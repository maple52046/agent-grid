// Package account defines users and their roles, dashboard sessions, and the
// revocable client credentials that connect local agents to AgentGrid.
package account

import (
	"regexp"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Role is a user's permission level.
type Role string

// Roles.
const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool { return r == RoleAdmin || r == RoleUser }

// User is a person who owns agents and channels.
type User struct {
	ID          string
	Username    string
	DisplayName string
	Role        Role
	// PasswordHash is an encoded Argon2id hash; never the password itself.
	PasswordHash string
	// DisabledAt is zero while the user is enabled.
	DisabledAt time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Disabled reports whether the user may no longer sign in or connect clients.
func (u User) Disabled() bool { return !u.DisabledAt.IsZero() }

// usernamePattern keeps usernames usable as a channel-name prefix: no "/",
// no "@" (they are not e-mail addresses), and no "." to keep names flat.
var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,31}$`)

// reservedNames are names of system channels and of future namespace kinds,
// which would make channel names ambiguous if users could claim them.
var reservedNames = map[string]bool{
	"general": true,
	"admin":   true,
	"system":  true,
	"api":     true,
	"team":    true,
	"project": true,
}

// Problem codes reported by this package.
const (
	CodeInvalidUsername = "invalid_username"
	CodeReservedName    = "reserved_name"
	CodeWeakPassword    = "weak_password"
	CodeUsernameTaken   = "username_taken"
	CodeInvalidRole     = "invalid_role"
)

// Password length bounds. The upper bound caps hashing cost per request.
const (
	MinPasswordLength = 8
	MaxPasswordLength = 256
)

// ValidateUsername reports whether name is a well-formed, unreserved username.
func ValidateUsername(name string) error {
	if !usernamePattern.MatchString(name) {
		return problem.Invalid(CodeInvalidUsername, "username must match %s", usernamePattern)
	}
	if reservedNames[name] {
		return problem.Invalid(CodeReservedName, "username %q is reserved", name)
	}
	return nil
}

// ValidatePassword reports whether pw satisfies the length policy.
func ValidatePassword(pw string) error {
	if len(pw) < MinPasswordLength || len(pw) > MaxPasswordLength {
		return problem.Invalid(CodeWeakPassword, "password must be %d to %d bytes long", MinPasswordLength, MaxPasswordLength)
	}
	return nil
}

// Principal is the authenticated identity behind a request.
type Principal struct {
	UserID   string
	Username string
	Role     Role
	// ClientID is set when the request carries a client credential and empty
	// for dashboard sessions.
	ClientID string
}

// IsAdmin reports whether the principal has the admin role.
func (p Principal) IsAdmin() bool { return p.Role == RoleAdmin }

// Client is a connected AgentGrid client and its revocable credential.
type Client struct {
	ID      string
	UserID  string
	Name    string
	OS      string
	Arch    string
	Version string
	// SecretHash is the SHA-256 of the credential; the credential itself is
	// shown to the client once and never stored.
	SecretHash string
	CreatedAt  time.Time
	LastSeenAt time.Time
	RevokedAt  time.Time
}

// Revoked reports whether the credential has been revoked.
func (c Client) Revoked() bool { return !c.RevokedAt.IsZero() }

// ClientInfo describes the machine a client runs on.
type ClientInfo struct {
	Name    string
	OS      string
	Arch    string
	Version string
}

// Session is a signed-in dashboard session.
type Session struct {
	// IDHash is the SHA-256 of the cookie value.
	IDHash     string
	UserID     string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	LastSeenAt time.Time
}

// PairingToken is a one-time token, created in the dashboard, that a
// non-interactive client exchanges for a credential.
type PairingToken struct {
	ID        string
	UserID    string
	TokenHash string
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    time.Time
}

// PairingStatus is the state of a pairing-code request.
type PairingStatus string

// Pairing states.
const (
	PairingPending  PairingStatus = "pending"
	PairingApproved PairingStatus = "approved"
	PairingDenied   PairingStatus = "denied"
	PairingExpired  PairingStatus = "expired"
	PairingConsumed PairingStatus = "consumed"
)

// Pairing is a client's request to be approved in the dashboard by the user
// who reads its code.
type Pairing struct {
	ID               string
	UserCode         string
	DeviceSecretHash string
	Info             ClientInfo
	Status           PairingStatus
	// UserID and ClientID are set on approval.
	UserID   string
	ClientID string
	// Credential is held only between approval and the client's next poll.
	Credential string
	CreatedAt  time.Time
	ExpiresAt  time.Time
}
