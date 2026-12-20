package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Note is one of a person's notes: what the API protects.
type Note struct {
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// Notes keeps each person's notes in memory, by their subject: an API keys
// its data on sub, never on an address, which can change.
type Notes struct {
	mu     sync.Mutex
	bySubj map[string][]Note
}

func NewNotes() *Notes { return &Notes{bySubj: map[string][]Note{}} }

func (n *Notes) List(w http.ResponseWriter, r *http.Request) {
	n.mu.Lock()
	notes := append([]Note{}, n.bySubj[CallerOf(r.Context()).Subject]...)
	n.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"notes": notes})
}

func (n *Notes) Add(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || strings.TrimSpace(body.Text) == "" {
		writeJSON(w, http.StatusBadRequest, problem{Error: "invalid_request", Detail: `send {"text": "…"}`})
		return
	}
	note := Note{Text: strings.TrimSpace(body.Text), CreatedAt: time.Now().UTC()}
	n.mu.Lock()
	subject := CallerOf(r.Context()).Subject
	n.bySubj[subject] = append(n.bySubj[subject], note)
	n.mu.Unlock()
	writeJSON(w, http.StatusCreated, note)
}
