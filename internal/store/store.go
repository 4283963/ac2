package store

import (
	"sync"

	"pond-monitor/internal/model"
)

type Store struct {
	mu          sync.RWMutex
	readings    map[string][]model.SensorReading
	states      map[string]*model.PondState
	suggestions map[string][]model.Suggestion
}

func New() *Store {
	return &Store{
		readings:    make(map[string][]model.SensorReading),
		states:      make(map[string]*model.PondState),
		suggestions: make(map[string][]model.Suggestion),
	}
}

func (s *Store) AppendReading(r model.SensorReading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readings[r.PondID] = append(s.readings[r.PondID], r)
}

func (s *Store) RecentReadings(pondID string, n int) []model.SensorReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := s.readings[pondID]
	if len(all) <= n {
		out := make([]model.SensorReading, len(all))
		copy(out, all)
		return out
	}
	out := make([]model.SensorReading, n)
	copy(out, all[len(all)-n:])
	return out
}

func (s *Store) LatestReading(pondID string) *model.SensorReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := s.readings[pondID]
	if len(all) == 0 {
		return nil
	}
	r := all[len(all)-1]
	return &r
}

func (s *Store) AllLatestReadings() map[string]model.SensorReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]model.SensorReading)
	for id, all := range s.readings {
		if len(all) > 0 {
			result[id] = all[len(all)-1]
		}
	}
	return result
}

func (s *Store) GetState(pondID string) *model.PondState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.states[pondID]
	if !ok {
		return nil
	}
	cp := *st
	if st.LastReading != nil {
		lr := *st.LastReading
		cp.LastReading = &lr
	}
	return &cp
}

func (s *Store) SetState(pondID string, state *model.PondState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states[pondID] = state
}

func (s *Store) AddSuggestion(sg model.Suggestion) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.suggestions[sg.PondID] = append(s.suggestions[sg.PondID], sg)
}

func (s *Store) ListSuggestions(pondID string) []model.Suggestion {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Suggestion, len(s.suggestions[pondID]))
	copy(out, s.suggestions[pondID])
	return out
}

func (s *Store) AllPondIDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.states))
	for id := range s.states {
		ids = append(ids, id)
	}
	return ids
}

func (s *Store) AllStates() map[string]*model.PondState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*model.PondState, len(s.states))
	for id, st := range s.states {
		cp := *st
		if st.LastReading != nil {
			lr := *st.LastReading
			cp.LastReading = &lr
		}
		result[id] = &cp
	}
	return result
}
