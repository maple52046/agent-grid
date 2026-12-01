// Package wire defines the JSON shapes of the AgentGrid HTTP API. The server
// handlers and the client share them so both ends agree on field names.
package wire

import "time"

// Error is the body of every error response.
type Error struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody carries a failure's category, stable code, and message.
type ErrorBody struct {
	Kind    string `json:"kind"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Limits are the server's messaging limits.
type Limits struct {
	ConcurrencyPerAgent   int `json:"concurrency_per_agent"`
	PendingPerAgent       int `json:"pending_per_agent"`
	DefaultTimeoutSeconds int `json:"default_timeout_seconds"`
	MaxTimeoutSeconds     int `json:"max_timeout_seconds"`
	LongPollSeconds       int `json:"long_poll_seconds"`
	HeartbeatSeconds      int `json:"heartbeat_seconds"`
	OfflineAfterSeconds   int `json:"offline_after_seconds"`
	MaxRequestBytes       int `json:"max_request_bytes"`
	MaxResultBytes        int `json:"max_result_bytes"`
}

// ServerInfo describes the server.
type ServerInfo struct {
	Version string    `json:"version"`
	Time    time.Time `json:"time"`
	Limits  Limits    `json:"limits"`
	// SignupEnabled reports whether people may create their own accounts.
	SignupEnabled bool `json:"signup_enabled"`
}

// User is a user account.
type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	Disabled    bool      `json:"disabled"`
	CreatedAt   time.Time `json:"created_at"`
}

// Me is the authenticated principal.
type Me struct {
	User User `json:"user"`
	// ClientID is set when the request used a client credential.
	ClientID string `json:"client_id,omitempty"`
	// PasswordChangeSuggested is set while the user's password is one an
	// admin chose.
	PasswordChangeSuggested bool `json:"password_change_suggested"`
}

// LoginRequest signs in to the dashboard.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// SignupRequest creates an account for the person sending it.
type SignupRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// SignupSettings is the self sign-up policy as admins see it.
type SignupSettings struct {
	Enabled bool `json:"enabled"`
	// Default is the deployment's setting, which applies while Source is
	// "default".
	Default bool `json:"default"`
	// Source is "default" or "admin".
	Source string `json:"source"`
	// UpdatedBy and UpdatedAt are set when Source is "admin".
	UpdatedBy string     `json:"updated_by,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// SetSignupRequest opens or closes self sign-up.
type SetSignupRequest struct {
	Enabled bool `json:"enabled"`
}

// CreateUserRequest creates a user.
type CreateUserRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

// UpdateUserRequest changes a user; absent fields stay.
type UpdateUserRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	Disabled    *bool   `json:"disabled,omitempty"`
	Role        *string `json:"role,omitempty"`
}

// SetPasswordRequest is an admin's password reset.
type SetPasswordRequest struct {
	Password string `json:"password"`
}

// ChangePasswordRequest changes the caller's own password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// UpdateProfileRequest changes the caller's profile.
type UpdateProfileRequest struct {
	DisplayName string `json:"display_name"`
}

// ClientInfo describes a client machine.
type ClientInfo struct {
	Name    string `json:"name"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
	Version string `json:"version"`
}

// StartPairingRequest starts a pairing-code request.
type StartPairingRequest struct {
	Client ClientInfo `json:"client"`
}

// StartPairingResponse is what the client shows its user.
type StartPairingResponse struct {
	PairingID       string    `json:"pairing_id"`
	UserCode        string    `json:"user_code"`
	DeviceSecret    string    `json:"device_secret"`
	VerificationURL string    `json:"verification_url"`
	ExpiresAt       time.Time `json:"expires_at"`
	IntervalSeconds int       `json:"interval_seconds"`
}

// PollPairingRequest polls a pairing.
type PollPairingRequest struct {
	DeviceSecret string `json:"device_secret"`
}

// PollPairingResponse reports a pairing's state and, once, the credential.
type PollPairingResponse struct {
	Status     string      `json:"status"`
	Credential *Credential `json:"credential,omitempty"`
}

// Pairing is a pending pairing as the approving user sees it.
type Pairing struct {
	UserCode  string     `json:"user_code"`
	Client    ClientInfo `json:"client"`
	ExpiresAt time.Time  `json:"expires_at"`
}

// DecidePairingRequest approves or denies a pairing code.
type DecidePairingRequest struct {
	UserCode string `json:"user_code"`
	Approve  bool   `json:"approve"`
}

// PairingToken is a one-time pairing token.
type PairingToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// ExchangeRequest trades a pairing token, or a username and password, for a
// client credential.
type ExchangeRequest struct {
	PairingToken string     `json:"pairing_token,omitempty"`
	Username     string     `json:"username,omitempty"`
	Password     string     `json:"password,omitempty"`
	Client       ClientInfo `json:"client"`
}

// Credential is a newly issued client credential.
type Credential struct {
	ClientID   string `json:"client_id"`
	Credential string `json:"credential"`
	Username   string `json:"username"`
	// PasswordChangeSuggested is set when the password used was one an
	// admin chose.
	PasswordChangeSuggested bool `json:"password_change_suggested,omitempty"`
}

// Client is a connected client.
type Client struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	OS         string     `json:"os"`
	Arch       string     `json:"arch"`
	Version    string     `json:"version"`
	CreatedAt  time.Time  `json:"created_at"`
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
	Revoked    bool       `json:"revoked"`
	Online     bool       `json:"online"`
}

// ClientList lists clients.
type ClientList struct {
	Clients []Client `json:"clients"`
}

// Agent is a registered agent.
type Agent struct {
	ID            string     `json:"id"`
	Ref           string     `json:"ref"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	OwnerID       string     `json:"owner_id"`
	OwnerUsername string     `json:"owner_username"`
	ClientID      string     `json:"client_id,omitempty"`
	Online        bool       `json:"online"`
	LastSeenAt    *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// AgentList lists agents.
type AgentList struct {
	Agents []Agent `json:"agents"`
}

// RegisterAgentRequest registers an agent for the calling client.
type RegisterAgentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// JoinGeneral defaults to true.
	JoinGeneral *bool `json:"join_general,omitempty"`
}

