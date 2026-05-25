package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"pond-monitor/internal/analyzer"
	"pond-monitor/internal/handler"
	"pond-monitor/internal/store"
)

func main() {
	s := store.New()
	a := analyzer.New(s)
	h := handler.New(a)

	go startStaleChecker(a)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/readings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.PostReading(w, r)
	})

	mux.HandleFunc("/api/ponds", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.GetAllPonds(w, r)
	})

	mux.HandleFunc("/api/ponds/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/ponds/")
		parts := strings.Split(path, "/")
		if len(parts) != 2 || parts[0] == "" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		switch parts[1] {
		case "status":
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			r.URL.Path = "/api/ponds/" + parts[0] + "/status"
			h.GetStatus(w, r)
		case "suggestions":
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			r.URL.Path = "/api/ponds/" + parts[0] + "/suggestions"
			h.GetSuggestions(w, r)
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	})

	addr := ":8080"
	log.Printf("pond-monitor listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func startStaleChecker(a *analyzer.Analyzer) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		sgs := a.CheckStalePonds(time.Now())
		for _, sg := range sgs {
			log.Printf("stale pond alert: %s - %s", sg.PondID, sg.Message)
		}
	}
}
