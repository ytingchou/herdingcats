package core

// Customization: one-prompt homepage layout/style + preset layouts +
// office mod scene.
//
// A Theme is pure presentation data (colors, density, layout mode, scene)
// persisted in state — no credentials, safe to export/import as a mod pack
// JSON and share with colleagues. The prompt parser is rule-based keyword
// matching (zh + en) so it applies instantly with no AI connected; when AI
// is connected the user may ask cat-helper to refine, which runs as an
// async job and never blocks the instant rule-based result.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Theme is one complete homepage look. All fields are validated/clamped by
// normalizeTheme before persisting or applying.
type Theme struct {
	Name         string    `json:"name"`
	Prompt       string    `json:"prompt,omitempty"`
	Mode         string    `json:"mode"` // light|dark
	Bg           string    `json:"bg"`
	Sidebar      string    `json:"sidebar"`
	Surface      string    `json:"surface"`
	Surface2     string    `json:"surface2"`
	Ink          string    `json:"ink"`
	Muted        string    `json:"muted"`
	Accent       string    `json:"accent"`
	AccentInk    string    `json:"accent_ink"`
	Line         string    `json:"line"`
	Radius       int       `json:"radius"`        // px 0..32
	FontScale    float64   `json:"font_scale"`    // 0.85..1.3
	Density      string    `json:"density"`       // comfort|compact
	SidebarWidth int       `json:"sidebar_width"` // px 200..360
	Layout       string    `json:"layout"`        // card|list
	AvatarScale  float64   `json:"avatar_scale"`  // 0.8..1.8
	Anim         string    `json:"anim"`          // none|subtle|lively
	Font         string    `json:"font"`          // sans|serif|mono
	Scene        string    `json:"scene"`         // classic|office
	SceneVariant string    `json:"scene_variant"` // office|cafe|space|starship|cyberpunk|retro|holiday|notebook|beach|newspaper|game|muse|grok|orca|herdr
	SceneTime    string    `json:"scene_time"`    // auto|day|night
	Effect       string    `json:"effect,omitempty"` // ""|christmas|kpop (festive overlays)
	Snow         int       `json:"snow,omitempty"`   // snowfall density 0..120 (christmas)
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
}

// ThemePreset is a gallery entry: a fun layout + the prompt that makes it,
// shown editable so users learn the prompt language by tweaking.
type ThemePreset struct {
	ID     string `json:"id"`
	Emoji  string `json:"emoji"`
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Prompt string `json:"prompt"`
	Theme  Theme  `json:"theme"`
}

func classicTheme() Theme {
	return Theme{
		Name: "經典貓咪", Prompt: "經典暖紙風、舒適密度、卡片版面",
		Mode: "light", Bg: "#f6f4ef", Sidebar: "#efece5", Surface: "#fffdfa",
		Surface2: "#f3efe7", Ink: "#26221d", Muted: "#7c7468", Accent: "#d96c2c",
		AccentInk: "#ffffff", Line: "#e4ddd1",
		Radius: 14, FontScale: 1, Density: "comfort", SidebarWidth: 264,
		Layout: "card", AvatarScale: 1, Anim: "subtle", Font: "sans",
		Scene: "classic", SceneVariant: "office", SceneTime: "auto",
	}
}

