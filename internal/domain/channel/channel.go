// Package channel defines channels, the scope in which agents discover and
// message each other, together with memberships, invitations, and the rules
// for naming and managing them.
package channel

import (
	"regexp"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// The default channel, created by the first migration. Every new agent joins
// it unless its owner opts out.
const (
	DefaultID   = "ch_general"
	DefaultSlug = "general"
)

// Channel is a communication and discovery scope.
type Channel struct {
	ID string
	// Namespace is empty for system channels and otherwise the owner's
	// username. Team and project namespaces may join it later.
	Namespace     string
	Slug          string
	Description   string
	OwnerID       string
	OwnerUsername string
	IsDefault     bool
	CreatedAt     time.Time
}

// Name returns the channel's globally unique name: the slug for system
// channels, "<namespace>/<slug>" otherwise.
func (c Channel) Name() string {
	if c.Namespace == "" {
		return c.Slug
	}
	return c.Namespace + "/" + c.Slug
}

// System reports whether the channel belongs to the system rather than a user.
func (c Channel) System() bool { return c.Namespace == "" }

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Problem codes reported by this package.
const (
	CodeInvalidSlug   = "invalid_channel_slug"
	CodeInvalidName   = "invalid_channel_name"
	CodeNameTaken     = "channel_name_taken"
	CodeNotInChannel  = "not_in_channel"
	CodeDefaultLocked = "default_channel_locked"
)

// MaxDescriptionLength bounds the description length in bytes.
const MaxDescriptionLength = 1024

// ValidateSlug reports whether slug is a well-formed channel slug.
func ValidateSlug(slug string) error {
	if !slugPattern.MatchString(slug) {
		return problem.Invalid(CodeInvalidSlug, "channel name must match %s", slugPattern)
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

// ParseName splits a channel name into namespace and slug. The namespace is a
// username, so it is normalized like one.
func ParseName(name string) (namespace, slug string, err error) {
	ns, s, found := strings.Cut(strings.TrimSpace(name), "/")
	if !found {
		ns, s = "", ns
	}
	ns = account.NormalizeUsername(ns)
	if found && ns == "" {
		return "", "", problem.Invalid(CodeInvalidName, "channel name %q has an empty prefix", name)
	}
	if err := ValidateSlug(s); err != nil {
		return "", "", err
	}
	return ns, s, nil
}

// CanManage reports whether p may change, delete, or manage the members of c.
// System channels are managed by admins only.
func CanManage(p account.Principal, c Channel) bool {
	return p.IsAdmin() || (c.OwnerID != "" && c.OwnerID == p.UserID)
}

// CanJoinDirectly reports whether p may add one of p's own agents to c without
// an invitation: c is the default channel or p manages c.
func CanJoinDirectly(p account.Principal, c Channel) bool {
	return c.IsDefault || CanManage(p, c)
}

// Membership records that an agent belongs to a channel.
type Membership struct {
	ChannelID string
	AgentID   string
	JoinedAt  time.Time
}

// InvitationStatus is the state of an invitation.
type InvitationStatus string

// Invitation states.
const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationDeclined InvitationStatus = "declined"
	InvitationCanceled InvitationStatus = "canceled"
)

// Invitation asks the owner of an agent to let it join a channel.
type Invitation struct {
	ID        string
	ChannelID string
	AgentID   string
	InvitedBy string
	Status    InvitationStatus
	CreatedAt time.Time
	DecidedAt time.Time
}
