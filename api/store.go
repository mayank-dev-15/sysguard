package main

import (
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"
)

type CPUInfo struct {
	UsagePercent float64 `json:"usage_percent"`
	Cores        int     `json:"cores"`
}

type MemoryInfo struct {
	TotalGB float64 `json:"total_gb"`
	UsedGB  float64 `json:"used_gb"`
	Percent float64 `json:"percent"`
}

type DiskInfo struct {
	Mount   string  `json:"mount"`
	TotalGB float64 `json:"total_gb"`
	UsedGB  float64 `json:"used_gb"`
	Percent float64 `json:"percent"`
}

type NetworkInfo struct {
	RXBytes uint64 `json:"rx_bytes"`
	TXBytes uint64 `json:"tx_bytes"`
}

type ProcessInfo struct {
	Name     string  `json:"name"`
	PID      uint32  `json:"pid"`
	CPU      float32 `json:"cpu"`
	MemoryMB float64 `json:"memory_mb"`
}

type MetricsSnapshot struct {
	Hostname  string        `json:"hostname"`
	Timestamp time.Time     `json:"timestamp"`
	CPU       CPUInfo       `json:"cpu"`
	Memory    MemoryInfo    `json:"memory"`
	Disks     []DiskInfo    `json:"disks"`
	Network   NetworkInfo   `json:"network"`
	Processes []ProcessInfo `json:"processes"`
}

type Alert struct {
	ID        int       `json:"id"`
	Hostname  string    `json:"hostname"`
	Rule      string    `json:"rule"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Acked     bool      `json:"acked"`
}

type Store struct {
	mu          sync.RWMutex
	latest      map[string]*MetricsSnapshot
	history     map[string][]*MetricsSnapshot
	maxHistory  int
	alerts      []Alert
	nextAlertID int
	subscribers map[string]chan *MetricsSnapshot
	filePath    string
}

func NewStore() *Store {
	return &Store{
		latest:      make(map[string]*MetricsSnapshot),
		history:     make(map[string][]*MetricsSnapshot),
		maxHistory:  360,
		alerts:      make([]Alert, 0),
		nextAlertID: 1,
		subscribers: make(map[string]chan *MetricsSnapshot),
		filePath:    "sysguard.json",
	}
}

func (s *Store) Save() {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data := struct {
		Latest      map[string]*MetricsSnapshot `json:"latest"`
		History     map[string][]*MetricsSnapshot `json:"history"`
		Alerts      []Alert                      `json:"alerts"`
		NextAlertID int                          `json:"next_alert_id"`
	}{
		Latest:      s.latest,
		History:     s.history,
		Alerts:      s.alerts,
		NextAlertID: s.nextAlertID,
	}

	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("save marshal error: %v", err)
		return
	}
	if err := os.WriteFile(s.filePath, b, 0644); err != nil {
		log.Printf("save write error: %v", err)
	}
}

func (s *Store) Load() {
	b, err := os.ReadFile(s.filePath)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("load read error: %v", err)
		}
		return
	}

	var data struct {
		Latest      map[string]*MetricsSnapshot    `json:"latest"`
		History     map[string][]*MetricsSnapshot  `json:"history"`
		Alerts      []Alert                        `json:"alerts"`
		NextAlertID int                            `json:"next_alert_id"`
	}
	if err := json.Unmarshal(b, &data); err != nil {
		log.Printf("load unmarshal error: %v", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest = data.Latest
	s.history = data.History
	s.alerts = data.Alerts
	s.nextAlertID = data.NextAlertID
	if s.latest == nil {
		s.latest = make(map[string]*MetricsSnapshot)
	}
	if s.history == nil {
		s.history = make(map[string][]*MetricsSnapshot)
	}
	if s.alerts == nil {
		s.alerts = make([]Alert, 0)
	}
}

func (s *Store) Ingest(m *MetricsSnapshot) {
	s.mu.Lock()

	s.latest[m.Hostname] = m

	s.history[m.Hostname] = append(s.history[m.Hostname], m)
	if len(s.history[m.Hostname]) > s.maxHistory {
		s.history[m.Hostname] = s.history[m.Hostname][len(s.history[m.Hostname])-s.maxHistory:]
	}

	s.evaluateAlertsLocked(m)

	subs := make([]chan *MetricsSnapshot, 0, len(s.subscribers))
	for _, ch := range s.subscribers {
		subs = append(subs, ch)
	}
	s.mu.Unlock()

	for _, ch := range subs {
		select {
		case ch <- m:
		default:
		}
	}
}

func (s *Store) evaluateAlertsLocked(m *MetricsSnapshot) {
	if m.CPU.UsagePercent > 90 {
		s.alerts = append(s.alerts, Alert{
			ID:        s.nextAlertID,
			Hostname:  m.Hostname,
			Rule:      "high-cpu",
			Severity:  "warning",
			Message:   "CPU usage exceeds 90%",
			Timestamp: m.Timestamp,
		})
		s.nextAlertID++
	}
	if m.Memory.Percent > 90 {
		s.alerts = append(s.alerts, Alert{
			ID:        s.nextAlertID,
			Hostname:  m.Hostname,
			Rule:      "high-memory",
			Severity:  "warning",
			Message:   "Memory usage exceeds 90%",
			Timestamp: m.Timestamp,
		})
		s.nextAlertID++
	}
	for _, d := range m.Disks {
		if d.Percent > 90 {
			s.alerts = append(s.alerts, Alert{
				ID:        s.nextAlertID,
				Hostname:  m.Hostname,
				Rule:      "high-disk",
				Severity:  "warning",
				Message:   "Disk " + d.Mount + " usage exceeds 90%",
				Timestamp: m.Timestamp,
			})
			s.nextAlertID++
		}
	}
	if len(s.alerts) > 1000 {
		s.alerts = s.alerts[len(s.alerts)-500:]
	}
}

func (s *Store) GetLatest(hostname string) *MetricsSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latest[hostname]
}

func (s *Store) GetAllLatest() map[string]*MetricsSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*MetricsSnapshot, len(s.latest))
	for k, v := range s.latest {
		result[k] = v
	}
	return result
}

func (s *Store) GetHistory(hostname string, limit int) []*MetricsSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h := s.history[hostname]
	if len(h) == 0 {
		return nil
	}
	if limit <= 0 || limit >= len(h) {
		result := make([]*MetricsSnapshot, len(h))
		copy(result, h)
		return result
	}
	result := make([]*MetricsSnapshot, limit)
	copy(result, h[len(h)-limit:])
	return result
}

func (s *Store) GetAlerts(limit int) []Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.alerts) == 0 {
		return nil
	}
	if limit <= 0 || limit >= len(s.alerts) {
		result := make([]Alert, len(s.alerts))
		copy(result, s.alerts)
		return result
	}
	result := make([]Alert, limit)
	copy(result, s.alerts[len(s.alerts)-limit:])
	return result
}

func (s *Store) Subscribe() (string, chan *MetricsSnapshot) {
	ch := make(chan *MetricsSnapshot, 8)
	s.mu.Lock()
	defer s.mu.Unlock()
	id := time.Now().Format("150405.000000")
	s.subscribers[id] = ch
	return id, ch
}

func (s *Store) Unsubscribe(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ch, ok := s.subscribers[id]; ok {
		close(ch)
		delete(s.subscribers, id)
	}
}
