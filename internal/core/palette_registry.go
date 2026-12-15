package core

// Palette registry: single source of truth for named palettes used by
// theme prompt parsing, gallery previews and office variants.
type palette struct{ mode, bg, sidebar, surface, surface2, ink, muted, accent, accentInk, line string }

var paletteRegistry = map[string]palette{
	"deep-sea": {"dark", "#06202e", "#082a3a", "#0b3548", "#10455c", "#dcf3ff", "#8fc3d9", "#22d3ee", "#06202e", "#17536e"},
	"night":    {"dark", "#171512", "#1e1b17", "#23201b", "#2b2721", "#f0eadf", "#a79c8c", "#e8843f", "#ffffff", "#38322a"},
	"pastel":   {"light", "#fdf1f4", "#f9e2ea", "#fffafc", "#fbeaf0", "#4a2b3a", "#a87b8d", "#e5638c", "#ffffff", "#f2ccd9"},
	"mono":     {"light", "#f4f4f2", "#e9e9e6", "#ffffff", "#eeeeea", "#141414", "#666660", "#141414", "#ffffff", "#cfcfc9"},
	"beach":    {"light", "#eef8f7", "#dff0ee", "#ffffff", "#e6f4f2", "#173f3c", "#6f9791", "#0d9488", "#ffffff", "#c8e4e0"},
	"forest":   {"light", "#eef5ec", "#e0eddc", "#fbfff9", "#e8f2e4", "#22391f", "#71856c", "#3d8b37", "#ffffff", "#cbdfc4"},
	"warm":     {"light", "#f7ead9", "#efdcC4", "#fffaf1", "#f3e3cb", "#3d2b1a", "#93765a", "#b5651d", "#ffffff", "#e3cdaa"},
}

func paletteByName(name string) palette { return paletteRegistry[name] }

// paletteSwatches derives gallery preview colors from a theme (registry
// is the source; gallery never hardcodes its own palette copies).
func paletteSwatches(t Theme) []string { return []string{t.Bg, t.Accent, t.Surface, t.Ink} }
