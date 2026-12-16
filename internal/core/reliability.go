package core

// v0.23 reliability: error classification, bounded transient retry with
// backoff, alternate-path fallback, completion-evidence check, plain
// diagnosis. Never silent-stuck: every failure ends with a reason and a
// next step the user can take.

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type errClass string

const (
	errTransient  errClass = "transient"  // retry may succeed
	errPermanent  errClass = "permanent"  // retry same way will fail
	errIncomplete errClass = "incomplete" // plan-only / no evidence
	errCancelledC errClass = "cancelled"
)

func classifyRunError(err error) errClass {
	if err == nil {
		return ""
	}
	if err == errCancelled {
		return errCancelledC
	}
	s := strings.ToLower(err.Error())
	for _, kw := range []string{"未實際執行", "incomplete", "empty result", "沒有證據", "no evidence"} {
		if strings.Contains(s, kw) {
			return errIncomplete
		}
	}
	for _, kw := range []string{
		"timed out", "timeout", "deadline", "connection reset", "connection refused",
		"broken pipe", "eof", "串流中斷", "完成前結束", "完成前中斷",
		"429", "rate limit", "too many requests", "502", "503", "504",
		"temporarily", "overloaded", "try again", "network", "dns",
		"i/o timeout", "server error", "internal error",
	} {
		if strings.Contains(s, kw) {
			return errTransient
		}
	}
	return errPermanent
}

// diagnoseError: plain zh-TW cause + concrete next step.
func diagnoseError(err error) string {
	if err == nil {
		return ""
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "找不到 pi") || strings.Contains(s, "not found"):
		return "找不到 Pi 執行檔。到「設定」指定 Pi 路徑，或確認 Pi 已安裝。"
	case strings.Contains(s, "401") || strings.Contains(s, "403") || strings.Contains(s, "unauthorized") || strings.Contains(s, "auth"):
		return "AI 連線被拒（金鑰/權限）。到「設定」檢查 LiteLLM/Pi 連線設定。"
	case strings.Contains(s, "429") || strings.Contains(s, "rate limit"):
		return "模型服務忙碌或達到速率上限。稍等再重跑，或換快速模型。"
	case strings.Contains(s, "timed out") || strings.Contains(s, "timeout"):
		return "執行逾時。把任務拆小一點，或換快速模型重跑。"
	case strings.Contains(s, "未實際執行") || strings.Contains(s, "incomplete"):
		return "Bot 只回覆計畫、沒有實際執行。重跑、換 Bot，或把任務寫得更具體。"
	case strings.Contains(s, "budget"):
		return "達到預算上限。到「成本」調整預算或等下個週期。"
	case strings.Contains(s, "permission") || strings.Contains(s, "權限"):
		return "權限不足被擋下。檢查檔案/目錄權限，或在需要你頁面核准。"
	}
	return "已自動嘗試恢復仍失敗。可重跑、換 Bot/模型，或把錯誤訊息貼給貓咪小幫手。"
}

func retryBackoff(attempt int) time.Duration {
	if v := os.Getenv("HERDINGCATS_RETRY_BACKOFF_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return time.Duration(n) * time.Millisecond
		}
	}
	if attempt <= 1 {
		return time.Second
	}
	return 3 * time.Second
}

// hasEvidenceMarker: completion claims backed by concrete evidence.
func hasEvidenceMarker(seg string) bool {
	lower := strings.ToLower(seg)
	for _, kw := range []string{
		"```", "測試通過", "tests pass", "test passed", "exit code",
		"已修改", "已建立", "已新增", "檔案：", "檔案:", ".go", ".md",
		".py", ".ts", ".js", ".json", "http://", "https://", "commit",
		"輸出如下", "結果如下", "證據",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// completionEvidenceOK: action tasks claiming done need evidence or a
// substantive deliverable body; short done-claims without either fail.
func completionEvidenceOK(objective, segment string, toolCalls int) bool {
	seg := strings.TrimSpace(segment)
	if seg == "" {
		return false
	}
	if !isActionObjective(objective) {
		return true
	}
	if hasEvidenceMarker(seg) {
		return true
	}
	// Substantive body (writing/analysis deliverable) counts.
	if len([]rune(seg)) >= 600 {
		return true
	}
	// Tools ran and reply says more than a bare done-claim: strip
	// done-claim words, remaining substance counts.
	if toolCalls > 0 {
		rest := seg
		for _, w := range []string{"已完成", "完成了", "done", "completed", "。", ".", "！", "!"} {
			rest = strings.ReplaceAll(rest, w, "")
		}
		if len([]rune(strings.TrimSpace(rest))) >= 4 {
			return true
		}
	}
	return false
}

func evidenceFollowUpPrompt(objective string) string {
	return fmt.Sprintf("你宣稱完成了，但回覆裡沒有可驗證的證據（改了哪些檔案、指令/測試輸出、成果內容）。"+
		"請實際驗證你的工作並補上證據；如果其實還沒做完，現在用工具做完：\n\n%s", objective)
}

// deltaCoalescer batches tiny text deltas (~30ms) for smooth streaming
// without flooding SSE/DOM; non-text events flush immediately.
// v0.26 first-token optimization: the FIRST text delta of a job is
// emitted immediately (no coalescing delay) so time-to-first-token
// is never inflated by buffering; only subsequent deltas coalesce.
type deltaCoalescer struct {
	emit  func(StreamEvent)
	mu    sync.Mutex
	buf   strings.Builder
	timer *time.Timer
	sent  bool // first text delta already emitted
}

func newDeltaCoalescer(emit func(StreamEvent)) *deltaCoalescer {
	return &deltaCoalescer{emit: emit}
}

func (c *deltaCoalescer) flush() {
	c.mu.Lock()
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
	var text string
	if c.buf.Len() > 0 {
		text = c.buf.String()
		c.buf.Reset()
		c.sent = true
	}
	c.mu.Unlock()
	if text != "" {
		c.emit(StreamEvent{Type: "text", Text: text})
	}
}

func (c *deltaCoalescer) sink(se StreamEvent) {
	if se.Type != "text" {
		c.flush()
		c.emit(se)
		return
	}
	c.mu.Lock()
	if !c.sent && c.buf.Len() == 0 {
		// First token: emit now, measure honestly, no 30ms wait.
		c.sent = true
		c.mu.Unlock()
		c.emit(se)
		return
	}
	c.buf.WriteString(se.Text)
	full := c.buf.Len() >= 512
	if !full && c.timer == nil {
		c.timer = time.AfterFunc(30*time.Millisecond, c.flush)
	}
	c.mu.Unlock()
	if full {
		c.flush()
	}
}

// alternateModel returns a fallback model not already tried: cheap
// model when main failed, main selection when cheap failed.
func (a *app) alternateModel(tried []string) string {
	seen := map[string]bool{}
	for _, m := range tried {
		seen[m] = true
	}
	candidates := []string{}
	if c := a.cheapModelRef(); c != "" {
		candidates = append(candidates, c)
	}
	source, selProvider, selModel, _, _, _, useDefault := a.effectiveSelection()
	if source != "" && selModel != "" && !useDefault {
		main := selModel
		if source == "existing-pi" && selProvider != "" {
			main = selProvider + "/" + selModel
		}
		candidates = append(candidates, main)
	}
	for _, c := range candidates {
		if c != "" && !seen[c] {
			return c
		}
	}
	return ""
}
