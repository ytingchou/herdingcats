package core

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Store is HerdingCats's durable local state.
//
// Atomic JSON state + append-only JSONL audit under HERDINGCATS_HOME
// (stdlib-only constraint; SQLite driver deferred — see DECISIONS.md).
//
// Concurrency model (audit batch A):
//   - Short write commands hold a cross-process lock file for the whole
//     command (acquired in Main BEFORE OpenStore, heartbeat-touched while
//     held, released only by its owner token). Contention past the wait
//     budget fails clearly instead of proceeding best-effort.
//   - Long-running processes (web/watch) release that lock
//     after load; every Save then takes the lock briefly, and if the
//     state file changed on disk since load (e.g. a CLI `patience`
//     while the web UI is running) Save three-way merges
//     base/mine/theirs instead of clobbering the external change.
//   - Writes use a unique temp file + fsync + rename, keeping the
//     previous good state as state.json.bak (also written atomically).
const stateSchemaVersion = 1

type Store struct {
	Home  string
	State *State

	mu         sync.Mutex // serializes Save/Refresh within this process
	baseHash   string     // sha256 of state.json as loaded/last saved ("" = no file)
	baseVal    any        // parsed generic form of that on-disk state (merge base)
	recovered  bool       // state came from .bak; first Save must not overwrite .bak
	heldLock   *fileLock  // cross-process lock held for a whole command, if any
	lockFailAt time.Time  // last failed short-lock attempt (avoid taxing every Save)
	lastStat   os.FileInfo
	errLog     io.Writer // Save failure log (default os.Stderr)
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

func ensureHomeDirs(home string) error {
	// Home holds state/audit/config: owner-only (0700), and tighten
	// pre-existing state/audit files to 0600.
	for _, d := range []string{"", "bots", "groups", "artifacts", "memory"} {
		if err := os.MkdirAll(filepath.Join(home, d), 0o700); err != nil {
			return err
		}
	}
	_ = os.Chmod(home, 0o700)
	for _, f := range []string{"state.json", "state.json.bak", "audit.jsonl", "mcp.json", "mcp-bot-tools.json"} {
		_ = os.Chmod(filepath.Join(home, f), 0o600)
	}
	return nil
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// schemaVersionOf probes schema_version without trusting the rest.
func schemaVersionOf(data []byte) (int, error) {
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return 0, err
	}
	return probe.SchemaVersion, nil
}

func checkSchema(data []byte, what string) error {
	v, err := schemaVersionOf(data)
	if err != nil {
		return err
	}
	if v > stateSchemaVersion {
		return fmt.Errorf("%s 的 schema_version=%d 比這個版本支援的 %d 還新；請升級 HerdingCats，不要用舊版覆寫新版資料", what, v, stateSchemaVersion)
	}
	return nil
}

func parseGeneric(data []byte) (any, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func OpenStore() (*Store, error) { return openStoreAt(HomeDir()) }

func openStoreAt(home string) (*Store, error) {
	if err := ensureHomeDirs(home); err != nil {
		return nil, err
	}
	s := &Store{Home: home, State: &State{SchemaVersion: stateSchemaVersion}}
	path := filepath.Join(home, "state.json")
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if v, verr := schemaVersionOf(data); verr == nil && v > stateSchemaVersion {
			// A newer schema is never "recovered" from an older .bak:
			// that would silently downgrade and overwrite newer data.
			// (Unparseable data falls through to .bak recovery below.)
			return nil, fmt.Errorf("state.json 的 schema_version=%d 比這個版本支援的 %d 還新；請升級 HerdingCats，不要用舊版覆寫新版資料", v, stateSchemaVersion)
		}
		if jerr := json.Unmarshal(data, s.State); jerr != nil {
			if rerr := s.recoverFromBak(jerr); rerr != nil {
				return nil, rerr
			}
			s.baseHash = hashBytes(data) // corrupt bytes are the on-disk truth
		} else {
			s.baseHash = hashBytes(data)
			s.baseVal, _ = parseGeneric(data)
		}
	case os.IsNotExist(err):
		// Missing state but a backup exists (crash between renames,
		// manual deletion): recover instead of starting empty.
		if _, berr := os.Stat(path + ".bak"); berr == nil {
			if rerr := s.recoverFromBak(err); rerr != nil {
				return nil, rerr
			}
		}
		s.baseHash = ""
	default:
		return nil, err
	}
	if s.State.SchemaVersion == 0 {
		s.State.SchemaVersion = stateSchemaVersion // legacy state, upgraded on Save
	}
	if s.baseVal == nil {
		if b, merr := json.Marshal(s.State); merr == nil {
			s.baseVal, _ = parseGeneric(b)
		}
	}
	if fi, serr := os.Stat(path); serr == nil {
		s.lastStat = fi
	}
	// Convergence migration: legacy schedules/patrols become unified
	// automation triggers, and removed-engine state (open interrupt
	// checkpoints, running races) is marked migrated without deleting
	// records (idempotent; persisted on next Save).
	migrateAutomation(s.State)
	migrateRemovedFeatures(s.State)
	return s, nil
}

// recoverFromBak loads state.json.bak and marks the store recovered so
// the first Save does not overwrite the backup we just recovered from
// with the corrupt/missing main file.
func (s *Store) recoverFromBak(cause error) error {
	bak, err := os.ReadFile(filepath.Join(s.Home, "state.json.bak"))
	if err != nil {
		return fmt.Errorf("state.json is corrupt/missing and backup unreadable: %w", cause)
	}
	if serr := checkSchema(bak, "state.json.bak"); serr != nil {
		return serr
	}
	st := &State{}
	if err := json.Unmarshal(bak, st); err != nil {
		return fmt.Errorf("state.json is corrupt and backup unreadable: %w", cause)
	}
	s.State = st
	s.recovered = true
	if b, merr := json.Marshal(st); merr == nil {
		s.baseVal, _ = parseGeneric(b)
	}
	return nil
}

// Recovered reports whether state was recovered from state.json.bak.
func (s *Store) Recovered() bool { return s.recovered }

// AttachLock records a cross-process lock acquired before OpenStore so
// Save knows the lock is already held and Unlock releases it.
func (s *Store) AttachLock(l *fileLock) { s.heldLock = l }

// Unlock releases the command lock, if any. Only the owner's token can
// remove the lock file (see fileLock.release).
func (s *Store) Unlock() {
	if s.heldLock != nil {
		s.heldLock.release()
		s.heldLock = nil
	}
}

// ReleaseCommandLock drops the whole-command lock early (long-running
// web/watch): from then on Save's short lock + merge protects
// against lost updates, and other CLI commands are not blocked for the
// process lifetime.
func (s *Store) ReleaseCommandLock() { s.Unlock() }

func (s *Store) logSaveErr(err error) {
	w := s.errLog
	if w == nil {
		w = os.Stderr
	}
	fmt.Fprintf(w, "herdingcats: 無法儲存狀態（state.json）：%v（記憶體中的變更還在，下次儲存會再試）\n", err)
}

// Save persists state atomically, merging external on-disk changes
// instead of clobbering them. Failures are logged (many callers cannot
// act on the error) and also returned.
func (s *Store) Save() error {
	err := s.save()
	if err != nil {
		s.logSaveErr(err)
	}
	return err
}

func (s *Store) save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.State.SchemaVersion > stateSchemaVersion {
		return fmt.Errorf("state schema_version=%d 比支援的 %d 還新，拒絕覆寫", s.State.SchemaVersion, stateSchemaVersion)
	}
	if s.State.SchemaVersion == 0 {
		s.State.SchemaVersion = stateSchemaVersion
	}
	s.recordDeletionsLocked()
	// Brief cross-process lock around check+merge+write, unless the
	// whole command already holds it. If another process holds it for
	// a long command we do NOT block the UI: proceed unlocked but
	// re-verify the file hash right before rename and redo the merge
	// if it moved (see loop below).
	locked := s.heldLock != nil
	var short *fileLock
	if !locked && time.Since(s.lockFailAt) > 2*time.Second {
		l, err := acquireFileLock(s.Home, 300*time.Millisecond)
		if err == nil {
			short, locked = l, true
			defer short.release()
		} else {
			s.lockFailAt = time.Now()
		}
	}
	path := filepath.Join(s.Home, "state.json")
	for attempt := 0; attempt < 4; attempt++ {
		disk, derr := os.ReadFile(path)
		diskExists := derr == nil
		if derr != nil && !os.IsNotExist(derr) {
			return derr
		}
		diskHash := ""
		if diskExists {
			diskHash = hashBytes(disk)
		}
		if diskHash != s.baseHash {
			// External change since load/last save: merge, never clobber.
			if diskExists {
				if serr := checkSchema(disk, "state.json"); serr != nil {
					return serr
				}
				theirs, perr := parseGeneric(disk)
				if perr != nil {
					if !s.recovered {
						return fmt.Errorf("state.json 在外部被改成無法解析的內容，拒絕覆寫（先檢查 %s）: %w", path, perr)
					}
					// Recovered store: disk is the corrupt original we
					// already know about; overwriting it is the point.
				} else if err := s.mergeExternal(theirs); err != nil {
					return err
				}
			}
			// disk deleted externally: our in-memory state is the truth.
			s.baseHash = diskHash
			if diskExists {
				if theirs, perr := parseGeneric(disk); perr == nil {
					s.baseVal = theirs
				}
			}
		}
		data, err := json.Marshal(s.State)
		if err != nil {
			return err
		}
		// Previous good state becomes .bak (atomically), except on the
		// first save after recovery — that would replace the backup we
		// recovered from with the corrupt file.
		if diskExists && !s.recovered {
			if _, perr := parseGeneric(disk); perr == nil {
				if err := atomicWriteFile(path+".bak", disk); err != nil {
					return fmt.Errorf("writing state.json.bak: %w", err)
				}
			}
		}
		tmp, err := writeTempSync(s.Home, data)
		if err != nil {
			return err
		}
		if !locked {
			// Unlocked path: if the file moved while we merged/wrote,
			// discard and redo against the new on-disk state.
			cur, cerr := os.ReadFile(path)
			curHash := ""
			if cerr == nil {
				curHash = hashBytes(cur)
			}
			if curHash != diskHash {
				os.Remove(tmp)
				continue
			}
		}
		if err := os.Rename(tmp, path); err != nil {
			os.Remove(tmp)
			return err
		}
		syncDir(s.Home)
		s.baseHash = hashBytes(data)
		s.baseVal, _ = parseGeneric(data)
		s.recovered = false
		if fi, serr := os.Stat(path); serr == nil {
			s.lastStat = fi
		}
		return nil
	}
	return fmt.Errorf("state.json 一直被其他程序修改，儲存重試多次仍衝突；請稍後再試")
}

