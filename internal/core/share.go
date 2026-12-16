package core

// Per-Bot quick sharing: export one/many Bots (or a Group with its Bots)
// as a single sanitized *.herdingcats-bot.json file or an HC-BOT-1: share
// code, and import with preview -> create-new or update-existing.
//
// Sanitization is structural first (only known definition fields are
// exported; memory/tasks/trust/schedules/usage/credentials never leave,
// with no opt-in: memory is never in a share/export pack)
// and then a secret scanner runs over every exported string. Every
// redaction is reported before export; the user confirms after seeing it.
// Import re-scans, verifies the checksum, previews a diff, backs up
// before updating, and never imports trust above supervised-write.

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	shareSchema     = "herdingcats/bot-share/v1"
	shareCodePrefix = "HC-BOT-1:"
	redactedMark    = "[已移除]"
	maxShareBytes   = 2 << 20
	maxShareBots    = 50
	maxPromptBytes  = 512 << 10
)

// builtinBotIDs are the 17 template Bots; --all-custom shares the rest.
var builtinBotIDs = map[string]bool{
	"assistant": true, "architect": true, "uiux-designer": true,
	"frontend-engineer": true, "python-engineer": true, "java-engineer": true,
	"airflow-engineer": true, "jira-pm": true, "weekly-reporter": true,
	"code-reviewer": true, "verification-engineer": true, "automation": true,
	"chief-of-staff": true, "incident-doctor": true, "meeting-assistant": true, "pr-reviewer": true, "cat-helper": true,
}

type Redaction struct {
	Field  string `json:"field"`
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"`
	Count  int    `json:"count"`
}

type SharedModel struct {
	Provider string   `json:"provider,omitempty"` // name only, never a URL/key
	Model    string   `json:"model,omitempty"`
	Models   []string `json:"models,omitempty"`
	Thinking string   `json:"thinking,omitempty"`
}

type SharedBot struct {
	ID                 string             `json:"id"`
	Name               string             `json:"name"`
	Version            string             `json:"version,omitempty"`
	Description        string             `json:"description,omitempty"`
	Role               string             `json:"role,omitempty"`
	Emoji              string             `json:"emoji,omitempty"`
	Color              string             `json:"color,omitempty"`
	Tone               string             `json:"tone,omitempty"`
	Tags               []string           `json:"tags,omitempty"`
	Model              SharedModel        `json:"model,omitempty"`
	Skills             []string           `json:"skills,omitempty"`
	Capabilities       []string           `json:"capabilities,omitempty"`
	MaxConcurrency     int                `json:"max_concurrency,omitempty"`
	MaxDelegationDepth int                `json:"max_delegation_depth,omitempty"`
	Permissions        map[string]string  `json:"permissions,omitempty"`
	PromptSoul         string             `json:"prompt_soul"`
	PromptAgents       string             `json:"prompt_agents"`
	Examples           string             `json:"examples,omitempty"`
	GroupMemberships   []string           `json:"group_memberships,omitempty"`
	Memory             []string           `json:"memory,omitempty"` // opt-in only, sanitized
	Evals              []SharedEvalCase   `json:"evals,omitempty"`  // test cases (sanitized)
	LastEval           *SharedEvalSummary `json:"last_eval,omitempty"`
}

// SharedEvalCase is one Bot evaluation case in a share pack.
type SharedEvalCase struct {
	Name       string          `json:"name"`
	Prompt     string          `json:"prompt"`
	Assertions []EvalAssertion `json:"assertions"`
}

// SharedEvalSummary is the exporter's last eval result (counts only).
type SharedEvalSummary struct {
	Mode       string   `json:"mode"`
	Passed     int      `json:"passed"`
	Failed     int      `json:"failed"`
	Manual     int      `json:"manual,omitempty"`
	Regression []string `json:"regression,omitempty"`
	At         string   `json:"at,omitempty"`
}

// SharedSkill is a teach-once skill in a share pack (sanitized).
type SharedSkill struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	WhenToUse    string       `json:"when_to_use,omitempty"`
	Steps        string       `json:"steps"`
	Inputs       []SkillInput `json:"inputs,omitempty"`
	OutputFormat string       `json:"output_format,omitempty"`
	Pitfalls     []string     `json:"pitfalls,omitempty"`
	Verification string       `json:"verification,omitempty"`
	BotIDs       []string     `json:"bot_ids,omitempty"`
}

type SharedGroup struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	Description          string   `json:"description,omitempty"`
	Coordinator          string   `json:"coordinator,omitempty"`
	Members              []string `json:"members"`
	MaxConcurrentWorkers int      `json:"max_concurrent_workers,omitempty"`
	MaxDelegationDepth   int      `json:"max_delegation_depth,omitempty"`
	MaxTaskRetries       int      `json:"max_task_retries,omitempty"`
}

type BotSharePack struct {
	Schema     string        `json:"schema"`
	Kind       string        `json:"kind"` // bot|bots|group
	Author     string        `json:"author,omitempty"`
	ExportedAt string        `json:"exported_at"`
	Bots       []SharedBot   `json:"bots"`
	Group      *SharedGroup  `json:"group,omitempty"`
	Skills     []SharedSkill `json:"skills,omitempty"`
	Checksum   string        `json:"checksum"`
}

