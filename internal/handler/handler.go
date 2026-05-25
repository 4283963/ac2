package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"pond-monitor/internal/analyzer"
	"pond-monitor/internal/model"
	"pond-monitor/internal/sanitizer"
)

type Handler struct {
	analyzer *analyzer.Analyzer
}

func New(a *analyzer.Analyzer) *Handler {
	return &Handler{analyzer: a}
}

func (h *Handler) PostReading(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "cannot read request body: "+err.Error())
		return
	}

	cleaned, err := sanitizer.Sanitize(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}

	reading := model.SensorReading{
		PondID:      cleaned.PondID,
		Sulfide:     cleaned.Sulfide,
		Temperature: cleaned.Temperature,
		ReportedAt:  cleaned.ReportedAt,
	}

	state, suggestion := h.analyzer.Process(reading)

	writeJSON(w, http.StatusOK, map[string]any{
		"state":      state,
		"suggestion": suggestion,
	})
}

func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	pondID := strings.TrimPrefix(r.URL.Path, "/api/ponds/")
	pondID = strings.TrimSuffix(pondID, "/status")
	if pondID == "" {
		writeError(w, http.StatusBadRequest, "pond_id is required")
		return
	}
	state := h.analyzer.Status(pondID)
	if state == nil {
		writeError(w, http.StatusNotFound, "pond not found")
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h *Handler) GetSuggestions(w http.ResponseWriter, r *http.Request) {
	pondID := strings.TrimPrefix(r.URL.Path, "/api/ponds/")
	pondID = strings.TrimSuffix(pondID, "/suggestions")
	if pondID == "" {
		writeError(w, http.StatusBadRequest, "pond_id is required")
		return
	}
	sgs := h.analyzer.Suggestions(pondID)
	writeJSON(w, http.StatusOK, map[string]any{"suggestions": sgs})
}

func (h *Handler) GetAllPonds(w http.ResponseWriter, r *http.Request) {
	states := h.analyzer.AllStates()
	ponds := make([]model.PondState, 0, len(states))
	for _, st := range states {
		ponds = append(ponds, *st)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ponds": ponds})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
