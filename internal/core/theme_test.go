package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseThemePrompt(t *testing.T) {
	theme, matched := parseThemePrompt("深海夜晚、卡片大一點、辦公室場景", classicTheme())
	if theme.Mode != "dark" || theme.Scene != "office" || theme.FontScale <= 1 {
		t.Fatalf("theme=%+v", theme)
	}
	if len(matched) < 3 {
		t.Fatalf("matched=%v", matched)
	}
	// Follow-ups compose on the current theme.
	theme2, _ := parseThemePrompt("再緊湊一點、夜晚開燈", theme)
	if theme2.Density != "compact" || theme2.SceneTime != "night" || theme2.Scene != "office" {
		t.Fatalf("theme2=%+v", theme2)
	}
	// Preset name applies the whole look incl. scene variant.
	cafe, m := parseThemePrompt("貓咪咖啡館", classicTheme())
	if cafe.SceneVariant != "cafe" || cafe.Scene != "office" || len(m) == 0 {
		t.Fatalf("cafe=%+v matched=%v", cafe, m)
	}
	// Beach house + day.
	beach, _ := parseThemePrompt("海邊小屋辦公室、白天場景", classicTheme())
	if beach.SceneVariant != "beach" || beach.SceneTime != "day" {
		t.Fatalf("beach=%+v", beach)
	}
	// Unknown prompt: no matches, theme unchanged (honest no-op).
	same, m := parseThemePrompt("xyzzy plugh", classicTheme())
	if len(m) != 0 || same.Bg != classicTheme().Bg {
		t.Fatalf("same=%+v matched=%v", same, m)
	}
}

func TestThemePresetsAndNormalize(t *testing.T) {
	presets := themePresets()
	if len(presets) != 15 {
		t.Fatalf("presets=%d want 15 (classic + 5 fun + 4 style packs + cyberpunk/holiday/retro98/christmas/kpop-neon)", len(presets))
	}
	for _, p := range presets {
		if p.Prompt == "" || p.Theme.Prompt != p.Prompt {
			t.Fatalf("preset %s prompt mismatch", p.ID)
		}
		// Every preset prompt must parse back to something recognizable.
		if _, matched := parseThemePrompt(p.Prompt, classicTheme()); len(matched) == 0 {
			t.Fatalf("preset %s prompt %q matches nothing", p.ID, p.Prompt)
		}
	}
	// Hostile mod pack values are clamped/sanitized, never injected.
	bad := normalizeTheme(Theme{
		Bg: "red;}</style><script>alert(1)</script>", Accent: "#12",
		Radius: 9999, FontScale: 99, SidebarWidth: 1, AvatarScale: -5,
		Mode: "evil", Density: "evil", Layout: "evil", Scene: "evil",
		SceneVariant: "../../etc", Name: strings.Repeat("x", 200),
	})
	if bad.Bg != classicTheme().Bg || bad.Radius != 32 || bad.FontScale != 1.3 ||
		bad.SidebarWidth != 200 || bad.AvatarScale != 0.8 || bad.Mode != "light" ||
		bad.Scene != "classic" || bad.SceneVariant != "office" || len([]rune(bad.Name)) > 41 {
		t.Fatalf("bad=%+v", bad)
	}
}

