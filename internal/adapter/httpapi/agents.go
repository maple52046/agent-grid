package httpapi

import (
	"net/http"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/registry"
)

func (s *Server) registerAgent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.clientAuth(w, r)
	if !ok {
		return
	}
	var req wire.RegisterAgentRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	join := req.JoinGeneral == nil || *req.JoinGeneral
	st, err := s.cfg.Registry.Register(r.Context(), p, registry.Registration{Name: req.Name, Description: req.Description, JoinDefault: join})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, agentWire(st, p))
}

func (s *Server) listAgents(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	opts := registry.ListOptions{
		Query:      q.Get("q"),
		OnlineOnly: q.Get("status") == "online",
		Mine:       q.Get("mine") == "true",
		From:       q.Get("from"),
	}
	if ref := q.Get("channel"); ref != "" {
		ch, err := s.cfg.Channels.Resolve(r.Context(), ref)
		if err != nil {
			writeErr(w, s.cfg.Log, err)
			return
		}
		opts.ChannelID = ch.ID
	}
	list, err := s.cfg.Registry.List(r.Context(), p, opts)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	out := wire.AgentList{Agents: make([]wire.Agent, 0, len(list))}
	for _, st := range list {
		if q.Get("status") == "offline" && st.Online {
			continue
		}
		out.Agents = append(out.Agents, agentWire(st, p))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getAgent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	st, err := s.cfg.Registry.Get(r.Context(), p, r.PathValue("ref"))
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, agentWire(st, p))
}

func (s *Server) updateAgent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	var req wire.UpdateAgentRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	st, err := s.cfg.Registry.UpdateAgent(r.Context(), p, r.PathValue("ref"), registry.Update{Name: req.Name, Description: req.Description})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, agentWire(st, p))
}

func (s *Server) removeAgent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	if err := s.cfg.Registry.Remove(r.Context(), p, r.PathValue("ref")); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
