package model

import "time"

type PondStatus string

const (
	StatusSafe     PondStatus = "safe"
	StatusWarning  PondStatus = "warning"
	StatusCritical PondStatus = "critical"
)

type DeviceHealth string

const (
	HealthNormal   DeviceHealth = "normal"
	HealthDegraded DeviceHealth = "degraded"
	HealthOffline  DeviceHealth = "offline"
)

type SensorReading struct {
	PondID      string    `json:"pond_id"`
	Sulfide     float64   `json:"sulfide"`
	Temperature float64   `json:"temperature"`
	ReportedAt  time.Time `json:"reported_at"`
	IsEstimated bool      `json:"is_estimated,omitempty"`
}

type PondState struct {
	PondID         string       `json:"pond_id"`
	Status         PondStatus   `json:"status"`
	LastReading    *SensorReading `json:"last_reading,omitempty"`
	SpikeStreak    int          `json:"spike_streak"`
	UpdatedAt      time.Time    `json:"updated_at"`
	DeviceHealth   DeviceHealth `json:"device_health"`
	DataEstimated  bool         `json:"data_estimated"`
}

type Suggestion struct {
	ID        string    `json:"id"`
	PondID    string    `json:"pond_id"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	CreatedAt time.Time `json:"created_at"`
}