func (p *BotSharePack) computeChecksum() string {
	cp := *p
	cp.Checksum = ""
	data, _ := json.Marshal(cp)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (p *BotSharePack) seal() { p.Checksum = p.computeChecksum() }

func (p *BotSharePack) bytes() []byte {
	data, _ := json.MarshalIndent(p, "", "  ")
	return append(data, '\n')
}

func (p *BotSharePack) code() (string, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(p.bytes()); err != nil {
		return "", err
	}
	if err := gz.Close(); err != nil {
		return "", err
	}
	return shareCodePrefix + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func (p *BotSharePack) filename() string {
	if p.Group != nil {
		return p.Group.ID + ".herdingcats-bot.json"
	}
	if len(p.Bots) == 1 {
		return p.Bots[0].ID + ".herdingcats-bot.json"
	}
	return "herdingcats-bots.herdingcats-bot.json"
}

// ---------- secret scanner / sanitizer ----------

type sanitizer struct {
	order []string
	byKey map[string]*Redaction
	exact []string // exact secret values to remove (env values, LiteLLM host)
}

func newSanitizer(exact []string) *sanitizer {
	s := &sanitizer{byKey: map[string]*Redaction{}}
	for _, e := range exact {
		if len(strings.TrimSpace(e)) >= 6 {
			s.exact = append(s.exact, e)
		}
	}
	// Secret-named environment values present in this process must never
	// leak through a prompt that happened to paste one.
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if ok && len(v) >= 8 && credKeyRe.MatchString(k) {
			s.exact = append(s.exact, v)
		}
	}
	sort.Slice(s.exact, func(i, j int) bool { return len(s.exact[i]) > len(s.exact[j]) })
	return s
}

func (s *sanitizer) add(field, kind, detail string, n int) {
	if n <= 0 {
		return
	}
	key := field + "\x00" + kind + "\x00" + detail
	if r, ok := s.byKey[key]; ok {
		r.Count += n
		return
	}
	r := &Redaction{Field: field, Kind: kind, Detail: detail, Count: n}
	s.byKey[key] = r
	s.order = append(s.order, key)
}

func (s *sanitizer) list() []Redaction {
	out := []Redaction{}
	for _, k := range s.order {
		out = append(out, *s.byKey[k])
	}
	return out
}

var (
	rePrivateKey = regexp.MustCompile(`-----BE` + `GIN [A-Z ]*PRIV` + `ATE KEY-----[\s\S]*?-----EN` + `D [A-Z ]*PRIV` + `ATE KEY-----`)
	reKnownToken = regexp.MustCompile(`\b(sk-[A-Za-z0-9_-]{8,}|ghp_[A-Za-z0-9]{8,}|gho_[A-Za-z0-9]{8,}|github_pat_[A-Za-z0-9_]{8,}|glpat-[A-Za-z0-9_-]{8,}|xox[baprs]-[A-Za-z0-9-]{8,}|AKIA[0-9A-Z]{16}|AIza[A-Za-z0-9_-]{20,}|hf_[A-Za-z0-9]{20,}|npm_[A-Za-z0-9]{20,}|pypi-[A-Za-z0-9_-]{20,}|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,})\b`)
	reBearer     = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{8,}`)
	reAuthHeader = regexp.MustCompile(`(?im)^(\s*(?:Authorization|Proxy-Authorization|X-Api-Key|Api-Key)\s*:\s*)\S.*$`)
	reAssign     = regexp.MustCompile("(?i)\\b(api[_-]?key|access[_-]?token|auth[_-]?token|refresh[_-]?token|id[_-]?token|password|passwd|pwd|secret|client[_-]?secret|private[_-]?key|credential|token)\\b(\\s*[:=]\\s*)(\"[^\"]*\"|'[^']*'|[^\\s,;]+)")
	reURLCred    = regexp.MustCompile(`(?i)\b(https?://)[^/\s:@]+:[^/\s@]+@`)
	reURLQuery   = regexp.MustCompile(`(?i)([?&](?:api[_-]?key|access[_-]?token|auth[_-]?token|token|key|secret|password|sig|signature|x-amz-signature|x-goog-signature|auth|credential|session|jwt)=)[^&\s"'<>]+`)
	reAssignIntl = regexp.MustCompile(`(密碼|密鑰|金鑰|私鑰|權杖|憑證|パスワード|비밀번호)(\s*[:=：]\s*)("[^"]*"|'[^']*'|[^\s,;，；]+)`)
	reDBConn     = regexp.MustCompile(`(?i)\b(postgres(?:ql)?|mysql|mariadb|mongodb(?:\+srv)?|redis|amqp|mssql|sqlserver|oracle)://[^\s"'<>]+`)
	reHexKey     = regexp.MustCompile(`\b(?:0x[0-9a-fA-F]{64}|[0-9a-fA-F]{64,})\b`)
	reEmail      = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)
	reHomeUnix   = regexp.MustCompile(`(/(?:home|Users)/)[^/\s:'"\[]+`)
	reHomeWin    = regexp.MustCompile(`(?i)([A-Za-z]:\\Users\\)[^\\\s:'"\[]+`)
	reEntropyTok = regexp.MustCompile(`[A-Za-z0-9+/=_-]{32,}`)
)

// clean redacts secrets/personal data from one string, recording findings
// under the given field label. The redaction report never contains the
// removed value itself.
func (s *sanitizer) clean(field, text string) string {
	if text == "" {
		return text
	}
	out := text
	for _, e := range s.exact {
		if strings.Contains(out, e) {
			s.add(field, "機密值", "與本機機密設定相同的值", strings.Count(out, e))
			out = strings.ReplaceAll(out, e, redactedMark)
		}
	}
	apply := func(re *regexp.Regexp, kind, detail, repl string) {
		n := len(re.FindAllString(out, -1))
		if n > 0 {
			s.add(field, kind, detail, n)
			out = re.ReplaceAllString(out, repl)
		}
	}
	apply(rePrivateKey, "私鑰", "PEM private key", redactedMark)
	apply(reKnownToken, "API 金鑰/權杖", "已知格式的金鑰或權杖", redactedMark)
	apply(reBearer, "授權權杖", "Bearer token", "Bearer "+redactedMark)
	apply(reAuthHeader, "授權標頭", "Authorization / API key header", "${1}"+redactedMark)
	// key=value assignments; env:NAME / ${NAME} references are safe names.
	{
		n := 0
		out = reAssign.ReplaceAllStringFunc(out, func(m string) string {
			sub := reAssign.FindStringSubmatch(m)
			val := strings.Trim(sub[3], `"'`)
			if strings.HasPrefix(val, "env:") || strings.HasPrefix(val, "${") || val == redactedMark {
				return m
			}
			n++
			return sub[1] + sub[2] + redactedMark
		})
		s.add(field, "帳號密碼/金鑰設定", "key=value 形式的機密", n)
	}
	apply(reDBConn, "資料庫連線字串", "DB connection string（含帳密）", "${1}://"+redactedMark)
	apply(reAssignIntl, "帳號密碼/金鑰設定", "中文/日文/韓文標籤的機密（密碼：…）", "${1}${2}"+redactedMark)
	apply(reHexKey, "疑似機密字串", "64+ 位 hex（疑似私鑰/金鑰）", redactedMark)
	apply(reURLCred, "網址內帳密", "URL 中的使用者名稱/密碼", "${1}"+redactedMark+"@")
	apply(reURLQuery, "網址內金鑰", "URL 參數中的金鑰/權杖", "${1}"+redactedMark)
	apply(reEmail, "電子郵件", "個人 email", redactedMark)
	apply(reHomeUnix, "個人路徑", "家目錄路徑（含使用者名稱）", "${1}"+redactedMark)
	apply(reHomeWin, "個人路徑", "Windows 家目錄路徑（含使用者名稱）", "${1}"+redactedMark)
	if home, err := os.UserHomeDir(); err == nil && len(home) > 3 && strings.Contains(out, home) {
		s.add(field, "個人路徑", "本機家目錄", strings.Count(out, home))
		out = strings.ReplaceAll(out, home, redactedMark)
	}
	// High-entropy tokens (likely pasted secrets). Pure hex (git SHAs,
	// checksums) and slug-like ids/model names are left alone.
	{
		n := 0
		out = reEntropyTok.ReplaceAllStringFunc(out, func(tok string) string {
			if looksHighEntropySecret(tok) {
				n++
				return redactedMark
			}
			return tok
		})
		s.add(field, "疑似機密字串", "高亂度長字串（疑似金鑰）", n)
	}
	return out
}

func looksHighEntropySecret(tok string) bool {
	if strings.HasPrefix(tok, "HC-BOT") || len(tok) < 32 {
		return false
	}
	var lower, upper, digit, symbol, hexOnly = false, false, false, false, true
	for _, r := range tok {
		switch {
		case r >= 'a' && r <= 'z':
			lower = true
			if r > 'f' {
				hexOnly = false
			}
		case r >= 'A' && r <= 'Z':
			upper = true
			if r > 'F' {
				hexOnly = false
			}
		case r >= '0' && r <= '9':
			digit = true
		default:
			symbol = true
			hexOnly = false
		}
	}
	if hexOnly {
		return false // git SHA / checksum
	}
	classes := 0
	for _, b := range []bool{lower, upper, digit, symbol} {
		if b {
			classes++
		}
	}
	if !(lower && upper && digit) || classes < 3 {
		return false
	}
	// Shannon entropy per character.
	freq := map[rune]int{}
	for _, r := range tok {
		freq[r]++
	}
	ent := 0.0
	for _, c := range freq {
		p := float64(c) / float64(len(tok))
		ent -= p * math.Log2(p)
	}
	return ent >= 4.2
}

func (s *sanitizer) cleanSlice(field string, in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, v := range in {
		out = append(out, s.clean(field, v))
	}
	return out
}

// scanRawForDropped reports definition fields that are never exported
// (env, headers, MCP servers, credential-like keys, unknown spec keys).
func (s *sanitizer) scanRawForDropped(botID string, raw map[string]any) {
	knownSpec := map[string]bool{
		"role": true, "runtime": true, "instructions": true, "skills": true,
		"execution": true, "memory": true, "workspace": true,
		"collaboration": true, "workers": true, "permissions": true,
	}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch t := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(t))
			for k := range t {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				p := path + "." + k
				lk := strings.ToLower(k)
				if credKeyRe.MatchString(k) || lk == "env" || lk == "headers" ||
					strings.HasPrefix(lk, "mcp") || lk == "args" || lk == "command" {
					s.add(botID, "未匯出欄位", p+"（可能含機密或本機設定）", 1)
					continue
				}
				walk(p, t[k])
			}
		case []any:
			for _, e := range t {
				walk(path, e)
			}
		}
	}
	if spec := getMap(raw, "spec"); spec != nil {
		for k := range spec {
			if !knownSpec[k] {
				s.add(botID, "未匯出欄位", "spec."+k+"（非標準分享欄位）", 1)
			}
		}
	}
	walk("bot.yaml", raw)
}

// ---------- export ----------

func (a *app) shareSanitizer() *sanitizer {
	var exact []string
	if a.store.State.LiteLLM != nil && a.store.State.LiteLLM.BaseURL != "" {
		exact = append(exact, a.store.State.LiteLLM.BaseURL)
		if u, err := url.Parse(a.store.State.LiteLLM.BaseURL); err == nil && u.Host != "" {
			exact = append(exact, u.Host)
		}
	}
	return newSanitizer(exact)
}

// permKeyRe: permission keys are emitted as YAML keys, so they must be
// plain identifiers — anything else is dropped, never quoted-through.
var permKeyRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)

var validThinking = map[string]bool{
	"off": true, "minimal": true, "low": true, "medium": true,
	"high": true, "xhigh": true, "max": true,
}

// cleanModelName keeps provider/model NAMES only; URLs or secret-looking
// values are dropped to "inherit".
func cleanModelName(s *sanitizer, field, m string) string {
	m = strings.TrimSpace(m)
	if m == "" {
		return ""
	}
	if strings.Contains(m, "://") || strings.ContainsAny(m, " \t\n") {
		s.add(field, "模型設定", "模型欄位含網址或異常內容，改為繼承本機設定", 1)
		return "inherit"
	}
	return s.clean(field, m)
}

func (a *app) buildSharePack(botIDs []string, groupID, author string) (*BotSharePack, []Redaction, error) {
	return a.buildSharePackOpts(botIDs, groupID, author, false, nil)
}

