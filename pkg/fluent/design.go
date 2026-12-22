// SPDX-License-Identifier: Apache-2.0

package fluent

import "path/filepath"

// FontSource is one explicit font asset for a typography weight role. Either
// Data (loaded in memory with App.LoadFontBytes, no temporary files) or Path
// (loaded with App.LoadFontFile) supplies the face; Data wins when both are
// set and a failing Data load falls back to Path. Name is the diagnostic label
// reported by LoadedFontVariants (defaults to the file basename or "bytes").
type FontSource struct {
	Name string
	Path string
	Data []byte
}

// FontSourceFromBytes builds an in-memory FontSource. The bytes are copied so
// later caller mutation cannot affect a Kit.
func FontSourceFromBytes(name string, data []byte) FontSource {
	return FontSource{Name: name, Data: append([]byte(nil), data...)}
}

// FontSourceFromPath builds a FontSource referencing an existing font file.
func FontSourceFromPath(path string) FontSource {
	return FontSource{Name: filepath.Base(path), Path: path}
}

// FontSpec lists the explicit font sources and system/platform font files
// loaded into an App during Install, in preference order. The kit never bundles
// Microsoft font binaries: explicit Sources (for example app-bundled/open
// fonts loaded from bytes or paths) are tried first, then Files searched in the
// configured font directory or platform font directories, then platform UI
// font fallbacks, and finally wenyi's default font. Missing files or invalid
// sources are skipped and text degrades predictably to the next available face.
type FontSpec struct {
	// RegularSources/SemiboldSources/BoldSources are explicit sources tried
	// before the corresponding Files lists for weights 400/600/700.
	RegularSources  []FontSource
	SemiboldSources []FontSource
	BoldSources     []FontSource
	// RegularFiles is tried in order for weight 400 (Segoe UI Variable first,
	// then static Segoe UI; entries may be file names or absolute paths).
	RegularFiles []string
	// SemiboldFiles is tried in order for weight 600.
	SemiboldFiles []string
	// BoldFiles is tried in order for weight 700.
	BoldFiles []string
}

// DefaultFontSpec returns the WinUI 3 / Fluent 2 system font preference list:
// Segoe UI Variable (SegUIVar.ttf) with static Segoe UI fallback on Windows,
// plus the platform UI font fallback chain when no explicit font directory is
// configured (see docs/fluent-design.md).
func DefaultFontSpec() FontSpec {
	return FontSpec{
		RegularFiles:  []string{"SegUIVar.ttf", "segoeui.ttf"},
		SemiboldFiles: []string{"seguisb.ttf"},
		BoldFiles:     []string{"segoeuib.ttf"},
	}
}

func cloneFontSources(sources []FontSource) []FontSource {
	if sources == nil {
		return nil
	}
	out := make([]FontSource, len(sources))
	for i, src := range sources {
		out[i] = FontSource{
			Name: src.Name,
			Path: src.Path,
			Data: append([]byte(nil), src.Data...),
		}
	}
	return out
}

func (f FontSpec) clone() FontSpec {
	return FontSpec{
		RegularSources:  cloneFontSources(f.RegularSources),
		SemiboldSources: cloneFontSources(f.SemiboldSources),
		BoldSources:     cloneFontSources(f.BoldSources),
		RegularFiles:    append([]string(nil), f.RegularFiles...),
		SemiboldFiles:   append([]string(nil), f.SemiboldFiles...),
		BoldFiles:       append([]string(nil), f.BoldFiles...),
	}
}

func (f *FontSpec) addSource(weight int, source FontSource) {
	if f == nil {
		return
	}
	copied := FontSource{Name: source.Name, Path: source.Path, Data: append([]byte(nil), source.Data...)}
	switch {
	case weight >= FontWeightBold:
		f.BoldSources = append(f.BoldSources, copied)
	case weight >= FontWeightSemibold:
		f.SemiboldSources = append(f.SemiboldSources, copied)
	default:
		f.RegularSources = append(f.RegularSources, copied)
	}
}

