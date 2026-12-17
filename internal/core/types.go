// Package core implements HerdingCats v0.9.1: a local-first, Git-native,
// multi-agent Bot platform built on Herdr (interactive) and Pi (runtime).
// Stdlib only by design; see .agent/DECISIONS.md.
package core

import "time"

const Version = "0.28.1"

type Usage struct {
	InputTokens      *int64   `json:"input_tokens,omitempty"`
	OutputTokens     *int64   `json:"output_tokens,omitempty"`
	CacheReadTokens  *int64   `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens *int64   `json:"cache_write_tokens,omitempty"`
	ReasoningTokens  *int64   `json:"reasoning_tokens,omitempty"`
	CostUSD          *float64 `json:"cost_usd,omitempty"`
	DurationMS       int64    `json:"duration_ms,omitempty"`
	Source           string   `json:"source,omitempty"` // "pi", "unavailable"
}

type Bot struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Version            string            `json:"version,omitempty"`
	Description        string            `json:"description,omitempty"`
	Role               string            `json:"role,omitempty"`
	Emoji              string            `json:"emoji,omitempty"` // avatar, persisted in bot.yaml metadata
	Color              string            `json:"color,omitempty"` // avatar background color (#rrggbb)
	Tone               string            `json:"tone,omitempty"`  // 專業|親切|簡潔|幽默, also written into SOUL.md
	Tags               []string          `json:"tags,omitempty"`
	Model              string            `json:"model,omitempty"`
	Models             []string          `json:"models,omitempty"` // cheap->expensive routing list
	Thinking           string            `json:"thinking,omitempty"`
	Skills             []string          `json:"skills,omitempty"`
	MCPTools           []string          `json:"mcp_tools,omitempty"` // allowlist patterns server/tool; empty = all MCP tools
	Capabilities       []string          `json:"required_capabilities,omitempty"`
	MaxConcurrency     int               `json:"max_concurrency,omitempty"`
	MaxDelegationDepth int               `json:"max_delegation_depth,omitempty"`
	Permissions        map[string]string `json:"permissions,omitempty"`
	Dir                string            `json:"dir,omitempty"`
	Raw                map[string]any    `json:"-"`
}

type Group struct {
	ID                   string         `json:"id"`
	Name                 string         `json:"name"`
	Description          string         `json:"description,omitempty"`
	Coordinator          string         `json:"coordinator,omitempty"`
	Members              []string       `json:"members"`
	MaxConcurrentWorkers int            `json:"max_concurrent_workers,omitempty"`
	MaxDelegationDepth   int            `json:"max_delegation_depth,omitempty"`
	MaxTaskRetries       int            `json:"max_task_retries,omitempty"`
	Dir                  string         `json:"-"`
	Raw                  map[string]any `json:"-"`
}

type Task struct {
	ID                string         `json:"id"`
	ParentID          string         `json:"parent_id,omitempty"`
	RootID            string         `json:"root_id,omitempty"`
	BotID             string         `json:"bot_id"`
	GroupID           string         `json:"group_id,omitempty"`
	Objective         string         `json:"objective"`
	Acceptance        []string       `json:"acceptance,omitempty"`
	Status            string         `json:"status"`
	Priority          int            `json:"priority,omitempty"`
	Attempts          int            `json:"attempts"`
	Depth             int            `json:"depth"`
	Chain             []string       `json:"chain,omitempty"` // bot ids from root to this task, for cycle checks
	IdempotencyKey    string         `json:"idempotency_key,omitempty"`
	WorkerID          string         `json:"worker_id,omitempty"`
	Host              string         `json:"host,omitempty"`
	Model             string         `json:"model,omitempty"`
	Result            string         `json:"result,omitempty"`
	Error             string         `json:"error,omitempty"`
	Artifacts         []string       `json:"artifacts,omitempty"`
	OutputKind        string         `json:"output_kind,omitempty"` // artifact|space|chat (deliverable.go)
	OutputReason      string         `json:"output_reason,omitempty"`
	SpaceID           string         `json:"space_id,omitempty"`
	Usage             *Usage         `json:"usage,omitempty"`
	Source            string         `json:"source,omitempty"` // run|delegate|mention|review|inbox|schedule|group|trigger|web|ask (legacy: race|interrupt)
	ProjectID         string         `json:"project_id,omitempty"`
	ProjectName       string         `json:"project_name,omitempty"`
	ProjectContext    string         `json:"project_context,omitempty"` // truncated conventions injected at runtime
	WorkDir           string         `json:"work_dir,omitempty"`        // cwd for runtime (worktree or project path)
	Repo              string         `json:"repo,omitempty"`
	BaseCommit        string         `json:"base_commit,omitempty"`
	Branch            string         `json:"branch,omitempty"`
	Worktree          string         `json:"worktree,omitempty"`
	WorktreeRemoved   bool           `json:"worktree_removed,omitempty"`
	RaceID            string         `json:"race_id,omitempty"`      // legacy race record link, preserved
	RaceOutcome       string         `json:"race_outcome,omitempty"` // winner|loser
	DurationMS        int64          `json:"duration_ms,omitempty"`
	Evidence          []Evidence     `json:"evidence,omitempty"`
	EvidenceCmd       string         `json:"evidence_cmd,omitempty"`
	EvidenceWaiver    string         `json:"evidence_waiver,omitempty"`
	Route             string         `json:"route,omitempty"`
	Complexity        string         `json:"complexity,omitempty"`          // simple|medium|complex (speed.go classifier)
	RouteDecision     string         `json:"route_decision,omitempty"`      // cheap-first|strong-first|single|override
	RouteReason       string         `json:"route_reason,omitempty"`        // classifier reasons, user-visible
	FirstTokenMS      *int64         `json:"first_token_ms,omitempty"`      // measured first text delta, nil = none arrived
	ContextCharsSaved int            `json:"context_chars_saved,omitempty"` // trimming saved chars (speed.go)
	ContextCacheHit   bool           `json:"context_cache_hit,omitempty"`
	ModelAttempts     []ModelAttempt `json:"model_attempts,omitempty"`
	TrustLevel        string         `json:"trust_level,omitempty"`
	NeedsApproval     bool           `json:"needs_approval,omitempty"`
	Approved          bool           `json:"approved,omitempty"`
	TrustVerdict      string         `json:"trust_verdict,omitempty"`
	Temporary         bool           `json:"temporary,omitempty"`   // 暫時對話: no memory/session write
	ArtifactID        string         `json:"artifact_id,omitempty"` // handoff/edit target: result becomes new version
	GoalID            string         `json:"goal_id,omitempty"`
	BudgetNote        string         `json:"budget_note,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type Message struct {
	ID            string    `json:"id"`
	From          string    `json:"from"`
	To            string    `json:"to,omitempty"`
	GroupID       string    `json:"group_id,omitempty"`
	TaskID        string    `json:"task_id,omitempty"`
	Type          string    `json:"type"` // direct|group|delegate|review|progress|approval|complete|artifact
	Body          string    `json:"body"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	DedupKey      string    `json:"dedup_key,omitempty"`
	Status        string    `json:"status"`           // queued|delivered|read
	Source        string    `json:"source,omitempty"` // mention|delegate|direct|approval
	CreatedAt     time.Time `json:"created_at"`
}

// InboxItem is a durable "needs you" entry (v0.2): approvals, questions,
// failed/blocked tasks waiting on a human decision.
type InboxItem struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"` // approval|question|failed|blocked
	TaskID     string    `json:"task_id,omitempty"`
	MessageID  string    `json:"message_id,omitempty"`
	BotID      string    `json:"bot_id,omitempty"`
	Title      string    `json:"title"`
	Body       string    `json:"body,omitempty"`
	Status     string    `json:"status"` // open|approved|rejected|answered
	Answer     string    `json:"answer,omitempty"`
	SourceKey  string    `json:"source_key,omitempty"` // dedup key
	MeetingID  string    `json:"meeting_id,omitempty"` // meeting proposal/escalation/action items
	Severity   string    `json:"severity,omitempty"`   // blocking|informational (policy.go)
	ActionType string    `json:"action_type,omitempty"`
	Count      int       `json:"count,omitempty"` // deduped repeats
	ExpiresAt  time.Time `json:"expires_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	ResolvedAt time.Time `json:"resolved_at,omitempty"`
}

// Race is a legacy agent-race record (engine removed in the
// convergence; kept so old state.json parses and re-saves losslessly).
type Race struct {
	ID        string    `json:"id"`
	Objective string    `json:"objective"`
	BotIDs    []string  `json:"bot_ids"`
	TaskIDs   []string  `json:"task_ids"`
	Winner    string    `json:"winner,omitempty"`
	Status    string    `json:"status"` // legacy: running|completed|picked|migrated
	CreatedAt time.Time `json:"created_at"`
}

type Worker struct {
	ID        string    `json:"id"`
	BotID     string    `json:"bot_id"`
	TaskID    string    `json:"task_id,omitempty"`
	Mode      string    `json:"mode"` // demo|pi-rpc|pi-interactive-herdr
	Host      string    `json:"host,omitempty"`
	Status    string    `json:"status"` // running|stopped|failed
	PID       int       `json:"pid,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Host is a legacy SSH-host record (host/SSH worker removed;
// preserved verbatim in state, never probed or executed).
type Host struct {
	Name         string    `json:"name"`
	SSHTarget    string    `json:"ssh_target"` // alias from user's ~/.ssh/config; never credentials
	Capabilities []string  `json:"capabilities,omitempty"`
	Hostname     string    `json:"hostname,omitempty"`
	User         string    `json:"user,omitempty"`
	Port         string    `json:"port,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Schedule struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Cron      string    `json:"cron"`
	Timezone  string    `json:"timezone"`
	BotID     string    `json:"bot_id"`
	Prompt    string    `json:"prompt"`
	Enabled   bool      `json:"enabled"`
	NextRun   time.Time `json:"next_run,omitempty"`
	LastRun   time.Time `json:"last_run,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Execution struct {
	ID           string    `json:"id"`
	ScheduleID   string    `json:"schedule_id"`
	ScheduledFor string    `json:"scheduled_for"` // dedup key component
	TaskID       string    `json:"task_id,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Memory struct {
	ID        string    `json:"id"`
	Scope     string    `json:"scope"` // global|project|bot|group|task
	Owner     string    `json:"owner,omitempty"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Source    string    `json:"source,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Registry is a legacy Git-registry record (registry removed;
// preserved verbatim, on-disk checkouts left untouched).
type Registry struct {
	Name      string    `json:"name"`
	Source    string    `json:"source"` // local path or git URL
	Path      string    `json:"path"`   // local checkout/folder
	Type      string    `json:"type"`   // local|git
	CreatedAt time.Time `json:"created_at"`
}

type State struct {
	SchemaVersion          int                          `json:"schema_version,omitempty"` // guarded in store.go; newer-than-supported refuses to load/save
	Seq                    int                          `json:"seq"`
	Tasks                  []*Task                      `json:"tasks"`
	Messages               []*Message                   `json:"messages"`
	Workers                []*Worker                    `json:"workers"`
	Hosts                  []*Host                      `json:"hosts"`
	Schedules              []*Schedule                  `json:"schedules"`
	Executions             []*Execution                 `json:"executions"`
	Memories               []*Memory                    `json:"memories"`
	Registries             []*Registry                  `json:"registries"`
	Inbox                  []*InboxItem                 `json:"inbox,omitempty"`
	Races                  []*Race                      `json:"races,omitempty"`
	Checkpoints            []*Checkpoint                `json:"checkpoints,omitempty"`
	Trust                  []*TrustRecord               `json:"trust,omitempty"`
	Budgets                []*Budget                    `json:"budgets,omitempty"`
	Patrols                []*Patrol                    `json:"patrols,omitempty"`
	PatrolRuns             []*PatrolRun                 `json:"patrol_runs,omitempty"`
	LiteLLM                *LiteLLMConfig               `json:"litellm,omitempty"`           // no key: key lives only in Pi models.json
	AISource               string                       `json:"ai_source,omitempty"`         // existing-pi|litellm
	ExistingPi             *ExistingPiSelection         `json:"existing_pi,omitempty"`       // selection only, no credentials
	PiDetection            *PiDetection                 `json:"pi_detection,omitempty"`      // credential-free cache
	ACPPreset              string                       `json:"acp_preset,omitempty"`        // pi|claude|codex|opencode (Herdr2 ACP preset)
	PiPath                 string                       `json:"pi_path,omitempty"`           // explicit pi binary/dir (setup pi-path); env HERDINGCATS_PI_PATH wins
	LastPiRPCError         string                       `json:"last_pi_rpc_error,omitempty"` // last real Pi failure for banner; cleared on success
	LastPiRPCErrorAt       time.Time                    `json:"last_pi_rpc_error_at,omitempty"`
	Jobs                   []*Job                       `json:"jobs,omitempty"`     // async streaming jobs (web/CLI)
	Patience               string                       `json:"patience,omitempty"` // fast|normal|patient (stuck notices)
	Projects               []*Project                   `json:"projects,omitempty"`
	CurrentProjectID       string                       `json:"current_project_id,omitempty"`
	Triggers               []*Trigger                   `json:"triggers,omitempty"`
	TriggerRuns            []*TriggerRun                `json:"trigger_runs,omitempty"`
	MemoryCandidates       []*MemoryCandidate           `json:"memory_candidates,omitempty"`
	Suggestions            []*Suggestion                `json:"suggestions,omitempty"`
	SuggestionPrefs        map[string]int               `json:"suggestion_dismissals,omitempty"` // kind -> dismiss count (learning)
	LearnedSkills          []*LearnedSkill              `json:"learned_skills,omitempty"`
	SkillCaptures          []*SkillCapture              `json:"skill_captures,omitempty"` // 錄製技能進行中/已停止的片段
	SkillPatternDismissals map[string]bool              `json:"skill_pattern_dismissals,omitempty"`
	Growth                 *GrowthSettings              `json:"growth,omitempty"`
	TeamRuns               []*TeamRun                   `json:"team_runs,omitempty"` // group collaboration boards
	Sessions               []*BotSession                `json:"sessions,omitempty"`  // per bot+project conversation segments
	ContextCheckpts        []*ContextCheckpoint         `json:"context_checkpoints,omitempty"`
	ContextSettings        *ContextSettings             `json:"context_settings,omitempty"`
	Goals                  []*Goal                      `json:"goals,omitempty"`     // Goal Mode long-running outcomes
	Artifacts              []*Artifact                  `json:"artifacts,omitempty"` // versioned 成果庫
	EvalCases              []*EvalCase                  `json:"eval_cases,omitempty"`
	EvalRuns               []*EvalRun                   `json:"eval_runs,omitempty"`
	Cost                   *CostSettings                `json:"cost,omitempty"`
	AskDefault             string                       `json:"ask_default,omitempty"`  // ""=auto-route | chief-of-staff
	CustomTheme            *Theme                       `json:"custom_theme,omitempty"` // one-prompt homepage look (presentation only)
	PrevTheme              *Theme                       `json:"prev_theme,omitempty"`   // undo target
	SavedThemes            []*Theme                     `json:"saved_themes,omitempty"`
	ThemeOnboarded         bool                         `json:"theme_onboarded,omitempty"`
	Meetings               []*Meeting                   `json:"meetings,omitempty"`          // autonomous bot meetings (meeting.go)
	ActiveLayout           string                       `json:"active_layout,omitempty"`     // layouts/<name>.json currently applied
	DeskOrder              []string                     `json:"desk_order,omitempty"`        // office seat order (bot ids, drag to swap)
	ModEnabled             map[string]bool              `json:"mod_enabled,omitempty"`       // mod name -> enabled (default true)
	ModStorage             map[string]map[string]string `json:"mod_storage,omitempty"`       // per-mod sandboxed key/value
	GalleryInstalled       map[string]string            `json:"gallery_installed,omitempty"` // "kind:name" -> source (gallery|private|local)
	Daily                  *DailyState                  `json:"daily,omitempty"`             // morning/offwork/night queue (daily.go)
	Onboarding             *OnboardingState             `json:"onboarding,omitempty"`        // demo first result + role pack (onboarding.go)
	Friction               *FrictionState               `json:"friction,omitempty"`          // hotkey/wall/weekly (friction.go)
	EnabledBots            map[string]bool              `json:"enabled_bots,omitempty"`      // nil=default minimal 3 bots
	Conversations          []*Conversation              `json:"conversations,omitempty"`     // persistent chat threads (conversation.go)
	ChatMessages           []*ChatMessage               `json:"chat_messages,omitempty"`
	PermissionPolicies     []*PermissionPolicy          `json:"permission_policies,omitempty"`
	StructuredMemories     []*StructuredMemory          `json:"structured_memories,omitempty"`
	Proactive              *ProactiveSettings           `json:"proactive,omitempty"`
	ProactiveItems         []*ProactiveItem             `json:"proactive_items,omitempty"`
	Tombstones             []*Tombstone                 `json:"tombstones,omitempty"`      // explicit entity deletions for cross-process merge (store.go)
	LatencySamples         []*LatencySample             `json:"latency_samples,omitempty"` // bounded per-model latency history (speed.go)
}

// Tombstone records an explicit top-level entity deletion
// ("<json-field>:<entity-id>") so merge can tell a real deletion from
// a stale process simply not having seen the entity yet.
type Tombstone struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
}

// Artifact is one versioned work product in the 成果庫. Content lives in
// Versions; CurrentVersion points at the live one. Restore appends a new
// version (never destroys history).
type Artifact struct {
	ID             string            `json:"id"`
	Title          string            `json:"title"`
	Kind           string            `json:"kind"` // markdown|mermaid|api-spec|sql|report|diff|test-report|html
	BotID          string            `json:"bot_id,omitempty"`
	TaskID         string            `json:"task_id,omitempty"`
	ProjectID      string            `json:"project_id,omitempty"`
	ProjectName    string            `json:"project_name,omitempty"`
	CurrentVersion int               `json:"current_version"`
	Versions       []ArtifactVersion `json:"versions"`
	Comments       []ArtifactComment `json:"comments,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type ArtifactComment struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"` // human | bot id
	Body      string    `json:"body"`
	Version   int       `json:"version,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type ArtifactVersion struct {
	Version   int       `json:"version"`
	Content   string    `json:"content"`             // text/preview; binary deliverables also set FileRel
	FileName  string    `json:"file_name,omitempty"` // e.g. 週報.pptx (v0.25 generated files)
	FileRel   string    `json:"file_rel,omitempty"`  // path under home/deliverables/
	MediaType string    `json:"media_type,omitempty"`
	Note      string    `json:"note,omitempty"`
	BotID     string    `json:"bot_id,omitempty"`
	TaskID    string    `json:"task_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// EvalAssertion kinds: contains|not-contains|regex|field|no-secret|
// no-unauthorized-write|manual. Value is the needle/pattern/field name.
type EvalAssertion struct {
	Kind  string `json:"kind"`
	Value string `json:"value,omitempty"`
}

type EvalCase struct {
	ID         string          `json:"id"`
	BotID      string          `json:"bot_id"`
	Name       string          `json:"name"`
	Prompt     string          `json:"prompt"`
	Assertions []EvalAssertion `json:"assertions"`
	Starter    bool            `json:"starter,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

type EvalCaseResult struct {
	CaseID  string   `json:"case_id"`
	Name    string   `json:"name"`
	Passed  bool     `json:"passed"`
	Manual  bool     `json:"manual,omitempty"` // needs human judgement; not counted as pass/fail proof
	Details []string `json:"details,omitempty"`
	Output  string   `json:"output,omitempty"` // excerpt, secret-redacted
	TaskID  string   `json:"task_id,omitempty"`
}

type EvalRun struct {
	ID         string           `json:"id"`
	BotID      string           `json:"bot_id"`
	BotVersion string           `json:"bot_version,omitempty"`
	Mode       string           `json:"mode"` // demo|pi-rpc|imported
	Passed     int              `json:"passed"`
	Failed     int              `json:"failed"`
	Manual     int              `json:"manual,omitempty"`
	Results    []EvalCaseResult `json:"results"`
	Regression []string         `json:"regression,omitempty"` // case names that used to pass
	StartedAt  time.Time        `json:"started_at"`
}

// CostSettings: weekly token quota + optional user-entered USD rate per
// 1M tokens per model. Rates are NEVER invented: no rate => tokens only.
type CostSettings struct {
	WeeklyQuotaTokens int64              `json:"weekly_quota_tokens,omitempty"`
	WeeklyBudgetUSD   float64            `json:"weekly_budget_usd,omitempty"` // LiteLLM 週預算，0=預設 US$500
	RatesPerMillion   map[string]float64 `json:"rates_per_million_usd,omitempty"`
	CheapModel        string             `json:"cheap_model,omitempty"`
	UpdatedAt         time.Time          `json:"updated_at,omitempty"`
}

// ContextSettings tunes anti-Dumb-Zone thresholds (percent of window).
type ContextSettings struct {
	WindowTokens  int64 `json:"window_tokens,omitempty"`  // 0 = auto (pi --list-models) or 200k default
	TrimPct       int   `json:"trim_pct,omitempty"`       // default 40
	CheckpointPct int   `json:"checkpoint_pct,omitempty"` // default 60
	RotatePct     int   `json:"rotate_pct,omitempty"`     // default 70
}

// SessionTurn is one stored conversation turn (working memory layer).
type SessionTurn struct {
	Role       string    `json:"role"` // user|assistant|summary
	Text       string    `json:"text"`
	ToolOutput string    `json:"tool_output,omitempty"`
	Tokens     int64     `json:"tokens,omitempty"` // estimate unless Source=pi on session
	TaskID     string    `json:"task_id,omitempty"`
	Trimmed    bool      `json:"trimmed,omitempty"`
	At         time.Time `json:"at"`
}

// BotSession is one conversation segment for a bot (+project). Rotation
// starts a new segment with a handoff summary; the user keeps talking to
// the same Bot. PiSessionName maps to the Pi --name used at launch.
type BotSession struct {
	ID             string        `json:"id"`
	BotID          string        `json:"bot_id"`
	ProjectID      string        `json:"project_id,omitempty"`
	Segment        int           `json:"segment"`
	PiSessionName  string        `json:"pi_session_name,omitempty"`
	Status         string        `json:"status"`              // active|rotated|interrupted|temporary
	Temporary      bool          `json:"temporary,omitempty"` // 暫時對話: no memory write
	Turns          []SessionTurn `json:"turns,omitempty"`
	UsedTokens     int64         `json:"used_tokens,omitempty"`
	WindowTokens   int64         `json:"window_tokens,omitempty"`
	UsageSource    string        `json:"usage_source,omitempty"` // pi|estimate
	CheckpointID   string        `json:"checkpoint_id,omitempty"`
	HandoffSummary string        `json:"handoff_summary,omitempty"`
	HandoffPending bool          `json:"handoff_pending,omitempty"` // inject on next run
	LastNotice     string        `json:"last_notice,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// ContextCheckpoint is an auto/manual summary: decisions, files, open
// questions, next steps. Viewable by the user （交接摘要）.
type ContextCheckpoint struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	BotID     string    `json:"bot_id"`
	ProjectID string    `json:"project_id,omitempty"`
	Reason    string    `json:"reason"` // threshold|manual|rotate|goal
	Summary   string    `json:"summary"`
	UsedPct   int       `json:"used_pct,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Goal is a long-running outcome with acceptance criteria (Goal Mode).
type Goal struct {
	ID           string           `json:"id"`
	Title        string           `json:"title"`
	Outcome      string           `json:"outcome"`
	BotID        string           `json:"bot_id,omitempty"`
	GroupID      string           `json:"group_id,omitempty"`
	ProjectID    string           `json:"project_id,omitempty"`
	Status       string           `json:"status"` // draft|running|paused|needs-you|completed|failed|cancelled
	Criteria     []GoalCriterion  `json:"criteria,omitempty"`
	Subtasks     []GoalSubtask    `json:"subtasks,omitempty"`
	Checkpoints  []GoalCheckpoint `json:"checkpoints,omitempty"`
	BudgetTokens int64            `json:"budget_tokens,omitempty"`
	TokensUsed   int64            `json:"tokens_used,omitempty"`
	TokensSource string           `json:"tokens_source,omitempty"` // pi|estimate
	TimeLimitMin int              `json:"time_limit_min,omitempty"`
	Report       string           `json:"report,omitempty"`
	Note         string           `json:"note,omitempty"`
	StartedAt    time.Time        `json:"started_at,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

type GoalCriterion struct {
	ID           string `json:"id"`
	Text         string `json:"text"`
	EvidenceKind string `json:"evidence_kind"` // command|diff|manual|result
	EvidenceCmd  string `json:"evidence_cmd,omitempty"`
	Status       string `json:"status"` // pending|passed|failed|needs-confirm
	Evidence     string `json:"evidence,omitempty"`
}

type GoalSubtask struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	BotID    string `json:"bot_id"`
	TaskID   string `json:"task_id,omitempty"`
	Status   string `json:"status"` // pending|running|completed|failed|skipped
	Attempts int    `json:"attempts,omitempty"`
	Result   string `json:"result,omitempty"`
}

type GoalCheckpoint struct {
	At        time.Time `json:"at"`
	SubtaskID string    `json:"subtask_id,omitempty"`
	Note      string    `json:"note"`
}

// GrowthSettings: Bot 養成 preferences (memory auto-save, look-around cadence).
type GrowthSettings struct {
	MemoryAutoSave bool      `json:"memory_auto_save,omitempty"` // auto-save low-risk candidates
	LookFrequency  string    `json:"look_frequency,omitempty"`   // off|daily|twice-daily|manual
	QuietStart     int       `json:"quiet_start,omitempty"`      // hour 0-23, -1 = unset via pointer below
	QuietEnd       int       `json:"quiet_end,omitempty"`
	QuietSet       bool      `json:"quiet_set,omitempty"`
	LastLookAt     time.Time `json:"last_look_at,omitempty"`
}

// MemoryCandidate is a proposed Bot memory awaiting user confirmation.
type MemoryCandidate struct {
	ID         string    `json:"id"`
	BotID      string    `json:"bot_id"`
	Fact       string    `json:"fact"`
	Kind       string    `json:"kind"` // preference|decision|correction|convention|feedback
	Source     string    `json:"source,omitempty"`
	TaskID     string    `json:"task_id,omitempty"`
	Status     string    `json:"status"`               // pending|approved|rejected|auto-saved
	Supersedes string    `json:"supersedes,omitempty"` // old fact this would replace
	Risk       string    `json:"risk,omitempty"`       // low|normal
	CreatedAt  time.Time `json:"created_at"`
}

// Suggestion is one read-only look-around finding; nothing runs until approved.
type Suggestion struct {
	ID         string    `json:"id"`
	Key        string    `json:"key"` // dedupe key
	Kind       string    `json:"kind"`
	Title      string    `json:"title"`
	Why        string    `json:"why"`
	Evidence   string    `json:"evidence,omitempty"`
	BotID      string    `json:"bot_id"`
	Prompt     string    `json:"prompt"`
	ProjectID  string    `json:"project_id,omitempty"`
	Priority   int       `json:"priority,omitempty"` // higher = sooner
	Status     string    `json:"status"`             // open|dismissed|snoozed|done
	SnoozeTill time.Time `json:"snooze_till,omitempty"`
	TaskID     string    `json:"task_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SkillInput struct {
	Name     string `json:"name"`
	Label    string `json:"label,omitempty"`
	Required bool   `json:"required,omitempty"`
	Default  string `json:"default,omitempty"`
}

type SkillVersion struct {
	Version   int       `json:"version"`
	Steps     string    `json:"steps"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type SkillExample struct {
	Input  string `json:"input"`
	Output string `json:"output,omitempty"`
	TaskID string `json:"task_id,omitempty"`
}

// SkillCapture is one 「錄製技能」 span: tasks created for a Bot between
// start and stop become the raw material for a skill draft. Corrections
// the user gave during the span become pitfalls.
type SkillCapture struct {
	ID        string    `json:"id"`
	BotID     string    `json:"bot_id"`
	Label     string    `json:"label,omitempty"`
	TaskIDs   []string  `json:"task_ids,omitempty"`
	Active    bool      `json:"active"`
	StartedAt time.Time `json:"started_at"`
	StoppedAt time.Time `json:"stopped_at,omitempty"`
}

// LearnedSkill is a teach-once skill distilled from one task, a span of
// conversation (skill mining / capture), or repeated similar requests.
type LearnedSkill struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	WhenToUse    string         `json:"when_to_use,omitempty"`
	Steps        string         `json:"steps"`
	Inputs       []SkillInput   `json:"inputs,omitempty"`
	OutputFormat string         `json:"output_format,omitempty"`
	Pitfalls     []string       `json:"pitfalls,omitempty"`
	Examples     []SkillExample `json:"examples,omitempty"`
	Verification string         `json:"verification,omitempty"`
	BotIDs       []string       `json:"bot_ids,omitempty"`
	Version      int            `json:"version"`
	History      []SkillVersion `json:"history,omitempty"`
	Runs         int            `json:"runs,omitempty"`
	Success      int            `json:"success,omitempty"`
	Failure      int            `json:"failure,omitempty"`
	SourceTaskID string         `json:"source_task_id,omitempty"`
	Provenance   []string       `json:"provenance,omitempty"` // task ids this skill was mined from
	Source       string         `json:"source,omitempty"`     // teach|mine|capture|pattern|manual
	LastUsedAt   time.Time      `json:"last_used_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// Job is one async streaming execution (web chat/ask/group, switch-bot,
// cheap rerun). Persisted so page reload can reattach; on server restart a
// still-"running" job is honestly marked interrupted (never faked as done).
type Job struct {
	ID             string     `json:"id"`
	TaskID         string     `json:"task_id,omitempty"`
	BotID          string     `json:"bot_id"`
	GroupID        string     `json:"group_id,omitempty"`
	Label          string     `json:"label,omitempty"`
	Objective      string     `json:"objective"`
	Status         string     `json:"status"` // running|done|error|cancelled|interrupted
	PartialText    string     `json:"partial_text,omitempty"`
	LastProgress   string     `json:"last_progress,omitempty"`
	StuckLevel     string     `json:"stuck_level,omitempty"` // idle|long-tool|long-total
	ParentJobID    string     `json:"parent_job_id,omitempty"`
	ConversationID string     `json:"conversation_id,omitempty"`
	ProjectID      string     `json:"project_id,omitempty"`
	ProjectName    string     `json:"project_name,omitempty"`
	Model          string     `json:"model,omitempty"`
	Complexity     string     `json:"complexity,omitempty"`
	RouteDecision  string     `json:"route_decision,omitempty"`
	RouteReason    string     `json:"route_reason,omitempty"`
	FirstTokenMS   *int64     `json:"first_token_ms,omitempty"`
	Error          string     `json:"error,omitempty"`
	Mentions       int        `json:"mentions,omitempty"`
	NextSeq        int64      `json:"next_seq,omitempty"`
	Events         []JobEvent `json:"events,omitempty"` // summary events (no text deltas; PartialText carries text)
	StartedAt      time.Time  `json:"started_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	FinishedAt     time.Time  `json:"finished_at,omitempty"`
}

// JobEvent is one SSE event. Type: status|text|tool|notice|heartbeat|done|error.
type JobEvent struct {
	Seq    int64  `json:"seq"`
	JobID  string `json:"job_id"`
	Type   string `json:"type"`
	Text   string `json:"text,omitempty"`
	Label  string `json:"label,omitempty"` // plain zh-TW progress
	Tool   string `json:"tool,omitempty"`
	Phase  string `json:"phase,omitempty"` // start|update|end
	ToolID string `json:"tool_id,omitempty"`
	Input  string `json:"input,omitempty"` // redacted, capped (Steps UI)
	Output string `json:"output,omitempty"` // redacted, capped
	IsError bool  `json:"is_error,omitempty"`
	Status string `json:"status,omitempty"`
	Level  string `json:"level,omitempty"` // stuck level for notices
	// FollowUpSuggestions rides the done/error event (rule-based chips).
	FollowUpSuggestions []FollowUpSuggestion `json:"follow_up_suggestions,omitempty"`
	At                  time.Time            `json:"at"`
}

type Evidence struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"` // diff|command|note|file|waiver|result
	Summary   string    `json:"summary"`
	Detail    string    `json:"detail,omitempty"`
	ExitCode  *int      `json:"exit_code,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
type ModelAttempt struct {
	Model        string `json:"model"`
	Status       string `json:"status"`
	Error        string `json:"error,omitempty"`
	FirstTokenMS *int64 `json:"first_token_ms,omitempty"`
	TotalMS      int64  `json:"total_ms,omitempty"`
}

// Checkpoint is a legacy interrupt-stack record (interrupt/stack
// removed; open ones are marked migrated on load, never deleted).
type Checkpoint struct {
	ID           string    `json:"id"`
	BotID        string    `json:"bot_id"`
	TaskID       string    `json:"task_id"`
	UrgentTaskID string    `json:"urgent_task_id,omitempty"`
	Objective    string    `json:"objective"`
	Progress     string    `json:"progress,omitempty"`
	ResultSoFar  string    `json:"result_so_far,omitempty"`
	Status       string    `json:"status"`
	Depth        int       `json:"depth"`
	CreatedAt    time.Time `json:"created_at"`
	PoppedAt     time.Time `json:"popped_at,omitempty"`
}
type TrustEvent struct {
	TaskID    string    `json:"task_id,omitempty"`
	Verdict   string    `json:"verdict"`
	Level     string    `json:"level"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
type TrustRecord struct {
	BotID      string       `json:"bot_id"`
	Level      string       `json:"level"` // propose-only|supervised-write|autonomous
	Approvals  int          `json:"approvals"`
	Rejections int          `json:"rejections"`
	Threshold  int          `json:"threshold"`
	History    []TrustEvent `json:"history,omitempty"`
	UpdatedAt  time.Time    `json:"updated_at"`
}
type Budget struct {
	GroupID       string    `json:"group_id,omitempty"`
	PerTaskTokens int64     `json:"per_task_tokens,omitempty"`
	PerDayTokens  int64     `json:"per_day_tokens,omitempty"`
	UpdatedAt     time.Time `json:"updated_at"`
}
type Patrol struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Cron      string    `json:"cron"`
	Timezone  string    `json:"timezone"`
	Check     string    `json:"check"`
	BotID     string    `json:"bot_id,omitempty"`
	Repo      string    `json:"repo,omitempty"`
	Days      int       `json:"days,omitempty"`
	Threshold int       `json:"threshold,omitempty"`
	Enabled   bool      `json:"enabled"`
	NextRun   time.Time `json:"next_run,omitempty"`
	LastRun   time.Time `json:"last_run,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
type PatrolRun struct {
	ID        string    `json:"id"`
	PatrolID  string    `json:"patrol_id"`
	Name      string    `json:"name"`
	Result    string    `json:"result"` // ok|anomaly|error
	Detail    string    `json:"detail,omitempty"`
	InboxID   string    `json:"inbox_id,omitempty"`
	TaskID    string    `json:"task_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Task state machine (spec section 11). Terminal: Completed, Cancelled.
var transitions = map[string][]string{
	"Draft":                {"Queued", "Cancelled"},
	"Queued":               {"Ready", "Running", "Paused", "WaitingForHuman", "Cancelled"},
	"Ready":                {"Running", "Paused", "WaitingForHuman", "Cancelled"},
	"Running":              {"WaitingForAgent", "WaitingForHuman", "WaitingForDependency", "Verifying", "Paused", "Completed", "Failed", "Cancelled"},
	"WaitingForAgent":      {"Running", "Failed", "Cancelled"},
	"WaitingForHuman":      {"Running", "Queued", "Verifying", "Failed", "Cancelled"},
	"WaitingForDependency": {"Ready", "Running", "Cancelled", "Failed"},
	"Paused":               {"Queued", "Running", "Cancelled"},
	"Verifying":            {"Completed", "Failed", "Running", "WaitingForHuman"},
	"Failed":               {"Queued", "Cancelled"},
	"Recovering":           {"Queued", "Failed"},
	"Completed":            {},
	"Cancelled":            {},
}

func CanTransition(from, to string) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// Project is a bound local folder: Bots run with cwd=Path (or an isolated
// worktree for code-changing tasks in git projects), conventions from
// AGENTS.md/README are injected truncated, per-project defaults apply.
type Project struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	Git          bool      `json:"git"`
	Branch       string    `json:"branch,omitempty"`
	Dirty        bool      `json:"dirty,omitempty"`
	Stack        []string  `json:"stack,omitempty"`
	HasReadme    bool      `json:"has_readme,omitempty"`
	HasAgents    bool      `json:"has_agents,omitempty"`
	Pinned       bool      `json:"pinned,omitempty"`
	DefaultBot   string    `json:"default_bot,omitempty"`
	DefaultGroup string    `json:"default_group,omitempty"`
	DefaultModel string    `json:"default_model,omitempty"`
	Notes        []string  `json:"notes,omitempty"`
	LastUsedAt   time.Time `json:"last_used_at,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// Trigger fires a Bot/Group task when a condition happens. Default disabled
// on create/import; budget + trust gates still apply at execution.
type Trigger struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Type             string            `json:"type"` // file|schedule|jira|git|webhook
	ProjectID        string            `json:"project_id,omitempty"`
	Condition        string            `json:"condition,omitempty"` // glob | JQL | branch | cron summary
	Include          []string          `json:"include,omitempty"`
	Exclude          []string          `json:"exclude,omitempty"`
	Cron             string            `json:"cron,omitempty"`
	Timezone         string            `json:"timezone,omitempty"`
	BotID            string            `json:"bot_id,omitempty"`
	GroupID          string            `json:"group_id,omitempty"`
	Prompt           string            `json:"prompt"` // template: {{file}} {{ticket}} {{branch}} {{commit}} {{project}} {{event}}
	Enabled          bool              `json:"enabled"`
	CooldownSec      int               `json:"cooldown_sec,omitempty"`
	DebounceSec      int               `json:"debounce_sec,omitempty"`
	MaxRunsPerDay    int               `json:"max_runs_per_day,omitempty"`
	NextRun          time.Time         `json:"next_run,omitempty"`
	LastRunAt        time.Time         `json:"last_run_at,omitempty"`
	LastResult       string            `json:"last_result,omitempty"`
	LastError        string            `json:"last_error,omitempty"`
	Seen             []string          `json:"seen,omitempty"` // jira key+updated / git refs dedupe baseline
	PendingSince     time.Time         `json:"pending_since,omitempty"`
	PendingFiles     []string          `json:"pending_files,omitempty"`
	FileSnapshot     map[string]string `json:"file_snapshot,omitempty"` // persisted file baseline (restart-safe)
	Baselined        bool              `json:"baselined,omitempty"`
	WebhookTokenHash string            `json:"webhook_token_hash,omitempty"` // sha256 only; plaintext shown once
	CreatedAt        time.Time         `json:"created_at"`
}

type TriggerRun struct {
	ID        string            `json:"id"`
	TriggerID string            `json:"trigger_id"`
	Status    string            `json:"status"` // dry-run|completed|failed|skipped
	Reason    string            `json:"reason,omitempty"`
	TaskID    string            `json:"task_id,omitempty"`
	Detail    string            `json:"detail,omitempty"`
	Vars      map[string]string `json:"vars,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}
