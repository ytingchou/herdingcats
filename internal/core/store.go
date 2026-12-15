package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Store is HerdingCats's durable local state.
//
// v0.1 uses atomic JSON state + append-only JSONL audit under HERDINGCATS_HOME
// (stdlib-only constraint; SQLite driver deferred — see DECISIONS.md for the
// migration path). Writes go to a temp file then rename, keeping state.json.bak,
// so a crash mid-write never corrupts the previous good state. A best-effort
// lock file serializes concurrent CLI invocations.
type Store struct {
	Home  string
	State *State
}

func HomeDir() string {
	if h := os.Getenv("HERDINGCATS_HOME"); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".herdingcats"
	}
	return filepath.Join(home, ".herdingcats")
}

func OpenStore() (*Store, error) {
	home := HomeDir()
	for _, d := range []string{"", "bots", "groups", "registries", "artifacts", "memory"} {
		if err := os.MkdirAll(filepath.Join(home, d), 0o755); err != nil {
			return nil, err
		}
	}
	s := &Store{Home: home, State: &State{}}
	data, err := os.ReadFile(filepath.Join(home, "state.json"))
	if err == nil {
		if err := json.Unmarshal(data, s.State); err != nil {
			// recover from backup rather than losing history
			bak, berr := os.ReadFile(filepath.Join(home, "state.json.bak"))
			if berr != nil || json.Unmarshal(bak, s.State) != nil {
				return nil, fmt.Errorf("state.json is corrupt and backup unreadable: %w", err)
			}
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.State, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(s.Home, "state.json")
	if old, err := os.ReadFile(path); err == nil {
		_ = os.WriteFile(path+".bak", old, 0o644)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Lock takes a best-effort advisory lock (O_EXCL lock file, stale after 30s).
func (s *Store) Lock() (func(), error) {
	lockPath := filepath.Join(s.Home, ".lock")
	deadline := time.Now().Add(5 * time.Second)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintf(f, "%d", os.Getpid())
			f.Close()
			return func() { os.Remove(lockPath) }, nil
		}
		if fi, serr := os.Stat(lockPath); serr == nil && time.Since(fi.ModTime()) > 30*time.Second {
			os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return func() {}, nil // best-effort: proceed rather than deadlock the user
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (s *Store) NextID(prefix string) string {
	s.State.Seq++
	return fmt.Sprintf("%s-%d-%04d", prefix, time.Now().Unix(), s.State.Seq)
}

// Audit appends a redacted JSONL audit event. Never logs raw secrets.
func (s *Store) Audit(event, detail string) {
	rec := map[string]any{
		"ts": time.Now().Format(time.RFC3339), "event": event, "detail": Redact(detail),
	}
	data, _ := json.Marshal(rec)
	f, err := os.OpenFile(filepath.Join(s.Home, "audit.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(append(data, '\n'))
}

func (s *Store) AuditTail(n int, filter string) []string {
	data, err := os.ReadFile(filepath.Join(s.Home, "audit.jsonl"))
	if err != nil {
		return nil
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l == "" {
			continue
		}
		if filter == "" || strings.Contains(l, filter) {
			lines = append(lines, l)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

func (s *Store) FindTask(id string) *Task {
	for _, t := range s.State.Tasks {
		if t.ID == id || strings.HasPrefix(t.ID, id) {
			return t
		}
	}
	return nil
}

func (s *Store) Transition(t *Task, to string) error {
	if !CanTransition(t.Status, to) {
		return fmt.Errorf("task %s: invalid transition %s -> %s", t.ID, t.Status, to)
	}
	t.Status = to
	t.UpdatedAt = time.Now()
	return nil
}

// AddMessage inserts a message, deduplicating on DedupKey when set.
// Returns (message, inserted).
func (s *Store) AddMessage(m *Message) (*Message, bool) {
	if m.DedupKey != "" {
		for _, e := range s.State.Messages {
			if e.DedupKey == m.DedupKey {
				return e, false
			}
		}
	}
	s.State.Messages = append(s.State.Messages, m)
	return m, true
}

// TryRecordExecution records a schedule execution unless the same
// (schedule, scheduled-for) already ran — duplicate-run prevention.
func (s *Store) TryRecordExecution(e *Execution) bool {
	for _, x := range s.State.Executions {
		if x.ScheduleID == e.ScheduleID && x.ScheduledFor == e.ScheduledFor {
			return false
		}
	}
	s.State.Executions = append(s.State.Executions, e)
	return true
}

func SortedBots(bots []*Bot) []*Bot {
	sort.Slice(bots, func(i, j int) bool { return bots[i].ID < bots[j].ID })
	return bots
}