// WithFontSource appends an explicit font source for a typography weight
// (FontWeightRegular, FontWeightSemibold or FontWeightBold; other weights map
// to the nearest role: >=700 bold, >=600 semibold, else regular). Sources are
// tried before the system/platform file chain and are copied into the Kit.
func WithFontSource(weight int, source FontSource) Option {
	return func(k *Kit) {
		if k != nil {
			k.design.Fonts.addSource(weight, source)
		}
	}
}

// Design is the explicit, data-driven WinUI 3 / Fluent 2 design-system
// configuration owned by a Kit: official palette values, the shared metrics
// ramp, the system icon mapping and the font file preferences. It is copied
// into each Kit; there is no ambient design, global theme, theme switching or
// package-global registry. Components derive their geometry, typography,
// iconography and visual states from the Design of the Kit that built them.
type Design struct {
	Palette Palette
	Metrics Metrics
	Icons   IconSet
	Fonts   FontSpec
	// Motion carries explicit per-Kit motion duration/easing tokens.
	Motion MotionSpec
	// Appearance carries explicit OS appearance facts (color scheme, high
	// contrast, reduced motion, accent/system colors) when the Design was
	// derived from a wenyi.SystemTheme via DesignFromSystem. It is value data
	// owned by the Design, not an ambient theme.
	Appearance SystemAppearance
}

// WinUIDesign returns the default WinUI 3 / Fluent 2 design for an explicit
// palette. Start from this value, adjust fields on the copy and pass it to
// WithDesign or Kit.WithDesign to customize one Kit without touching others.
func WinUIDesign(p Palette) Design {
	if p == (Palette{}) {
		p = LightPalette()
	}
	return Design{
		Palette: p,
		Metrics: WinUIMetrics(),
		Icons:   DefaultIconSet(),
		Fonts:   DefaultFontSpec(),
		Motion:  DefaultMotionSpec(),
	}
}

// WithPalette returns a copy of the design with a different explicit palette
// and all other metric/icon/font configuration preserved.
func (d Design) WithPalette(p Palette) Design {
	d = d.clone()
	if p != (Palette{}) {
		d.Palette = p
	}
	return normalizeDesign(d)
}

// clone deep-copies the reference-typed parts of a Design so a caller's copy
// can never mutate a Kit's configuration after construction.
func (d Design) clone() Design {
	out := d
	out.Icons = d.Icons.clone()
	out.Fonts = d.Fonts.clone()
	return out
}

