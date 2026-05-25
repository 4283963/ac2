package analyzer

import (
	"fmt"
	"time"

	"pond-monitor/internal/model"
	"pond-monitor/internal/store"
)

const (
	SpikeThreshold  = 3
	StaleTimeout = 15 * time.Minute
)

type Analyzer struct {
	store *store.Store
}

func New(s *store.Store) *Analyzer {
	return &Analyzer{store: s}
}

func (a *Analyzer) Process(r model.SensorReading) (*model.PondState, *model.Suggestion) {
	a.store.AppendReading(r)

	previous := a.store.GetState(r.PondID)
	if previous == nil {
		previous = &model.PondState{
			PondID:       r.PondID,
			Status:       model.StatusSafe,
			DeviceHealth: model.HealthNormal,
		}
	}

	health := model.HealthNormal
	if previous.DeviceHealth == model.HealthOffline {
		health = model.HealthDegraded
	}

	recent := a.store.RecentReadings(r.PondID, 2)
	streak := previous.SpikeStreak
	if len(recent) >= 2 {
		prevReading := recent[len(recent)-2]
		if r.Sulfide > prevReading.Sulfide {
			streak++
		} else {
			streak = 0
		}
	} else {
		streak = 0
	}

	var status model.PondStatus
	switch {
	case streak >= SpikeThreshold:
		status = model.StatusCritical
	case streak >= 1:
		status = model.StatusWarning
	default:
		status = model.StatusSafe
	}

	lr := r
	state := &model.PondState{
		PondID:        r.PondID,
		Status:          status,
		LastReading:   &lr,
		SpikeStreak:   streak,
		UpdatedAt:     time.Now(),
		DeviceHealth:  health,
		DataEstimated: false,
	}
	a.store.SetState(r.PondID, state)

	var suggestion *model.Suggestion
	if status == model.StatusCritical && previous.Status != model.StatusCritical {
		suggestion = buildSuggestion(r.PondID, r)
		a.store.AddSuggestion(*suggestion)
	}

	return state, suggestion
}

func (a *Analyzer) CheckStalePonds(now time.Time) []model.Suggestion {
	var suggestions []model.Suggestion
	ids := a.store.AllPondIDs()
	for _, id := range ids {
		state := a.store.GetState(id)
		if state == nil {
			continue
		}
		if state.LastReading == nil {
			continue
		}
		elapsed := now.Sub(state.LastReading.ReportedAt)
		if elapsed < StaleTimeout {
			continue
		}
		var newHealth model.DeviceHealth
		if elapsed >= StaleTimeout*2 {
			newHealth = model.HealthOffline
		} else {
			newHealth = model.HealthDegraded
		}
		prevStatus := state.Status
		state.DeviceHealth = newHealth
		state.UpdatedAt = now

		estimated := a.estimateFromNeighbors(id, now)
		if estimated != nil {
			a.store.AppendReading(*estimated)
			state.LastReading = estimated
			state.DataEstimated = true
			recent := a.store.RecentReadings(id, 2)
			streak := 0
			if len(recent) >= 2 {
				prevReading := recent[len(recent)-2]
				if estimated.Sulfide > prevReading.Sulfide {
					streak = state.SpikeStreak + 1
				}
			}
			state.SpikeStreak = streak
			switch {
			case streak >= SpikeThreshold:
				state.Status = model.StatusCritical
			case streak >= 1:
				state.Status = model.StatusWarning
			default:
				state.Status = model.StatusSafe
			}
			if state.Status == model.StatusCritical && prevStatus != model.StatusCritical {
				sg := buildSuggestion(id, *estimated)
				a.store.AddSuggestion(*sg)
				suggestions = append(suggestions, *sg)
			}
		}
		a.store.SetState(id, state)
	}
	return suggestions
}

func (a *Analyzer) estimateFromNeighbors(pondID string, now time.Time) *model.SensorReading {
	all := a.store.AllLatestReadings()
	delete(all, pondID)
	if len(all) == 0 {
		return nil
	}
	var totalS, totalT float64
	var count int
	for _, r := range all {
		if r.IsEstimated {
			continue
		}
		totalS += r.Sulfide
		totalT += r.Temperature
		count++
	}
	if count == 0 {
		return nil
	}
	return &model.SensorReading{
		PondID:      pondID,
		Sulfide:     totalS / float64(count),
		Temperature: totalT / float64(count),
		ReportedAt:  now,
		IsEstimated: true,
	}
}

func buildSuggestion(pondID string, r model.SensorReading) *model.Suggestion {
	prefix := ""
	if r.IsEstimated {
		prefix = "[估算数据·"
	}
	msg := fmt.Sprintf(
		"%s池塘 %s 硫化物浓度连续飙升至 %.2f mg/L，水温 %.1f°C，底泥严重恶化。立即停止投喂，开启增氧机并启动底泥清理作业，必要时排水晒塘。",
		prefix, pondID, r.Sulfide, r.Temperature,
	)
	severity := "critical"
	if r.IsEstimated {
		severity = "critical-estimated"
	}
	return &model.Suggestion{
		ID:        fmt.Sprintf("sg-%s-%d", pondID, time.Now().UnixNano()),
		PondID:    pondID,
		Message:   msg,
		Severity:  severity,
		CreatedAt: time.Now(),
	}
}

func (a *Analyzer) Status(pondID string) *model.PondState {
	return a.store.GetState(pondID)
}

func (a *Analyzer) Suggestions(pondID string) []model.Suggestion {
	return a.store.ListSuggestions(pondID)
}

func (a *Analyzer) AllStates() map[string]*model.PondState {
	return a.store.AllStates()
}