// buildSharePackOpts: includeMemory is explicit opt-in (default never
// shared); skillIDs attaches teach-once skills, sanitized like prompts.
func (a *app) buildSharePackOpts(botIDs []string, groupID, author string, includeMemory bool, skillIDs []string) (*BotSharePack, []Redaction, error) {
	a.ensureDefaults()
	s := a.shareSanitizer()
	groups, _ := LoadGroups(a.store.Home)
	var sharedGroup *SharedGroup
	if groupID != "" {
		g, err := FindGroup(a.store.Home, groupID)
		if err != nil {
			return nil, nil, err
		}
		botIDs = append([]string{}, g.Members...)
		sharedGroup = &SharedGroup{
			ID: g.ID, Name: s.clean("group.name", g.Name),
			Description: s.clean("group.description", g.Description),
			Coordinator: g.Coordinator, Members: append([]string{}, g.Members...),
			MaxConcurrentWorkers: g.MaxConcurrentWorkers,
			MaxDelegationDepth:   g.MaxDelegationDepth,
			MaxTaskRetries:       g.MaxTaskRetries,
		}
	}
	if len(botIDs) == 0 && len(skillIDs) == 0 {
		return nil, nil, fmt.Errorf("沒有指定要分享的 Bot")
	}
	if len(botIDs) > maxShareBots {
		return nil, nil, fmt.Errorf("一次最多分享 %d 個 Bot", maxShareBots)
	}
	seen := map[string]bool{}
	var bots []SharedBot
	for _, id := range botIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		b, err := FindBot(a.store.Home, id)
		if err != nil {
			return nil, nil, err
		}
		read := func(name string) string {
			data, _ := os.ReadFile(filepath.Join(b.Dir, name))
			return string(data)
		}
		// Files other than the three prompt files never leave this machine.
		if entries, err := os.ReadDir(b.Dir); err == nil {
			for _, e := range entries {
				switch e.Name() {
				case "bot.yaml", "SOUL.md", "AGENTS.md", "examples.md":
				default:
					s.add(b.ID, "未匯出檔案", "Bot 資料夾內的額外檔案（不分享）", 1)
				}
			}
		}
		s.scanRawForDropped(b.ID, b.Raw)
		var memberships []string
		for _, g := range groups {
			for _, m := range g.Members {
				if m == b.ID {
					memberships = append(memberships, g.ID)
				}
			}
		}
		models := []string{}
		for _, m := range b.Models {
			if cm := cleanModelName(s, b.ID+".model", m); cm != "" {
				models = append(models, cm)
			}
		}
		provider, model := "", ""
		if len(models) > 0 {
			model = models[0]
			if i := strings.Index(model, "/"); i > 0 && model != "inherit" {
				provider, model = model[:i], model[i+1:]
			}
		}
		thinking := b.Thinking
		if !validThinking[thinking] {
			thinking = "medium"
		}
		perms := map[string]string{}
		for k, v := range b.Permissions {
			if credKeyRe.MatchString(k) || !permKeyRe.MatchString(k) {
				s.add(b.ID, "未匯出欄位", "permissions."+k, 1)
				continue
			}
			perms[k] = s.clean(b.ID+".permissions."+k, v)
		}
		if len(perms) == 0 {
			perms = nil
		}
		// Memory NEVER leaves in a share/export pack (audit H2): the
		// includeMemory flag is accepted for compatibility and ignored.
		_ = includeMemory
		if mems := readBotMemories(b); len(mems) > 0 {
			s.add(b.ID, "未匯出記憶", "Bot 記憶一律不分享", len(mems))
		}
		var sharedEvals []SharedEvalCase
		for _, c := range a.evalCasesFor(b.ID) {
			assertions := make([]EvalAssertion, 0, len(c.Assertions))
			for _, as := range c.Assertions {
				assertions = append(assertions, EvalAssertion{Kind: as.Kind, Value: s.clean(b.ID+".eval", as.Value)})
			}
			sharedEvals = append(sharedEvals, SharedEvalCase{
				Name: s.clean(b.ID+".eval", c.Name), Prompt: s.clean(b.ID+".eval", c.Prompt), Assertions: assertions,
			})
		}
		var lastEval *SharedEvalSummary
		if lr := a.lastEvalRun(b.ID); lr != nil {
			lastEval = &SharedEvalSummary{Mode: s.clean(b.ID+".eval", lr.Mode), Passed: lr.Passed, Failed: lr.Failed,
				Manual: lr.Manual, Regression: s.cleanSlice(b.ID+".eval", lr.Regression), At: lr.StartedAt.Format(time.RFC3339)}
		}
		bots = append(bots, SharedBot{
			Evals: sharedEvals, LastEval: lastEval,
			ID: b.ID, Name: s.clean(b.ID+".name", b.Name),
			Version: s.clean(b.ID+".version", b.Version), Description: s.clean(b.ID+".description", b.Description),
			Role: s.clean(b.ID+".role", b.Role), Emoji: sanitizeEmoji(s.clean(b.ID+".emoji", b.Emoji)),
			Color: sanitizeCSSColor(b.Color, ""), Tone: s.clean(b.ID+".tone", b.Tone), Tags: s.cleanSlice(b.ID+".tags", b.Tags),
			Model:              SharedModel{Provider: provider, Model: model, Models: models, Thinking: thinking},
			Skills:             s.cleanSlice(b.ID+".skills", b.Skills),
			Capabilities:       s.cleanSlice(b.ID+".capabilities", b.Capabilities),
			MaxConcurrency:     b.MaxConcurrency,
			MaxDelegationDepth: b.MaxDelegationDepth,
			Permissions:        perms,
			PromptSoul:         s.clean(b.ID+".prompt_soul", read("SOUL.md")),
			PromptAgents:       s.clean(b.ID+".prompt_agents", read("AGENTS.md")),
			Examples:           s.clean(b.ID+".examples", read("examples.md")),
			GroupMemberships:   memberships,
		})
	}
	var sharedSkills []SharedSkill
	for _, sid := range skillIDs {
		sk := a.findSkill(sid)
		if sk == nil {
			return nil, nil, fmt.Errorf("找不到技能 %s", sid)
		}
		inputs := make([]SkillInput, 0, len(sk.Inputs))
		for _, in := range sk.Inputs {
			inputs = append(inputs, SkillInput{
				Name:     s.clean("skill."+sk.ID+".input", in.Name),
				Label:    s.clean("skill."+sk.ID+".input", in.Label),
				Default:  s.clean("skill."+sk.ID+".input", in.Default),
				Required: in.Required,
			})
		}
		sharedSkills = append(sharedSkills, SharedSkill{
			ID: sk.ID, Name: s.clean("skill."+sk.ID+".name", sk.Name),
			WhenToUse: s.clean("skill."+sk.ID+".when", sk.WhenToUse),
			Steps:     s.clean("skill."+sk.ID+".steps", sk.Steps),
			Inputs:    inputs, Verification: s.clean("skill."+sk.ID+".verification", sk.Verification),
			OutputFormat: s.clean("skill."+sk.ID+".output", sk.OutputFormat),
			Pitfalls:     s.cleanSlice("skill."+sk.ID+".pitfalls", sk.Pitfalls),
			BotIDs:       sk.BotIDs,
		})
	}
	kind := "bot"
	if len(bots) == 0 && len(sharedSkills) > 0 {
		kind = "skill"
	}
	if sharedGroup != nil {
		kind = "group"
	} else if len(bots) > 1 {
		kind = "bots"
	}
	pack := &BotSharePack{
		Schema: shareSchema, Kind: kind,
		Author:     s.clean("author", strings.TrimSpace(author)),
		ExportedAt: time.Now().Format(time.RFC3339),
		Bots:       bots, Group: sharedGroup, Skills: sharedSkills,
	}
	pack.seal()
	return pack, s.list(), nil
}

type shareSummary struct {
	Filename   string      `json:"filename"`
	Kind       string      `json:"kind"`
	Author     string      `json:"author,omitempty"`
	Bots       []botBrief  `json:"bots"`
	Group      *groupBrief `json:"group,omitempty"`
	Included   []string    `json:"included"`
	Excluded   []string    `json:"excluded"`
	Redactions []Redaction `json:"redactions"`
}

type botBrief struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Role        string   `json:"role,omitempty"`
	Model       string   `json:"model,omitempty"`
	Thinking    string   `json:"thinking,omitempty"`
	Skills      []string `json:"skills,omitempty"`
	PromptChars int      `json:"prompt_chars"`
	Groups      []string `json:"groups,omitempty"`
}

type groupBrief struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

func briefOf(sb SharedBot) botBrief {
	model := sb.Model.Model
	if sb.Model.Provider != "" {
		model = sb.Model.Provider + "/" + model
	}
	return botBrief{
		ID: sb.ID, Name: sb.Name, Description: sb.Description, Role: sb.Role,
		Model: model, Thinking: sb.Model.Thinking, Skills: sb.Skills,
		PromptChars: len([]rune(sb.PromptSoul)) + len([]rune(sb.PromptAgents)),
		Groups:      sb.GroupMemberships,
	}
}

