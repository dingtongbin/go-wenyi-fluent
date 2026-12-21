// SPDX-License-Identifier: Apache-2.0

package fluent

import "testing"

func TestWinUIMetricsControlRampConsistency(t *testing.T) {
	m := WinUIMetrics()
	if m.FocusRingWidth != StrokeThick {
		t.Errorf("FocusRingWidth = %v, want %v", m.FocusRingWidth, StrokeThick)
	}
	if m.Density != ComfortableDensity {
		t.Errorf("Density = %q, want comfortable", m.Density)
	}
	if m.Icon.Small != 16 || m.Icon.Medium != 20 || m.Icon.Large != 24 {
		t.Errorf("Icon size ramp = %+v, want 16/20/24", m.Icon)
	}
	wantHeights := map[Size]float32{SizeSmall: 24, SizeMedium: 32, SizeLarge: 40}
	wantIcons := map[Size]float32{SizeSmall: 16, SizeMedium: 20, SizeLarge: 24}
	for size, want := range wantHeights {
		button := m.Button.Sizes.For(size)
		input := m.Input.Sizes.For(size)
		choice := m.Choice.For(size)
		sw := m.Switch.For(size)
		slider := m.Slider.For(size)
		for name, got := range map[string]float32{
			"button": button.Height,
			"input":  input.Height,
			"choice": choice.Height,
			"switch": sw.Height,
			"slider": slider.Height,
		} {
			if got != want {
				t.Errorf("%s %s height = %v, want %v", size, name, got, want)
			}
		}
		if button.Radius != RadiusMedium || input.Radius != RadiusMedium || choice.Radius != RadiusMedium {
			t.Errorf("%s shared control radius is not RadiusMedium", size)
		}
		if button.IconSize != wantIcons[size] {
			t.Errorf("%s button icon size = %v, want %v", size, button.IconSize, wantIcons[size])
		}
	}
	// Same-size Buttons and TextBoxes share exact height/padding/radius.
	for size, spec := range map[Size]SizeSpec{
		SizeSmall: m.Button.Sizes.Small, SizeMedium: m.Button.Sizes.Medium, SizeLarge: m.Button.Sizes.Large,
	} {
		if in := m.Input.Sizes.For(size); in.Height != spec.Height || in.Radius != spec.Radius {
			t.Errorf("%s input recipe %+v does not match button height/radius %+v", size, in, spec)
		}
	}
	// WinUI 3 checkbox/radio indicator ladder and switch tracks.
	if m.Choice.Small.Indicator != 16 || m.Choice.Medium.Indicator != 20 || m.Choice.Large.Indicator != 24 {
		t.Errorf("choice indicator ladder = %v/%v/%v, want 16/20/24",
			m.Choice.Small.Indicator, m.Choice.Medium.Indicator, m.Choice.Large.Indicator)
	}
	if m.Switch.Medium.TrackWidth != 40 || m.Switch.Medium.TrackHeight != 20 || m.Switch.Medium.ThumbSize != 18 {
		t.Errorf("medium switch track = %+v, want 40x20 with 18px thumb", m.Switch.Medium)
	}
	if m.Switch.Small.TrackWidth != 32 || m.Switch.Small.TrackHeight != 16 || m.Switch.Small.ThumbSize != 14 {
		t.Errorf("small switch track = %+v, want 32x16 with 14px thumb", m.Switch.Small)
	}
	if m.Progress.ThicknessMedium != 2 || m.Progress.ThicknessLarge != 4 {
		t.Errorf("progress thickness = %v/%v, want 2/4", m.Progress.ThicknessMedium, m.Progress.ThicknessLarge)
	}
	if m.Card.Medium.Padding != 12 || m.Card.Medium.Radius != RadiusMedium || m.Card.Large.Padding != 16 {
		t.Errorf("card metrics = %+v", m.Card)
	}
	if m.Tabs.Medium.Height != 44 || m.Tabs.Medium.UnderlineHeight != 3 || m.Tabs.Medium.UnderlineInset != 12 {
		t.Errorf("medium tabs metrics = %+v", m.Tabs.Medium)
	}
	if m.Expander.HeaderHeight != 48 || m.Expander.PaddingH != 12 || m.Expander.ChevronSize != 16 {
		t.Errorf("expander metrics = %+v, want header 48 / padding 12 / chevron 16", m.Expander)
	}
	if m.Skeleton.TextHeight != 12 || m.Skeleton.CircleSize != 32 || m.Skeleton.LineGap != 8 {
		t.Errorf("skeleton metrics = %+v, want 12/32/8", m.Skeleton)
	}
	if m.Avatar.Medium != 32 || m.Avatar.Small != 24 || m.Avatar.Large != 40 || m.Avatar.PresenceMedium != 12 {
		t.Errorf("avatar metrics = %+v, want 24/32/40 and presence 10/12/16", m.Avatar)
	}
	if m.Tag.Medium.Height != 28 || m.Tag.Small.Height != 24 || m.Tag.Large.Height != 32 {
		t.Errorf("tag metrics = %+v, want 24/28/32 heights", m.Tag)
	}
	if m.ListView.Small.ItemHeight != 28 || m.ListView.Medium.ItemHeight != 32 ||
		m.ListView.Large.ItemHeight != 36 || m.ListView.DefaultHeight != 240 {
		t.Errorf("listview metrics = %+v, want 28/32/36 row ramp and 240 default height", m.ListView)
	}
	for _, size := range []Size{SizeSmall, SizeMedium, SizeLarge} {
		if spec := m.ListView.For(size); spec.Role != Body1 {
			t.Errorf("listview %s role = %q, want Body1", size, spec.Role)
		}
	}
}

