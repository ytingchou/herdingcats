package core

// v0.14 hardening: panic recovery, crash reports, bounded growth,
// self-healing diagnostics. A panic in one request/job must never
// take down the whole Bot team (previously zero recover() anywhere).

import (
	"fmt"
	"net/http"
	"net/http/pprof"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

var (
	processStart = time.Now()
	crashCount   atomic.Int64
)

// appendBoundedLog appends one line, rotating at maxBytes (keep one .1).
func appendBoundedLog(path, line string, maxBytes int64) {
	if st, err := os.Stat(path); err == nil && st.Size() > maxBytes {
		os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(line)
	if !strings.HasSuffix(line, "\n") {
		f.WriteString("\n")
	}
}

// recordCrash writes a bounded, redacted crash report locally.
func (a *app) recordCrash(where string, rec any) {
	crashCount.Add(1)
	home := ""
	if a != nil && a.store != nil {
		home = a.store.Home
	}
	if home == "" {
		return
	}
	entry := fmt.Sprintf("[%s] %s panic: %v\n%s\n---\n",
		time.Now().Format(time.RFC3339), where, rec, Redact(string(debug.Stack())))
	appendBoundedLog(filepath.Join(home, "crash-reports.log"), entry, 1<<20)
	if a.store != nil {
		a.store.Audit("crash.recovered", where)
	}
}

// recoverMiddleware: one bad request -> 500 + crash report, server lives.
func (ws *webServer) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				ws.app.recordCrash("http "+r.URL.Path, rec)
				writeJSON(w, 500, map[string]any{"error": "內部錯誤已自動復原，程式沒有停。細節在 crash-reports.log"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// versionAPI + pprof (token-authorized, loopback server only by design).
func (ws *webServer) versionAPI(w http.ResponseWriter, r *http.Request) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	writeJSON(w, 200, map[string]any{
		"version": Version, "go": runtime.Version(),
		"os": runtime.GOOS, "arch": runtime.GOARCH,
		"uptime_sec": int(time.Since(processStart).Seconds()),
		"goroutines": runtime.NumGoroutine(),
		"heap_mb":    ms.HeapInuse >> 20, "sys_mb": ms.Sys >> 20,
		"crashes_recovered": crashCount.Load(),
	})
}

func (ws *webServer) pprofAPI(w http.ResponseWriter, r *http.Request, path string) {
	switch strings.TrimPrefix(path, "debug/pprof/") {
	case "goroutine":
		pprof.Handler("goroutine").ServeHTTP(w, r)
	case "heap":
		pprof.Handler("heap").ServeHTTP(w, r)
	case "profile":
		pprof.Profile(w, r)
	default:
		pprof.Index(w, r)
	}
}

// compactState bounds unbounded history slices so state.json and memory
// stay flat over months of use. Only finished/old records are trimmed;
// running work and user content (tasks/messages/memories) are kept
// with generous caps.
// compactStateAudited trims and audit-logs what was dropped, so
// history loss is never silent. Called from Store.save (lock held).
func (s *Store) compactStateAudited() {
	dropped := compactState(s.State)
	if len(dropped) > 0 {
		parts := []string{}
		for _, k := range sortedCountKeys(dropped) {
			parts = append(parts, fmt.Sprintf("%s=%d", k, dropped[k]))
		}
		s.Audit("state.compacted", strings.Join(parts, " "))
	}
}

func sortedCountKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// compactState returns per-collection dropped counts.
func compactState(st *State) map[string]int {
	dropped := map[string]int{}
	const (
		maxExecutions  = 2000
		maxRuns        = 500
		maxFinishedJob = 200
		maxMessages    = 10000
	)
	if len(st.Executions) > maxExecutions {
		dropped["executions"] = len(st.Executions) - maxExecutions
		st.Executions = st.Executions[len(st.Executions)-maxExecutions:]
	}
	if len(st.TriggerRuns) > maxRuns {
		dropped["trigger_runs"] = len(st.TriggerRuns) - maxRuns
		st.TriggerRuns = st.TriggerRuns[len(st.TriggerRuns)-maxRuns:]
	}
	if len(st.PatrolRuns) > maxRuns {
		dropped["patrol_runs"] = len(st.PatrolRuns) - maxRuns
		st.PatrolRuns = st.PatrolRuns[len(st.PatrolRuns)-maxRuns:]
	}
	if len(st.EvalRuns) > maxRuns {
		dropped["eval_runs"] = len(st.EvalRuns) - maxRuns
		st.EvalRuns = st.EvalRuns[len(st.EvalRuns)-maxRuns:]
	}
	if len(st.ChatMessages) > chatMessagesCap {
		// Drop oldest bubbles of archived threads first, then oldest overall;
		// never drop a running job's bubble.
		archived := map[string]bool{}
		for _, c := range st.Conversations {
			if c.Archived {
				archived[c.ID] = true
			}
		}
		drop := len(st.ChatMessages) - chatMessagesCap
		kept := st.ChatMessages[:0]
		for _, m := range st.ChatMessages {
			if drop > 0 && archived[m.ConversationID] && m.Status != "running" {
				drop--
				dropped["chat_messages"]++
				continue
			}
			kept = append(kept, m)
		}
		st.ChatMessages = kept
		if drop > 0 {
			kept = st.ChatMessages[:0]
			for _, m := range st.ChatMessages {
				if drop > 0 && m.Status != "running" {
					drop--
					dropped["chat_messages"]++
					continue
				}
				kept = append(kept, m)
			}
			st.ChatMessages = kept
		}
	}
	if len(st.Messages) > maxMessages {
		dropped["messages"] = len(st.Messages) - maxMessages
		st.Messages = st.Messages[len(st.Messages)-maxMessages:]
	}
	finished := 0
	for _, j := range st.Jobs {
		if j.Status != "running" {
			finished++
		}
	}
	if finished > maxFinishedJob {
		drop := finished - maxFinishedJob
		dropped["finished_jobs"] = drop
		kept := st.Jobs[:0]
		for _, j := range st.Jobs {
			if drop > 0 && j.Status != "running" {
				drop--
				continue
			}
			kept = append(kept, j)
		}
		st.Jobs = kept
	}
	// Mod storage: cap per-mod keys/value size (sandboxed but
	// unbounded). Eviction is deterministic: keys sorted, the
	// lexicographically-last keys beyond the cap are dropped
	// (map iteration order must not decide what survives).
	for _, kv := range st.ModStorage {
		if len(kv) > 200 {
			keys := make([]string, 0, len(kv))
			for k := range kv {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys[200:] {
				delete(kv, k)
				dropped["mod_storage_keys"]++
			}
		}
		for k, v := range kv {
			if len(v) > 64<<10 {
				kv[k] = v[:64<<10]
				dropped["mod_storage_truncated"]++
			}
		}
	}
	return dropped
}

// capPartialText keeps streaming text bounded (tail is what matters).
const maxPartialText = 200 << 10

func capPartialText(s string) string {
	if len(s) <= maxPartialText {
		return s
	}
	return "…（前面內容過長已截斷）\n" + s[len(s)-maxPartialText:]
}