func summarizePack(pack *BotSharePack, redactions []Redaction) shareSummary {
	sum := shareSummary{
		Filename: pack.filename(), Kind: pack.Kind, Author: pack.Author,
		Redactions: redactions,
		Included: []string{
			"Bot 名稱、說明、角色、標籤", "提示詞（SOUL/AGENTS）與範例",
			"技能與權限設定", "模型偏好（只有 provider/model 名稱）與思考深度",
			"所屬群組名稱",
		},
		Excluded: []string{
			"API Key、密碼、權杖等所有機密", "個人記憶、任務與對話歷史",
			"LiteLLM 網址與金鑰、環境變數值", "個人路徑與 email",
			"信任等級、排程/巡邏、用量紀錄",
		},
	}
	for _, b := range pack.Bots {
		sum.Bots = append(sum.Bots, briefOf(b))
	}
	if pack.Group != nil {
		sum.Group = &groupBrief{ID: pack.Group.ID, Name: pack.Group.Name, Members: pack.Group.Members}
		sum.Included = append(sum.Included, "群組定義與成員名單")
	}
	if sum.Redactions == nil {
		sum.Redactions = []Redaction{}
	}
	return sum
}

func printRedactions(a *app, redactions []Redaction) {
	if len(redactions) == 0 {
		a.printf("🛡️  去敏檢查：沒有發現機密或個人資料。")
		return
	}
	a.printf("🛡️  去敏檢查：以下內容已移除/未匯出（共 %d 類）：", len(redactions))
	for _, r := range redactions {
		a.printf("   - [%s] %s：%s ×%d", r.Field, r.Kind, r.Detail, r.Count)
	}
}

// confirmShare asks on a TTY; --yes confirms non-interactively.
func (a *app) confirmShare(yes bool, prompt string) bool {
	if yes {
		return true
	}
	if !isTTY(a.in) {
		return false
	}
	fmt.Fprintf(a.out, "%s [y/N] ", prompt)
	line, _ := bufio.NewReader(a.in).ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes"
}

func isTTY(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func (a *app) cmdBotShare(pos []string, flags map[string]string) error {
	var ids []string
	if flags["all-custom"] == "true" {
		bots, _ := LoadBots(a.store.Home)
		for _, b := range bots {
			if !builtinBotIDs[b.ID] {
				ids = append(ids, b.ID)
			}
		}
		if len(ids) == 0 {
			return fmt.Errorf("還沒有自訂 Bot 可以分享（內建 16 個不算）。先建立或匯入一個 Bot 再分享。")
		}
	}
	for _, p := range pos {
		ids = append(ids, strings.Split(p, ",")...)
	}
	groupID := flags["group"]
	if len(ids) == 0 && groupID == "" {
		return usageErr("bot share <id>[,<id>...] [--out file] [--code] [--author \"顯示名稱\"] | bot share --all-custom | bot share --group <group-id>")
	}
	pack, redactions, err := a.buildSharePackOpts(ids, groupID, flags["author"], flags["include-memory"] == "true", nil)
	if err != nil {
		return err
	}
	sum := summarizePack(pack, redactions)
	if a.json && flags["yes"] != "true" {
		a.printJSON(sum)
		return nil
	}
	a.printf("📦 分享預覽（%s）：", sum.Filename)
	for _, b := range sum.Bots {
		a.printf("   🤖 %s（%s）模型=%s 思考=%s 提示詞 %d 字", b.Name, b.ID, b.Model, b.Thinking, b.PromptChars)
	}
	if sum.Group != nil {
		a.printf("   👥 群組 %s（%s）成員：%s", sum.Group.Name, sum.Group.ID, strings.Join(sum.Group.Members, ", "))
	}
	a.printf("會分享：%s", strings.Join(sum.Included, "、"))
	a.printf("不會分享：%s", strings.Join(sum.Excluded, "、"))
	printRedactions(a, redactions)
	if !a.confirmShare(flags["yes"] == "true", "確認匯出分享檔？") {
		return fmt.Errorf("已取消。確認上面的去敏清單沒問題後，加上 --yes 再跑一次即可匯出。")
	}
	if flags["code"] == "true" {
		code, err := pack.code()
		if err != nil {
			return err
		}
		a.printf("%s", code)
		a.printf("👆 把上面整段分享碼貼給同事（聊天/Email 都可以），同事在 HerdingCats 按「匯入 Bot」貼上就好。")
	}
	out := flags["out"]
	if out == "" && flags["code"] != "true" {
		out = pack.filename()
	}
	if out != "" {
		if err := os.WriteFile(out, pack.bytes(), 0o644); err != nil {
			return err
		}
		a.printf("✅ 已匯出：%s", out)
		a.printf("同事匯入方式：herdingcats bot import %s（或在 Web 介面拖放這個檔案）", out)
	}
	a.store.Audit("bot.share", fmt.Sprintf("kind=%s bots=%d redactions=%d", pack.Kind, len(pack.Bots), len(redactions)))
	return nil
}

// ---------- import ----------

func parseShareInput(a *app, content string) (*BotSharePack, []Redaction, error) {
	content = strings.TrimSpace(content)
	if len(content) > maxShareBytes*2 {
		return nil, nil, fmt.Errorf("分享內容太大了（上限約 2MB），請確認貼的是完整的分享碼或檔案")
	}
	var raw []byte
	if strings.HasPrefix(content, shareCodePrefix) {
		b64 := strings.Join(strings.Fields(strings.TrimPrefix(content, shareCodePrefix)), "")
		gzData, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return nil, nil, fmt.Errorf("分享碼格式不正確，請確認有完整複製（開頭是 %s）", shareCodePrefix)
		}
		zr, err := gzip.NewReader(bytes.NewReader(gzData))
		if err != nil {
			return nil, nil, fmt.Errorf("分享碼解壓失敗，可能複製時漏了字")
		}
		raw, err = io.ReadAll(io.LimitReader(zr, maxShareBytes+1))
		if err != nil {
			return nil, nil, fmt.Errorf("分享碼解壓失敗，可能複製時漏了字")
		}
	} else {
		raw = []byte(content)
	}
	if len(raw) > maxShareBytes {
		return nil, nil, fmt.Errorf("分享檔太大了（上限約 2MB）")
	}
	var pack BotSharePack
	if err := json.Unmarshal(raw, &pack); err != nil {
		return nil, nil, fmt.Errorf("這不是 HerdingCats Bot 分享檔（JSON 解析失敗）：%v", err)
	}
	if !strings.HasPrefix(pack.Schema, "herdingcats/bot-share/") {
		return nil, nil, fmt.Errorf("不支援的分享格式 %q，請確認檔案來自 HerdingCats 的「分享 Bot」", pack.Schema)
	}
	if pack.Checksum == "" || pack.Checksum != pack.computeChecksum() {
		return nil, nil, fmt.Errorf("⚠️ 校驗碼不符：這個分享檔可能被修改或損壞，已拒絕匯入。請同事重新分享一次。")
	}
	if (len(pack.Bots) == 0 && len(pack.Skills) == 0) || len(pack.Bots) > maxShareBots {
		return nil, nil, fmt.Errorf("分享檔裡的 Bot 數量不合理（%d）", len(pack.Bots))
	}
	// Re-scan on import: a hand-crafted pack must not smuggle secrets in.
	s := a.shareSanitizer()
	pack.Author = s.clean("author", pack.Author)
	for i := range pack.Bots {
		b := &pack.Bots[i]
		if !ValidID(b.ID) {
			return nil, nil, fmt.Errorf("Bot id %q 不合法", b.ID)
		}
		if strings.TrimSpace(b.Name) == "" {
			return nil, nil, fmt.Errorf("Bot %s 缺少名稱", b.ID)
		}
		if len(b.PromptSoul) > maxPromptBytes || len(b.PromptAgents) > maxPromptBytes {
			return nil, nil, fmt.Errorf("Bot %s 提示詞太長", b.ID)
		}
		b.Name = s.clean(b.ID+".name", b.Name)
		b.Description = s.clean(b.ID+".description", b.Description)
		b.Role = s.clean(b.ID+".role", b.Role)
		b.Tags = s.cleanSlice(b.ID+".tags", b.Tags)
		b.Skills = s.cleanSlice(b.ID+".skills", b.Skills)
		b.Capabilities = s.cleanSlice(b.ID+".capabilities", b.Capabilities)
		b.PromptSoul = s.clean(b.ID+".prompt_soul", b.PromptSoul)
		b.PromptAgents = s.clean(b.ID+".prompt_agents", b.PromptAgents)
		b.Examples = s.clean(b.ID+".examples", b.Examples)
		if len(b.Memory) > 0 {
			s.add(b.ID, "未匯入記憶", "分享包內的記憶一律不匯入", len(b.Memory))
			b.Memory = nil
		}
		b.Version = s.clean(b.ID+".version", b.Version)
		b.Emoji = sanitizeEmoji(s.clean(b.ID+".emoji", b.Emoji))
		b.Tone = s.clean(b.ID+".tone", b.Tone)
		if b.Color != "" && !validCSSColor(b.Color) {
			s.add(b.ID, "未匯入欄位", "color 不是合法色碼，已移除", 1)
			b.Color = ""
		}
		for _, m := range b.GroupMemberships {
			if !ValidID(m) {
				return nil, nil, fmt.Errorf("Bot %s 的群組 id %q 不合法", b.ID, m)
			}
		}
		b.Model.Provider = cleanModelName(s, b.ID+".model", b.Model.Provider)
		b.Model.Model = cleanModelName(s, b.ID+".model", b.Model.Model)
		for j, m := range b.Model.Models {
			b.Model.Models[j] = cleanModelName(s, b.ID+".model", m)
		}
		if !validThinking[b.Model.Thinking] {
			b.Model.Thinking = "medium"
		}
		for k, v := range b.Permissions {
			if credKeyRe.MatchString(k) || !permKeyRe.MatchString(k) {
				delete(b.Permissions, k)
				s.add(b.ID, "未匯入欄位", "permissions."+k, 1)
				continue
			}
			b.Permissions[k] = s.clean(b.ID+".permissions."+k, v)
		}
	}
	for i := range pack.Bots {
		b := &pack.Bots[i]
		if len(b.Evals) > 50 {
			b.Evals = b.Evals[:50]
		}
		for j := range b.Evals {
			b.Evals[j].Name = s.clean(b.ID+".eval", b.Evals[j].Name)
			b.Evals[j].Prompt = s.clean(b.ID+".eval", b.Evals[j].Prompt)
			for k := range b.Evals[j].Assertions {
				if !validAssertionKinds[b.Evals[j].Assertions[k].Kind] {
					b.Evals[j].Assertions[k].Kind = "manual"
				}
				b.Evals[j].Assertions[k].Value = s.clean(b.ID+".eval", b.Evals[j].Assertions[k].Value)
			}
		}
	}
	for i := range pack.Bots {
		if le := pack.Bots[i].LastEval; le != nil {
			le.Mode = s.clean(pack.Bots[i].ID+".eval", le.Mode)
			le.Regression = s.cleanSlice(pack.Bots[i].ID+".eval", le.Regression)
		}
	}
	for i := range pack.Skills {
		sk := &pack.Skills[i]
		if !ValidID(sk.ID) {
			return nil, nil, fmt.Errorf("技能 id %q 不合法", sk.ID)
		}
		for j := range sk.Inputs {
			sk.Inputs[j].Name = s.clean("skill."+sk.ID+".input", sk.Inputs[j].Name)
			sk.Inputs[j].Label = s.clean("skill."+sk.ID+".input", sk.Inputs[j].Label)
			sk.Inputs[j].Default = s.clean("skill."+sk.ID+".input", sk.Inputs[j].Default)
		}
		for _, id := range sk.BotIDs {
			if !ValidID(id) {
				return nil, nil, fmt.Errorf("技能 %s 的 Bot id %q 不合法", sk.ID, id)
			}
		}
		sk.Name = s.clean("skill."+sk.ID+".name", sk.Name)
		sk.WhenToUse = s.clean("skill."+sk.ID+".when", sk.WhenToUse)
		sk.Steps = s.clean("skill."+sk.ID+".steps", sk.Steps)
		sk.Verification = s.clean("skill."+sk.ID+".verification", sk.Verification)
		sk.OutputFormat = s.clean("skill."+sk.ID+".output", sk.OutputFormat)
		sk.Pitfalls = s.cleanSlice("skill."+sk.ID+".pitfalls", sk.Pitfalls)
	}
	if pack.Group != nil {
		if !ValidID(pack.Group.ID) || len(pack.Group.Members) == 0 {
			return nil, nil, fmt.Errorf("群組定義不合法")
		}
		for _, m := range pack.Group.Members {
			if !ValidID(m) {
				return nil, nil, fmt.Errorf("群組成員 id %q 不合法", m)
			}
		}
		if pack.Group.Coordinator != "" && !ValidID(pack.Group.Coordinator) {
			return nil, nil, fmt.Errorf("群組 coordinator id %q 不合法", pack.Group.Coordinator)
		}
		pack.Group.Name = s.clean("group.name", pack.Group.Name)
		pack.Group.Description = s.clean("group.description", pack.Group.Description)
	}
	return &pack, s.list(), nil
}