// Refresh picks up external on-disk changes (CLI edits while web/watch/
// watch is running) by three-way merging them into in-memory state,
// preserving unsaved in-memory work and entity pointers. Cheap stat
// check first; returns whether anything changed. Caller must hold a.mu
// (state mutation) — same rule as Save.
func (s *Store) Refresh() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.Home, "state.json")
	fi, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) && s.baseHash == "" {
			return false, nil
		}
		if os.IsNotExist(err) {
			return false, nil // deleted externally; keep in-memory truth
		}
		return false, err
	}
	if s.lastStat != nil && fi.Size() == s.lastStat.Size() && fi.ModTime().Equal(s.lastStat.ModTime()) {
		return false, nil
	}
	disk, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	s.lastStat = fi
	if hashBytes(disk) == s.baseHash {
		return false, nil
	}
	if serr := checkSchema(disk, "state.json"); serr != nil {
		return false, serr
	}
	theirs, perr := parseGeneric(disk)
	if perr != nil {
		return false, fmt.Errorf("state.json 外部內容無法解析，保留目前記憶體狀態: %w", perr)
	}
	if err := s.mergeExternal(theirs); err != nil {
		return false, err
	}
	s.baseHash = hashBytes(disk)
	s.baseVal = theirs
	s.recovered = false
	return true, nil
}

