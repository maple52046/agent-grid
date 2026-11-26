package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/maple52046/agent-grid/internal/adapter/wire"
	"github.com/maple52046/agent-grid/internal/app/messaging"
	"github.com/maple52046/agent-grid/internal/app/registry"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	var req wire.SendMessageRequest
	if !decode(w, r, int64(s.cfg.Messaging.Limits().MaxRequestBytes), &req) {
		return
	}
	m, err := s.cfg.Messaging.Send(r.Context(), p, messaging.SendInput{
		Channel:       req.Channel,
		From:          req.From,
		To:            req.To,
		Content:       req.Content,
		Timeout:       time.Duration(req.TimeoutSeconds) * time.Second,
		CorrelationID: req.CorrelationID,
	})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusAccepted, messageWire(m))
}

// waitParam parses the "wait" query parameter in seconds.
func waitParam(r *http.Request) (time.Duration, error) {
	v := r.URL.Query().Get("wait")
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, problem.Invalid("invalid_wait", "wait must be a non-negative number of seconds")
	}
	return time.Duration(n) * time.Second, nil
}

func (s *Server) getMessage(w http.ResponseWriter, r *http.Request) {
	p, ok := s.auth(w, r)
	if !ok {
		return
	}
	wait, err := waitParam(r)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	m, err := s.cfg.Messaging.Get(r.Context(), p, r.PathValue("id"), wait)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, messageWire(m))
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request) {
	p, ok := s.clientAuth(w, r)
	if !ok {
		return
	}
	var req wire.ClientSessionRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	if err := s.cfg.Registry.StartSession(r.Context(), p, registry.Session{Info: infoDomain(req.Client), AgentIDs: req.Agents}); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, wire.ClientSessionResponse{ClientID: p.ClientID, Limits: limitsWire(s.cfg.Messaging.Limits())})
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	p, ok := s.clientAuth(w, r)
	if !ok {
		return
	}
	var req wire.HeartbeatRequest
	if !decode(w, r, defaultBodyLimit, &req) {
		return
	}
	if err := s.cfg.Registry.Heartbeat(r.Context(), p, req.Agents); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) disconnect(w http.ResponseWriter, r *http.Request) {
	p, ok := s.clientAuth(w, r)
	if !ok {
		return
	}
	s.cfg.Registry.Disconnect(p)
	w.WriteHeader(http.StatusNoContent)
}

// slotsParam parses repeated "slot=<agent-id>:<n>" query parameters.
func slotsParam(r *http.Request) (map[string]int, error) {
	slots := make(map[string]int)
	for _, v := range r.URL.Query()["slot"] {
		id, n, ok := strings.Cut(v, ":")
		count, err := strconv.Atoi(n)
		if !ok || id == "" || err != nil || count < 0 {
			return nil, problem.Invalid("invalid_slot", "slot must be <agent-id>:<count>")
		}
		slots[id] = count
	}
	return slots, nil
}

func (s *Server) inbox(w http.ResponseWriter, r *http.Request) {
	p, ok := s.clientAuth(w, r)
	if !ok {
		return
	}
	slots, err := slotsParam(r)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	wait, err := waitParam(r)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	s.cfg.Registry.Seen(p)
	msgs, err := s.cfg.Messaging.Inbox(r.Context(), p, slots, wait)
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	if len(msgs) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	now := s.cfg.Now()
	out := wire.InboxResponse{Deliveries: make([]wire.Delivery, 0, len(msgs))}
	for _, m := range msgs {
		out.Deliveries = append(out.Deliveries, wire.Delivery{
			MessageID:     m.ID,
			Channel:       m.ChannelName,
			From:          m.SenderRef,
			AgentID:       m.ReceiverAgentID,
			AgentRef:      m.ReceiverRef,
			Content:       m.Content,
			CorrelationID: m.CorrelationID,
			TimeoutMillis: max(m.DeadlineAt.Sub(now).Milliseconds(), 0),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) startMessage(w http.ResponseWriter, r *http.Request) {
	p, ok := s.clientAuth(w, r)
	if !ok {
		return
	}
	if err := s.cfg.Messaging.Start(r.Context(), p, r.PathValue("id")); err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// replyOverhead leaves room for the JSON envelope and escaping around a
// reply of the maximum result size.
const replyOverhead = 64 << 10

func (s *Server) replyMessage(w http.ResponseWriter, r *http.Request) {
	p, ok := s.clientAuth(w, r)
	if !ok {
		return
	}
	var req wire.ReplyRequest
	// JSON escaping can grow text up to six-fold, so the body limit is set for
	// a fully escaped reply; the content itself is checked against the result
	// limit by the use case.
	if !decode(w, r, int64(6*s.cfg.Messaging.Limits().MaxResultBytes+replyOverhead), &req) {
		return
	}
	err := s.cfg.Messaging.Reply(r.Context(), p, r.PathValue("id"), messaging.Reply{
		OK:           req.Status == wire.ReplyCompleted,
		Content:      req.Content,
		ErrorCode:    req.ErrorCode,
		ErrorMessage: req.ErrorMessage,
	})
	if err != nil {
		writeErr(w, s.cfg.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
