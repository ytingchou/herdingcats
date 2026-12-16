package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatHelperBotInstalled(t *testing.T) {
	a, _ := testApp(t)
	bot, err := FindBot(a.store.Home, "cat-helper")
	if err != nil {
		t.Fatalf("cat-helper not installed: %v", err)
	}
	if bot.Name != "貓咪小幫手" {
		t.Fatalf("name=%q", bot.Name)
	}
	inst := BotInstructions(bot)
	for _, want := range []string{"貓咪小幫手", "不編造", "LiteLLM", "HC-BOT-1"} {
		if !strings.Contains(inst, want) {
			t.Fatalf("instructions missing %q", want)
		}
	}
}

func TestHelperFAQFallback(t *testing.T) {
	for q, want := range map[string]string{
		"怎麼開始？":      "三步驟",
		"連不上 AI 怎麼辦": "測試連線",
		"怎麼分享 Bot":   "HC-BOT-1",
		"Bot 卡住了":    "不會自己把 Bot 殺掉",
		"快捷鍵有哪些":     "命令面板",
	} {
		if ans := matchHelperFAQ(q); !strings.Contains(ans, want) {
			t.Fatalf("FAQ %q: got %q want contains %q", q, ans, want)
		}
	}
	if ans := matchHelperFAQ("量子力學是什麼"); ans != "" {
		t.Fatalf("unrelated question should not match FAQ, got %q", ans)
	}
	// Substring false positives must fall through to the AI, not the FAQ:
	// "hi" inside "this", "tag" inside "stage", a trailing 喵, and broad
	// CJK words like 自動/專案/更新 in unrelated questions.
	for _, q := range []string{
		"this page is blank, what happened",
		"which stage is the task in",
		"怎麼匯出成果喵",
		"Bot 會自動備份嗎",
		"這個專案的進度如何",
		"Bot 的記憶會更新嗎",
	} {
		if ans := matchHelperFAQ(q); ans != "" {
			t.Fatalf("FAQ false positive for %q: %q", q, ans)
		}
	}
	// Real greetings and update questions still match.
	if ans := matchHelperFAQ("hi"); !strings.Contains(ans, "貓咪小幫手") {
		t.Fatalf("greeting FAQ lost: %q", ans)
	}
	if ans := matchHelperFAQ("怎麼更新到新版"); !strings.Contains(ans, "sync") {
		t.Fatalf("update FAQ lost: %q", ans)
	}
}

func TestHelpAPIWithoutAI(t *testing.T) {
	_, h := testWeb(t)
	// FAQ answer works before AI setup.
	rec := webReq(h, "POST", "/api/help", `{"text":"怎麼開始？","page":"首頁"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("help code=%d body=%s", rec.Code, rec.Body)
	}
	var r map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r["source"] != "faq" || !strings.Contains(r["answer"].(string), "三步驟") {
		t.Fatalf("unexpected help response: %v", r)
	}
	// Unknown question without AI: honest fallback, no fake AI answer.
	rec = webReq(h, "POST", "/api/help", `{"text":"量子力學是什麼"}`, testWebToken)
	if rec.Code != 200 {
		t.Fatalf("help fallback code=%d", rec.Code)
	}
	r = map[string]any{}
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r["source"] != "faq" || !strings.Contains(r["answer"].(string), "連上 AI") {
		t.Fatalf("unexpected fallback: %v", r)
	}
	// Token required.
	if rec := webReq(h, "POST", "/api/help", `{"text":"怎麼開始？"}`, ""); rec.Code != 401 {
		t.Fatalf("no token code=%d", rec.Code)
	}
}

func TestCatPanelInUI(t *testing.T) {
	for _, want := range []string{"catBtn", "catPanel", "catChips", "貓咪小幫手", "catAsk", "api('help'"} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("web UI missing %q", want)
		}
	}
}

func TestProjectSkillFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	var first string
	for _, rel := range []string{
		filepath.Join("skills", "herdingcats", "SKILL.md"),
		filepath.Join(".pi", "skills", "herdingcats", "SKILL.md"),
	} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("skill file %s: %v", rel, err)
		}
		s := string(data)
		if !strings.HasPrefix(s, "---\nname: herdingcats\ndescription: ") {
			t.Fatalf("skill %s frontmatter invalid: %.80q", rel, s)
		}
		for _, want := range []string{"herdingcats inbox approve", "HC-BOT-1", "X-HC-Token", "cat-helper"} {
			if !strings.Contains(s, want) {
				t.Fatalf("skill %s missing %q", rel, want)
			}
		}
		if first == "" {
			first = s
		} else if s != first {
			t.Fatalf("skill copies differ: %s", rel)
		}
	}
}
