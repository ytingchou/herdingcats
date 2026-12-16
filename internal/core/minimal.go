package core

// Minimal mode (v0.19): only three Bots enabled by default — general
// assistant, weekly reporter, cat helper. Everything else stays in
// code/templates but hidden until re-enabled in Settings. Focus is
// Bot interaction + chat excellence, not feature sprawl.

var defaultEnabledBots = map[string]bool{
	"assistant": true, "weekly-reporter": true, "cat-helper": true,
}

func botEnabled(st *State, id string) bool {
	if st != nil && st.EnabledBots != nil {
		if v, ok := st.EnabledBots[id]; ok {
			return v
		}
	}
	return defaultEnabledBots[id]
}

func (a *app) enabledBots(bots []*Bot) []*Bot {
	out := []*Bot{}
	for _, b := range bots {
		if botEnabled(a.store.State, b.ID) {
			out = append(out, b)
		}
	}
	return out
}
