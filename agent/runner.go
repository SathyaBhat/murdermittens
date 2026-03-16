package agent

import (
	"log"
	"sync"
	"time"
)

type Runner struct {
	registry *Registry
	interval time.Duration
	stopCh   chan struct{}
	running  bool
	mu       sync.RWMutex
}

func NewRunner(registry *Registry, interval time.Duration) *Runner {
	return &Runner{
		registry: registry,
		interval: interval,
		stopCh:   make(chan struct{}),
		running:  false,
	}
}

func (r *Runner) Start() {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return
	}
	r.running = true
	r.mu.Unlock()

	go r.run()
}

func (r *Runner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.running {
		return
	}
	r.running = false
	close(r.stopCh)
	r.stopCh = make(chan struct{})
}

func (r *Runner) run() {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.tick()
		}
	}
}

func (r *Runner) tick() {
	agents := r.registry.List()
	for _, a := range agents {
		if err := a.Tick(); err != nil {
			log.Printf("Agent %s tick error: %v", a.Name(), err)
		}
	}
}

func (r *Runner) IsRunning() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.running
}