// mergeExternal three-way merges theirs (on disk) into s.State in
// place. s.mu must be held.
func (s *Store) mergeExternal(theirs any) error {
	s.recordDeletionsLocked()
	mineBytes, err := json.Marshal(s.State)
	if err != nil {
		return err
	}
	mine, err := parseGeneric(mineBytes)
	if err != nil {
		return err
	}
	merged := merge3(s.baseVal, mine, theirs)
	mergedBytes, err := json.Marshal(merged)
	if err != nil {
		return err
	}
	if err := applyStateInPlace(s.State, mergedBytes); err != nil {
		return err
	}
	s.applyTombstonesLocked(mine, s.baseVal)
	return nil
}

// entityIDsByField indexes top-level entity slices: field -> id -> entity.
func entityIDsByField(v any) map[string]map[string]any {
	out := map[string]map[string]any{}
	m, ok := v.(map[string]any)
	if !ok {
		return out
	}
	for field, val := range m {
		list, ok := val.([]any)
		if !ok {
			continue
		}
		ids := map[string]any{}
		for _, e := range list {
			if em, ok := e.(map[string]any); ok {
				if id, ok := em["id"].(string); ok && id != "" {
					ids[id] = e
				}
			}
		}
		if len(ids) > 0 {
			out[field] = ids
		}
	}
	return out
}

