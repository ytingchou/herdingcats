// Package core implements HerdingCats v0.2.0: a local-first, Git-native,
// multi-agent Bot platform built on Herdr (interactive) and Pi (runtime).
// Stdlib only by design; see .agent/DECISIONS.md.
package core

import "time"

const Version = "0.2.0"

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
	Tags               []string          `json:"tags,omitempty"`
	Model              string            `json:"model,omitempty"`
	Thinking           string            `json:"thinking,omitempty"`
	Skills             []string          `json:"skills,omitempty"`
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
	ID              string    `json:"id"`
	ParentID        string    `json:"parent_id,omitempty"`
	RootID          string    `json:"root_id,omitempty"`
	BotID           string    `json:"bot_id"`
	GroupID         string    `json:"group_id,omitempty"`
	Objective       string    `json:"objective"`
	Acceptance      []string  `json:"acceptance,omitempty"`
	Status          string    `json:"status"`
	Priority        int       `json:"priority,omitempty"`
	Attempts        int       `json:"attempts"`
	Depth           int       `json:"depth"`
	Chain           []string  `json:"chain,omitempty"` // bot ids from root to this task, for cycle checks
	IdempotencyKey  string    `json:"idempotency_key,omitempty"`
	WorkerID        string    `json:"worker_id,omitempty"`
	Host            string    `json:"host,omitempty"`
	Model           string    `json:"model,omitempty"`
	Result          string    `json:"result,omitempty"`
	Error           string    `json:"error,omitempty"`
	Artifacts       []string  `json:"artifacts,omitempty"`
	Usage           *Usage    `json:"usage,omitempty"`
	Source          string    `json:"source,omitempty"` // run|delegate|mention|review|inbox|race|schedule|group
	Repo            string    `json:"repo,omitempty"`
	BaseCommit      string    `json:"base_commit,omitempty"`
	Branch          string    `json:"branch,omitempty"`
	Worktree        string    `json:"worktree,omitempty"`
	WorktreeRemoved bool      `json:"worktree_removed,omitempty"`
	RaceID          string    `json:"race_id,omitempty"`
	RaceOutcome     string    `json:"race_outcome,omitempty"` // winner|loser
	DurationMS      int64     `json:"duration_ms,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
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
	CreatedAt  time.Time `json:"created_at"`
	ResolvedAt time.Time `json:"resolved_at,omitempty"`
}

// Race is one agent-race group (v0.2): same objective, parallel Bots.
type Race struct {
	ID        string    `json:"id"`
	Objective string    `json:"objective"`
	BotIDs    []string  `json:"bot_ids"`
	TaskIDs   []string  `json:"task_ids"`
	Winner    string    `json:"winner,omitempty"`
	Status    string    `json:"status"` // running|completed|picked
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

type Registry struct {
	Name      string    `json:"name"`
	Source    string    `json:"source"` // local path or git URL
	Path      string    `json:"path"`   // local checkout/folder
	Type      string    `json:"type"`   // local|git
	CreatedAt time.Time `json:"created_at"`
}

type State struct {
	Seq        int          `json:"seq"`
	Tasks      []*Task      `json:"tasks"`
	Messages   []*Message   `json:"messages"`
	Workers    []*Worker    `json:"workers"`
	Hosts      []*Host      `json:"hosts"`
	Schedules  []*Schedule  `json:"schedules"`
	Executions []*Execution `json:"executions"`
	Memories   []*Memory    `json:"memories"`
	Registries []*Registry  `json:"registries"`
	Inbox      []*InboxItem `json:"inbox,omitempty"`
	Races      []*Race      `json:"races,omitempty"`
}

// Task state machine (spec section 11). Terminal: Completed, Cancelled.
var transitions = map[string][]string{
	"Draft":                {"Queued", "Cancelled"},
	"Queued":               {"Ready", "Running", "Paused", "WaitingForHuman", "Cancelled"},
	"Ready":                {"Running", "Paused", "WaitingForHuman", "Cancelled"},
	"Running":              {"WaitingForAgent", "WaitingForHuman", "WaitingForDependency", "Verifying", "Paused", "Completed", "Failed", "Cancelled"},
	"WaitingForAgent":      {"Running", "Failed", "Cancelled"},
	"WaitingForHuman":      {"Running", "Queued", "Failed", "Cancelled"},
	"WaitingForDependency": {"Ready", "Running", "Cancelled", "Failed"},
	"Paused":               {"Queued", "Cancelled"},
	"Verifying":            {"Completed", "Failed", "Running"},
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
