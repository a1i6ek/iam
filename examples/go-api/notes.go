package main

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Note is one of a person's notes: what the API protects.
type Note struct {
	ID        string    `json:"id"`
	Owner     string    `json:"owner"` // the author's sub
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// Notes keeps everyone's notes in memory. An API keys its data on sub,
// never on an address, which can change.
//
// The permissions, each a scope on the token:
//   - notes.read: list your own notes
//   - notes.write: add notes, and delete your own
//   - notes.manage: list everyone's, and delete anyone's (a moderator)
type Notes struct {
	mu    sync.Mutex
	notes []Note
}

func NewNotes() *Notes { return &Notes{} }

// Mine lists the caller's own notes.
func (n *Notes) Mine(w http.ResponseWriter, r *http.Request) {
	subject := CallerOf(r.Context()).Subject
	n.mu.Lock()
	mine := []Note{}
	for _, note := range n.notes {
		if note.Owner == subject {
			mine = append(mine, note)
		}
	}
	n.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"notes": mine})
}

// All lists everyone's notes: notes.manage only (the route requires it).
func (n *Notes) All(w http.ResponseWriter, _ *http.Request) {
	n.mu.Lock()
	all := slices.Clone(n.notes)
	n.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"notes": all})
}

func (n *Notes) Add(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || strings.TrimSpace(body.Text) == "" {
		writeJSON(w, http.StatusBadRequest, problem{Error: "invalid_request", Detail: `send {"text": "…"}`})
		return
	}
	note := Note{
		ID:        rand.Text(),
		Owner:     CallerOf(r.Context()).Subject,
		Text:      strings.TrimSpace(body.Text),
		CreatedAt: time.Now().UTC(),
	}
	n.mu.Lock()
	n.notes = append(n.notes, note)
	n.mu.Unlock()
	writeJSON(w, http.StatusCreated, note)
}

// Delete removes a note: its author may (the route requires notes.write),
// anyone else only with notes.manage. A permission that depends on the
// data is checked here, beside it.
func (n *Notes) Delete(w http.ResponseWriter, r *http.Request) {
	caller := CallerOf(r.Context())
	n.mu.Lock()
	defer n.mu.Unlock()

	at := slices.IndexFunc(n.notes, func(note Note) bool { return note.ID == r.PathValue("id") })
	if at < 0 {
		writeJSON(w, http.StatusNotFound, problem{Error: "not_found", Detail: "there is no such note"})
		return
	}
	if n.notes[at].Owner != caller.Subject && !caller.Can("notes.manage") {
		forbidden(w, "notes.manage")
		return
	}
	n.notes = slices.Delete(n.notes, at, at+1)
	w.WriteHeader(http.StatusNoContent)
}