// recordDeletionsLocked turns "entity was in base, gone in mine" into
// explicit tombstones, so other processes merging later can tell a
// real deletion from a stale snapshot. Also drops tombstones for
// entities present again (recreated) and prunes old ones. s.mu held.
func (s *Store) recordDeletionsLocked() {
	mineBytes, err := json.Marshal(s.State)
	if err != nil {
		return
	}
	mine, err := parseGeneric(mineBytes)
	if err != nil {
		return
	}
	baseIDs := entityIDsByField(s.baseVal)
	mineIDs := entityIDsByField(mine)
	existing := map[string]bool{}
	for _, ts := range s.State.Tombstones {
		existing[ts.ID] = true
	}
	for field, ids := range baseIDs {
		if field == "tombstones" {
			continue
		}
		for id := range ids {
			if _, present := mineIDs[field][id]; !present {
				key := field + ":" + id
				if !existing[key] {
					s.State.Tombstones = append(s.State.Tombstones,
						&Tombstone{ID: key, At: time.Now()})
					existing[key] = true
				}
			}
		}
	}
	kept := s.State.Tombstones[:0]
	for _, ts := range s.State.Tombstones {
		if time.Since(ts.At) > 30*24*time.Hour {
			continue
		}
		if field, id, ok := strings.Cut(ts.ID, ":"); ok {
			if _, present := mineIDs[field][id]; present {
				continue // recreated locally: deletion no longer applies
			}
		}
		kept = append(kept, ts)
	}
	s.State.Tombstones = kept
}

