package core

// v0.26.0 speed: task-complexity routing, per-model latency metrics,
// prompt/context trimming + assembly cache, bounded read-only
// parallelism, and the /api/speed + `herdingcats speed` surfaces.
//
// Honesty rules (same as cost center): latency is only ever measured
// locally (first text delta / total wall time of an attempt); when
// there are no samples the report says unavailable instead of
// inventing numbers. DEMO attempts are labeled mode=demo so they
// never masquerade as real model latency.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------- 1. Task complexity classifier + routing ----------

type complexityDecision struct {
	Level   string   `json:"level"` // simple|medium|complex
	Score   int      `json:"score"`
	Reasons []string `json:"reasons,omitempty"`
	Route   string   `json:"route"` // cheap-first|strong-first|single
}

var complexKeywords = []string{
	// architecture / design
	"架構", "系統設計", "architecture", "architect", "design doc", "技術選型",
	// debugging / root cause
	"除錯", "排查", "根因", "debug", "root cause", "stack trace", "race condition", "死結", "deadlock",
	// refactor / migration / performance / security
	"重構", "refactor", "遷移", "migration", "migrate", "效能優化", "性能優化",
	"performance optim", "資安", "security audit", "漏洞", "vulnerability",
	// multi-step / planning+execution
	"多步驟", "multi-step", "multistep", "規劃並實作", "規劃並執行", "從零建立",
	"end-to-end", "端到端", "跨專案", "跨系統", "分散式", "distributed",
	"演算法", "algorithm", "資料庫設計", "schema design",
}

var mediumKeywords = []string{
	"分析", "比較", "整理", "摘要", "總結", "翻譯", "改寫", "撰寫", "寫一篇",
	"週報", "報告", "規劃", "計畫", "計劃", "檢查", "review", "analyze",
	"analyse", "compare", "summarize", "summary", "translate", "report",
	"plan", "draft", "explain", "解釋", "說明為什麼", "評估", "evaluate",
	"寫程式", "寫 code", "implement", "實作", "新增功能", "修 bug", "fix ",
}

// classifyTaskComplexity scores an objective from length, structure,
// code/debug/architecture/multi-step keywords (zh+en) and attachments.
// It is a transparent rule set, not a model call: the reasons are
// recorded on the task/job so users can see why a route was chosen.
func classifyTaskComplexity(objective string, attachments int) complexityDecision {
	obj := strings.TrimSpace(objective)
	lower := strings.ToLower(obj)
	runes := len([]rune(obj))
	score := 0
	var reasons []string
	add := func(n int, why string) {
		score += n
		reasons = append(reasons, why)
	}
	switch {
	case runes > 2000:
		add(3, fmt.Sprintf("任務很長（%d 字）", runes))
	case runes > 800:
		add(2, fmt.Sprintf("任務偏長（%d 字）", runes))
	case runes > 300:
		add(1, fmt.Sprintf("任務中等長度（%d 字）", runes))
	}
	lines := strings.Count(obj, "\n") + 1
	switch {
	case lines > 20:
		add(2, fmt.Sprintf("多行內容（%d 行）", lines))
	case lines > 8:
		add(1, fmt.Sprintf("多行內容（%d 行）", lines))
	}
	if strings.Contains(obj, "```") {
		add(2, "含程式碼區塊")
	}
	// Numbered / sequenced steps.
	steps := 0
	for _, line := range strings.Split(obj, "\n") {
		line = strings.TrimSpace(line)
		if len(line) >= 2 && line[0] >= '1' && line[0] <= '9' &&
			(line[1] == '.' || line[1] == ')' || strings.HasPrefix(line[1:], "、")) {
			steps++
		}
	}
	if steps >= 3 {
		add(2, fmt.Sprintf("多步驟清單（%d 步）", steps))
	} else if (strings.Contains(obj, "然後") && strings.Contains(obj, "接著")) ||
		(strings.Contains(lower, "first") && strings.Contains(lower, "then")) {
		add(1, "先後順序步驟")
	}
	if n := strings.Count(obj, "？") + strings.Count(obj, "?"); n >= 3 {
		add(1, fmt.Sprintf("多個問題（%d 個）", n))
	}
	complexHits := 0
	for _, kw := range complexKeywords {
		if strings.Contains(lower, kw) && complexHits < 3 {
			complexHits++
			add(2, "複雜關鍵字「"+kw+"」")
		}
	}
	mediumHits := 0
	for _, kw := range mediumKeywords {
		if strings.Contains(lower, kw) && mediumHits < 3 {
			mediumHits++
			add(1, "中等關鍵字「"+strings.TrimSpace(kw)+"」")
		}
	}
	if attachments > 0 {
		if attachments >= 3 {
			add(2, fmt.Sprintf("%d 個附件", attachments))
		} else {
			add(1, fmt.Sprintf("%d 個附件", attachments))
		}
	}
	// Attachment note injected into the objective counts too (callers
	// that do not pass an explicit count still classify honestly).
	if attachments == 0 && strings.Contains(obj, "[附件檔案") {
		add(1, "含附件")
	}
	level := "simple"
	switch {
	case score >= 5:
		level = "complex"
	case score >= 2:
		level = "medium"
	}
	if len(reasons) == 0 {
		reasons = []string{"短任務、無複雜關鍵字"}
	}
	route := "cheap-first"
	if level == "complex" {
		route = "strong-first"
	}
	return complexityDecision{Level: level, Score: score, Reasons: reasons, Route: route}
}