type importBotPreview struct {
	Brief      botBrief           `json:"brief"`
	Exists     bool               `json:"exists"`
	ExistingID string             `json:"existing_id,omitempty"`
	SameNameID string             `json:"same_name_id,omitempty"`
	Diff       []string           `json:"diff,omitempty"`
	EvalCases  int                `json:"eval_cases,omitempty"`
	LastEval   *SharedEvalSummary `json:"last_eval,omitempty"`
}

type importPreview struct {
	Kind       string             `json:"kind"`
	Author     string             `json:"author,omitempty"`
	ExportedAt string             `json:"exported_at,omitempty"`
	ChecksumOK bool               `json:"checksum_ok"`
	Bots       []importBotPreview `json:"bots"`
	Group      *groupBrief        `json:"group,omitempty"`
	GroupDiff  []string           `json:"group_diff,omitempty"`
	Redactions []Redaction        `json:"redactions"`
	Warnings   []string           `json:"warnings,omitempty"`
}

func promptDiffSummary(label, oldText, newText string) []string {
	if oldText == newText {
		return nil
	}
	count := func(t string) map[string]int {
		m := map[string]int{}
		for _, ln := range strings.Split(t, "\n") {
			m[ln]++
		}
		return m
	}
	oldC, newC := count(oldText), count(newText)
	added, removed := 0, 0
	var samples []string
	for ln, c := range newC {
		if d := c - oldC[ln]; d > 0 {
			added += d
			if strings.TrimSpace(ln) != "" && len(samples) < 3 {
				samples = append(samples, "＋ "+truncate(strings.TrimSpace(ln), 70))
			}
		}
	}
	for ln, c := range oldC {
		if d := c - newC[ln]; d > 0 {
			removed += d
		}
	}
	sort.Strings(samples)
	return append([]string{fmt.Sprintf("%s：新增 %d 行、移除 %d 行", label, added, removed)}, samples...)
}

func (a *app) previewImport(pack *BotSharePack, redactions []Redaction) importPreview {
	prev := importPreview{
		Kind: pack.Kind, Author: pack.Author, ExportedAt: pack.ExportedAt,
		ChecksumOK: true, Redactions: redactions,
	}
	if prev.Redactions == nil {
		prev.Redactions = []Redaction{}
	}
	bots, _ := LoadBots(a.store.Home)
	byID := map[string]*Bot{}
	byName := map[string]*Bot{}
	for _, b := range bots {
		byID[b.ID] = b
		byName[b.Name] = b
	}
	for _, sb := range pack.Bots {
		p := importBotPreview{Brief: briefOf(sb), EvalCases: len(sb.Evals), LastEval: sb.LastEval}
		if ex, ok := byID[sb.ID]; ok {
			p.Exists, p.ExistingID = true, ex.ID
			cmp := func(label, oldV, newV string) {
				if oldV != newV {
					p.Diff = append(p.Diff, fmt.Sprintf("%s：%q → %q", label, truncate(oldV, 60), truncate(newV, 60)))
				}
			}
			cmp("名稱", ex.Name, sb.Name)
			cmp("說明", ex.Description, sb.Description)
			cmp("角色", ex.Role, sb.Role)
			newModel := sb.Model.Model
			if sb.Model.Provider != "" {
				newModel = sb.Model.Provider + "/" + newModel
			}
			cmp("模型", ex.Model, newModel)
			cmp("思考深度", ex.Thinking, sb.Model.Thinking)
			cmp("技能", strings.Join(ex.Skills, ","), strings.Join(sb.Skills, ","))
			oldSoul, _ := os.ReadFile(filepath.Join(ex.Dir, "SOUL.md"))
			oldAgents, _ := os.ReadFile(filepath.Join(ex.Dir, "AGENTS.md"))
			p.Diff = append(p.Diff, promptDiffSummary("SOUL 提示詞", string(oldSoul), sb.PromptSoul)...)
			p.Diff = append(p.Diff, promptDiffSummary("AGENTS 提示詞", string(oldAgents), sb.PromptAgents)...)
			if len(p.Diff) == 0 {
				p.Diff = []string{"與現有 Bot 完全相同，沒有差異"}
			}
		} else if ex, ok := byName[sb.Name]; ok {
			p.SameNameID = ex.ID
			prev.Warnings = append(prev.Warnings,
				fmt.Sprintf("已有同名 Bot「%s」（id=%s），建立新的會並存，更新則會覆蓋 id=%s 的那個", sb.Name, sb.ID, ex.ID))
		}
		prev.Bots = append(prev.Bots, p)
	}
	if pack.Group != nil {
		prev.Group = &groupBrief{ID: pack.Group.ID, Name: pack.Group.Name, Members: pack.Group.Members}
		if g, err := FindGroup(a.store.Home, pack.Group.ID); err == nil {
			if strings.Join(g.Members, ",") != strings.Join(pack.Group.Members, ",") {
				prev.GroupDiff = append(prev.GroupDiff,
					fmt.Sprintf("成員：%s → %s", strings.Join(g.Members, ","), strings.Join(pack.Group.Members, ",")))
			}
			if g.Name != pack.Group.Name {
				prev.GroupDiff = append(prev.GroupDiff, fmt.Sprintf("群組名稱：%q → %q", g.Name, pack.Group.Name))
			}
			if len(prev.GroupDiff) == 0 {
				prev.GroupDiff = []string{"與現有群組相同"}
			}
		}
		inPack := map[string]bool{}
		for _, b := range pack.Bots {
			inPack[b.ID] = true
		}
		for _, m := range pack.Group.Members {
			if !inPack[m] {
				if _, ok := byID[m]; !ok {
					prev.Warnings = append(prev.Warnings, "群組成員 "+m+" 不在分享包裡，本機也沒有這個 Bot")
				}
			}
		}
	}
	return prev
}