func themePresets() []ThemePreset {
	mk := func(id, emoji, name, desc, prompt string, mutate func(*Theme)) ThemePreset {
		t := classicTheme()
		t.Name, t.Prompt = name, prompt
		mutate(&t)
		return ThemePreset{ID: id, Emoji: emoji, Name: name, Desc: desc, Prompt: prompt, Theme: normalizeTheme(t)}
	}
	return []ThemePreset{
		mk("classic", "🐱", "經典貓咪", "原本的暖紙風，耐看好上手", "經典暖紙風、舒適密度、卡片版面", func(t *Theme) {}),
		mk("cat-cafe", "☕", "貓咪咖啡館", "暖色木質、圓角大、頭像放大，辦公室變咖啡館", "貓咪咖啡館：暖色、圓角大、頭像放大、辦公室場景", func(t *Theme) {
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#f7ead9", "#efdcC4", "#fffaf1", "#f3e3cb"
			t.Ink, t.Muted, t.Accent, t.Line = "#3d2b1a", "#93765a", "#b5651d", "#e3cdaa"
			t.Radius, t.AvatarScale, t.Anim = 22, 1.35, "lively"
			t.Scene, t.SceneVariant = "office", "cafe"
		}),
		mk("space-station", "🚀", "太空站控制台", "深色、緊湊、等寬感，Bot 在太空站值班", "太空站控制台：深色夜晚、緊湊、字小一點、辦公室場景", func(t *Theme) {
			t.Mode = "dark"
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#0b1020", "#0e1526", "#141c33", "#1b2745"
			t.Ink, t.Muted, t.Accent, t.Line = "#dbe7ff", "#8fa3c8", "#38bdf8", "#26355c"
			t.Radius, t.FontScale, t.Density, t.SidebarWidth = 8, 0.92, "compact", 232
			t.Scene, t.SceneVariant, t.SceneTime = "office", "space", "night"
		}),
		mk("spring-notebook", "🌸", "春日手帳", "粉彩、舒適、柔和，辦公室是海邊小屋", "春日手帳：粉彩、舒適密度、圓角、海邊小屋辦公室", func(t *Theme) {
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#fdf1f4", "#f9e2ea", "#fffafc", "#fbeaf0"
			t.Ink, t.Muted, t.Accent, t.Line = "#4a2b3a", "#a87b8d", "#e5638c", "#f2ccd9"
			t.Radius, t.AvatarScale = 20, 1.15
			t.Scene, t.SceneVariant = "office", "beach"
		}),
		mk("newspaper", "📰", "報紙編輯室", "黑白、列表式、資訊密度高", "報紙編輯室：黑白、列表版面、緊湊、圓角小", func(t *Theme) {
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#f4f4f2", "#e9e9e6", "#ffffff", "#eeeeea"
			t.Ink, t.Muted, t.Accent, t.Line = "#141414", "#666660", "#141414", "#cfcfc9"
			t.Radius, t.Density, t.Layout, t.Anim = 4, "compact", "list", "none"
			t.SceneVariant = "newspaper"
		}),
		mk("game-board", "🎮", "遊戲任務板", "高對比深色、徽章放大、Bot 像遊戲角色", "遊戲任務板：深色、高對比、頭像放大、動畫活潑、辦公室場景", func(t *Theme) {
			t.Mode = "dark"
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#16121f", "#1d1830", "#241d3a", "#2e2550"
			t.Ink, t.Muted, t.Accent, t.AccentInk, t.Line = "#f3efff", "#b3a8d9", "#a3e635", "#1a2e05", "#3d3468"
			t.Radius, t.AvatarScale, t.Anim = 16, 1.5, "lively"
			t.Scene, t.SceneVariant = "office", "game"
		}),
		// Named style packs: inspired-by looks only, no copied assets.
		mk("muse-style", "🐱", "Muse 風格", "暖紙、柔和卡片、留白舒服，像貼心助理的工作桌", "使用 Muse 風格", func(t *Theme) {
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#f7f3ec", "#efe8dc", "#fffdf8", "#f3ede1"
			t.Ink, t.Muted, t.Accent, t.Line = "#2b2620", "#857a6b", "#d97742", "#e6dccb"
			t.Radius, t.Density, t.Layout, t.AvatarScale, t.Font = 18, "comfort", "card", 1.15, "sans"
			t.Scene, t.SceneVariant = "office", "muse"
		}),
		mk("grok-style", "⚡", "Grok Bot 風格", "深黑高對比、科技感、資訊銳利", "使用 Grok Bot 風格", func(t *Theme) {
			t.Mode = "dark"
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#050505", "#0a0a0a", "#111111", "#1a1a1a"
			t.Ink, t.Muted, t.Accent, t.AccentInk, t.Line = "#f5f5f5", "#9a9a9a", "#ffffff", "#050505", "#2c2c2c"
			t.Radius, t.Density, t.FontScale, t.SidebarWidth, t.Font = 10, "compact", 0.95, 236, "sans"
			t.Scene, t.SceneVariant, t.SceneTime = "office", "grok", "night"
		}),
		mk("orca-style", "🐋", "Orca 風格", "團隊任務板感、鮮明狀態色、密度高", "使用 Orca 風格", func(t *Theme) {
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#eef4fb", "#dfeaf7", "#ffffff", "#e7f0fa"
			t.Ink, t.Muted, t.Accent, t.Line = "#12263f", "#5d748e", "#0e7fd6", "#c3d7ec"
			t.Radius, t.Density, t.Layout, t.SidebarWidth, t.Font = 12, "compact", "card", 300, "sans"
			t.Scene, t.SceneVariant = "office", "orca"
		}),
		mk("herdr-style", "⌨️", "herdr app 風格", "終端機窗格、等寬字、mod 辦公室", "使用 herdr app 風格", func(t *Theme) {
			t.Mode = "dark"
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#0c1210", "#0f1714", "#131d19", "#1a2721"
			t.Ink, t.Muted, t.Accent, t.AccentInk, t.Line = "#c9f2d8", "#7fae90", "#3ddc84", "#06240f", "#274236"
			t.Radius, t.Density, t.Layout, t.FontScale, t.Font = 6, "compact", "list", 0.93, "mono"
			t.Scene, t.SceneVariant, t.SceneTime = "office", "herdr", "night"
		}),
		mk("cyberpunk", "🌃", "賽博龐克霓虹", "霓虹招牌、深色街道感，Bot 在霓虹辦公室值班", "賽博龐克霓虹辦公室、深色、夜晚開燈", func(t *Theme) {
			t.Mode = "dark"
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#0d0a1a", "#120e24", "#181233", "#201845"
			t.Ink, t.Muted, t.Accent, t.AccentInk, t.Line = "#f0eaff", "#a79bd9", "#ff2e88", "#ffffff", "#33255e"
			t.Radius, t.Density, t.Anim = 10, "compact", "lively"
			t.Scene, t.SceneVariant, t.SceneTime = "office", "cyberpunk", "night"
		}),
		mk("holiday", "🎄", "節慶小屋", "聖誕樹、燈串、熱可可，辦公室過節", "節慶小屋辦公室、暖色、夜晚開燈", func(t *Theme) {
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#f3efe4", "#e6e8d8", "#fffdf4", "#ecead9"
			t.Ink, t.Muted, t.Accent, t.Line = "#2e3a2a", "#7d8a74", "#b91c1c", "#d8dcc4"
			t.Radius, t.AvatarScale, t.Anim = 18, 1.2, "lively"
			t.Scene, t.SceneVariant = "office", "holiday"
		}),
		mk("christmas", "🎄", "聖誕節慶首頁", "下雪、爬牆聖誕老人、巴牆麋鹿、聖誕樹與彩燈，到處小巧思", "聖誕節風格", func(t *Theme) {
			t.Mode = "dark"
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#12261c", "#0d1f16", "#1a3325", "#22402f"
			t.Ink, t.Muted, t.Accent, t.Line = "#fdf6e3", "#b7c9ae", "#e11d48", "#2e4a38"
			t.Radius, t.AvatarScale, t.Anim = 18, 1.25, "lively"
			t.Scene, t.SceneVariant, t.SceneTime = "office", "christmas", "night"
			t.Effect, t.Snow = "christmas", 70
		}),
		mk("kpop-neon", "💜", "K-pop Neon", "霓虹舞台、粉紫青光暈、應援棒粒子、小卡式卡片", "K-pop neon 風格", func(t *Theme) {
			t.Mode = "dark"
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#14081f", "#1c0b2e", "#241040", "#30165a"
			t.Ink, t.Muted, t.Accent, t.Line = "#fdf4ff", "#c4a8e8", "#ff4ecd", "#46237a"
			t.Radius, t.AvatarScale, t.Anim, t.Density = 20, 1.3, "lively", "compact"
			t.Scene, t.SceneVariant, t.SceneTime = "office", "kpop", "night"
			t.Effect = "kpop"
		}),
		mk("retro98", "🪟", "復古 98", "CRT 掃描線、米色視窗、懷舊辦公室", "復古 98 辦公室、緊湊、圓角小", func(t *Theme) {
			t.Bg, t.Sidebar, t.Surface, t.Surface2 = "#008080", "#c0c0c0", "#e8e8e0", "#d4d0c8"
			t.Ink, t.Muted, t.Accent, t.AccentInk, t.Line = "#141414", "#555550", "#000080", "#ffffff", "#808080"
			t.Radius, t.Density, t.Font, t.Anim = 2, "compact", "mono", "none"
			t.Scene, t.SceneVariant = "office", "retro"
		}),
	}
}

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func oneOf(v string, allowed []string, def string) string {
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return def
}