func TestIconSetMappingCompletenessAndResolution(t *testing.T) {
	icons := DefaultIconSet()
	if len(icons.Glyphs) == 0 {
		t.Fatal("default icon set has no glyphs")
	}
	for name := range icons.Glyphs {
		if symbol := icons.Symbols[name]; symbol == "" {
			t.Errorf("icon %q has no deterministic symbol fallback", name)
		}
	}
	for name := range icons.FilledGlyphs {
		if _, ok := icons.Glyphs[name]; !ok {
			t.Errorf("filled icon %q has no regular glyph", name)
		}
		if symbol := icons.FilledSymbols[name]; symbol == "" {
			t.Errorf("filled icon %q has no deterministic symbol fallback", name)
		}
	}
	for alias, target := range icons.Aliases {
		if _, ok := icons.Glyphs[target]; !ok {
			t.Errorf("alias %q targets unknown icon %q", alias, target)
		}
	}
	for legacy, target := range icons.Legacy {
		if _, ok := icons.Glyphs[target]; !ok {
			t.Errorf("legacy glyph %q targets unknown icon %q", legacy, target)
		}
	}
	cases := map[string]string{
		"add":              "add",
		"ADD":              "add",
		"Add":              "add",
		"chevron-down":     "chevrondown",
		"chevronDown":      "chevrondown",
		"ChevronDown":      "chevrondown",
		"favorite-star":    "favoritestar",
		"favoriteStarFill": "favoritestarfill",
		"＋":                "add",
		"✎":                "edit",
		"⋯":                "more",
		"◐":                "contrast",
		"⌫":                "backspace",
	}
	for input, want := range cases {
		got, ok, _ := icons.iconCanonical(input)
		if !ok || got != want {
			t.Errorf("iconCanonical(%q) = %q/%v, want %q", input, got, ok, want)
		}
	}
	if got, ok, _ := icons.iconCanonical("not-an-icon"); ok || got != "" {
		t.Errorf("arbitrary text resolved as icon %q", got)
	}
	// A raw PUA code point reverses to the canonical entry so the fallback
	// symbol remains available when no icon font is installed.
	if got, ok, _ := icons.iconCanonical("\uE710"); !ok || got != "add" {
		t.Errorf("PUA E710 canonical = %q/%v, want add", got, ok)
	}
	if _, ok, raw := icons.iconCanonical("\uE123"); ok || raw != 0xE123 {
		t.Errorf("unknown PUA = ok:%v raw:%U", ok, raw)
	}
}

func TestDesignNormalizationAndIsolation(t *testing.T) {
	zero := normalizeDesign(Design{})
	if zero.Palette != LightPalette() {
		t.Errorf("zero Design did not normalize to light palette")
	}
	if zero.Metrics != WinUIMetrics() {
		t.Errorf("zero Design did not normalize to WinUI metrics")
	}
	if len(zero.Icons.Glyphs) == 0 || len(zero.Fonts.RegularFiles) == 0 {
		t.Errorf("zero Design did not normalize icons/fonts")
	}
	if zero.Fonts.RegularFiles[0] != "SegUIVar.ttf" || zero.Fonts.RegularFiles[1] != "segoeui.ttf" {
		t.Errorf("default regular font preference = %v, want SegUIVar then segoeui", zero.Fonts.RegularFiles)
	}

	d := WinUIDesign(DarkPalette())
	d.Metrics.Button.Sizes.Medium.Height = 36
	d.Icons.Glyphs["add"] = 0xE000
	d.Fonts.RegularFiles[0] = "custom.ttf"
	k := New(WithDesign(d))
	// Mutating caller-owned values after New must not affect the Kit.
	d.Metrics.Button.Sizes.Medium.Height = 99
	d.Icons.Glyphs["add"] = 0xE001
	d.Fonts.RegularFiles[0] = "mutated.ttf"
	got := k.Design()
	if got.Metrics.Button.Sizes.Medium.Height != 36 {
		t.Errorf("kit metrics mutated through caller design copy: %v", got.Metrics.Button.Sizes.Medium.Height)
	}
	if got.Icons.Glyphs["add"] != 0xE000 {
		t.Errorf("kit icon map mutated through caller design copy: %U", got.Icons.Glyphs["add"])
	}
	if got.Fonts.RegularFiles[0] != "custom.ttf" {
		t.Errorf("kit font list mutated through caller design copy: %v", got.Fonts.RegularFiles)
	}
	if got.Palette != DarkPalette() {
		t.Errorf("kit palette = %v, want DarkPalette", got.Palette.Name)
	}
	// Design() returns a copy as well.
	got.Icons.Glyphs["add"] = 0xE002
	if again := k.Design(); again.Icons.Glyphs["add"] != 0xE000 {
		t.Errorf("Design() exposed mutable kit icon map")
	}
	// WithPalette preserves custom metrics/icons/fonts.
	derived := k.WithPalette(LightPalette())
	dd := derived.Design()
	if dd.Palette != LightPalette() || dd.Metrics.Button.Sizes.Medium.Height != 36 {
		t.Errorf("WithPalette did not preserve custom design: %+v", dd.Metrics.Button.Sizes.Medium)
	}
	if k.Palette() != DarkPalette() {
		t.Errorf("WithPalette mutated original kit palette")
	}
}