func complexityLabelZh(level string) string {
	switch level {
	case "complex":
		return "複雜任務"
	case "medium":
		return "中等任務"
	}
	return "簡單任務"
}

// routeModelsForComplexity orders the attempt list: simple/medium go
// cheap/fast first (fall back to main on failure), complex goes
// strong/main first (fall back to cheap). Empty/duplicate entries are
// dropped; botModels (bot.yaml cheap->expensive list) is the fallback
// when no configured cheap/main pair exists.
func routeModelsForComplexity(level, cheap, main string, botModels []string) []string {
	var order []string
	switch {
	case cheap != "" && main != "" && cheap != main:
		if level == "complex" {
			order = []string{main, cheap}
		} else {
			order = []string{cheap, main}
		}
	case main != "":
		order = []string{main}
	case cheap != "":
		order = []string{cheap}
	case len(botModels) > 0:
		order = append(order, botModels...)
		if level == "complex" && len(order) > 1 {
			// bot.yaml lists cheap->expensive; complex starts strong.
			for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
				order[i], order[j] = order[j], order[i]
			}
		}
	}
	seen := map[string]bool{}
	out := order[:0]
	for _, m := range order {
		if m == "" || seen[m] {
			continue
		}
		seen[m] = true
		out = append(out, m)
	}
	return out
}

// ---------- 2. Latency metrics per model ----------

const latencySampleCap = 500

// LatencySample is one measured model attempt. FirstTokenMS is nil
// when no text delta arrived (failure before first token) — never 0
// fabricated. Bounded history lives in state (newest 500).
type LatencySample struct {
	ID           string    `json:"id"`
	Model        string    `json:"model"`
	Mode         string    `json:"mode"` // pi-rpc|demo|builtin-acp-bridge|acp...
	Complexity   string    `json:"complexity,omitempty"`
	FirstTokenMS *int64    `json:"first_token_ms,omitempty"`
	TotalMS      int64     `json:"total_ms"`
	Success      bool      `json:"success"`
	At           time.Time `json:"at"`
}

func (a *app) recordLatencyLocked(s LatencySample) {
	if s.Model == "" {
		s.Model = "(預設模型)"
	}
	if s.ID == "" {
		s.ID = a.store.NextID("lat")
	}
	if s.At.IsZero() {
		s.At = time.Now()
	}
	a.store.State.LatencySamples = append(a.store.State.LatencySamples, &s)
	if n := len(a.store.State.LatencySamples); n > latencySampleCap {
		a.store.State.LatencySamples = a.store.State.LatencySamples[n-latencySampleCap:]
	}
}

type ModelLatency struct {
	Model             string    `json:"model"`
	Mode              string    `json:"mode,omitempty"`
	Samples           int       `json:"samples"`
	Success           int       `json:"success"`
	Fail              int       `json:"fail"`
	FirstTokenSamples int       `json:"first_token_samples"`
	FirstTokenP50MS   *int64    `json:"first_token_p50_ms,omitempty"`
	FirstTokenP95MS   *int64    `json:"first_token_p95_ms,omitempty"`
	TotalP50MS        *int64    `json:"total_p50_ms,omitempty"`
	TotalP95MS        *int64    `json:"total_p95_ms,omitempty"`
	LastAt            time.Time `json:"last_at,omitempty"`
}