// normalizeTheme validates every field, falling back to classic values, so
// a hand-edited or imported mod pack can never break the UI or inject CSS.
func normalizeTheme(t Theme) Theme {
	c := classicTheme()
	color := func(v, def string) string {
		if hexColorRe.MatchString(v) {
			return strings.ToLower(v)
		}
		return def
	}
	t.Mode = oneOf(t.Mode, []string{"light", "dark"}, c.Mode)
	t.Bg = color(t.Bg, c.Bg)
	t.Sidebar = color(t.Sidebar, c.Sidebar)
	t.Surface = color(t.Surface, c.Surface)
	t.Surface2 = color(t.Surface2, c.Surface2)
	t.Ink = color(t.Ink, c.Ink)
	t.Muted = color(t.Muted, c.Muted)
	t.Accent = color(t.Accent, c.Accent)
	t.AccentInk = color(t.AccentInk, c.AccentInk)
	t.Line = color(t.Line, c.Line)
	if t.Radius == 0 {
		t.Radius = c.Radius
	}
	t.Radius = clampI(t.Radius, 0, 32)
	if t.FontScale == 0 {
		t.FontScale = 1
	}
	t.FontScale = clampF(t.FontScale, 0.85, 1.3)
	t.Density = oneOf(t.Density, []string{"comfort", "compact"}, c.Density)
	if t.SidebarWidth == 0 {
		t.SidebarWidth = c.SidebarWidth
	}
	t.SidebarWidth = clampI(t.SidebarWidth, 200, 360)
	t.Layout = oneOf(t.Layout, []string{"card", "list"}, c.Layout)
	if t.AvatarScale == 0 {
		t.AvatarScale = 1
	}
	t.AvatarScale = clampF(t.AvatarScale, 0.8, 1.8)
	t.Anim = oneOf(t.Anim, []string{"none", "subtle", "lively"}, c.Anim)
	t.Font = oneOf(t.Font, []string{"sans", "serif", "mono"}, c.Font)
	t.Scene = oneOf(t.Scene, []string{"classic", "office"}, c.Scene)
	t.SceneVariant = oneOf(t.SceneVariant,
		[]string{"office", "cafe", "space", "starship", "cyberpunk", "retro", "holiday", "christmas", "kpop", "notebook", "beach", "newspaper", "game", "muse", "grok", "orca", "herdr"}, c.SceneVariant)
	t.SceneTime = oneOf(t.SceneTime, []string{"auto", "day", "night"}, c.SceneTime)
	t.Effect = oneOf(t.Effect, []string{"", "christmas", "kpop"}, "")
	if t.Effect == "christmas" && t.Snow == 0 {
		t.Snow = 70
	}
	t.Snow = clampI(t.Snow, 0, 120)
	if strings.TrimSpace(t.Name) == "" {
		t.Name = "自訂主題"
	}
	t.Name = truncateRunes(strings.TrimSpace(t.Name), 40)
	t.Prompt = truncateRunes(strings.TrimSpace(t.Prompt), 300)
	return t
}