// ---------- apply import / backup / rollback ----------

type importResult struct {
	Created     []string          `json:"created"`
	Updated     []string          `json:"updated"`
	Backups     map[string]string `json:"backups,omitempty"`
	GroupID     string            `json:"group_id,omitempty"`
	GroupAction string            `json:"group_action,omitempty"`
	FirstBotID  string            `json:"first_bot_id,omitempty"`
	FirstBot    string            `json:"first_bot_name,omitempty"`
	Message     string            `json:"message"`
}

func uniqueID(base string, exists func(string) bool) string {
	if !exists(base) {
		return base
	}
	for i := 2; ; i++ {
		suffix := fmt.Sprintf("-%d", i)
		b := base
		if len(b)+len(suffix) > 64 {
			b = b[:64-len(suffix)]
		}
		if cand := b + suffix; !exists(cand) {
			return cand
		}
	}
}

// yamlQuote emits a YAML double-quoted scalar with every control
// character escaped, so imported strings can never break out of their
// scalar and inject new YAML structure.
func yamlQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString("\\\"")
		case '\\':
			b.WriteString("\\\\")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		default:
			if r < 0x20 || r == 0x7f {
				b.WriteString(fmt.Sprintf("\\u%04x", r))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// emitYAMLValue is a tiny emitter for preserving unknown local fields.
func emitYAMLValue(sb *strings.Builder, indent int, v any) {
	pad := strings.Repeat(" ", indent)
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !permKeyRe.MatchString(k) {
				continue // unsafe YAML key: drop rather than inject
			}
			switch t[k].(type) {
			case map[string]any, []any:
				sb.WriteString(pad + k + ":\n")
				emitYAMLValue(sb, indent+2, t[k])
			default:
				sb.WriteString(pad + k + ": " + yamlScalar(t[k]) + "\n")
			}
		}
	case []any:
		for _, e := range t {
			switch e.(type) {
			case map[string]any, []any:
				sb.WriteString(pad + "-\n")
				emitYAMLValue(sb, indent+2, e)
			default:
				sb.WriteString(pad + "- " + yamlScalar(e) + "\n")
			}
		}
	default:
		sb.WriteString(pad + yamlScalar(v) + "\n")
	}
}