func TestThemeAPI(t *testing.T) {
	_, h := testWeb(t)

	rec := webReq(h, "GET", "/api/theme", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "貓咪咖啡館") {
		t.Fatalf("GET theme code=%d body=%s", rec.Code, rec.Body)
	}
	// Prompt applies + persists.
	rec = webReq(h, "POST", "/api/theme/prompt", `{"prompt":"深海夜晚、辦公室場景"}`, testWebToken)
	var resp struct {
		Theme   Theme    `json:"theme"`
		Matched []string `json:"matched"`
		Message string   `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Theme.Scene != "office" || resp.Theme.Mode != "dark" {
		t.Fatalf("prompt resp=%+v err=%v body=%s", resp, err, rec.Body)
	}
	// Undo returns to classic, undo again swaps back.
	rec = webReq(h, "POST", "/api/theme/undo", `{}`, testWebToken)
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Theme.Scene != "classic" {
		t.Fatalf("undo theme=%+v", resp.Theme)
	}
	// Preset + save + export/import roundtrip.
	rec = webReq(h, "POST", "/api/theme/preset", `{"preset_id":"game-board"}`, testWebToken)
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Theme.SceneVariant != "game" {
		t.Fatalf("preset theme=%+v", resp.Theme)
	}
	rec = webReq(h, "POST", "/api/theme/save", `{"name":"我的遊戲風"}`, testWebToken)
	if !strings.Contains(rec.Body.String(), "我的遊戲風") {
		t.Fatalf("save body=%s", rec.Body)
	}
	rec = webReq(h, "POST", "/api/theme/export", `{}`, testWebToken)
	var exp struct {
		Pack string `json:"pack"`
	}
	json.Unmarshal(rec.Body.Bytes(), &exp)
	if !strings.Contains(exp.Pack, "herdingcats-theme-mod") {
		t.Fatalf("export pack=%s", exp.Pack)
	}
	webReq(h, "POST", "/api/theme/reset", `{}`, testWebToken)
	packJSON, _ := json.Marshal(map[string]string{"pack": exp.Pack})
	rec = webReq(h, "POST", "/api/theme/import", string(packJSON), testWebToken)
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Theme.SceneVariant != "game" {
		t.Fatalf("import theme=%+v body=%s", resp.Theme, rec.Body)
	}
	// Garbage pack rejected.
	rec = webReq(h, "POST", "/api/theme/import", `{"pack":"{}"}`, testWebToken)
	if rec.Code != 400 {
		t.Fatalf("garbage import code=%d", rec.Code)
	}
	// Onboarding flag.
	webReq(h, "POST", "/api/theme/onboarded", `{}`, testWebToken)
	rec = webReq(h, "GET", "/api/theme", "", testWebToken)
	if !strings.Contains(rec.Body.String(), `"onboarded":true`) {
		t.Fatalf("onboarded body=%s", rec.Body)
	}
}

func TestOfficeMeetingDataAndUIWiring(t *testing.T) {
	ws, _ := testWeb(t)
	a := ws.app
	a.store.State.TeamRuns = append(a.store.State.TeamRuns, &TeamRun{
		ID: "team-1", Goal: "做監控頁", Status: "running",
		Members: []string{"architect", "frontend-engineer"},
	})
	home := a.buildHome()
	if len(home.Meeting) != 2 || home.MeetingGoal != "做監控頁" {
		t.Fatalf("meeting=%v goal=%q", home.Meeting, home.MeetingGoal)
	}
	for _, want := range []string{
		"customBar", "themePrompt", "officeScene", "officeCanvas", "officeFit", "officeZoomAt", "meetingSeat", "使用 Muse 風格", "使用 Grok Bot 風格", "使用 Orca 風格", "使用 herdr app 風格",
		"applyThemePrompt", "openPresetGallery", "openThemeGuide", "renderOffice",
		"toggleOffice", "換個樣子", "辦公室場景", "預設畫廊",
	} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("webHTML missing %q", want)
		}
	}
	if strings.Contains(webHTML, `\\`) {
		t.Fatal("webHTML contains double backslash (raw string bug)")
	}
	// Cat helper knows customization.
	if ans := matchHelperFAQ("怎麼換版面？"); !strings.Contains(ans, "辦公室") {
		t.Fatalf("faq answer=%q", ans)
	}
}

func TestStylePackPrompts(t *testing.T) {
	cases := []struct{ prompt, variant, font, mode string }{
		{"使用 Muse 風格", "muse", "sans", "light"},
		{"use muse style", "muse", "sans", "light"},
		{"使用 Grok Bot 風格", "grok", "sans", "dark"},
		{"使用 Orca 風格", "orca", "sans", "light"},
		{"使用 herdr app 風格", "herdr", "mono", "dark"},
		{"herdr 終端機窗格", "herdr", "mono", "dark"},
	}
	for _, c := range cases {
		theme, matched := parseThemePrompt(c.prompt, classicTheme())
		if theme.SceneVariant != c.variant || theme.Font != c.font || theme.Mode != c.mode || theme.Scene != "office" || len(matched) == 0 {
			t.Fatalf("%q -> %+v matched=%v", c.prompt, theme, matched)
		}
	}
}
