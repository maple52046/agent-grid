// Package account defines users and their roles, dashboard sessions, and the
// revocable client credentials that connect local agents to AgentGrid.
package account

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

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
	// PasswordChangeSuggested is set while the password is one an admin chose,
	// so the dashboard suggests replacing it at the next sign-in.
	PasswordChangeSuggested bool
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// Disabled reports whether the user may no longer sign in or connect clients.
func (u User) Disabled() bool { return !u.DisabledAt.IsZero() }

// usernamePattern applies after NormalizeUsername. Usernames prefix agent and
// channel names, which are lowercase, so they are stored lowercase too.
// Usernames cannot be changed once created.
var usernamePattern = regexp.MustCompile(`^[a-z0-9]{2,12}$`)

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
	CodeSignupDisabled  = "signup_disabled"
)

// Password policy for new passwords, counted in characters.
const (
	MinPasswordChars = 6
	MaxPasswordChars = 36
	// MinPasswordKinds is how many of digits, uppercase letters, lowercase
	// letters, and symbols a new password must mix.
	MinPasswordKinds = 2
)

// MaxPasswordBytes bounds any password the server hashes, including at sign-in,
// to cap hashing cost per request. It is looser than the policy for new
// passwords so that passwords set under an earlier policy keep working.
const MaxPasswordBytes = 256

// NormalizeUsername returns the stored form of a username as typed: trimmed
// and lowercase, so "Alice" and "alice" name the same user.
func NormalizeUsername(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// ValidateUsername reports whether name, already normalized, is a well-formed,
// unreserved username.
func ValidateUsername(name string) error {
	if !usernamePattern.MatchString(name) {
		return problem.Invalid(CodeInvalidUsername, "username must be 2 to 12 letters or digits")
	}
	if reservedNames[name] {
		return problem.Invalid(CodeReservedName, "username %q is reserved", name)
	}
	return nil
}

// ValidatePassword reports whether pw satisfies the policy for new passwords.
func ValidatePassword(pw string) error {
	if n := utf8.RuneCountInString(pw); n < MinPasswordChars || n > MaxPasswordChars {
		return problem.Invalid(CodeWeakPassword, "password must be %d to %d characters long", MinPasswordChars, MaxPasswordChars)
	}
	if passwordKinds(pw) < MinPasswordKinds {
		return problem.Invalid(CodeWeakPassword, "password must mix at least %d of digits, uppercase letters, lowercase letters, and symbols", MinPasswordKinds)
	}
	return nil
}

// passwordKinds counts which of digits, uppercase ASCII letters, lowercase
// ASCII letters, and symbols (every other character) pw contains.
func passwordKinds(pw string) int {
	var digit, upper, lower, symbol int
	for _, r := range pw {
		switch {
		case r >= '0' && r <= '9':
			digit = 1
		case r >= 'A' && r <= 'Z':
			upper = 1
		case r >= 'a' && r <= 'z':
			lower = 1
		default:
			symbol = 1
		}
	}
	return digit + upper + lower + symbol
}

// Setting is a server-wide option an admin set in the dashboard.
type Setting struct {
	Key   string
	Value string
	// UpdatedBy is the ID of the admin who set it; UpdatedByUsername is that
	// admin's username, empty once the admin is deleted.
	UpdatedBy         string
	UpdatedByUsername string
	UpdatedAt         time.Time
}

// SignupPolicy says whether people may create their own accounts and where
// that answer comes from.
type SignupPolicy struct {
	Enabled bool
	// Default is the deployment's setting, which applies until an admin
	// chooses otherwise.
	Default bool
	// Overridden is set when an admin's choice replaces Default; UpdatedBy
	// (a username) and UpdatedAt then record who chose and when.
	Overridden bool
	UpdatedBy  string
	UpdatedAt  time.Time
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
