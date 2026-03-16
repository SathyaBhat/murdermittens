package agent

import "time"

type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
)

type Agent interface {
	Name() string
	Tick() error
	Health() HealthStatus
	LastTick() time.Time
}

type AgentHealth struct {
	Name     string       `json:"name"`
	Status   HealthStatus `json:"status"`
	LastTick time.Time    `json:"lastTick"`
}