type SpeedReport struct {
	Available   bool           `json:"available"` // false = no samples yet (honest)
	Note        string         `json:"note"`
	SampleCount int            `json:"sample_count"`
	Models      []ModelLatency `json:"models"`
	Context     map[string]any `json:"context"`
	PiPool      map[string]any `json:"pi_pool"`
	GeneratedAt time.Time      `json:"generated_at"`
}

// percentileMS: nearest-rank percentile over a copy (input untouched).
func percentileMS(values []int64, pct int) *int64 {
	if len(values) == 0 {
		return nil
	}
	sorted := append([]int64{}, values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	rank := (pct*len(sorted) + 99) / 100 // ceil(pct/100 * n)
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	v := sorted[rank-1]
	return &v
}

func aggregateLatency(samples []*LatencySample) []ModelLatency {
	type bucket struct {
		ml     ModelLatency
		firsts []int64
		totals []int64
	}
	byKey := map[string]*bucket{}
	var keys []string
	for _, s := range samples {
		if s == nil {
			continue
		}
		key := s.Model + "\x00" + s.Mode
		b := byKey[key]
		if b == nil {
			b = &bucket{ml: ModelLatency{Model: s.Model, Mode: s.Mode}}
			byKey[key] = b
			keys = append(keys, key)
		}
		b.ml.Samples++
		if s.Success {
			b.ml.Success++
		} else {
			b.ml.Fail++
		}
		if s.FirstTokenMS != nil {
			b.firsts = append(b.firsts, *s.FirstTokenMS)
		}
		b.totals = append(b.totals, s.TotalMS)
		if s.At.After(b.ml.LastAt) {
			b.ml.LastAt = s.At
		}
	}
	sort.Strings(keys)
	out := []ModelLatency{}
	for _, k := range keys {
		b := byKey[k]
		b.ml.FirstTokenSamples = len(b.firsts)
		b.ml.FirstTokenP50MS = percentileMS(b.firsts, 50)
		b.ml.FirstTokenP95MS = percentileMS(b.firsts, 95)
		b.ml.TotalP50MS = percentileMS(b.totals, 50)
		b.ml.TotalP95MS = percentileMS(b.totals, 95)
		out = append(out, b.ml)
	}
	return out
}

func (a *app) buildSpeedReport() SpeedReport {
	a.mu.Lock()
	samples := append([]*LatencySample{}, a.store.State.LatencySamples...)
	a.mu.Unlock()
	models := aggregateLatency(samples)
	rep := SpeedReport{
		Available:   len(samples) > 0,
		SampleCount: len(samples),
		Models:      models,
		Context:     a.contextCacheStats(),
		PiPool:      piPoolStats(),
		GeneratedAt: time.Now(),
	}
	if rep.Available {
		rep.Note = "本機實測：首字＝第一個文字 delta 到達時間，總時＝單次模型嘗試 wall time；DEMO 嘗試標 mode=demo，不代表真模型速度。"
	} else {
		rep.Note = "尚無延遲樣本（unavailable）：跑過任務後這裡才會有實測 p50/p95，不編造數字。"
		rep.Models = []ModelLatency{}
	}
	return rep
}

func (a *app) cmdSpeed(args []string) error {
	rep := a.buildSpeedReport()
	if a.json {
		a.printJSON(rep)
		return nil
	}
	a.printf("⚡ 速度儀表（v%s）", Version)
	if !rep.Available {
		a.printf("%s", rep.Note)
	} else {
		a.printf("樣本 %d 筆（最近 %d 筆保留）", rep.SampleCount, latencySampleCap)
		for _, m := range rep.Models {
			a.printf("- %s [%s] 樣本 %d（成功 %d / 失敗 %d）首字 p50 %s p95 %s（n=%d）總時 p50 %s p95 %s",
				m.Model, firstNonEmpty(m.Mode, "?"), m.Samples, m.Success, m.Fail,
				msOrNA(m.FirstTokenP50MS), msOrNA(m.FirstTokenP95MS), m.FirstTokenSamples,
				msOrNA(m.TotalP50MS), msOrNA(m.TotalP95MS))
		}
	}
	a.printf("Context 快取：命中 %v / 未命中 %v，修剪省下 %v 字（本次執行）",
		rep.Context["hits"], rep.Context["misses"], rep.Context["chars_saved"])
	a.printf("Pi 預熱池：%v（HERDINGCATS_PI_POOL=0 停用）", rep.PiPool["summary"])
	return nil
}

func msOrNA(v *int64) string {
	if v == nil {
		return "無資料"
	}
	return strconv.FormatInt(*v, 10) + "ms"
}

func (ws *webServer) speedAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeJSON(w, 405, map[string]any{"error": "GET only"})
		return
	}
	writeJSON(w, 200, ws.app.buildSpeedReport())
}