// applyTombstonesLocked removes tombstoned entities after a merge,
// unless this process modified/recreated the entity since base (local
// change wins over a concurrent delete, and the tombstone is dropped).
func (s *Store) applyTombstonesLocked(minePre, base any) {
	if len(s.State.Tombstones) == 0 {
		return
	}
	mineIDs := entityIDsByField(minePre)
	baseIDs := entityIDsByField(base)
	deleteSet := map[string]bool{}
	var kept []*Tombstone
	for _, ts := range s.State.Tombstones {
		field, id, ok := strings.Cut(ts.ID, ":")
		if !ok {
			continue
		}
		mineEnt, inMine := mineIDs[field][id]
		baseEnt, inBase := baseIDs[field][id]
		if inMine && (!inBase || !reflect.DeepEqual(mineEnt, baseEnt)) {
			continue // locally modified/recreated: keep entity, drop tombstone
		}
		deleteSet[ts.ID] = true
		kept = append(kept, ts)
	}
	s.State.Tombstones = kept
	if len(deleteSet) == 0 {
		return
	}
	dv := reflect.ValueOf(s.State).Elem()
	dt := dv.Type()
	for i := 0; i < dv.NumField(); i++ {
		field := strings.Split(dt.Field(i).Tag.Get("json"), ",")[0]
		df := dv.Field(i)
		if df.Kind() != reflect.Slice || df.Type().Elem().Kind() != reflect.Ptr ||
			df.Type().Elem().Elem().Kind() != reflect.Struct {
			continue
		}
		if _, hasID := df.Type().Elem().Elem().FieldByName("ID"); !hasID {
			continue
		}
		out := reflect.MakeSlice(df.Type(), 0, df.Len())
		for j := 0; j < df.Len(); j++ {
			e := df.Index(j)
			if e.IsNil() {
				continue
			}
			if deleteSet[field+":"+e.Elem().FieldByName("ID").String()] {
				continue
			}
			out = reflect.Append(out, e)
		}
		df.Set(out)
	}
}

// merge3: base = as loaded, mine = in-memory, theirs = on disk now.
// Unchanged-on-one-side wins from the other side; entity slices merge
// by id/name so concurrent additions on both sides survive; true
// scalar conflicts keep mine (the process about to write), except seq
// and schema_version which take the max.
func merge3(base, mine, theirs any) any { return merge3Depth(base, mine, theirs, 0) }

func merge3Depth(base, mine, theirs any, depth int) any {
	// Top-level entity slices union instead of treating absence as
	// deletion: a stale/clobbered snapshot missing entities must not
	// delete them. Real deletions travel as tombstones (applied by
	// mergeExternal). This check precedes the mine==base shortcut,
	// which would otherwise return the clobbered theirs wholesale.
	if depth == 1 {
		// Normalize nil (JSON null for an empty slice) to empty so the
		// mine==base shortcut cannot return a null/clobbered theirs.
		ms, mok := mine.([]any)
		ts, tok := theirs.([]any)
		if mine == nil {
			ms, mok = []any{}, true
		}
		if theirs == nil {
			ts, tok = []any{}, true
		}
		if mok && tok && (len(ms) > 0 || len(ts) > 0) {
			if merged, ok := mergeEntitySlice(base, ms, ts, true); ok {
				return merged
			}
		}
	}
	// At the top level, mine==base must still go through the map merge:
	// theirs may be a clobbered snapshot missing entities that union
	// merge (depth 1) would preserve.
	if depth > 0 && reflect.DeepEqual(mine, base) {
		return theirs
	}
	if reflect.DeepEqual(theirs, base) || reflect.DeepEqual(mine, theirs) {
		return mine
	}
	bm, bok := base.(map[string]any)
	mm, mok := mine.(map[string]any)
	tm, tok := theirs.(map[string]any)
	if mok && tok {
		if !bok {
			bm = map[string]any{}
		}
		out := map[string]any{}
		keys := map[string]bool{}
		for k := range bm {
			keys[k] = true
		}
		for k := range mm {
			keys[k] = true
		}
		for k := range tm {
			keys[k] = true
		}
		for k := range keys {
			bv, inB := bm[k]
			mv, inM := mm[k]
			tv, inT := tm[k]
			if k == "seq" || k == "schema_version" || monotonicKeys[k] {
				// Counters only move forward; max() prevents a stale
				// snapshot from regressing e.g. a job's next_seq (which
				// would duplicate SSE sequence numbers).
				out[k] = maxNum(mv, tv)
				continue
			}
			// Slice fields: absence (omitempty) or null is an empty
			// slice, not a deletion — normalize and merge as slices,
			// otherwise a stale snapshot missing the key would wipe
			// entities this process already has.
			_, mvSlice := mv.([]any)
			_, tvSlice := tv.([]any)
			if depth == 0 && (mvSlice || tvSlice) {
				if !inM || mv == nil {
					mv = []any{}
				}
				if !inT || tv == nil {
					tv = []any{}
				}
				out[k] = merge3Depth(bv, mv, tv, depth+1)
				continue
			}
			switch {
			case inM && inT:
				out[k] = merge3Depth(bv, mv, tv, depth+1)
			case inM && !inT:
				// Deleted on disk: keep only if we changed it.
				if !inB || !reflect.DeepEqual(mv, bv) {
					out[k] = mv
				}
			case !inM && inT:
				if !inB || !reflect.DeepEqual(tv, bv) {
					out[k] = tv
				}
			}
		}
		return out
	}
	if ms, ok := mine.([]any); ok {
		if ts, ok := theirs.([]any); ok {
			if merged, ok := mergeEntitySlice(base, ms, ts, false); ok {
				return merged
			}
		}
	}
	return mine
}

