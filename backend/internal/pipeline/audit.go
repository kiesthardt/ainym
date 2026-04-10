package pipeline

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Stage identifies which pipeline hop produced an audit entry.
type Stage string

const (
	StageProxy     Stage = "proxy"
	StageExternal  Stage = "external"
)

// AuditEntry is one recorded request/response pair for a stage.
type AuditEntry struct {
	ID        string          `json:"id"`
	Stage     Stage           `json:"stage"`
	Timestamp time.Time       `json:"timestamp"`
	Request   json.RawMessage `json:"request"`
	Response  json.RawMessage `json:"response"`
	Error     string          `json:"error,omitempty"`
}

// AuditLog keeps a bounded in-memory history.
type AuditLog struct {
	mu      sync.Mutex
	max     int
	next    int
	entries []AuditEntry
}

// NewAuditLog returns a log that retains at most maxEntries (minimum 1).
func NewAuditLog(maxEntries int) *AuditLog {
	if maxEntries < 1 {
		maxEntries = 1
	}
	return &AuditLog{max: maxEntries}
}

// Append adds an entry and returns it with ID set.
func (a *AuditLog) Append(stage Stage, request, response []byte, errMsg string) AuditEntry {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.next++
	e := AuditEntry{
		ID:        fmt.Sprintf("%d", a.next),
		Stage:     stage,
		Timestamp: time.Now().UTC(),
		Request:   json.RawMessage(append([]byte(nil), request...)),
		Response:  json.RawMessage(append([]byte(nil), response...)),
		Error:     errMsg,
	}
	a.entries = append(a.entries, e)
	if len(a.entries) > a.max {
		a.entries = a.entries[len(a.entries)-a.max:]
	}
	return e
}

// List returns up to limit recent entries, newest last, optionally filtered by stage ("all" = no filter).
func (a *AuditLog) List(filter Stage, limit int) []AuditEntry {
	a.mu.Lock()
	defer a.mu.Unlock()

	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	var filtered []AuditEntry
	for _, e := range a.entries {
		if filter != "" && e.Stage != filter {
			continue
		}
		filtered = append(filtered, e)
	}
	if len(filtered) > limit {
		filtered = filtered[len(filtered)-limit:]
	}
	out := make([]AuditEntry, len(filtered))
	copy(out, filtered)
	return out
}