// ---------- 3. Prompt/context trimming + assembly cache ----------

// trimContextSection caps one injected context section at capRunes,
// preserving head (60%) and tail (40%) so both the framing and the
// most recent material survive. Returns trimmed text + chars saved.
// The user's own objective is never passed through here.
func trimContextSection(s string, capRunes int) (string, int) {
	r := []rune(s)
	if capRunes <= 0 || len(r) <= capRunes {
		return s, 0
	}
	marker := fmt.Sprintf("\n…（上下文已修剪：省下約 %d 字，保留開頭與結尾）…\n", len(r)-capRunes)
	markerRunes := len([]rune(marker))
	budget := capRunes - markerRunes
	if budget < 40 {
		return string(r[:capRunes]), len(r) - capRunes
	}
	head := budget * 6 / 10
	tail := budget - head
	out := string(r[:head]) + marker + string(r[len(r)-tail:])
	return out, len(r) - len([]rune(out))
}

// Per-section caps (runes). Conversation keeps the largest share;
// memory/project blocks were already bounded by their builders, these
// caps are the second, uniform line of defense.
var contextSectionCaps = map[string]int{
	"conversation": 6000,
	"handoff":      3000,
	"structured":   1600,
	"memory":       1600,
	"project":      4500,
	"mcp":          1200,
	"instructions": 9000,
}

type contextCacheEntry struct {
	prefix    string
	saved     int
	expiresAt time.Time
}

type contextCache struct {
	mu         sync.Mutex
	entries    map[string]contextCacheEntry
	hits       int
	misses     int
	charsSaved int
}

const contextCacheTTL = 60 * time.Second
const contextCacheMaxEntries = 64

func (a *app) ctxCache() *contextCache {
	a.ctxMu.Lock()
	defer a.ctxMu.Unlock()
	if a.ctxCacheInst == nil {
		a.ctxCacheInst = &contextCache{entries: map[string]contextCacheEntry{}}
	}
	return a.ctxCacheInst
}

func (a *app) contextCacheStats() map[string]any {
	c := a.ctxCache()
	c.mu.Lock()
	defer c.mu.Unlock()
	return map[string]any{
		"hits": c.hits, "misses": c.misses, "chars_saved": c.charsSaved,
		"entries": len(c.entries), "ttl_seconds": int(contextCacheTTL.Seconds()),
		"note": "本次執行統計；快取 key=Bot+任務雜湊+脈絡指紋，TTL 60 秒，記憶/對話變更會換指紋自動失效",
	}
}

// invalidateContextCache drops cached assemblies (all, or one Bot's).
// Fingerprint changes already invalidate on memory/session edits;
// this is the explicit belt-and-braces hook for memory writes.
func (a *app) invalidateContextCache(botID string) {
	c := a.ctxCache()
	c.mu.Lock()
	defer c.mu.Unlock()
	if botID == "" {
		c.entries = map[string]contextCacheEntry{}
		return
	}
	prefix := botID + "|"
	for k := range c.entries {
		if strings.HasPrefix(k, prefix) {
			delete(c.entries, k)
		}
	}
}

// contextFingerprint captures everything the assembled prefix depends
// on besides bot+objective, so any relevant change misses the cache:
// session turns/updated, handoff pending, structured-memory count +
// newest update, bot MEMORY.md stat, project context hash.
func (a *app) contextFingerprint(bot *Bot, t *Task) string {
	var b strings.Builder
	if s := a.activeSession(bot.ID, t.ProjectID); s != nil {
		fmt.Fprintf(&b, "sess:%s:%d:%d:%v;", s.ID, len(s.Turns), s.UpdatedAt.UnixNano(), s.HandoffPending)
	}
	n, newest := 0, int64(0)
	for _, m := range a.store.State.StructuredMemories {
		if m.Status == "active" {
			n++
			if u := m.UpdatedAt.UnixNano(); u > newest {
				newest = u
			}
		}
	}
	fmt.Fprintf(&b, "sm:%d:%d;", n, newest)
	if bot.Dir != "" {
		if st, err := os.Stat(filepath.Join(bot.Dir, "MEMORY.md")); err == nil {
			fmt.Fprintf(&b, "mem:%d:%d;", st.Size(), st.ModTime().UnixNano())
		}
	}
	if t.ProjectContext != "" {
		sum := sha256.Sum256([]byte(t.ProjectContext))
		fmt.Fprintf(&b, "proj:%s;", hex.EncodeToString(sum[:8]))
	}
	return b.String()
}