type palette struct{ mode, bg, sidebar, surface, surface2, ink, muted, accent, accentInk, line string }

func (t *Theme) applyPalette(p palette) {
	t.Mode, t.Bg, t.Sidebar, t.Surface, t.Surface2 = p.mode, p.bg, p.sidebar, p.surface, p.surface2
	t.Ink, t.Muted, t.Accent, t.AccentInk, t.Line = p.ink, p.muted, p.accent, p.accentInk, p.line
}

// parseThemePrompt turns one sentence into a theme, starting from base so
// follow-ups compose ("再深一點、卡片大一點"). Returns the theme and the
// zh labels of what matched, so the UI can say exactly what changed —
// no match is reported honestly instead of pretending.
func parseThemePrompt(prompt string, base Theme) (Theme, []string) {
	t := normalizeTheme(base)
	p := strings.ToLower(strings.TrimSpace(prompt))
	var matched []string
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(p, w) {
				return true
			}
		}
		return false
	}
	note := func(label string) { matched = append(matched, label) }

	// Named style packs (inspired-by): aliases zh/en.
	styleAliases := []struct {
		id    string
		words []string
	}{
		{"muse-style", []string{"muse", "繆斯"}},
		{"grok-style", []string{"grok"}},
		{"orca-style", []string{"orca", "虎鯨"}},
		{"herdr-style", []string{"herdr"}},
		{"christmas", []string{"聖誕", "christmas", "xmas"}},
		{"kpop-neon", []string{"kpop", "k-pop", "韓流", "應援"}},
	}
	styleMatched := false
	for _, sa := range styleAliases {
		if !has(sa.words...) {
			continue
		}
		for _, preset := range themePresets() {
			if preset.ID == sa.id {
				t = preset.Theme
				note("套用風格包「" + preset.Name + "」")
				styleMatched = true
			}
		}
		break
	}

	// Preset names first: whole-look shortcuts.
	for _, preset := range themePresets() {
		if !styleMatched && preset.ID != "classic" && strings.Contains(p, preset.Name) {
			keep := t.Scene
			t = preset.Theme
			if !has("辦公室", "場景", "office") && keep == "classic" {
				// Naming a preset applies its scene too — that is the fun.
			}
			note("套用預設「" + preset.Name + "」")
			break
		}
	}

	// Palettes.
	switch {
	case styleMatched:
		// style pack palette wins over generic keywords in its own prompt
	case has("深海", "海洋", "deep sea", "ocean"):
		t.applyPalette(palette{"dark", "#06202e", "#082a3a", "#0b3548", "#10455c", "#dcf3ff", "#8fc3d9", "#22d3ee", "#06202e", "#17536e"})
		note("深海配色")
	case has("夜晚", "深色", "暗色", "dark", "night", "太空", "星空"):
		t.applyPalette(palette{"dark", "#171512", "#1e1b17", "#23201b", "#2b2721", "#f0eadf", "#a79c8c", "#e8843f", "#ffffff", "#38322a"})
		note("深色夜晚")
	case has("粉彩", "粉紅", "粉色", "pastel", "櫻花", "春日"):
		t.applyPalette(palette{"light", "#fdf1f4", "#f9e2ea", "#fffafc", "#fbeaf0", "#4a2b3a", "#a87b8d", "#e5638c", "#ffffff", "#f2ccd9"})
		note("粉彩配色")
	case has("黑白", "報紙", "mono", "newspaper"):
		t.applyPalette(palette{"light", "#f4f4f2", "#e9e9e6", "#ffffff", "#eeeeea", "#141414", "#666660", "#141414", "#ffffff", "#cfcfc9"})
		note("黑白配色")
	case has("海邊", "沙灘", "beach", "夏天"):
		t.applyPalette(palette{"light", "#eef8f7", "#dff0ee", "#ffffff", "#e6f4f2", "#173f3c", "#6f9791", "#0d9488", "#ffffff", "#c8e4e0"})
		note("海邊配色")
	case has("森林", "綠色", "forest", "green"):
		t.applyPalette(palette{"light", "#eef5ec", "#e0eddc", "#fbfff9", "#e8f2e4", "#22391f", "#71856c", "#3d8b37", "#ffffff", "#cbdfc4"})
		note("森林配色")
	case has("暖色", "暖紙", "咖啡", "warm", "木質"):
		t.applyPalette(palette{"light", "#f7ead9", "#efdcC4", "#fffaf1", "#f3e3cb", "#3d2b1a", "#93765a", "#b5651d", "#ffffff", "#e3cdaa"})
		note("暖色配色")
	case has("淺色", "明亮", "light", "白天"):
		c := classicTheme()
		t.applyPalette(palette{c.Mode, c.Bg, c.Sidebar, c.Surface, c.Surface2, c.Ink, c.Muted, c.Accent, c.AccentInk, c.Line})
		note("淺色明亮")
	}
	// Accent-only colors compose on top of a palette.
	accents := []struct {
		words []string
		hex   string
		label string
	}{
		{[]string{"橘色", "橙色", "orange"}, "#ea580c", "橘色強調"},
		{[]string{"藍色", "blue"}, "#2563eb", "藍色強調"},
		{[]string{"紫色", "purple"}, "#7c3aed", "紫色強調"},
		{[]string{"紅色", "red"}, "#dc2626", "紅色強調"},
		{[]string{"金色", "gold"}, "#b45309", "金色強調"},
	}
	for _, a := range accents {
		if has(a.words...) {
			t.Accent = a.hex
			note(a.label)
			break
		}
	}

	// Layout & sizing.
	if has("緊湊", "compact", "密度高", "資訊多") {
		t.Density = "compact"
		note("緊湊密度")
	}
	if has("舒適", "寬鬆", "留白", "comfort", "spacious") {
		t.Density = "comfort"
		note("舒適密度")
	}
	if has("列表", "list") {
		t.Layout = "list"
		note("列表版面")
	}
	if has("卡片", "card") {
		t.Layout = "card"
		note("卡片版面")
	}
	if has("大卡片", "卡片大", "大一點", "字大", "放大", "bigger", "large") {
		t.FontScale = clampF(t.FontScale+0.08, 0.85, 1.3)
		note("字體放大")
	}
	if has("字小", "小一點", "smaller") {
		t.FontScale = clampF(t.FontScale-0.08, 0.85, 1.3)
		note("字體縮小")
	}
	if has("圓角大", "大圓角", "圓潤", "round") {
		t.Radius = 24
		note("大圓角")
	}
	if has("圓角小", "方正", "直角", "sharp") {
		t.Radius = 4
		note("小圓角")
	}
	if has("頭像大", "頭像放大", "角色大") {
		t.AvatarScale = 1.5
		note("頭像放大")
	}
	if has("頭像小") {
		t.AvatarScale = 0.85
		note("頭像縮小")
	}
	if has("側邊欄寬", "側欄寬", "sidebar wide") {
		t.SidebarWidth = 320
		note("側邊欄加寬")
	}
	if has("側邊欄窄", "側欄窄", "sidebar narrow") {
		t.SidebarWidth = 216
		note("側邊欄變窄")
	}
	if has("動畫活潑", "活潑", "lively", "熱鬧") {
		t.Anim = "lively"
		note("動畫活潑")
	}
	if has("不要動畫", "安靜", "no animation", "calm") {
		t.Anim = "none"
		note("關閉動畫")
	}

	if has("等寬", "終端機字", "monospace", "mono font") {
		t.Font = "mono"
		note("等寬字體")
	}
	if has("襯線", "serif") {
		t.Font = "serif"
		note("襯線字體")
	}

	// Scene (office mod).
	if has("辦公室", "office", "場景", "mod", "遊戲畫面", "看bot工作", "看 bot 工作") {
		t.Scene = "office"
		note("辦公室場景")
	}
	if has("經典版面", "一般版面", "不要辦公室", "classic layout") {
		t.Scene = "classic"
		note("經典版面")
	}
	switch {
	case has("咖啡館", "cafe"):
		t.Scene, t.SceneVariant = "office", "cafe"
		note("咖啡館場景")
	case has("太空站", "space station"):
		t.Scene, t.SceneVariant = "office", "space"
		note("太空站場景")
	case has("海邊小屋", "beach house"):
		t.Scene, t.SceneVariant = "office", "beach"
		note("海邊小屋場景")
	case has("手帳", "notebook"):
		t.SceneVariant = "notebook"
		note("手帳裝飾")
	case has("星艦", "艦橋", "starship"):
		t.Scene, t.SceneVariant = "office", "starship"
		note("星艦場景（艦橋）")
	case has("賽博龐克", "霓虹", "cyberpunk") && t.Effect != "kpop":
		t.Scene, t.SceneVariant = "office", "cyberpunk"
		note("賽博龐克霓虹場景")
	case has("節慶", "聖誕", "holiday", "christmas"):
		t.Scene = "office"
		if t.Effect == "christmas" {
			t.SceneVariant = "christmas"
			note("聖誕節慶場景")
		} else {
			t.SceneVariant = "holiday"
			note("節慶小屋場景")
		}
	case has("復古", "retro", "win98", "windows 98"):
		t.Scene, t.SceneVariant = "office", "retro"
		note("復古 98 場景（CRT 掃描線）")
	case has("遊戲任務", "遊戲風", "game"):
		t.Scene, t.SceneVariant = "office", "game"
		note("遊戲任務板場景")
	}
	if has("雪大一點", "大雪", "雪花多") {
		t.Effect = "christmas"
		t.Snow = clampI(t.Snow+40, 0, 120)
		note("雪花變多")
	}
	if has("雪小一點", "小雪", "雪花少") {
		t.Snow = clampI(t.Snow-40, 0, 120)
		note("雪花變少")
	}
	if has("開燈", "夜晚開燈", "晚上", "night scene") {
		t.SceneTime = "night"
		note("場景夜晚開燈")
	}
	if has("白天場景", "日光", "day scene") {
		t.SceneTime = "day"
		note("場景白天")
	}

	t.Prompt = strings.TrimSpace(prompt)
	if len(matched) > 0 && t.Name == classicTheme().Name {
		t.Name = "自訂主題"
	}
	return normalizeTheme(t), matched
}

