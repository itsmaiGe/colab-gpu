package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	usageHistoryFile   = "usage_history.json"
	maxStoredSessions  = 2000
	defaultHistoryDays = 365
)

// UsageSession records one completed Colab GPU/CPU VM boot-to-shutdown session.
type UsageSession struct {
	ID          string   `json:"id"`
	StartedAt   string   `json:"started_at"`
	EndedAt     string   `json:"ended_at"`
	DurationSec int      `json:"duration_sec"`
	GPU         string   `json:"gpu"`
	DeviceName  string   `json:"device_name,omitempty"`
	Models      []string `json:"models"`
	CUUsed      float64  `json:"cu_used"`
	Estimated   bool     `json:"estimated,omitempty"`
	StopReason  string   `json:"stop_reason,omitempty"`
}

// DailyUsage aggregates compute-unit consumption for one calendar day (YYYY-MM-DD).
type DailyUsage struct {
	Date        string  `json:"date"`
	CU          float64 `json:"cu"`
	Sessions    int     `json:"sessions"`
	DurationSec int     `json:"duration_sec"`
}

// UsageReport is returned by GET /v0/management/colab/usage.
type UsageReport struct {
	Days          int            `json:"days"`
	TodayCU       float64        `json:"today_cu"`
	RangeCU       float64        `json:"range_cu"`
	TotalCU       float64        `json:"total_cu"`
	SessionCount  int            `json:"session_count"`  // sessions inside the reported range
	TotalSessions int            `json:"total_sessions"` // all stored sessions, same scope as TotalCU
	Daily         []DailyUsage   `json:"daily"`
	Sessions      []UsageSession `json:"sessions"`
}

// activeSessionTracker tracks in-memory telemetry for a currently running Colab VM.
type activeSessionTracker struct {
	StartedAt      time.Time
	GPU            string
	DeviceName     string
	EstCUHour      float64
	StartBalanceCU float64
	HasStartBal    bool
	Models         []string
}

func (a *activeSessionTracker) AddModel(id string) {
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	for _, existing := range a.Models {
		if strings.EqualFold(existing, id) {
			return
		}
	}
	a.Models = append(a.Models, id)
}

// UsageStore persists completed Colab VM sessions atomically (0600) in stateDir/usage_history.json.
type UsageStore struct {
	mu       sync.RWMutex
	stateDir string
	sessions []UsageSession
	version  uint64
}

func newUsageStore(stateDir string) *UsageStore {
	s := &UsageStore{stateDir: stateDir}
	s.loadLocked()
	return s
}

func (s *UsageStore) SetStateDir(dir string) {
	if dir == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if dir != s.stateDir {
		s.stateDir = dir
		s.sessions = nil
		s.loadLocked()
		s.version++
	}
}

func (s *UsageStore) Version() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.version
}

func (s *UsageStore) filePathLocked() string {
	return filepath.Join(s.stateDir, usageHistoryFile)
}

func (s *UsageStore) loadLocked() {
	if s.stateDir == "" {
		return
	}
	raw, err := os.ReadFile(s.filePathLocked())
	if err != nil {
		return
	}
	var list []UsageSession
	if err := json.Unmarshal(raw, &list); err != nil {
		return
	}
	if len(list) > maxStoredSessions {
		list = list[:maxStoredSessions]
	}
	s.sessions = list
}

func (s *UsageStore) saveLocked() error {
	if s.stateDir == "" {
		return nil
	}
	raw, err := json.MarshalIndent(s.sessions, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic0600(s.stateDir, s.filePathLocked(), raw)
}

// Record prepends a newly completed session (newest first) and persists to disk.
func (s *UsageStore) Record(sess UsageSession) error {
	sess.CUUsed = roundCU(math.Max(0, sess.CUUsed))
	if sess.Models == nil {
		sess.Models = []string{}
	}
	if sess.ID == "" {
		sess.ID = fmt.Sprintf("s-%d", time.Now().UnixNano())
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]UsageSession, 0, minInt(len(s.sessions)+1, maxStoredSessions))
	next = append(next, sess)
	if len(s.sessions) >= maxStoredSessions {
		next = append(next, s.sessions[:maxStoredSessions-1]...)
	} else {
		next = append(next, s.sessions...)
	}
	s.sessions = next
	s.version++
	return s.saveLocked()
}

// Report builds a daily calendar series for the past `days` days (client timezone)
// alongside the newest-first session list. When days >= 365, aligns the start date
// to the Sunday 52 weeks prior (365–371 days) so the GitHub-style weekly grid has
// a clean straight left edge.
func (s *UsageStore) Report(days int, now time.Time) UsageReport {
	if days <= 0 {
		days = defaultHistoryDays
	}
	if days > 371 {
		days = 371
	}
	if now.IsZero() {
		now = time.Now()
	}

	s.mu.RLock()
	all := make([]UsageSession, len(s.sessions))
	copy(all, s.sessions)
	s.mu.RUnlock()

	loc := now.Location()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	todayKey := todayStart.Format("2006-01-02")
	spanDays := days
	if days >= 365 {
		spanDays = 52*7 + int(todayStart.Weekday()) + 1
	}
	rangeStart := todayStart.AddDate(0, 0, -(spanDays - 1))

	daily := make([]DailyUsage, spanDays)
	indexByDate := make(map[string]int, spanDays)
	for i := 0; i < spanDays; i++ {
		d := rangeStart.AddDate(0, 0, i).Format("2006-01-02")
		daily[i] = DailyUsage{Date: d}
		indexByDate[d] = i
	}

	var totalCU, rangeCU, todayCU float64
	inRange := make([]UsageSession, 0, len(all))
	for _, sess := range all {
		totalCU += sess.CUUsed
		ts, err := time.Parse(time.RFC3339, sess.StartedAt)
		if err != nil {
			continue
		}
		dayKey := ts.In(loc).Format("2006-01-02")
		if dayKey == todayKey {
			todayCU += sess.CUUsed
		}
		if idx, ok := indexByDate[dayKey]; ok {
			daily[idx].CU = roundCU(daily[idx].CU + sess.CUUsed)
			daily[idx].Sessions++
			daily[idx].DurationSec += sess.DurationSec
			rangeCU += sess.CUUsed
			inRange = append(inRange, sess)
		}
	}

	return UsageReport{
		Days:          days,
		TodayCU:       roundCU(todayCU),
		RangeCU:       roundCU(rangeCU),
		TotalCU:       roundCU(totalCU),
		SessionCount:  len(inRange),
		TotalSessions: len(all),
		Daily:         daily,
		Sessions:      inRange,
	}
}

func roundCU(v float64) float64 {
	return math.Round(v*100) / 100
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