// normalizeDesign fills zero sections from the WinUI 3 defaults and clones
// maps/slices so every Kit owns an isolated configuration value.
func normalizeDesign(d Design) Design {
	defaults := WinUIDesign(LightPalette())
	d = d.clone()
	if d.Palette == (Palette{}) {
		d.Palette = LightPalette()
	}
	if d.Motion == (MotionSpec{}) {
		d.Motion = defaults.Motion
	}
	dm := defaults.Metrics
	if d.Metrics == (Metrics{}) {
		d.Metrics = dm
	} else {
		m := d.Metrics
		if m.Density == "" {
			m.Density = ComfortableDensity
		}
		if m.FocusRingWidth <= 0 {
			m.FocusRingWidth = dm.FocusRingWidth
		}
		if m.Icon == (IconMetrics{}) {
			m.Icon = dm.Icon
		}
		if m.Button == (ButtonMetrics{}) {
			m.Button = dm.Button
		}
		if m.Input == (InputMetrics{}) {
			m.Input = dm.Input
		}
		if m.TextArea == (TextAreaMetrics{}) {
			m.TextArea = dm.TextArea
		}
		if m.Choice == (ChoiceMetrics{}) {
			m.Choice = dm.Choice
		}
		if m.Switch == (SwitchMetrics{}) {
			m.Switch = dm.Switch
		}
		if m.Slider == (SliderMetrics{}) {
			m.Slider = dm.Slider
		}
		if m.Progress == (ProgressMetrics{}) {
			m.Progress = dm.Progress
		}
		if m.Spinner == (SpinnerMetrics{}) {
			m.Spinner = dm.Spinner
		}
		if m.Badge == (BadgeMetrics{}) {
			m.Badge = dm.Badge
		}
		if m.Tag == (TagMetrics{}) {
			m.Tag = dm.Tag
		}
		if m.Avatar == (AvatarMetrics{}) {
			m.Avatar = dm.Avatar
		}
		if m.Skeleton == (SkeletonMetrics{}) {
			m.Skeleton = dm.Skeleton
		}
		if m.Expander == (ExpanderMetrics{}) {
			m.Expander = dm.Expander
		}
		if m.Card == (CardMetrics{}) {
			m.Card = dm.Card
		}
		if m.Tabs == (TabsMetrics{}) {
			m.Tabs = dm.Tabs
		}
		if m.Field == (FieldMetrics{}) {
			m.Field = dm.Field
		}
		if m.InfoBar == (InfoBarMetrics{}) {
			m.InfoBar = dm.InfoBar
		}
		if m.Dialog == (DialogMetrics{}) {
			m.Dialog = dm.Dialog
		}
		if m.Tooltip == (TooltipMetrics{}) {
			m.Tooltip = dm.Tooltip
		}
		if m.Divider == (DividerMetrics{}) {
			m.Divider = dm.Divider
		}
		if m.ListView == (ListViewMetrics{}) {
			m.ListView = dm.ListView
		}
		if m.Scrollbar == (ScrollbarMetrics{}) {
			m.Scrollbar = dm.Scrollbar
		}
		d.Metrics = m
	}
	if len(d.Icons.Glyphs) == 0 && len(d.Icons.Symbols) == 0 && len(d.Icons.Aliases) == 0 && len(d.Icons.Legacy) == 0 {
		d.Icons = defaults.Icons
	} else {
		if len(d.Icons.Files) == 0 {
			d.Icons.Files = append([]string(nil), defaults.Icons.Files...)
		}
		if d.Icons.Glyphs == nil {
			d.Icons.Glyphs = make(map[string]rune)
		}
		if d.Icons.FilledGlyphs == nil {
			d.Icons.FilledGlyphs = make(map[string]rune)
		}
		if d.Icons.Symbols == nil {
			d.Icons.Symbols = make(map[string]string)
		}
		if d.Icons.FilledSymbols == nil {
			d.Icons.FilledSymbols = make(map[string]string)
		}
		if d.Icons.Aliases == nil {
			d.Icons.Aliases = make(map[string]string)
		}
		if d.Icons.Legacy == nil {
			d.Icons.Legacy = make(map[string]string)
		}
		if d.Icons.Vectors == nil {
			// Keep the bundled vector provider when a caller only overrides
			// glyphs/symbols; an explicit non-nil empty map disables it.
			d.Icons.Vectors = defaults.Icons.clone().Vectors
		}
	}
	if len(d.Fonts.RegularFiles) == 0 && len(d.Fonts.SemiboldFiles) == 0 && len(d.Fonts.BoldFiles) == 0 &&
		len(d.Fonts.RegularSources) == 0 && len(d.Fonts.SemiboldSources) == 0 && len(d.Fonts.BoldSources) == 0 {
		d.Fonts = defaults.Fonts
	}
	return d
}

// WithDesign sets an explicit design configuration (palette, metrics, icon
// mapping and font preferences) on a Kit. The value is copied; later changes
// to caller-owned maps or slices do not affect the Kit.
func WithDesign(d Design) Option {
	return func(k *Kit) {
		if k != nil {
			k.design = normalizeDesign(d)
		}
	}
}

// Design returns a copy of the explicit design configuration owned by this Kit.
func (k *Kit) Design() Design {
	if k == nil {
		return WinUIDesign(LightPalette())
	}
	return k.design.clone()
}
