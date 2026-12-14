package app

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// fontChoices are the offered editor font families. "" in a Style means
// the platform default; these names map to widely available families on
// every target (NSGo resolves them through the platform text engine).
var fontChoices = []string{"Serif", "Sans", "Monospace"}

func (s *AppState) persist() {
	st := s.settings.Get()
	_ = SaveSettings(s.dir, st)
	s.applyTheme()
}

func (s *AppState) applyTheme() {
	st := s.settings.Get()
	switch st.Theme {
	case "dark":
		s.cx.SetAppearance(core.AppearanceDark)
	case "light":
		s.cx.SetAppearance(core.AppearanceLight)
	default:
		s.cx.SetAppearance(core.AppearanceSystem)
	}
}

// settingsPanel is the Typora-style preferences popover: font family,
// font size, theme (system/light/dark), auto-save, and pane visibility.
// Changes persist to the storage dir immediately.
func (s *AppState) settingsPanel(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	row := func(label string, control core.Node) core.Node {
		return core.View{
			Style: core.Style{FlexDirection: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(4, 0)},
			Children: []core.Node{
				core.Text{Content: label, Style: core.Style{Width: core.Pt(110), FlexShrink: core.NoShrink}},
				control,
			},
		}
	}
	seg := func(label string, active bool, fn func()) core.Node {
		variant := ui.ButtonGhost
		if active {
			variant = ui.ButtonPrimary
		}
		return ui.Button{Text: label, Variant: variant, OnPress: fn}
	}
	fontSeg := func() []core.Node {
		var out []core.Node
		for _, f := range fontChoices {
			f := f
			out = append(out, seg(f, s.settings.Get().FontFamily == f, func() {
				st := s.settings.Get()
				st.FontFamily = f
				s.settings.Set(st)
				s.persist()
			}))
		}
		return out
	}
	themeSeg := func() []core.Node {
		return []core.Node{
			seg("System", s.settings.Get().Theme == "system", func() { s.setTheme("system") }),
			seg("Light", s.settings.Get().Theme == "light", func() { s.setTheme("light") }),
			seg("Dark", s.settings.Get().Theme == "dark", func() { s.setTheme("dark") }),
		}
	}
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Position: core.Absolute, Top: core.Pt(52), Right: core.Pt(12), Width: core.Pt(360),
				Background: colors.Surface(), BorderWidth: 1, BorderColor: colors.Border(),
				CornerRadius: 12, Padding: core.All(16), Gap: 10,
			}
		},
		Children: []core.Node{
			core.View{Style: core.Style{FlexDirection: core.Row, AlignItems: core.AlignCenter}, Children: []core.Node{
				core.Text{Content: "Settings", Style: ui.TypeBody.Merge(core.Style{FontWeight: core.FontWeightSemibold})},
				core.View{Style: core.Style{FlexGrow: 1}},
				ui.Button{Text: "Close", Variant: ui.ButtonGhost, OnPress: func() { s.settingsOpen.Set(false) }},
			}},
			row("Font", core.View{Style: core.Style{FlexDirection: core.Row, Gap: 4}, Children: fontSeg()}),
			row("Font size", core.View{Style: core.Style{FlexDirection: core.Row, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{
				ui.Button{Text: "A−", Variant: ui.ButtonGhost, OnPress: func() { s.bumpFont(-1) }},
				core.Text{ContentFunc: func() string { return fmt.Sprintf("%d pt", s.settings.Get().FontSize) }},
				ui.Button{Text: "A+", Variant: ui.ButtonGhost, OnPress: func() { s.bumpFont(1) }},
			}}),
			row("Theme", core.View{Style: core.Style{FlexDirection: core.Row, Gap: 4}, Children: themeSeg()}),
			row("Auto-save", ui.Switch{
				Checked:  func() bool { return s.settings.Get().AutoSave },
				OnChange: func(v bool) { st := s.settings.Get(); st.AutoSave = v; s.settings.Set(st); s.persist() },
				Label:    "Save on edit",
			}),
			row("File pane", ui.Switch{
				Checked:  func() bool { return s.settings.Get().ShowFiles },
				OnChange: func(v bool) { st := s.settings.Get(); st.ShowFiles = v; s.settings.Set(st); s.persist() },
				Label:    "Show files",
			}),
			row("Outline pane", ui.Switch{
				Checked:  func() bool { return s.settings.Get().ShowOutline },
				OnChange: func(v bool) { st := s.settings.Get(); st.ShowOutline = v; s.settings.Set(st); s.persist() },
				Label:    "Show outline",
			}),
			core.Text{ContentFunc: func() string {
				return "Data folder: " + s.dir + "  ·  MarkNSGo " + version
			}, StyleFunc: ui.Colored(colors.Muted)},
		},
	}
}

func (s *AppState) setTheme(t string) {
	st := s.settings.Get()
	st.Theme = t
	s.settings.Set(st)
	s.persist()
}

func (s *AppState) bumpFont(delta int) {
	st := s.settings.Get()
	st.FontSize += delta
	if st.FontSize < 10 {
		st.FontSize = 10
	}
	if st.FontSize > 32 {
		st.FontSize = 32
	}
	s.settings.Set(st)
	s.persist()
}