func yamlScalar(v any) string {
	switch t := v.(type) {
	case string:
		return yamlQuote(t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int64:
		return fmt.Sprint(t)
	case float64:
		return fmt.Sprint(t)
	case nil:
		return "null"
	default:
		return yamlQuote(fmt.Sprint(t))
	}
}

// writeSharedBot writes bot.yaml + prompt files. On update, unknown local
// top-level fields are preserved under their original keys, and extra
// local files in the directory are left untouched.
func writeSharedBot(dir string, sb SharedBot, targetID string, preserveRaw map[string]any) error {
	if !ValidID(targetID) {
		return fmt.Errorf("Bot id %q 不合法", targetID)
	}
	if sb.Color != "" && !validCSSColor(sb.Color) {
		return fmt.Errorf("Bot %s 的 color 不是合法色碼", targetID)
	}
	for k := range sb.Permissions {
		if !permKeyRe.MatchString(k) || credKeyRe.MatchString(k) {
			return fmt.Errorf("Bot %s 的 permission key %q 不合法", targetID, k)
		}
	}
	model := "inherit"
	if len(sb.Model.Models) > 0 {
		model = sb.Model.Models[0]
	} else if sb.Model.Model != "" {
		model = sb.Model.Model
		if sb.Model.Provider != "" {
			model = sb.Model.Provider + "/" + model
		}
	}
	var y strings.Builder
	y.WriteString("apiVersion: herdingcats/v1\nkind: Bot\n\nmetadata:\n")
	y.WriteString("  id: " + yamlQuote(targetID) + "\n")
	y.WriteString("  name: " + yamlQuote(sb.Name) + "\n")
	if sb.Version != "" {
		y.WriteString("  version: " + yamlQuote(sb.Version) + "\n")
	}
	y.WriteString("  description: " + yamlQuote(sb.Description) + "\n")
	if sb.Emoji != "" {
		y.WriteString("  emoji: " + yamlQuote(sb.Emoji) + "\n")
	}
	if sb.Color != "" {
		y.WriteString("  color: " + yamlQuote(sb.Color) + "\n")
	}
	if sb.Tone != "" {
		y.WriteString("  tone: " + yamlQuote(sb.Tone) + "\n")
	}
	if len(sb.Tags) > 0 {
		y.WriteString("  tags:\n")
		for _, t := range sb.Tags {
			y.WriteString("    - " + yamlQuote(t) + "\n")
		}
	}
	y.WriteString("\nspec:\n  role: " + yamlQuote(firstNonEmpty(sb.Role, "custom")) + "\n")
	y.WriteString("  runtime:\n    type: pi\n    model: " + yamlQuote(model) + "\n")
	thinking := sb.Model.Thinking
	if !validThinking[thinking] {
		thinking = "medium"
	}
	y.WriteString("    thinking: " + yamlQuote(thinking) + "\n")
	y.WriteString("  instructions:\n    soul: SOUL.md\n    rules: AGENTS.md\n")
	y.WriteString("  skills:\n")
	skills := sb.Skills
	if len(skills) == 0 {
		skills = []string{"general"}
	}
	for _, sk := range skills {
		y.WriteString("    - " + yamlQuote(sk) + "\n")
	}
	y.WriteString("  execution:\n    requiredCapabilities:\n")
	caps := sb.Capabilities
	if len(caps) == 0 {
		caps = []string{"none"}
	}
	for _, c := range caps {
		y.WriteString("      - " + yamlQuote(c) + "\n")
	}
	y.WriteString("  memory:\n    enabled: true\n    scope: project\n")
	y.WriteString("  workspace:\n    strategy: git-worktree\n")
	depth := sb.MaxDelegationDepth
	if depth <= 0 {
		depth = 3
	}
	conc := sb.MaxConcurrency
	if conc <= 0 {
		conc = 1
	}
	y.WriteString(fmt.Sprintf("  collaboration:\n    enabled: true\n    maxDelegationDepth: %d\n", depth))
	y.WriteString(fmt.Sprintf("  workers:\n    maxConcurrency: %d\n", conc))
	y.WriteString("  permissions:\n")
	perms := sb.Permissions
	if len(perms) == 0 {
		perms = map[string]string{"read": "allow", "write": "workspace",
			"gitCommit": "ask", "gitPush": "ask", "externalWrite": "ask"}
	}
	keys := make([]string, 0, len(perms))
	for k := range perms {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		y.WriteString("    " + k + ": " + yamlQuote(perms[k]) + "\n")
	}
	// Preserve unknown local fields (private config) on update.
	if preserveRaw != nil {
		known := map[string]bool{"apiVersion": true, "kind": true, "metadata": true, "spec": true}
		var extra []string
		for k := range preserveRaw {
			if !known[k] && permKeyRe.MatchString(k) {
				extra = append(extra, k)
			}
		}
		sort.Strings(extra)
		for _, k := range extra {
			y.WriteString("\n" + k + ":\n")
			emitYAMLValue(&y, 2, preserveRaw[k])
		}
	}
	// Validate BEFORE writing anything (credential rejection included):
	// a bad pack must not leave half-written definition files behind.
	if _, err := ParseBotYAML([]byte(y.String()), dir); err != nil {
		return fmt.Errorf("匯入的 Bot 定義驗證失敗：%w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "bot.yaml"), []byte(y.String()), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "SOUL.md"), []byte(sb.PromptSoul), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(sb.PromptAgents), 0o600); err != nil {
		return err
	}
	if sb.Examples != "" {
		_ = os.WriteFile(filepath.Join(dir, "examples.md"), []byte(sb.Examples), 0o600)
	}
	return nil
}

func writeSharedGroup(home string, sg *SharedGroup, targetID string, memberMap map[string]string) error {
	if !ValidID(targetID) {
		return fmt.Errorf("群組 id %q 不合法", targetID)
	}
	members := make([]string, 0, len(sg.Members))
	for _, m := range sg.Members {
		if mapped, ok := memberMap[m]; ok {
			members = append(members, mapped)
		} else {
			members = append(members, m)
		}
	}
	coord := sg.Coordinator
	if mapped, ok := memberMap[coord]; ok {
		coord = mapped
	}
	if coord == "" && len(members) > 0 {
		coord = members[0]
	}
	var y strings.Builder
	y.WriteString("apiVersion: herdingcats/v1\nkind: BotGroup\n\nmetadata:\n")
	for _, m := range members {
		if !ValidID(m) {
			return fmt.Errorf("群組成員 id %q 不合法", m)
		}
	}
	if coord != "" && !ValidID(coord) {
		return fmt.Errorf("群組 coordinator id %q 不合法", coord)
	}
	y.WriteString("  id: " + yamlQuote(targetID) + "\n  name: " + yamlQuote(sg.Name) + "\n")
	y.WriteString("  description: " + yamlQuote(sg.Description) + "\n\nspec:\n")
	y.WriteString("  coordinator: " + yamlQuote(coord) + "\n  members:\n")
	for _, m := range members {
		y.WriteString("    - " + yamlQuote(m) + "\n")
	}
	y.WriteString(fmt.Sprintf("  collaboration:\n    maxConcurrentWorkers: %d\n    maxDelegationDepth: %d\n    maxTaskRetries: %d\n",
		maxInt(sg.MaxConcurrentWorkers, 4), maxInt(sg.MaxDelegationDepth, 3), maxInt(sg.MaxTaskRetries, 2)))
	if _, err := ParseGroupYAML([]byte(y.String())); err != nil {
		return err
	}
	dest, err := containedJoin(home, "groups", targetID+".yaml")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	return os.WriteFile(dest, []byte(y.String()), 0o600)
}

func maxInt(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

var backupNameRe = regexp.MustCompile(`^\d{8}-\d{6}\.\d{3}$`)

func (a *app) backupBotDir(botID, srcDir string) (string, error) {
	if !ValidID(botID) {
		return "", fmt.Errorf("Bot id %q 不合法", botID)
	}
	ts := time.Now().Format("20060102-150405.000")
	dest, err := containedJoin(a.store.Home, "backups", "bots", botID, ts)
	if err != nil {
		return "", err
	}
	if err := CopyDir(srcDir, dest); err != nil {
		return "", err
	}
	meta, _ := json.Marshal(map[string]string{"bot_id": botID, "backed_up_at": time.Now().Format(time.RFC3339)})
	_ = os.WriteFile(filepath.Join(dest, ".backup-meta.json"), meta, 0o600)
	return dest, nil
}

func (a *app) backupGroupFile(groupID string) (string, error) {
	if !ValidID(groupID) {
		return "", fmt.Errorf("群組 id %q 不合法", groupID)
	}
	src, err := containedJoin(a.store.Home, "groups", groupID+".yaml")
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	ts := time.Now().Format("20060102-150405.000")
	dest, err := containedJoin(a.store.Home, "backups", "groups", groupID, ts+".yaml")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return "", err
	}
	return dest, os.WriteFile(dest, data, 0o600)
}

// capTrustAfterImport: imported/updated Bots never run above supervised.
// Existing trust history is preserved; only the level is capped.
func (a *app) capTrustAfterImport(botID string) {
	r := a.trustRecord(botID) // creates supervised default for new Bots
	if trustIndex(r.Level) > trustIndex("supervised-write") {
		r.Level = "supervised-write"
		r.History = append(r.History, TrustEvent{
			Verdict: "imported-cap", Level: r.Level,
			Note: "匯入/更新後信任等級上限為 supervised-write", CreatedAt: time.Now(),
		})
		r.UpdatedAt = time.Now()
	}
}

func (a *app) applyImport(pack *BotSharePack, mode string) (*importResult, error) {
	if mode != "create" && mode != "update" {
		return nil, fmt.Errorf("匯入模式必須是 create（建立新的）或 update（更新現有）")
	}
	a.ensureDefaults()
	res := &importResult{Created: []string{}, Updated: []string{}, Backups: map[string]string{}}
	memberMap := map[string]string{}
	for _, sb := range pack.Bots {
		existing, _ := FindBot(a.store.Home, sb.ID)
		if existing != nil && mode == "update" {
			backup, err := a.backupBotDir(sb.ID, existing.Dir)
			if err != nil {
				return nil, fmt.Errorf("備份現有 Bot %s 失敗，已中止：%w", sb.ID, err)
			}
			res.Backups[sb.ID] = backup
			if err := writeSharedBot(existing.Dir, sb, sb.ID, existing.Raw); err != nil {
				return nil, err
			}
			res.Updated = append(res.Updated, sb.ID)
			memberMap[sb.ID] = sb.ID
		} else {
			targetID := uniqueID(sb.ID, func(id string) bool {
				_, err := os.Stat(filepath.Join(a.store.Home, "bots", id))
				return err == nil
			})
			dir := filepath.Join(a.store.Home, "bots", targetID)
			if err := writeSharedBot(dir, sb, targetID, nil); err != nil {
				return nil, err
			}
			res.Created = append(res.Created, targetID)
			memberMap[sb.ID] = targetID
		}
		// Memory, schedules, patrols in state are untouched; no schedules
		// are created for imported Bots. Trust is capped at supervised.
		a.capTrustAfterImport(memberMap[sb.ID])
		// Memory in a pack is never applied (audit H2).
		// Eval cases travel with the Bot; last-result summary is recorded
		// as an imported baseline (labeled, never as local proof).
		targetBotID := memberMap[sb.ID]
		for _, se := range sb.Evals {
			found := false
			for _, c := range a.store.State.EvalCases {
				if c.BotID == targetBotID && c.Name == se.Name {
					c.Prompt, c.Assertions = se.Prompt, se.Assertions
					found = true
				}
			}
			if !found {
				a.store.State.EvalCases = append(a.store.State.EvalCases, &EvalCase{
					ID: a.store.NextID("eval"), BotID: targetBotID, Name: se.Name,
					Prompt: se.Prompt, Assertions: se.Assertions, CreatedAt: time.Now(),
				})
			}
		}
		if sb.LastEval != nil {
			at, _ := time.Parse(time.RFC3339, sb.LastEval.At)
			a.store.State.EvalRuns = append(a.store.State.EvalRuns, &EvalRun{
				ID: a.store.NextID("evalrun"), BotID: targetBotID, Mode: "imported",
				Passed: sb.LastEval.Passed, Failed: sb.LastEval.Failed, Manual: sb.LastEval.Manual,
				Regression: sb.LastEval.Regression, StartedAt: at,
			})
		}
		if res.FirstBotID == "" {
			res.FirstBotID = memberMap[sb.ID]
			res.FirstBot = sb.Name
		}
	}
	if pack.Group != nil {
		_, gerr := FindGroup(a.store.Home, pack.Group.ID)
		if gerr == nil && mode == "update" {
			backup, err := a.backupGroupFile(pack.Group.ID)
			if err != nil {
				return nil, err
			}
			res.Backups["group:"+pack.Group.ID] = backup
			if err := writeSharedGroup(a.store.Home, pack.Group, pack.Group.ID, memberMap); err != nil {
				return nil, err
			}
			res.GroupID, res.GroupAction = pack.Group.ID, "updated"
		} else {
			targetID := uniqueID(pack.Group.ID, func(id string) bool {
				_, err := os.Stat(filepath.Join(a.store.Home, "groups", id+".yaml"))
				return err == nil
			})
			if err := writeSharedGroup(a.store.Home, pack.Group, targetID, memberMap); err != nil {
				return nil, err
			}
			res.GroupID, res.GroupAction = targetID, "created"
		}
	}
	for _, ss := range pack.Skills {
		sk := &LearnedSkill{Name: ss.Name, WhenToUse: ss.WhenToUse, Steps: ss.Steps,
			Inputs: ss.Inputs, Verification: ss.Verification, BotIDs: ss.BotIDs,
			OutputFormat: ss.OutputFormat, Pitfalls: ss.Pitfalls, Source: "import"}
		if ex := a.findSkill(ss.ID); ex != nil && mode == "update" {
			sk.ID = ex.ID
		}
		a.saveSkill(sk)
	}
	a.store.Audit("bot.import.share", fmt.Sprintf("mode=%s created=%v updated=%v group=%s",
		mode, res.Created, res.Updated, res.GroupID))
	if err := a.store.Save(); err != nil {
		return nil, err
	}
	res.Message = fmt.Sprintf("匯入完成：建立 %d 個、更新 %d 個 Bot。信任等級為 supervised（需要核准），沒有建立任何排程。",
		len(res.Created), len(res.Updated))
	return res, nil
}

func (a *app) restoreBotBackup(botID string) (string, error) {
	if !ValidID(botID) {
		return "", fmt.Errorf("Bot id %q 不合法", botID)
	}
	root, err := containedJoin(a.store.Home, "backups", "bots", botID)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) == 0 {
		return "", fmt.Errorf("Bot %s 沒有備份可以還原", botID)
	}
	var dirs []string
	for _, e := range entries {
		// Only timestamp-named real directories; symlinks and stray
		// entries are never restore sources.
		if e.IsDir() && e.Type()&os.ModeSymlink == 0 && backupNameRe.MatchString(e.Name()) {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) == 0 {
		return "", fmt.Errorf("Bot %s 沒有備份可以還原", botID)
	}
	sort.Strings(dirs)
	latest, err := containedJoin(root, dirs[len(dirs)-1])
	if err != nil {
		return "", err
	}
	dst, err := containedJoin(a.store.Home, "bots", botID)
	if err != nil {
		return "", err
	}
	// Back up current state first so rollback itself is reversible.
	if _, err := os.Stat(dst); err == nil {
		if _, err := a.backupBotDir(botID, dst); err != nil {
			return "", err
		}
		if err := os.RemoveAll(dst); err != nil {
			return "", err
		}
	}
	if err := CopyDir(latest, dst); err != nil {
		return "", err
	}
	_ = os.Remove(filepath.Join(dst, ".backup-meta.json"))
	a.capTrustAfterImport(botID)
	a.store.Audit("bot.restore-backup", botID+" from "+dirs[len(dirs)-1])
	_ = a.store.Save()
	return dirs[len(dirs)-1], nil
}

func (a *app) restoreGroupBackup(groupID string) (string, error) {
	if !ValidID(groupID) {
		return "", fmt.Errorf("群組 id %q 不合法", groupID)
	}
	root, err := containedJoin(a.store.Home, "backups", "groups", groupID)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) == 0 {
		return "", fmt.Errorf("群組 %s 沒有備份可以還原", groupID)
	}
	var files []string
	for _, e := range entries {
		if e.Type()&os.ModeSymlink == 0 &&
			backupNameRe.MatchString(strings.TrimSuffix(e.Name(), ".yaml")) &&
			strings.HasSuffix(e.Name(), ".yaml") {
			files = append(files, e.Name())
		}
	}
	if len(files) == 0 {
		return "", fmt.Errorf("群組 %s 沒有備份可以還原", groupID)
	}
	sort.Strings(files)
	latest := files[len(files)-1]
	if _, err := a.backupGroupFile(groupID); err != nil {
		// no current file to back up; continue
		_ = err
	}
	srcPath, err := containedJoin(root, latest)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return "", err
	}
	if _, err := ParseGroupYAML(data); err != nil {
		return "", fmt.Errorf("備份群組定義驗證失敗，已拒絕還原：%w", err)
	}
	dest, err := containedJoin(a.store.Home, "groups", groupID+".yaml")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(dest, data, 0o600); err != nil {
		return "", err
	}
	a.store.Audit("group.restore-backup", groupID+" from "+latest)
	return latest, nil
}

