package agent

import "sync"

type Registry struct {
	mu     sync.RWMutex
	agents map[string]Agent
}

func NewRegistry() *Registry {
	return &Registry{
		agents: make(map[string]Agent),
	}
}

func (r *Registry) Register(a Agent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.agents[a.Name()] = a
}

func (r *Registry) Get(name string) (Agent, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.agents[name]
	return a, ok
}

func (r *Registry) List() []Agent {
	r.mu.RLock()
	defer r.mu.RUnlock()
	agents := make([]Agent, 0, len(r.agents))
	for _, a := range r.agents {
		agents = append(agents, a)
	}
	return agents
}

func (r *Registry) GetHealth() []AgentHealth {
	r.mu.RLock()
	defer r.mu.RUnlock()
	health := make([]AgentHealth, 0, len(r.agents))
	for _, a := range r.agents {
		health = append(health, AgentHealth{
			Name:     a.Name(),
			Status:   a.Health(),
			LastTick: a.LastTick(),
		})
	}
	return health
}
