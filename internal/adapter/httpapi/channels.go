package httpapi

import (
	"net/http"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/channels"
	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/channel"
)

func (s *Server) listChannels(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	list, err := s.cfg.Channels.List(r.Context(), p, channels.ListOptions{Query: q.Get("q"), Related: q.Get("related") == "true", Agent: q.Get("agent")})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := wire.ChannelList{Channels: make([]wire.Channel, 0, len(list))}
	for _, v := range list {
		out.Channels = append(out.Channels, channelWire(v))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createChannel(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	var req wire.CreateChannelRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	v, err := s.cfg.Channels.Create(r.Context(), p, channels.NewChannel{Slug: req.Slug, Description: req.Description, System: req.System})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, channelWire(v))
}

func (s *Server) getChannel(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	v, err := s.cfg.Channels.Get(r.Context(), p, r.PathValue("ref"))
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, channelWire(v))
}

func (s *Server) updateChannel(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	var req wire.UpdateChannelRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	v, err := s.cfg.Channels.UpdateDescription(r.Context(), p, r.PathValue("ref"), req.Description)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, channelWire(v))
}

func (s *Server) deleteChannel(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	if err := s.cfg.Channels.Delete(r.Context(), p, r.PathValue("ref")); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listMembers(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	list, err := s.cfg.Channels.Members(r.Context(), p, r.PathValue("ref"))
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := wire.MemberList{Members: make([]wire.Member, 0, len(list))}
	for _, m := range list {
		out.Members = append(out.Members, wire.Member{Agent: agentWire(registry.Status{Agent: m.Agent, Online: m.Online}, p), JoinedAt: m.JoinedAt.UTC()})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) addMember(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	var req wire.AddMemberRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	res, err := s.cfg.Channels.AddMember(r.Context(), p, r.PathValue("ref"), req.Agent)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := wire.AddMemberResponse{Joined: res.Joined}
	status := http.StatusOK
	if res.Invitation != nil {
		inv := invitationWire(*res.Invitation, p.UserID)
		out.Invitation = &inv
		status = http.StatusAccepted
	}
	writeJSON(w, status, out)
}

func (s *Server) removeMember(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	if err := s.cfg.Channels.RemoveMember(r.Context(), p, r.PathValue("ref"), r.PathValue("agent")); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listInvitations(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	list, err := s.cfg.Channels.ListInvitations(r.Context(), p, channel.InvitationStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := wire.InvitationList{Invitations: make([]wire.Invitation, 0, len(list))}
	for _, v := range list {
		out.Invitations = append(out.Invitations, invitationWire(v, p.UserID))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) decideInvitation(accept bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.auth(w, r)
		if !ok {
			return
		}
		if err := s.cfg.Channels.Decide(r.Context(), p, r.PathValue("id"), accept); err != nil {
			writeErr(w, s.cfg.Log, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