var monotonicKeys = map[string]bool{
	"next_seq": true, "runs": true, "success": true, "failure": true,
	"attempts": true, "version": true, "current_version": true,
	"mentions": true, "tokens_used": true, "used_tokens": true,
	"speech_count": true, "round": true,
}

func maxNum(a, b any) any {
	af, _ := a.(float64)
	bf, _ := b.(float64)
	if bf > af {
		return b
	}
	if a == nil {
		return b
	}
	return a
}

func entityKey(v any) (string, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return "", false
	}
	for _, field := range []string{"id", "name", "key"} {
		if s, ok := m[field].(string); ok && s != "" {
			return field + ":" + s, true
		}
	}
	return "", false
}

func mergeEntitySlice(base any, mine, theirs []any, union bool) ([]any, bool) {
	index := func(list []any) (map[string]any, []string, bool) {
		m := map[string]any{}
		var order []string
		for _, e := range list {
			k, ok := entityKey(e)
			if !ok {
				return nil, nil, false
			}
			if _, dup := m[k]; dup {
				return nil, nil, false
			}
			m[k] = e
			order = append(order, k)
		}
		return m, order, true
	}
	var baseList []any
	if bl, ok := base.([]any); ok {
		baseList = bl
	}
	bm, _, ok := index(baseList)
	if !ok {
		return nil, false
	}
	mm, mOrder, ok := index(mine)
	if !ok {
		return nil, false
	}
	tm, tOrder, ok := index(theirs)
	if !ok {
		return nil, false
	}
	out := []any{}
	seen := map[string]bool{}
	emit := func(k string) {
		if seen[k] {
			return
		}
		seen[k] = true
		bv, inB := bm[k]
		mv, inM := mm[k]
		tv, inT := tm[k]
		switch {
		case inM && inT:
			out = append(out, merge3Depth(bv, mv, tv, 2))
		case inM && !inT:
			if union || !inB || !reflect.DeepEqual(mv, bv) {
				out = append(out, mv)
			}
		case !inM && inT:
			if union || !inB || !reflect.DeepEqual(tv, bv) {
				out = append(out, tv)
			}
		}
	}
	for _, k := range tOrder {
		emit(k)
	}
	for _, k := range mOrder {
		emit(k)
	}
	return out, true
}