// themeModPack is the shareable export format.
type themeModPack struct {
	Kind    string `json:"kind"` // herdingcats-theme-mod
	Version int    `json:"version"`
	Theme   Theme  `json:"theme"`
}

func (a *app) currentTheme() Theme {
	if a.store.State.CustomTheme != nil {
		return normalizeTheme(*a.store.State.CustomTheme)
	}
	return classicTheme()
}

// applyThemeLocked persists a theme, remembering the previous one for undo.
// Caller holds a.mu.
func (a *app) applyThemeLocked(t Theme) Theme {
	prev := a.currentTheme()
	a.store.State.PrevTheme = &prev
	t = normalizeTheme(t)
	t.UpdatedAt = time.Now()
	a.store.State.CustomTheme = &t
	a.store.Save()
	return t
}

func (ws *webServer) themeAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	if path == "theme" && r.Method == "GET" {
		a.mu.Lock()
		defer a.mu.Unlock()
		saved := a.store.State.SavedThemes
		if saved == nil {
			saved = []*Theme{}
		}
		writeJSON(w, 200, map[string]any{
			"theme": a.currentTheme(), "presets": themePresets(),
			"saved": saved, "onboarded": a.store.State.ThemeOnboarded,
			"ai_configured": a.aiConfigured(),
		})
		return
	}
	if r.Method != "POST" {
		writeJSON(w, 405, map[string]any{"error": "POST only"})
		return
	}
	var req struct {
		Prompt   string          `json:"prompt"`
		PresetID string          `json:"preset_id"`
		Name     string          `json:"name"`
		Theme    *Theme          `json:"theme"`
		Pack     json.RawMessage `json:"pack"`
		AIRefine bool            `json:"ai_refine"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "請求格式錯誤"})
		return
	}
	switch path {
	case "theme/prompt":
		if strings.TrimSpace(req.Prompt) == "" {
			writeJSON(w, 400, map[string]any{"error": "打一句話描述想要的樣子，例如「深海夜晚、卡片大一點、辦公室場景」"})
			return
		}
		a.mu.Lock()
		theme, matched := parseThemePrompt(req.Prompt, a.currentTheme())
		applied := a.applyThemeLocked(theme)
		// Layout files ride the same prompt box: 「使用 office-first layout」
		// 「切換版面 board」switches the window-tree layout (layout.go).
		var layoutPayload map[string]any
		var layoutProblems []string
		layoutName, layoutAsked := parseLayoutPrompt(req.Prompt)
		if layoutAsked {
			layoutPayload, layoutProblems = a.switchLayoutLocked(layoutName)
			if layoutProblems == nil {
				matched = append(matched, "切換版面「"+layoutName+"」")
			}
		}
		a.mu.Unlock()
		resp := map[string]any{"theme": applied, "matched": matched}
		if layoutPayload != nil {
			resp["layout"] = layoutPayload
		}
		if len(layoutProblems) > 0 {
			resp["layout_error"] = "版面切換失敗：" + strings.Join(layoutProblems, "；")
		}
		if len(matched) == 0 {
			resp["message"] = "喵，這句我還聽不懂，先不亂改。可以試試：深海／暖色／粉彩／黑白、緊湊／舒適、大卡片、辦公室／海邊小屋、夜晚開燈，或「切換版面 office-first」。"
		} else {
			resp["message"] = "🎨 已套用：" + strings.Join(matched, "、")
		}
		if len(layoutProblems) > 0 {
			resp["message"] = resp["message"].(string) + "（" + resp["layout_error"].(string) + "）"
		}
		if req.AIRefine {
			if !a.aiConfigured() {
				resp["ai_note"] = "AI 還沒連線，先用規則解析即時套用；連上 AI 後可以請貓咪小幫手精修。"
			} else if bot, err := FindBot(a.store.Home, "cat-helper"); err == nil {
				objective := fmt.Sprintf("使用者想把 HerdingCats 首頁改成：「%s」。規則解析已套用（%s）。請用一句話建議還可以怎麼微調得更好看（配色/密度/場景），不要輸出程式碼。", req.Prompt, strings.Join(matched, "、"))
				if job, err := a.startJob(bot, objective, "", "主題精修建議", execOptions{}, ""); err == nil {
					resp["job_id"] = job.ID
					resp["ai_note"] = "🤖 已請貓咪小幫手想精修建議，完成後看對話。"
				}
			}
		}
		writeJSON(w, 200, resp)
	case "theme/preset":
		for _, p := range themePresets() {
			if p.ID == req.PresetID {
				a.mu.Lock()
				applied := a.applyThemeLocked(p.Theme)
				a.mu.Unlock()
				writeJSON(w, 200, map[string]any{"theme": applied,
					"message": "🎨 已套用「" + p.Emoji + " " + p.Name + "」，prompt 可以改了再套用看看"})
				return
			}
		}
		writeJSON(w, 404, map[string]any{"error": "找不到這個預設版面"})
	case "theme/apply":
		if req.Theme == nil {
			writeJSON(w, 400, map[string]any{"error": "缺少 theme"})
			return
		}
		a.mu.Lock()
		applied := a.applyThemeLocked(*req.Theme)
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"theme": applied, "message": "🎨 已套用主題「" + applied.Name + "」"})
	case "theme/undo":
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.store.State.PrevTheme == nil {
			writeJSON(w, 200, map[string]any{"theme": a.currentTheme(), "message": "沒有上一個主題可以復原"})
			return
		}
		cur := a.currentTheme()
		prev := *a.store.State.PrevTheme
		a.store.State.PrevTheme = &cur
		prev.UpdatedAt = time.Now()
		a.store.State.CustomTheme = &prev
		a.store.Save()
		writeJSON(w, 200, map[string]any{"theme": prev, "message": "↩️ 已復原上一個主題"})
	case "theme/reset":
		a.mu.Lock()
		applied := a.applyThemeLocked(classicTheme())
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"theme": applied, "message": "🐱 已回到經典貓咪"})
	case "theme/save":
		a.mu.Lock()
		defer a.mu.Unlock()
		t := a.currentTheme()
		if strings.TrimSpace(req.Name) != "" {
			t.Name = strings.TrimSpace(req.Name)
		}
		t.UpdatedAt = time.Now()
		replaced := false
		for i, s := range a.store.State.SavedThemes {
			if s.Name == t.Name {
				a.store.State.SavedThemes[i] = &t
				replaced = true
			}
		}
		if !replaced {
			a.store.State.SavedThemes = append(a.store.State.SavedThemes, &t)
		}
		a.store.Save()
		writeJSON(w, 200, map[string]any{"theme": t, "saved": a.store.State.SavedThemes,
			"message": "💾 已存成主題「" + t.Name + "」，下次在預設畫廊點它就套用"})
	case "theme/export":
		a.mu.Lock()
		pack := themeModPack{Kind: "herdingcats-theme-mod", Version: 1, Theme: a.currentTheme()}
		a.mu.Unlock()
		raw, _ := json.MarshalIndent(pack, "", "  ")
		writeJSON(w, 200, map[string]any{"pack": string(raw),
			"filename": "herdingcats-theme-mod.json",
			"message":  "📦 主題 mod 包已產生，複製給同事匯入就能用同一套版面"})
	case "theme/import":
		var pack themeModPack
		raw := []byte(req.Pack)
		// Accept either the pack object or a JSON string containing it.
		var asString string
		if err := json.Unmarshal(raw, &asString); err == nil {
			raw = []byte(asString)
		}
		if err := json.Unmarshal(raw, &pack); err != nil || pack.Kind != "herdingcats-theme-mod" {
			writeJSON(w, 400, map[string]any{"error": "這不是 HerdingCats 主題 mod 包（kind 必須是 herdingcats-theme-mod）"})
			return
		}
		a.mu.Lock()
		applied := a.applyThemeLocked(pack.Theme)
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"theme": applied,
			"message": "📥 已匯入並套用主題「" + applied.Name + "」（所有數值都經過安全檢查）"})
	case "theme/onboarded":
		a.mu.Lock()
		a.store.State.ThemeOnboarded = true
		a.store.Save()
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown theme endpoint"})
	}
}

// parseLayoutPrompt recognizes layout-file switches in the theme prompt box:
// 「使用 office-first layout」「切換版面 board」「換成 chat-focus 版面」
// plus zh aliases （經典/辦公室優先/任務板/對話專注/復古98). A bare custom
// name works too when the sentence mentions layout/版面. Returns ok=false
// when the prompt is not about layouts at all.
func parseLayoutPrompt(prompt string) (string, bool) {
	p := strings.ToLower(strings.TrimSpace(prompt))
	mentionsLayout := strings.Contains(p, "layout") || strings.Contains(p, "版面")
	if !mentionsLayout {
		return "", false
	}
	aliases := []struct {
		name  string
		words []string
	}{
		{"office-first", []string{"office-first", "office first", "辦公室優先"}},
		{"chat-focus", []string{"chat-focus", "chat focus", "對話專注"}},
		{"retro98", []string{"retro98", "retro 98", "復古98", "復古 98"}},
		{"board", []string{"board", "任務板", "看板"}},
		{"classic", []string{"classic", "經典"}},
	}
	for _, a := range aliases {
		for _, w := range a.words {
			if strings.Contains(p, w) {
				return a.name, true
			}
		}
	}
	// Custom layout name: token after 使用/切換版面/換成/layout.
	re := regexp.MustCompile(`(?:使用|切換版面|換成|換到|layout)\s*[:：]?\s*([a-z0-9][a-z0-9-_]{0,40})`)
	if m := re.FindStringSubmatch(p); m != nil && m[1] != "layout" {
		return m[1], true
	}
	return "", false
}
