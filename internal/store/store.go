// Package store persists incidents and service registry in a JSON file.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Incident struct {
	ID          string            `json:"id"`
	Fingerprint string            `json:"fingerprint"`
	Title       string            `json:"title"`
	Service     string            `json:"service"`
	Provider    string            `json:"provider,omitempty"`
	Cluster     string            `json:"cluster,omitempty"`
	Severity    string            `json:"severity"`
	Status      string            `json:"status"`
	StartedAt   time.Time         `json:"started_at"`
	ResolvedAt  *time.Time        `json:"resolved_at,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	RootCause   *RootCause        `json:"root_cause,omitempty"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type RootCause struct {
	Summary   string            `json:"summary"`
	Rule      string            `json:"rule,omitempty"`
	Signals   []string          `json:"signals,omitempty"`
	Evidence  map[string]string `json:"evidence,omitempty"`
	Generated time.Time         `json:"generated_at"`
}

type Store struct {
	path string
	mu   sync.RWMutex
	data struct {
		Incidents map[string]*Incident `json:"incidents"`
	}
}

func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("store: data file path is empty")
	}
	s := &Store{path: path}
	s.data.Incidents = map[string]*Incident{}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("store: read %s: %w", filepath.Base(s.path), err)
	}
	if err := json.Unmarshal(b, &s.data); err != nil {
		return fmt.Errorf("store: parse %s: %w", filepath.Base(s.path), err)
	}
	if s.data.Incidents == nil {
		s.data.Incidents = map[string]*Incident{}
	}
	return nil
}

func (s *Store) flush() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("store: mkdir: %w", err)
	}
	tmp := s.path + ".tmp"
	b, err := json.MarshalIndent(&s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("store: marshal: %w", err)
	}
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("store: write: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("store: rename: %w", err)
	}
	return nil
}

func (s *Store) Upsert(inc *Incident) error {
	if inc == nil || inc.ID == "" {
		return errors.New("store: incident id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	inc.UpdatedAt = time.Now().UTC()
	s.data.Incidents[inc.ID] = inc
	return s.flush()
}

func (s *Store) Get(id string) (*Incident, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inc, ok := s.data.Incidents[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *inc
	return &cp, nil
}

func (s *Store) ByFingerprint(fp string) (*Incident, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, inc := range s.data.Incidents {
		if inc.Fingerprint == fp {
			cp := *inc
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *Store) List(status string) ([]*Incident, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Incident, 0, len(s.data.Incidents))
	for _, inc := range s.data.Incidents {
		if status != "" && inc.Status != status {
			continue
		}
		out = append(out, inc)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].StartedAt.After(out[j].StartedAt)
	})
	return out, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data.Incidents[id]; !ok {
		return ErrNotFound
	}
	delete(s.data.Incidents, id)
	return s.flush()
}
