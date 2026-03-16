package agent

import (
	"testing"
	"time"
)

type mockAgent struct {
	name     string
	health   HealthStatus
	lastTick time.Time
}

func (m *mockAgent) Name() string         { return m.name }
func (m *mockAgent) Tick() error          { return nil }
func (m *mockAgent) Health() HealthStatus { return m.health }
func (m *mockAgent) LastTick() time.Time  { return m.lastTick }

func TestRegister(t *testing.T) {
	reg := NewRegistry()

	agent := &mockAgent{name: "test", health: HealthStatusHealthy}
	reg.Register(agent)

	got, ok := reg.Get("test")
	if !ok {
		t.Error("Expected to find registered agent")
	}
	if got.Name() != "test" {
		t.Errorf("Expected name 'test', got '%s'", got.Name())
	}
}

func TestGetNotFound(t *testing.T) {
	reg := NewRegistry()

	_, ok := reg.Get("nonexistent")
	if ok {
		t.Error("Expected not to find agent")
	}
}

func TestList(t *testing.T) {
	reg := NewRegistry()

	reg.Register(&mockAgent{name: "agent1", health: HealthStatusHealthy})
	reg.Register(&mockAgent{name: "agent2", health: HealthStatusUnhealthy})

	agents := reg.List()
	if len(agents) != 2 {
		t.Errorf("Expected 2 agents, got %d", len(agents))
	}
}

func TestListEmpty(t *testing.T) {
	reg := NewRegistry()

	agents := reg.List()
	if len(agents) != 0 {
		t.Errorf("Expected 0 agents, got %d", len(agents))
	}
}

func TestGetHealth(t *testing.T) {
	reg := NewRegistry()

	reg.Register(&mockAgent{name: "agent1", health: HealthStatusHealthy})
	reg.Register(&mockAgent{name: "agent2", health: HealthStatusUnhealthy})

	health := reg.GetHealth()
	if len(health) != 2 {
		t.Errorf("Expected 2 health entries, got %d", len(health))
	}

	for _, h := range health {
		if h.Name == "agent1" && h.Status != HealthStatusHealthy {
			t.Error("Expected agent1 to be healthy")
		}
		if h.Name == "agent2" && h.Status != HealthStatusUnhealthy {
			t.Error("Expected agent2 to be unhealthy")
		}
	}
}

func TestOverrideAgent(t *testing.T) {
	reg := NewRegistry()

	reg.Register(&mockAgent{name: "test", health: HealthStatusHealthy})
	reg.Register(&mockAgent{name: "test", health: HealthStatusUnhealthy})

	agents := reg.List()
	if len(agents) != 1 {
		t.Errorf("Expected 1 agent (override), got %d", len(agents))
	}

	got, _ := reg.Get("test")
	if got.Health() != HealthStatusUnhealthy {
		t.Error("Expected agent to be overridden with unhealthy status")
	}
}
