package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

const ledgerFile = "assignments.json"

// Ledger is the durable record of every Colab runtime this plugin allocated and has not yet
// confirmed released. It is the single source of truth for ownership: an endpoint enters the
// ledger the moment Google assigns it and leaves only after a successful unassign, so a crash,
// a host restart, or a failed release can never strand a billing VM, and runtimes started
// elsewhere on the same Google account are never touched.
type Ledger struct {
	mu        sync.Mutex
	stateDir  string
	endpoints []string
}

func newLedger(stateDir string) *Ledger {
	l := &Ledger{stateDir: stateDir}
	l.loadLocked()
	return l
}

func (l *Ledger) SetStateDir(dir string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if dir != "" && dir != l.stateDir {
		l.stateDir = dir
		l.endpoints = nil
		l.loadLocked()
	}
}

func (l *Ledger) loadLocked() {
	raw, err := os.ReadFile(filepath.Join(l.stateDir, ledgerFile))
	if err != nil {
		return
	}
	_ = json.Unmarshal(raw, &l.endpoints)
}

func (l *Ledger) saveLocked() error {
	raw, err := json.Marshal(l.endpoints)
	if err != nil {
		return err
	}
	return writeFileAtomic0600(l.stateDir, filepath.Join(l.stateDir, ledgerFile), raw)
}

// Add records endpoint as owned. Idempotent.
func (l *Ledger) Add(endpoint string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, ep := range l.endpoints {
		if ep == endpoint {
			return nil
		}
	}
	l.endpoints = append(l.endpoints, endpoint)
	return l.saveLocked()
}

// Remove forgets endpoint after its release was confirmed. Idempotent.
func (l *Ledger) Remove(endpoint string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, ep := range l.endpoints {
		if ep == endpoint {
			l.endpoints = append(l.endpoints[:i:i], l.endpoints[i+1:]...)
			return l.saveLocked()
		}
	}
	return nil
}

// Except returns every owned endpoint other than active (the runtime currently in use).
func (l *Ledger) Except(active string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, 0, len(l.endpoints))
	for _, ep := range l.endpoints {
		if ep != active {
			out = append(out, ep)
		}
	}
	return out
}

func (l *Ledger) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.endpoints)
}