// UpdateAgentRequest changes an agent; absent fields stay.
type UpdateAgentRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// Channel is a channel as the caller sees it.
type Channel struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Namespace      string    `json:"namespace"`
	Slug           string    `json:"slug"`
	Description    string    `json:"description"`
	OwnerUsername  string    `json:"owner_username,omitempty"`
	System         bool      `json:"system"`
	IsDefault      bool      `json:"is_default"`
	MemberCount    int       `json:"member_count"`
	OnlineCount    int       `json:"online_count"`
	MembersVisible bool      `json:"members_visible"`
	IsMember       bool      `json:"is_member"`
	CreatedAt      time.Time `json:"created_at"`
}

// ChannelList lists channels.
type ChannelList struct {
	Channels []Channel `json:"channels"`
}

// CreateChannelRequest creates a channel. Only admins may set System.
type CreateChannelRequest struct {
	Slug        string `json:"slug"`
	Description string `json:"description"`
	System      bool   `json:"system"`
}

// UpdateChannelRequest changes a channel.
type UpdateChannelRequest struct {
	Description string `json:"description"`
}

// Member is a channel member.
type Member struct {
	Agent
	JoinedAt time.Time `json:"joined_at"`
}

// MemberList lists channel members.
type MemberList struct {
	Members []Member `json:"members"`
}

// AddMemberRequest adds or invites an agent.
type AddMemberRequest struct {
	Agent string `json:"agent"`
}

// AddMemberResponse reports whether the agent joined or was invited.
type AddMemberResponse struct {
	Joined     bool        `json:"joined"`
	Invitation *Invitation `json:"invitation,omitempty"`
}

// Invitation is an invitation for an agent to join a channel.
type Invitation struct {
	ID          string     `json:"id"`
	ChannelID   string     `json:"channel_id"`
	ChannelName string     `json:"channel_name"`
	AgentID     string     `json:"agent_id"`
	AgentRef    string     `json:"agent_ref"`
	InvitedBy   string     `json:"invited_by"`
	Status      string     `json:"status"`
	Incoming    bool       `json:"incoming"`
	CreatedAt   time.Time  `json:"created_at"`
	DecidedAt   *time.Time `json:"decided_at,omitempty"`
}

// InvitationList lists invitations.
type InvitationList struct {
	Invitations []Invitation `json:"invitations"`
}

// SendMessageRequest sends a message.
type SendMessageRequest struct {
	Channel        string `json:"channel"`
	From           string `json:"from"`
	To             string `json:"to"`
	Content        string `json:"content"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
	CorrelationID  string `json:"correlation_id,omitempty"`
}

// Message is a message and, once finished, its reply.
type Message struct {
	ID            string     `json:"id"`
	Channel       string     `json:"channel"`
	From          string     `json:"from"`
	To            string     `json:"to"`
	Content       string     `json:"content"`
	Reply         string     `json:"reply,omitempty"`
	Status        string     `json:"status"`
	ErrorCode     string     `json:"error_code,omitempty"`
	ErrorMessage  string     `json:"error_message,omitempty"`
	CorrelationID string     `json:"correlation_id"`
	CreatedAt     time.Time  `json:"created_at"`
	DeadlineAt    time.Time  `json:"deadline_at"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
}

// ClientSessionRequest starts a client session.
type ClientSessionRequest struct {
	Client ClientInfo `json:"client"`
	Agents []string   `json:"agents"`
}

// ClientSessionResponse configures a client session.
type ClientSessionResponse struct {
	ClientID string `json:"client_id"`
	Limits   Limits `json:"limits"`
}

// HeartbeatRequest keeps a client's agents online.
type HeartbeatRequest struct {
	Agents []string `json:"agents"`
}

// Delivery is a claimed message handed to a client.
type Delivery struct {
	MessageID     string `json:"message_id"`
	Channel       string `json:"channel"`
	From          string `json:"from"`
	AgentID       string `json:"agent_id"`
	AgentRef      string `json:"agent_ref"`
	Content       string `json:"content"`
	CorrelationID string `json:"correlation_id"`
	// TimeoutMillis is the time left until the deadline, so clients need not
	// trust their clock to agree with the server's.
	TimeoutMillis int64 `json:"timeout_ms"`
}

// InboxResponse carries claimed messages.
type InboxResponse struct {
	Deliveries []Delivery `json:"deliveries"`
}

// ReplyRequest reports a message's outcome.
type ReplyRequest struct {
	Status       string `json:"status"`
	Content      string `json:"content,omitempty"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// Reply statuses.
const (
	ReplyCompleted = "completed"
	ReplyFailed    = "failed"
)