func TestRecipesResolveStateColorsFromPalette(t *testing.T) {
	light := WinUIDesign(LightPalette())
	dark := WinUIDesign(DarkPalette())
	primary := light.ButtonRecipe(ButtonPrimary, SizeMedium)
	if primary.Height != 32 || primary.MinWidth != 96 || primary.IconSize != 20 || primary.IconGap != 6 {
		t.Errorf("primary medium recipe geometry = %+v", primary)
	}
	if primary.States.Rest.Background != light.Palette.BrandBackground ||
		primary.States.Hover.Background != light.Palette.BrandBackgroundHover ||
		primary.States.Pressed.Background != light.Palette.BrandBackgroundPressed {
		t.Errorf("primary button states do not follow palette brand ramp")
	}
	if primary.States.Focus.Border != light.Palette.StrokeFocus2 {
		t.Errorf("button focus border = %+v, want StrokeFocus2", primary.States.Focus.Border)
	}
	secondary := light.ButtonRecipe(ButtonSecondary, SizeSmall)
	if secondary.Height != 24 || secondary.Role != Caption1 || secondary.States.Rest.Border != light.Palette.Stroke1 {
		t.Errorf("secondary small recipe = %+v", secondary)
	}
	input := light.InputRecipe(SizeMedium)
	if input.Height != 32 || input.PaddingLeft != 12 || input.PaddingRight != 12 ||
		input.States.Rest.Border != light.Palette.Stroke1 ||
		input.States.Hover.Border != light.Palette.Stroke1Hover ||
		input.States.Focus.Border != light.Palette.CompoundBrandStroke ||
		input.States.Invalid.Border != light.Palette.PaletteRedBorder2 ||
		input.States.Disabled.Border != light.Palette.StrokeDisabled {
		t.Errorf("input medium recipe = %+v", input)
	}
	tab := light.TabRecipe(SizeMedium)
	if tab.Height != 41 || tab.PaddingTop != 12 || tab.PaddingBottom != 9 ||
		tab.Role != Body1 {
		t.Errorf("tab medium recipe = %+v", tab)
	}
	dk := dark.InputRecipe(SizeMedium)
	if dk.States.Focus.Border != dark.Palette.CompoundBrandStroke || dk.States.Focus.Border == input.States.Focus.Border {
		t.Errorf("dark input focus color did not follow dark palette")
	}
	choice := light.ChoiceRecipe(SizeMedium)
	if choice.Height != 32 || choice.Indicator != 20 || choice.Gap != 8 || choice.Inset != 8 {
		t.Errorf("choice medium recipe = %+v", choice)
	}
	sw := light.SwitchRecipe(SizeLarge)
	if sw.Height != 40 || sw.TrackWidth != 48 || sw.TrackHeight != 24 || sw.ThumbSize != 22 {
		t.Errorf("switch large recipe = %+v", sw)
	}
	list := light.ListViewRecipe(SizeMedium)
	if list.ItemHeight != 32 || list.Role != Body1 || list.DefaultHeight != 240 ||
		list.Foreground != light.Palette.Foreground1 ||
		list.Background != light.Palette.Background1 ||
		list.HoverBackground != light.Palette.SubtleBackgroundHover ||
		list.PressedBackground != light.Palette.SubtleBackgroundPressed ||
		list.SelectedBackground != light.Palette.SubtleBackgroundSelected ||
		list.FocusBorder != light.Palette.StrokeFocus2 {
		t.Errorf("listview light medium recipe = %+v", list)
	}
	dkList := dark.ListViewRecipe(SizeLarge)
	if dkList.ItemHeight != 36 || dkList.Role != Body1 ||
		dkList.Foreground != dark.Palette.Foreground1 ||
		dkList.Background != dark.Palette.Background1 ||
		dkList.HoverBackground != dark.Palette.SubtleBackgroundHover ||
		dkList.Background == list.Background || dkList.Foreground == list.Foreground {
		t.Errorf("listview dark large recipe = %+v", dkList)
	}
}
