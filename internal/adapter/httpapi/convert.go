package httpapi

import (
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/channels"
	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/message"
)

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

func seconds(d time.Duration) int { return int(d / time.Second) }

func limitsWire(l message.Limits) wire.Limits {
	return wire.Limits{
		ConcurrencyPerAgent:   l.ConcurrencyPerAgent,
		PendingPerAgent:       l.PendingPerAgent,
		DefaultTimeoutSeconds: seconds(l.DefaultTimeout),
		MaxTimeoutSeconds:     seconds(l.MaxTimeout),
		LongPollSeconds:       seconds(l.LongPoll),
		HeartbeatSeconds:      seconds(l.Heartbeat),
		OfflineAfterSeconds:   seconds(l.OfflineAfter),
		MaxRequestBytes:       l.MaxRequestBytes,
		MaxResultBytes:        l.MaxResultBytes,
	}
}

func userWire(u account.User) wire.User {
	return wire.User{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, Role: string(u.Role), Disabled: u.Disabled(), CreatedAt: u.CreatedAt.UTC()}
}

// meWire describes the signed-in user u to that user, who alone sees whether
// a password change is suggested.
func meWire(u account.User, clientID string) wire.Me {
	return wire.Me{User: userWire(u), ClientID: clientID, PasswordChangeSuggested: u.PasswordChangeSuggested}
}

func signupWire(pol account.SignupPolicy) wire.SignupSettings {
	out := wire.SignupSettings{Enabled: pol.Enabled, Default: pol.Default, Source: "default"}
	if pol.Overridden {
		out.Source, out.UpdatedBy, out.UpdatedAt = "admin", pol.UpdatedBy, timePtr(pol.UpdatedAt)
	}
	return out
}

// agentWire converts an agent for viewer; the client that serves an agent is
// shown to its owner and admins only.
func agentWire(st registry.Status, viewer account.Principal) wire.Agent {
	a := wire.Agent{
		ID:            st.ID,
		Ref:           st.Ref(),
		Name:          st.Name,
		Description:   st.Description,
		OwnerID:       st.OwnerID,
		OwnerUsername: st.OwnerUsername,
		Online:        st.Online,
		LastSeenAt:    timePtr(st.LastSeenAt),
		CreatedAt:     st.CreatedAt.UTC(),
	}
	if viewer.IsAdmin() || viewer.UserID == st.OwnerID {
		a.ClientID = st.ClientID
	}
	return a
}

func channelWire(v channels.View) wire.Channel {
	return wire.Channel{
		ID:             v.ID,
		Name:           v.Name(),
		Namespace:      v.Namespace,
		Slug:           v.Slug,
		Description:    v.Description,
		OwnerUsername:  v.OwnerUsername,
		System:         v.System(),
		IsDefault:      v.IsDefault,
		MemberCount:    v.MemberCount,
		OnlineCount:    v.OnlineCount,
		MembersVisible: v.MembersVisible,
		IsMember:       v.IsMember,
		CreatedAt:      v.CreatedAt.UTC(),
	}
}

func invitationWire(v channels.InvitationView, viewerID string) wire.Invitation {
	return wire.Invitation{
		ID:          v.ID,
		ChannelID:   v.ChannelID,
		ChannelName: v.ChannelName,
		AgentID:     v.AgentID,
		AgentRef:    v.AgentRef,
		InvitedBy:   v.InvitedByUsername,
		Status:      string(v.Status),
		Incoming:    v.AgentOwnerID == viewerID,
		CreatedAt:   v.CreatedAt.UTC(),
		DecidedAt:   timePtr(v.DecidedAt),
	}
}

func messageWire(m message.Message) wire.Message {
	return wire.Message{
		ID:            m.ID,
		Channel:       m.ChannelName,
		From:          m.SenderRef,
		To:            m.ReceiverRef,
		Content:       m.Content,
		Reply:         m.Reply,
		Status:        string(m.Status),
		ErrorCode:     m.ErrorCode,
		ErrorMessage:  m.ErrorMessage,
		CorrelationID: m.CorrelationID,
		CreatedAt:     m.CreatedAt.UTC(),
		DeadlineAt:    m.DeadlineAt.UTC(),
		FinishedAt:    timePtr(m.FinishedAt),
	}
}

func infoDomain(c wire.ClientInfo) account.ClientInfo {
	return account.ClientInfo{Name: c.Name, OS: c.OS, Arch: c.Arch, Version: c.Version}
}

func infoWire(c account.ClientInfo) wire.ClientInfo {
	return wire.ClientInfo{Name: c.Name, OS: c.OS, Arch: c.Arch, Version: c.Version}
}