// applyStateInPlace replaces dst's contents with merged JSON while
// preserving pointers of top-level entities (jobs/tasks/team runs…)
// that background goroutines may hold: an entity present before and
// after keeps its address, only its fields are overwritten.
func applyStateInPlace(dst *State, data []byte) error {
	fresh := &State{}
	if err := json.Unmarshal(data, fresh); err != nil {
		return err
	}
	dv := reflect.ValueOf(dst).Elem()
	fv := reflect.ValueOf(fresh).Elem()
	for i := 0; i < dv.NumField(); i++ {
		df, ff := dv.Field(i), fv.Field(i)
		if df.Kind() == reflect.Slice && df.Type().Elem().Kind() == reflect.Ptr &&
			df.Type().Elem().Elem().Kind() == reflect.Struct {
			if _, hasID := df.Type().Elem().Elem().FieldByName("ID"); hasID {
				old := map[string]reflect.Value{}
				for j := 0; j < df.Len(); j++ {
					e := df.Index(j)
					if !e.IsNil() {
						old[e.Elem().FieldByName("ID").String()] = e
					}
				}
				merged := reflect.MakeSlice(df.Type(), 0, ff.Len())
				for j := 0; j < ff.Len(); j++ {
					e := ff.Index(j)
					if e.IsNil() {
						continue
					}
					if prev, ok := old[e.Elem().FieldByName("ID").String()]; ok {
						prev.Elem().Set(e.Elem()) // same pointer, new fields
						merged = reflect.Append(merged, prev)
					} else {
						merged = reflect.Append(merged, e)
					}
				}
				df.Set(merged)
				continue
			}
		}
		df.Set(ff)
	}
	return nil
}

// writeTempSync writes data to a unique temp file in dir, fsyncs, and
// returns its path. Unique names mean concurrent savers never share a
// temp file (the old fixed state.json.tmp could interleave).
func writeTempSync(dir string, data []byte) (string, error) {
	f, err := os.CreateTemp(dir, ".state-*.tmp")
	if err != nil {
		return "", err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return "", err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return "", err
	}
	os.Chmod(tmp, 0o600)
	return tmp, nil
}

func atomicWriteFile(path string, data []byte) error {
	tmp, err := writeTempSync(filepath.Dir(path), data)
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	syncDir(filepath.Dir(path))
	return nil
}

func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		d.Sync() // best effort; unsupported on some platforms
		d.Close()
	}
}

// ---------- cross-process lock ----------

type lockInfo struct {
	PID     int    `json:"pid"`
	Token   string `json:"token"`
	Started string `json:"started"`
}

type fileLock struct {
	path  string
	token string
	stop  chan struct{}
	done  chan struct{}
	once  sync.Once
}

var (
	lockHeartbeat  = 5 * time.Second
	lockStaleAfter = 30 * time.Second
)

// lockWaitBudget: how long a write command waits for another holder
// before failing clearly. Env override exists for tests.
func lockWaitBudget() time.Duration {
	if v := os.Getenv("HERDINGCATS_LOCK_TIMEOUT_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return time.Duration(n) * time.Millisecond
		}
	}
	return 10 * time.Second
}

func readLockInfo(path string) (lockInfo, os.FileInfo, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return lockInfo{}, nil, false
	}
	fi, err := os.Stat(path)
	if err != nil {
		return lockInfo{}, nil, false
	}
	var info lockInfo
	if json.Unmarshal(data, &info) != nil {
		// Legacy lock files held a bare pid.
		if pid, perr := strconv.Atoi(strings.TrimSpace(string(data))); perr == nil {
			info.PID = pid
		}
	}
	return info, fi, true
}

// lockStealable: steal only when the holder is provably gone — pid dead
// (and the file is not brand-new, avoiding the create/write race), or
// no heartbeat for lockStaleAfter (mtime that old means the heartbeat
// goroutine is not running: hung process or reused pid).
func lockStealable(info lockInfo, fi os.FileInfo, now time.Time) bool {
	age := now.Sub(fi.ModTime())
	if age > lockStaleAfter {
		return true
	}
	if info.PID > 0 && info.PID != os.Getpid() && age > time.Second && !processAlive(info.PID) {
		return true
	}
	return false
}