// assembleContextPrefix builds the injected context (conversation,
// handoff, structured memory, bot memory, project, MCP hint), each
// section trimmed to its cap, and caches the result per
// bot+objective-hash+fingerprint for contextCacheTTL. Caller holds
// a.mu (the section builders read store state). Returns the prefix
// ("" when nothing to inject), chars saved by trimming, cache hit.
func (a *app) assembleContextPrefix(bot *Bot, t *Task, objective string) (string, int, bool) {
	objSum := sha256.Sum256([]byte(objective))
	key := bot.ID + "|" + hex.EncodeToString(objSum[:12]) + "|" + a.contextFingerprint(bot, t)
	c := a.ctxCache()
	now := time.Now()
	c.mu.Lock()
	if e, ok := c.entries[key]; ok && now.Before(e.expiresAt) {
		c.hits++
		c.charsSaved += e.saved
		c.mu.Unlock()
		return e.prefix, e.saved, true
	}
	c.misses++
	c.mu.Unlock()

	saved := 0
	section := func(name, s string) string {
		out, sv := trimContextSection(s, contextSectionCaps[name])
		saved += sv
		return out
	}
	var parts []string
	if !t.Temporary {
		if cp := a.conversationPrefix(bot.ID, t.ProjectID, t.ID); cp != "" {
			parts = append(parts, section("conversation", cp))
		}
		if hp := a.handoffPrefix(bot.ID, t.ProjectID); hp != "" {
			parts = append(parts, section("handoff", hp))
		}
	}
	if sc := a.structuredMemoryContext(objective); sc != "" {
		parts = append(parts, section("structured", sc))
	}
	if mc := memoryContext(bot, objective); mc != "" {
		parts = append(parts, section("memory", mc))
	}
	if t.ProjectContext != "" {
		parts = append(parts, section("project", t.ProjectContext))
	}
	if hint := a.mcpPromptHint(bot); hint != "" {
		parts = append(parts, section("mcp", hint))
	}
	prefix := ""
	if len(parts) > 0 {
		// One trailing "## 任務" marker so taskObjectiveOnly finds
		// exactly the user objective after it.
		prefix = strings.Join(parts, "\n\n") + "\n\n## 任務\n\n"
	}

	c.mu.Lock()
	if len(c.entries) >= contextCacheMaxEntries {
		// Evict expired first, then arbitrary oldest-ish entries.
		for k, e := range c.entries {
			if now.After(e.expiresAt) {
				delete(c.entries, k)
			}
		}
		for k := range c.entries {
			if len(c.entries) < contextCacheMaxEntries {
				break
			}
			delete(c.entries, k)
		}
	}
	c.entries[key] = contextCacheEntry{prefix: prefix, saved: saved, expiresAt: now.Add(contextCacheTTL)}
	c.charsSaved += saved
	c.mu.Unlock()
	return prefix, saved, false
}

// ---------- 4. Bounded parallelism for read-only work ----------

// parallelBounded runs fn over items with at most limit concurrent
// goroutines (errgroup-style, stdlib only), preserving input order in
// results/errors. SAFETY RULE: only use for positively read-only,
// independent work (MCP tools/list across servers, MCP read-only tool
// batches, meeting votes from a shared snapshot). Anything that can
// write, needs approval, or depends on a previous result must stay
// sequential — callers classify first, this helper does not.
func parallelBounded[T any](items []T, limit int, fn func(T) error) []error {
	errs := make([]error, len(items))
	if limit <= 0 {
		limit = 4
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, item := range items {
		wg.Add(1)
		go func(i int, item T) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			errs[i] = fn(item)
		}(i, item)
	}
	wg.Wait()
	return errs
}
