package audit

import (
	"sync"
	"time"
)

type Event struct {
	Time       time.Time `json:"time"`
	Tool       string    `json:"tool"`
	Route      string    `json:"route"`
	Method     string    `json:"method,omitempty"`
	Host       string    `json:"host,omitempty"`
	Path       string    `json:"path,omitempty"`
	StatusCode int       `json:"status_code,omitempty"`
	Command    []string  `json:"command,omitempty"`
	Decision   string    `json:"decision"`
	Error      string    `json:"error,omitempty"`
}

type Log struct {
	mu     sync.Mutex
	events []Event
}

func NewLog() *Log {
	return &Log{}
}

func (l *Log) Record(event Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if event.Time.IsZero() {
		event.Time = time.Now().UTC()
	}
	l.events = append(l.events, event)
}

func (l *Log) Events() []Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Event, len(l.events))
	copy(out, l.events)
	return out
}
