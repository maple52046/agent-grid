// Package agent defines registered agents, how they are named and referred
// to, and when they count as online.
package agent

import (
	"regexp"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Agent is a registered agent. Its runtime, model, and secrets stay on the
// client machine and are not part of the registry.
type Agent struct {
	ID            string
	OwnerID       string
	OwnerUsername string
	// ClientID is the client that registered the agent and delivers its messages.
	ClientID    string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// LastSeenAt is persisted at a coarse interval; live presence is tracked
	// in memory.
	LastSeenAt time.Time
}

// Ref returns the agent's human-readable reference, "<username>/<name>".
func (a Agent) Ref() string { return a.OwnerUsername + "/" + a.Name }

// namePattern matches channel slugs too, so "<username>/<name>" references
// read the same way for agents and channels.
var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Problem codes reported by this package.
const (
	CodeInvalidName = "invalid_agent_name"
	CodeInvalidRef  = "invalid_agent_ref"
	CodeNameTaken   = "agent_name_taken"
)

// MaxDescriptionLength bounds the description length in bytes.
const MaxDescriptionLength = 1024

// ValidateName reports whether name is a well-formed agent name.
func ValidateName(name string) error {
	if !namePattern.MatchString(name) {
		return problem.Invalid(CodeInvalidName, "agent name must match %s", namePattern)
	}
	return nil
}

// ValidateDescription reports whether d fits the length limit.
func ValidateDescription(d string) error {
	if len(d) > MaxDescriptionLength {
		return problem.Invalid("invalid_description", "description must be at most %d bytes", MaxDescriptionLength)
	}
	return nil
}

// Ref identifies an agent either by ID or by "<username>/<name>".
type Ref struct {
	ID       string
	Username string
	Name     string
}

// ParseRef parses s as an agent reference. A value containing "/" is a
// "<username>/<name>" reference; any other value is an agent ID.
func ParseRef(s string) (Ref, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Ref{}, problem.Invalid(CodeInvalidRef, "agent reference is empty")
	}
	username, name, found := strings.Cut(s, "/")
	if !found {
		return Ref{ID: s}, nil
	}
	if username == "" || name == "" || strings.Contains(name, "/") {
		return Ref{}, problem.Invalid(CodeInvalidRef, "agent reference %q must be an ID or <username>/<name>", s)
	}
	return Ref{Username: account.NormalizeUsername(username), Name: name}, nil
}

// Online reports whether an agent last seen at lastSeen is online at now.
func Online(lastSeen, now time.Time, offlineAfter time.Duration) bool {
	return !lastSeen.IsZero() && now.Sub(lastSeen) < offlineAfter
}
