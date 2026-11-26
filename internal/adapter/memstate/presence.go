package memstate

import (
	"slices"
	"sync"
	"time"
)

// Presence tracks when clients and the agents they serve were last seen. It
// implements registry.Presence and is safe for concurrent use.
type Presence struct {
	mu      sync.Mutex
	clients map[string]*clientPresence
	agents  map[string]agentPresence
}

type clientPresence struct {
	seen   time.Time
	agents []string
}

type agentPresence struct {
	clientID string
	seen     time.Time
}

// NewPresence returns an empty tracker.
func NewPresence() *Presence {
	return &Presence{clients: make(map[string]*clientPresence), agents: make(map[string]agentPresence)}
}

// Touch records that the client, serving agentIDs, is alive at now.
func (p *Presence) Touch(clientID string, agentIDs []string, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c := p.clients[clientID]
	if c == nil {
		c = &clientPresence{}
		p.clients[clientID] = c
	}
	for _, id := range c.agents {
		if !slices.Contains(agentIDs, id) && p.agents[id].clientID == clientID {
			delete(p.agents, id)
		}
	}
	c.seen = now
	c.agents = slices.Clone(agentIDs)
	for _, id := range agentIDs {
		p.agents[id] = agentPresence{clientID: clientID, seen: now}
	}
}

// AgentSeen returns when the agent was last seen.
func (p *Presence) AgentSeen(agentID string) (time.Time, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.agents[agentID]
	return a.seen, ok
}

// ClientSeen returns when the client was last seen.
func (p *Presence) ClientSeen(clientID string) (time.Time, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, ok := p.clients[clientID]
	if !ok {
		return time.Time{}, false
	}
	return c.seen, true
}

// ClientAgents returns the agents the client serves.
func (p *Presence) ClientAgents(clientID string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, ok := p.clients[clientID]; ok {
		return slices.Clone(c.agents)
	}
	return nil
}

// Forget drops the client and its agents.
func (p *Presence) Forget(clientID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, ok := p.clients[clientID]; ok {
		for _, id := range c.agents {
			if p.agents[id].clientID == clientID {
				delete(p.agents, id)
			}
		}
		delete(p.clients, clientID)
	}
}