// ---------- CLI import (share file / code) ----------

func isShareInput(arg string) bool {
	return strings.HasPrefix(arg, shareCodePrefix) ||
		strings.HasSuffix(arg, ".herdingcats-bot.json") ||
		strings.HasSuffix(arg, ".json")
}

func (a *app) cmdBotImportShare(arg string, flags map[string]string) error {
	content := arg
	if !strings.HasPrefix(arg, shareCodePrefix) {
		data, err := os.ReadFile(arg)
		if err != nil {
			return fmt.Errorf("找不到分享檔 %q，請確認路徑，或直接貼上 HC-BOT-1: 開頭的分享碼", arg)
		}
		content = string(data)
	}
	pack, redactions, err := parseShareInput(a, content)
	if err != nil {
		return err
	}
	prev := a.previewImport(pack, redactions)
	if a.json && flags["create"] != "true" && flags["update"] != "true" && flags["yes"] != "true" {
		a.printJSON(prev)
		return nil
	}
	a.printf("📥 匯入預覽（校驗碼 ✓%s）：", map[bool]string{true: "，作者：" + prev.Author, false: ""}[prev.Author != ""])
	for _, p := range prev.Bots {
		a.printf("   🤖 %s（%s）模型=%s 思考=%s 技能=%s 提示詞 %d 字",
			p.Brief.Name, p.Brief.ID, p.Brief.Model, p.Brief.Thinking,
			strings.Join(p.Brief.Skills, ","), p.Brief.PromptChars)
		if p.EvalCases > 0 {
			line := fmt.Sprintf("      🧪 附 %d 個評測案例", p.EvalCases)
			if p.LastEval != nil {
				line += fmt.Sprintf("，分享者上次結果：✅%d ❌%d 👀%d（%s）", p.LastEval.Passed, p.LastEval.Failed, p.LastEval.Manual, p.LastEval.Mode)
			}
			line += "；加 --verify 可先在本機驗證再決定更新"
			a.printf("%s", line)
		}
		if p.Exists {
			a.printf("      本機已有同 id 的 Bot，差異：")
			for _, d := range p.Diff {
				a.printf("      - %s", d)
			}
		}
	}
	if prev.Group != nil {
		a.printf("   👥 群組 %s（%s）成員：%s", prev.Group.Name, prev.Group.ID, strings.Join(prev.Group.Members, ", "))
		for _, d := range prev.GroupDiff {
			a.printf("      - %s", d)
		}
	}
	for _, w := range prev.Warnings {
		a.printf("   ⚠️  %s", w)
	}
	printRedactions(a, redactions)
	if flags["verify"] == "true" {
		// 在本機驗證：用分享包的評測案例跑目前本機的 Bot（更新前先看品質）。
		for _, sb := range pack.Bots {
			if len(sb.Evals) == 0 {
				continue
			}
			local, ferr := FindBot(a.store.Home, sb.ID)
			if ferr != nil {
				a.printf("🧪 %s：本機還沒有這個 Bot，先 --create 建立後再 bot eval run %s 驗證。", sb.ID, sb.ID)
				continue
			}
			var cases []*EvalCase
			for i, se := range sb.Evals {
				cases = append(cases, &EvalCase{ID: fmt.Sprintf("pack-%d", i), BotID: sb.ID, Name: se.Name, Prompt: se.Prompt, Assertions: se.Assertions})
			}
			run, rerr := a.runEvalCases(local, cases, flags["demo"] == "true", false)
			if rerr != nil {
				a.printf("🧪 %s 本機驗證失敗：%v", sb.ID, rerr)
				continue
			}
			a.printf("🧪 %s 本機驗證（%s）：✅%d ❌%d 👀%d", sb.ID, run.Mode, run.Passed, run.Failed, run.Manual)
			for _, r := range run.Results {
				if !r.Passed {
					a.printf("   ❌ %s：%s", r.Name, strings.Join(r.Details, "；"))
				}
			}
		}
		if flags["create"] != "true" && flags["update"] != "true" && flags["yes"] != "true" {
			a.printf("（只驗證、未匯入。確認後加 --create 或 --update）")
			return nil
		}
	}
	mode := ""
	switch {
	case flags["create"] == "true":
		mode = "create"
	case flags["update"] == "true":
		mode = "update"
	case flags["yes"] == "true":
		mode = "update" // update existing, create missing
	case isTTY(a.in):
		fmt.Fprintf(a.out, "選擇：[1] 建立新的 Bot（不覆蓋現有） [2] 更新現有 Bot（先自動備份） [0] 取消：")
		line, _ := bufio.NewReader(a.in).ReadString('\n')
		switch strings.TrimSpace(line) {
		case "1":
			mode = "create"
		case "2":
			mode = "update"
		default:
			a.printf("已取消匯入。")
			return nil
		}
	default:
		return fmt.Errorf("已顯示預覽。請加 --create（建立新的）或 --update（更新現有，先備份）再跑一次。")
	}
	res, err := a.applyImport(pack, mode)
	if err != nil {
		return err
	}
	if a.json {
		a.printJSON(res)
		return nil
	}
	a.printf("✅ %s", res.Message)
	for id, b := range res.Backups {
		a.printf("   備份：%s → %s（還原：herdingcats bot restore-backup %s）", id, b, strings.TrimPrefix(id, "group:"))
	}
	if res.FirstBotID != "" {
		a.printf("👉 使用這個 Bot：herdingcats chat %s \"你好，介紹一下你自己\"", res.FirstBotID)
	}
	return nil
}

// writeSanitizedBotDir renders one Bot through the share sanitizer
// (allowlist fields only, secrets redacted, no memory) into destDir as
// bot.yaml/SOUL.md/AGENTS.md/examples.md. Every export path (bot
// export, team pack, clone-from-share) goes through here so no export
// can bypass sanitization by copying the raw Bot folder.
func (a *app) writeSanitizedBotDir(botID, destDir string) ([]Redaction, error) {
	pack, redactions, err := a.buildSharePack([]string{botID}, "", "")
	if err != nil {
		return nil, err
	}
	if len(pack.Bots) != 1 {
		return nil, fmt.Errorf("找不到 Bot %s", botID)
	}
	if err := writeSharedBot(destDir, pack.Bots[0], pack.Bots[0].ID, nil); err != nil {
		return nil, err
	}
	return redactions, nil
}

// writeSanitizedGroupFile renders one group through the sanitizer.
func (a *app) writeSanitizedGroupFile(groupID, home string) ([]Redaction, error) {
	pack, redactions, err := a.buildSharePack(nil, groupID, "")
	if err != nil {
		return nil, err
	}
	if pack.Group == nil {
		return nil, fmt.Errorf("找不到群組 %s", groupID)
	}
	if err := writeSharedGroup(home, pack.Group, pack.Group.ID, nil); err != nil {
		return nil, err
	}
	return redactions, nil
}
