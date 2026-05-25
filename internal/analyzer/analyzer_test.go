package analyzer

import (
	"testing"
	"time"

	"pond-monitor/internal/model"
	"pond-monitor/internal/store"
)

func TestCheckStalePonds_DegradedAndEstimated(t *testing.T) {
	s := store.New()
	a := New(s)

	now := time.Now()
	s.AppendReading(model.SensorReading{
		PondID:      "pond-a",
		Sulfide:     1.0,
		Temperature: 22.0,
		ReportedAt:  now.Add(-20 * time.Minute),
	})
	s.AppendReading(model.SensorReading{
		PondID:      "pond-b",
		Sulfide:     2.0,
		Temperature: 24.0,
		ReportedAt:  now.Add(-1 * time.Minute),
	})
	s.SetState("pond-a", &model.PondState{
		PondID:       "pond-a",
		Status:       model.StatusSafe,
		SpikeStreak:  0,
		UpdatedAt:    now.Add(-20 * time.Minute),
		DeviceHealth: model.HealthNormal,
		LastReading: &model.SensorReading{
			PondID:      "pond-a",
			Sulfide:     1.0,
			Temperature: 22.0,
			ReportedAt:  now.Add(-20 * time.Minute),
		},
	})
	s.SetState("pond-b", &model.PondState{
		PondID:       "pond-b",
		Status:       model.StatusSafe,
		SpikeStreak:  0,
		UpdatedAt:    now.Add(-1 * time.Minute),
		DeviceHealth: model.HealthNormal,
		LastReading: &model.SensorReading{
			PondID:      "pond-b",
			Sulfide:     2.0,
			Temperature: 24.0,
			ReportedAt:  now.Add(-1 * time.Minute),
		},
	})

	sgs := a.CheckStalePonds(now)

	stateA := s.GetState("pond-a")
	if stateA == nil {
		t.Fatal("pond-a state should exist")
	}
	if stateA.DeviceHealth != model.HealthDegraded {
		t.Errorf("expected pond-a health=degraded, got %s", stateA.DeviceHealth)
	}
	if !stateA.DataEstimated {
		t.Error("expected pond-a data to be estimated")
	}
	if stateA.LastReading == nil || !stateA.LastReading.IsEstimated {
		t.Error("expected pond-a last reading to be estimated")
	}
	expectedSulfide := 2.0
	if stateA.LastReading.Sulfide != expectedSulfide {
		t.Errorf("expected estimated sulfide=%.1f, got %.1f", expectedSulfide, stateA.LastReading.Sulfide)
	}
	if len(sgs) != 0 {
		t.Errorf("expected no suggestions, got %d", len(sgs))
	}

	stateB := s.GetState("pond-b")
	if stateB.DeviceHealth != model.HealthNormal {
		t.Errorf("expected pond-b health=normal, got %s", stateB.DeviceHealth)
	}
	if stateB.DataEstimated {
		t.Error("expected pond-b data not to be estimated")
	}
}

func TestCheckStalePonds_OfflineAfterDoubleTimeout(t *testing.T) {
	s := store.New()
	a := New(s)

	now := time.Now()
	s.AppendReading(model.SensorReading{
		PondID:      "pond-x",
		Sulfide:     1.0,
		Temperature: 22.0,
		ReportedAt:  now.Add(-40 * time.Minute),
	})
	s.AppendReading(model.SensorReading{
		PondID:      "pond-y",
		Sulfide:     3.0,
		Temperature: 25.0,
		ReportedAt:  now.Add(-1 * time.Minute),
	})
	s.SetState("pond-x", &model.PondState{
		PondID:       "pond-x",
		Status:       model.StatusSafe,
		SpikeStreak:  0,
		UpdatedAt:    now.Add(-40 * time.Minute),
		DeviceHealth: model.HealthNormal,
		LastReading: &model.SensorReading{
			PondID:      "pond-x",
			Sulfide:     1.0,
			Temperature: 22.0,
			ReportedAt:  now.Add(-40 * time.Minute),
		},
	})
	s.SetState("pond-y", &model.PondState{
		PondID:       "pond-y",
		Status:       model.StatusSafe,
		SpikeStreak:  0,
		UpdatedAt:    now.Add(-1 * time.Minute),
		DeviceHealth: model.HealthNormal,
		LastReading: &model.SensorReading{
			PondID:      "pond-y",
			Sulfide:     3.0,
			Temperature: 25.0,
			ReportedAt:  now.Add(-1 * time.Minute),
		},
	})

	a.CheckStalePonds(now)

	stateX := s.GetState("pond-x")
	if stateX.DeviceHealth != model.HealthOffline {
		t.Errorf("expected pond-x health=offline, got %s", stateX.DeviceHealth)
	}
	expectedSulfide := 3.0
	if stateX.LastReading == nil || stateX.LastReading.Sulfide != expectedSulfide {
		t.Errorf("expected estimated sulfide=%.1f, got %v", expectedSulfide, stateX.LastReading)
	}
}

func TestProcessRestoresHealthFromOffline(t *testing.T) {
	s := store.New()
	a := New(s)

	s.SetState("pond-z", &model.PondState{
		PondID:       "pond-z",
		Status:       model.StatusSafe,
		SpikeStreak:  0,
		UpdatedAt:    time.Now().Add(-1 * time.Hour),
		DeviceHealth: model.HealthOffline,
	})

	r := model.SensorReading{
		PondID:      "pond-z",
		Sulfide:     1.5,
		Temperature: 23.0,
		ReportedAt:  time.Now(),
	}
	state, _ := a.Process(r)

	if state.DeviceHealth != model.HealthDegraded {
		t.Errorf("expected health=degraded after recovery from offline, got %s", state.DeviceHealth)
	}
	if state.DataEstimated {
		t.Error("expected data not estimated after real reading")
	}
}