func acquireFileLock(home string, wait time.Duration) (*fileLock, error) {
	if err := ensureHomeDirs(home); err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".lock")
	tokenBytes := make([]byte, 16)
	rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)
	deadline := time.Now().Add(wait)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			info := lockInfo{PID: os.Getpid(), Token: token, Started: time.Now().Format(time.RFC3339)}
			data, _ := json.Marshal(info)
			if _, werr := f.Write(data); werr != nil {
				f.Close()
				os.Remove(path)
				return nil, werr
			}
			f.Sync()
			f.Close()
			l := &fileLock{path: path, token: token, stop: make(chan struct{}), done: make(chan struct{})}
			go l.heartbeat()
			return l, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		info, fi, ok := readLockInfo(path)
		if ok && lockStealable(info, fi, time.Now()) {
			// Re-check identity right before removing so we never
			// delete a fresh lock that replaced the stale one.
			if info2, fi2, ok2 := readLockInfo(path); ok2 &&
				info2.Token == info.Token && fi2.ModTime().Equal(fi.ModTime()) {
				os.Remove(path)
			}
			continue
		}
		if time.Now().After(deadline) {
			holder := "未知程序"
			if ok && info.PID > 0 {
				holder = fmt.Sprintf("pid %d（%s 開始）", info.PID, info.Started)
			}
			return nil, fmt.Errorf("另一個 HerdingCats 程序正在使用同一份資料（%s，lock: %s）；等它結束後再試，或確認它已關閉後刪除 lock 檔", holder, path)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// heartbeat touches the lock mtime while held so a long command is
// never mistaken for stale. Stops if the file is no longer ours.
func (l *fileLock) heartbeat() {
	defer close(l.done)
	tick := time.NewTicker(lockHeartbeat)
	defer tick.Stop()
	for {
		select {
		case <-l.stop:
			return
		case now := <-tick.C:
			info, _, ok := readLockInfo(l.path)
			if !ok || info.Token != l.token {
				return // stolen/replaced: not ours to touch
			}
			os.Chtimes(l.path, now, now)
		}
	}
}

// release removes the lock only if it is still ours (token match) —
// never delete another process's lock.
func (l *fileLock) release() {
	l.once.Do(func() {
		close(l.stop)
		<-l.done
		if info, _, ok := readLockInfo(l.path); ok && info.Token == l.token {
			os.Remove(l.path)
		}
	})
}

// Lock is kept for compatibility: acquire the command lock and attach
// it to the store. Unlike the old best-effort version it returns an
// error on contention instead of silently proceeding.
func (s *Store) Lock() (func(), error) {
	l, err := acquireFileLock(s.Home, lockWaitBudget())
	if err != nil {
		return func() {}, err
	}
	s.AttachLock(l)
	return s.Unlock, nil
}

func (s *Store) NextID(prefix string) string {
	s.State.Seq++
	// pid component: concurrent processes (web + CLI) can both bump seq
	// from the same base before a merge; pid keeps ids unique.
	return fmt.Sprintf("%s-%d-%04d-%d", prefix, time.Now().Unix(), s.State.Seq, os.Getpid())
}

// Audit appends a redacted JSONL audit event. Never logs raw secrets.
func (s *Store) Audit(event, detail string) {
	rec := map[string]any{
		"ts": time.Now().Format(time.RFC3339), "event": event, "detail": Redact(detail),
	}
	data, _ := json.Marshal(rec)
	f, err := os.OpenFile(filepath.Join(s.Home, "audit.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_ = f.Chmod(0o600)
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

// deepCopy returns a JSON-round-trip copy. Handlers return snapshots
// instead of live state pointers so marshaling a response can never
// race a background goroutine mutating the original.
func deepCopy[T any](v T) T {
	data, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out T
	if json.Unmarshal(data, &out) != nil {
		return v
	}
	return out
}

func SortedBots(bots []*Bot) []*Bot {
	sort.Slice(bots, func(i, j int) bool { return bots[i].ID < bots[j].ID })
	return bots
}
