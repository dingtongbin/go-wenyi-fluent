// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ColorFormat selects the display format of a ColorPicker input. Parsing
// accepts hex, rgb()/rgba() and hsv()/hsva() text regardless of this setting.
type ColorFormat string

const (
	ColorFormatHex ColorFormat = "hex"
	ColorFormatRGB ColorFormat = "rgb"
	ColorFormatHSV ColorFormat = "hsv"
)

// ColorPickerProps configures k.ColorPicker and the registered
// "<namespace>.colorpicker" factory. Alpha enables the alpha channel in
// formatting/parsing and the popup alpha slider; when false alpha is forced
// opaque. Presets overrides the default preset palette; Recent seeds the
// recent swatch list and RecentMax caps it (default 8).
type ColorPickerProps struct {
	Value        wenyi.Color
	Format       ColorFormat
	Alpha        bool
	Presets      []wenyi.Color
	Recent       []wenyi.Color
	RecentMax    int
	Placeholder  string
	Label        string
	SwatchLabel  string
	Size         Size
	Invalid      bool
	Disabled     bool
	Width        float32
	MinWidth     float32
	MaxWidth     float32
	Height       float32
	Grow         bool
	OnChange     func(wenyi.Color)
	OnTextChange func(text string)
	OnRecent     func(colors []wenyi.Color)
	OnReady      func(*ColorPickerController)
	DebugName    string

	valueSet   bool
	presetsSet bool
}

// ColorPickerOption configures k.ColorPicker.
type ColorPickerOption interface{ applyColorPicker(*ColorPickerProps) }

type colorPickerSwatch struct {
	color  wenyi.Color
	button *wenyi.Element
	base   wenyi.Style
}

// ColorPickerController exposes programmatic control over a ColorPicker.
type ColorPickerController struct {
	valueFn    func() wenyi.Color
	setValueFn func(wenyi.Color)
	textFn     func() string
	setTextFn  func(string)
	recentFn   func() []wenyi.Color
	openFn     func() bool
	setOpenFn  func(bool)
}

// Value returns the current normalized color.
func (c *ColorPickerController) Value() wenyi.Color {
	if c == nil || c.valueFn == nil {
		return wenyi.Color{}
	}
	return c.valueFn()
}

// SetValue commits a color (alpha normalized to opaque when Alpha is off) and
// emits OnChange when it changes.
func (c *ColorPickerController) SetValue(color wenyi.Color) {
	if c != nil && c.setValueFn != nil {
		c.setValueFn(color)
	}
}

// Text returns the current input text.
func (c *ColorPickerController) Text() string {
	if c == nil || c.textFn == nil {
		return ""
	}
	return c.textFn()
}

// SetText updates the input text and parses/validates it like typing.
func (c *ColorPickerController) SetText(text string) {
	if c != nil && c.setTextFn != nil {
		c.setTextFn(text)
	}
}

// Recent returns a copy of the recent swatch colors.
func (c *ColorPickerController) Recent() []wenyi.Color {
	if c == nil || c.recentFn == nil {
		return nil
	}
	return c.recentFn()
}

// Open reports whether the swatch popup is open.
func (c *ColorPickerController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// SetOpen opens or closes the swatch popup.
func (c *ColorPickerController) SetOpen(open bool) {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(open)
	}
}

// Close closes the swatch popup and restores input focus.
func (c *ColorPickerController) Close() {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(false)
	}
}

type colorPickerValueOption struct {
	color wenyi.Color
}

func (o colorPickerValueOption) applyColorPicker(p *ColorPickerProps) {
	p.Value = o.color
	p.valueSet = true
}

// ColorPickerValue sets the initial color explicitly (including transparent
// black when alpha is enabled).
func ColorPickerValue(color wenyi.Color) colorPickerValueOption {
	return colorPickerValueOption{color: color}
}

type colorPickerFormatOption ColorFormat

func (o colorPickerFormatOption) applyColorPicker(p *ColorPickerProps) { p.Format = ColorFormat(o) }

// ColorPickerFormat selects the display format (hex, rgb or hsv; default hex).
func ColorPickerFormat(format ColorFormat) colorPickerFormatOption {
	return colorPickerFormatOption(format)
}

type colorPickerAlphaOption bool

func (o colorPickerAlphaOption) applyColorPicker(p *ColorPickerProps) { p.Alpha = bool(o) }

// ColorPickerAlpha enables explicit alpha channel formatting/parsing and the
// popup alpha slider.
func ColorPickerAlpha(v bool) colorPickerAlphaOption { return colorPickerAlphaOption(v) }

type colorPickerPresetsOption []wenyi.Color

func (o colorPickerPresetsOption) applyColorPicker(p *ColorPickerProps) {
	p.Presets = append([]wenyi.Color(nil), []wenyi.Color(o)...)
	p.presetsSet = true
}

// ColorPickerPresets overrides the default preset swatches.
func ColorPickerPresets(colors ...wenyi.Color) colorPickerPresetsOption {
	return colorPickerPresetsOption(append([]wenyi.Color(nil), colors...))
}

type colorPickerRecentOption []wenyi.Color

func (o colorPickerRecentOption) applyColorPicker(p *ColorPickerProps) {
	p.Recent = append([]wenyi.Color(nil), []wenyi.Color(o)...)
}

// ColorPickerRecent seeds the recent swatch list.
func ColorPickerRecent(colors ...wenyi.Color) colorPickerRecentOption {
	return colorPickerRecentOption(append([]wenyi.Color(nil), colors...))
}

type colorPickerRecentMaxOption int

func (o colorPickerRecentMaxOption) applyColorPicker(p *ColorPickerProps) { p.RecentMax = int(o) }

// ColorPickerRecentMax caps the recent swatch list (default 8, clamped 1-32).
func ColorPickerRecentMax(n int) colorPickerRecentMaxOption { return colorPickerRecentMaxOption(n) }

type colorPickerPlaceholderOption string

func (o colorPickerPlaceholderOption) applyColorPicker(p *ColorPickerProps) {
	p.Placeholder = string(o)
}

// ColorPickerPlaceholder overrides the input placeholder ("Enter a color").
func ColorPickerPlaceholder(text string) colorPickerPlaceholderOption {
	return colorPickerPlaceholderOption(text)
}

type colorPickerLabelOption string

func (o colorPickerLabelOption) applyColorPicker(p *ColorPickerProps) { p.Label = string(o) }

// ColorPickerLabel sets the accessible input name ("Color").
func ColorPickerLabel(label string) colorPickerLabelOption { return colorPickerLabelOption(label) }

type colorPickerSwatchLabelOption string

func (o colorPickerSwatchLabelOption) applyColorPicker(p *ColorPickerProps) {
	p.SwatchLabel = string(o)
}

// ColorPickerSwatchLabel sets the swatch trigger accessible name ("Choose
// color").
func ColorPickerSwatchLabel(label string) colorPickerSwatchLabelOption {
	return colorPickerSwatchLabelOption(label)
}

type colorPickerChangeOption struct{ fn func(wenyi.Color) }

func (o colorPickerChangeOption) applyColorPicker(p *ColorPickerProps) { p.OnChange = o.fn }

// OnColorPickerChange registers a callback invoked when the parsed color
// changes.
func OnColorPickerChange(fn func(wenyi.Color)) colorPickerChangeOption {
	return colorPickerChangeOption{fn: fn}
}

type colorPickerRecentChangeOption struct{ fn func([]wenyi.Color) }

func (o colorPickerRecentChangeOption) applyColorPicker(p *ColorPickerProps) { p.OnRecent = o.fn }

// OnColorPickerRecent registers a callback invoked with a copy of the recent
// swatch list when it changes.
func OnColorPickerRecent(fn func([]wenyi.Color)) colorPickerRecentChangeOption {
	return colorPickerRecentChangeOption{fn: fn}
}

type colorPickerControlOption struct{ fn func(*ColorPickerController) }

func (o colorPickerControlOption) applyColorPicker(p *ColorPickerProps) { p.OnReady = o.fn }

// ColorPickerControl receives a controller for programmatic value/text/recent/
// popup control.
func ColorPickerControl(fn func(*ColorPickerController)) colorPickerControlOption {
	return colorPickerControlOption{fn: fn}
}

func (s Size) applyColorPicker(p *ColorPickerProps)             { p.Size = s }
func (o widthOption) applyColorPicker(p *ColorPickerProps)      { p.Width = float32(o) }
func (o minWidthOption) applyColorPicker(p *ColorPickerProps)   { p.MinWidth = float32(o) }
func (o maxWidthOption) applyColorPicker(p *ColorPickerProps)   { p.MaxWidth = float32(o) }
func (o heightOption) applyColorPicker(p *ColorPickerProps)     { p.Height = float32(o) }
func (o growOption) applyColorPicker(p *ColorPickerProps)       { p.Grow = bool(o) }
func (o disabledOption) applyColorPicker(p *ColorPickerProps)   { p.Disabled = true }
func (o invalidOption) applyColorPicker(p *ColorPickerProps)    { p.Invalid = true }
func (o textChangeOption) applyColorPicker(p *ColorPickerProps) { p.OnTextChange = o.fn }

var (
	_ ColorPickerOption = SizeMedium
	_ ColorPickerOption = Width(0)
	_ ColorPickerOption = MinWidth(0)
	_ ColorPickerOption = MaxWidth(0)
	_ ColorPickerOption = Height(0)
	_ ColorPickerOption = Grow()
	_ ColorPickerOption = Disabled()
	_ ColorPickerOption = Invalid()
	_ ColorPickerOption = OnTextChange(nil)
	_ ColorPickerOption = ColorPickerValue(wenyi.Color{})
	_ ColorPickerOption = ColorPickerFormat(ColorFormatHex)
	_ ColorPickerOption = ColorPickerAlpha(false)
	_ ColorPickerOption = ColorPickerPresets()
	_ ColorPickerOption = ColorPickerRecent()
	_ ColorPickerOption = ColorPickerRecentMax(8)
	_ ColorPickerOption = ColorPickerPlaceholder("")
	_ ColorPickerOption = ColorPickerLabel("")
	_ ColorPickerOption = ColorPickerSwatchLabel("")
	_ ColorPickerOption = OnColorPickerChange(nil)
	_ ColorPickerOption = OnColorPickerRecent(nil)
	_ ColorPickerOption = ColorPickerControl(nil)
	_ ColorPickerOption = debugNameOption("")
)

var defaultColorPresets = []wenyi.Color{
	wenyi.RGBA(0, 0, 0, 255),
	wenyi.RGBA(255, 255, 255, 255),
	wenyi.RGBA(128, 128, 128, 255),
	wenyi.RGBA(209, 52, 56, 255),
	wenyi.RGBA(247, 99, 12, 255),
	wenyi.RGBA(255, 185, 0, 255),
	wenyi.RGBA(16, 124, 16, 255),
	wenyi.RGBA(0, 153, 188, 255),
	wenyi.RGBA(0, 120, 212, 255),
	wenyi.RGBA(135, 100, 184, 255),
	wenyi.RGBA(232, 17, 35, 255),
	wenyi.RGBA(93, 63, 49, 255),
}

func normalizeColor(c wenyi.Color, alpha bool) wenyi.Color {
	if !alpha {
		c.A = 255
	}
	return c
}

func sameColor(a, b wenyi.Color, alpha bool) bool {
	if !alpha {
		return a.R == b.R && a.G == b.G && a.B == b.B
	}
	return a == b
}

func colorFormatAlpha(a uint8) string {
	v := math.Round(float64(a)/255.0*1000.0) / 1000.0
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func rgbToHSV(c wenyi.Color) (h, s, v float64) {
	r := float64(c.R) / 255.0
	g := float64(c.G) / 255.0
	b := float64(c.B) / 255.0
	maxV := math.Max(r, math.Max(g, b))
	minV := math.Min(r, math.Min(g, b))
	v = maxV
	delta := maxV - minV
	if maxV > 0 {
		s = delta / maxV
	}
	if delta <= 0 {
		return 0, s, v
	}
	switch maxV {
	case r:
		h = (g - b) / delta
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/delta + 2
	default:
		h = (r-g)/delta + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	if h >= 360 {
		h = 0
	}
	return h, s, v
}

func hsvToRGB(h, s, v float64, a uint8) wenyi.Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	if s < 0 {
		s = 0
	}
	if s > 1 {
		s = 1
	}
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	toByte := func(f float64) uint8 {
		return uint8(math.Round((f + m) * 255))
	}
	return wenyi.RGBA(toByte(r), toByte(g), toByte(b), a)
}

func formatPickerColor(c wenyi.Color, format ColorFormat, alpha bool) string {
	switch format {
	case ColorFormatRGB:
		if alpha {
			return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, colorFormatAlpha(c.A))
		}
		return fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B)
	case ColorFormatHSV:
		h, s, v := rgbToHSV(c)
		hi := int(math.Round(h)) % 360
		si := int(math.Round(s * 100))
		vi := int(math.Round(v * 100))
		if alpha {
			return fmt.Sprintf("hsva(%d, %d%%, %d%%, %s)", hi, si, vi, colorFormatAlpha(c.A))
		}
		return fmt.Sprintf("hsv(%d, %d%%, %d%%)", hi, si, vi)
	default:
		if alpha {
			return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
		}
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
}

func parseHexColor(text string, alpha bool) (wenyi.Color, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(text), "#")
	if len(s) != 3 && len(s) != 4 && len(s) != 6 && len(s) != 8 {
		return wenyi.Color{}, false
	}
	parseByte := func(pair string) (uint8, bool) {
		v, err := strconv.ParseUint(pair, 16, 8)
		if err != nil {
			return 0, false
		}
		return uint8(v), true
	}
	parseNibble := func(nib string) (uint8, bool) {
		v, err := strconv.ParseUint(nib, 16, 8)
		if err != nil {
			return 0, false
		}
		return uint8(v * 17), true
	}
	switch len(s) {
	case 3:
		r, ok1 := parseNibble(s[0:1])
		g, ok2 := parseNibble(s[1:2])
		b, ok3 := parseNibble(s[2:3])
		if !ok1 || !ok2 || !ok3 {
			return wenyi.Color{}, false
		}
		return normalizeColor(wenyi.RGBA(r, g, b, 255), alpha), true
	case 4:
		r, ok1 := parseNibble(s[0:1])
		g, ok2 := parseNibble(s[1:2])
		b, ok3 := parseNibble(s[2:3])
		a, ok4 := parseNibble(s[3:4])
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return wenyi.Color{}, false
		}
		return normalizeColor(wenyi.RGBA(r, g, b, a), alpha), true
	case 6:
		r, ok1 := parseByte(s[0:2])
		g, ok2 := parseByte(s[2:4])
		b, ok3 := parseByte(s[4:6])
		if !ok1 || !ok2 || !ok3 {
			return wenyi.Color{}, false
		}
		return normalizeColor(wenyi.RGBA(r, g, b, 255), alpha), true
	default:
		r, ok1 := parseByte(s[0:2])
		g, ok2 := parseByte(s[2:4])
		b, ok3 := parseByte(s[4:6])
		a, ok4 := parseByte(s[6:8])
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return wenyi.Color{}, false
		}
		return normalizeColor(wenyi.RGBA(r, g, b, a), alpha), true
	}
}

func parseRGBColor(text string, alpha bool) (wenyi.Color, bool) {
	trimmed := strings.TrimSpace(text)
	lower := strings.ToLower(trimmed)
	if !((strings.HasPrefix(lower, "rgb(") || strings.HasPrefix(lower, "rgba(")) && strings.HasSuffix(trimmed, ")")) {
		return wenyi.Color{}, false
	}
	inner := trimmed[strings.Index(trimmed, "(")+1 : len(trimmed)-1]
	parts := strings.Split(inner, ",")
	if len(parts) != 3 && len(parts) != 4 {
		return wenyi.Color{}, false
	}
	channels := [3]uint8{}
	for i := 0; i < 3; i++ {
		v, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || v < 0 || v > 255 {
			return wenyi.Color{}, false
		}
		channels[i] = uint8(v)
	}
	a := uint8(255)
	if len(parts) == 4 {
		v, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
		if err != nil || v < 0 || v > 1 || math.IsNaN(v) || math.IsInf(v, 0) {
			return wenyi.Color{}, false
		}
		a = uint8(math.Round(v * 255))
	}
	return normalizeColor(wenyi.RGBA(channels[0], channels[1], channels[2], a), alpha), true
}

func parseHSVColor(text string, alpha bool) (wenyi.Color, bool) {
	trimmed := strings.TrimSpace(text)
	lower := strings.ToLower(trimmed)
	if !((strings.HasPrefix(lower, "hsv(") || strings.HasPrefix(lower, "hsva(")) && strings.HasSuffix(trimmed, ")")) {
		return wenyi.Color{}, false
	}
	inner := trimmed[strings.Index(trimmed, "(")+1 : len(trimmed)-1]
	parts := strings.Split(inner, ",")
	if len(parts) != 3 && len(parts) != 4 {
		return wenyi.Color{}, false
	}
	h, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil || h < 0 || h > 360 || math.IsNaN(h) || math.IsInf(h, 0) {
		return wenyi.Color{}, false
	}
	parsePercent := func(raw string) (float64, bool) {
		s := strings.TrimSpace(raw)
		s = strings.TrimSuffix(s, "%")
		s = strings.TrimSpace(s)
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || v < 0 || v > 100 || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return v / 100.0, true
	}
	s, ok1 := parsePercent(parts[1])
	v, ok2 := parsePercent(parts[2])
	if !ok1 || !ok2 {
		return wenyi.Color{}, false
	}
	a := uint8(255)
	if len(parts) == 4 {
		av, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
		if err != nil || av < 0 || av > 1 || math.IsNaN(av) || math.IsInf(av, 0) {
			return wenyi.Color{}, false
		}
		a = uint8(math.Round(av * 255))
	}
	return normalizeColor(hsvToRGB(h, s, v, a), alpha), true
}

func parsePickerColor(text string, alpha bool) (wenyi.Color, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return wenyi.Color{}, false
	}
	lower := strings.ToLower(trimmed)
	switch {
	case strings.HasPrefix(lower, "rgb(") || strings.HasPrefix(lower, "rgba("):
		return parseRGBColor(trimmed, alpha)
	case strings.HasPrefix(lower, "hsv(") || strings.HasPrefix(lower, "hsva("):
		return parseHSVColor(trimmed, alpha)
	default:
		if strings.HasPrefix(trimmed, "#") {
			return parseHexColor(trimmed, alpha)
		}
		if c, ok := parseHexColor(trimmed, alpha); ok {
			return c, true
		}
		return wenyi.Color{}, false
	}
}

// ColorPicker builds a WinUI 3 / Fluent 2 color picker: a native Input with a
// leading color swatch trigger button, trailing chevron, hex/RGB/HSV
// formatting and parsing, optional alpha channel/slider, explicit preset and
// recent swatch palettes, validation styling and a clamped/flipped scene-root
// absolute swatch popup (the documented public absolute-layout fallback until
// wenyi exposes a generic overlay primitive).
func (k *Kit) ColorPicker(parent *wenyi.Element, opts ...ColorPickerOption) *wenyi.Element {
	props := ColorPickerProps{
		Format:      ColorFormatHex,
		Placeholder: "Enter a color",
		Label:       "Color",
		SwatchLabel: "Choose color",
		Size:        SizeMedium,
		RecentMax:   8,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyColorPicker(&props)
		}
	}
	return k.buildColorPicker(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildColorPicker(parent *wenyi.Element, props ColorPickerProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "colorpicker", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	spec := k.design.Metrics.Input.Sizes.For(size)
	iconSize := spec.IconSize
	if iconSize <= 0 {
		iconSize = k.design.Metrics.Icon.For(size)
	}
	format := props.Format
	if format != ColorFormatRGB && format != ColorFormatHSV {
		format = ColorFormatHex
	}
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "Enter a color"
	}
	label := props.Label
	if label == "" {
		label = "Color"
	}
	swatchLabel := props.SwatchLabel
	if swatchLabel == "" {
		swatchLabel = "Choose color"
	}
	alphaEnabled := props.Alpha
	recentMax := props.RecentMax
	if recentMax < 1 || recentMax > 32 {
		recentMax = 8
	}
	presets := append([]wenyi.Color(nil), defaultColorPresets...)
	if props.presetsSet || props.Presets != nil {
		presets = append([]wenyi.Color(nil), props.Presets...)
	}
	for i := range presets {
		presets[i] = normalizeColor(presets[i], alphaEnabled)
	}
	value := props.Value
	if !props.valueSet && value == (wenyi.Color{}) {
		value = wenyi.RGBA(0, 0, 0, 255)
	}
	value = normalizeColor(value, alphaEnabled)

	recent := make([]wenyi.Color, 0, recentMax)
	addRecentColor := func(c wenyi.Color) bool {
		c = normalizeColor(c, alphaEnabled)
		out := make([]wenyi.Color, 0, recentMax)
		out = append(out, c)
		for _, existing := range recent {
			if sameColor(existing, c, alphaEnabled) {
				continue
			}
			if len(out) >= recentMax {
				break
			}
			out = append(out, existing)
		}
		changed := len(out) != len(recent)
		if !changed {
			for i := range out {
				if out[i] != recent[i] {
					changed = true
					break
				}
			}
		}
		if changed {
			recent = out
			if props.OnRecent != nil {
				props.OnRecent(append([]wenyi.Color(nil), recent...))
			}
		}
		return changed
	}
	for _, c := range props.Recent {
		_ = addRecentColor(c)
	}

	// Input geometry: leading swatch trigger + trailing chevron + invalid slot.
	actionSize := recipe.Height - 2*recipe.BorderWidth
	if actionSize < 20 {
		actionSize = 20
	}
	swatchTriggerSize := actionSize - 4
	if swatchTriggerSize < 16 {
		swatchTriggerSize = 16
	}
	padLeft := recipe.PaddingLeft + actionSize + 6
	padRight := recipe.PaddingRight + iconSize + 6 + 20
	slotTop := (recipe.Height-iconSize)/2 - recipe.BorderWidth - recipe.PaddingTop
	if slotTop < 0 {
		slotTop = 0
	}
	actionTop := (recipe.Height-actionSize)/2 - recipe.BorderWidth - recipe.PaddingTop
	if actionTop < 0 {
		actionTop = 0
	}

	states := recipe.States
	visualInvalid := props.Invalid
	inputBaseStyle := func() wenyi.Style {
		colors := states
		border := colors.Rest.Border
		if visualInvalid {
			border = colors.Invalid.Border
		}
		base := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Height(recipe.Height).
			PaddingTRBL(recipe.PaddingTop, padRight, recipe.PaddingBottom+recipe.BorderWidth, padLeft).
			MinWidth(recipe.MinWidth).
			Background(colors.Rest.Background).
			BorderWidthTRBL(recipe.BorderWidth, recipe.BorderWidth, 0, recipe.BorderWidth).
			BorderColor(border).
			Radius(recipe.Radius).
			FlexShrink(0)
		if props.Width > 0 {
			base = base.Width(props.Width)
		}
		if props.MinWidth > 0 {
			base = base.MinWidth(props.MinWidth)
		}
		if props.MaxWidth > 0 {
			base = base.MaxWidth(props.MaxWidth)
		}
		if props.Grow {
			base = base.FlexGrow(1).FlexShrink(1)
		}
		return base
	}
	initialColor := states.Rest.Foreground
	if props.Disabled {
		initialColor = states.Disabled.Foreground
	}
	ts := roleStyle(recipe.Role, initialColor, fonts)
	input := wenyi.NewInput(parent, placeholder, "", inputBaseStyle(), ts)
	setElementDebugName(input, debugRoot)
	_ = input.SetTextStyle(ts)
	if props.Disabled {
		_ = input.SetEnabled(false)
	}
	_, _ = input.OnEnabledChange(func(v bool) {
		if v {
			_ = input.SetTextStyle(roleStyle(recipe.Role, states.Rest.Foreground, fonts))
		} else {
			_ = input.SetTextStyle(roleStyle(recipe.Role, states.Disabled.Foreground, fonts))
		}
	})

	underlineBar := wenyi.NewContainer(input, wenyi.NewStyle())
	setElementDebugName(underlineBar, debugChildName(debugRoot, "underline"))
	underlineRest := states.Rest.Border
	underlineHover := states.Hover.Border
	underlinePress := states.Pressed.Border
	underlineFocus := states.Focus.Border
	if visualInvalid {
		underlineRest = states.Invalid.Border
		underlineHover = states.Invalid.Border
		underlineFocus = states.Invalid.Border
	}
	syncUnderline := func() {
		if underlineBar == nil || !underlineBar.Valid() {
			return
		}
		info, err := input.Info()
		if err != nil {
			return
		}
		state := info.State
		color := underlineRest
		height := recipe.BorderWidth
		switch {
		case state&wenyi.ComponentStateEnabled == 0:
			color = states.Disabled.Border
		case state&wenyi.ComponentStateFocused != 0:
			color = underlineFocus
			height = k.design.Metrics.Input.FocusUnderline
		case state&wenyi.ComponentStatePressed != 0:
			color = underlinePress
		case state&wenyi.ComponentStateHovered != 0:
			color = underlineHover
		}
		_ = underlineBar.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().
			Left(recipe.Radius - recipe.BorderWidth - padLeft).
			Right(recipe.Radius - recipe.BorderWidth - padRight).
			Bottom(-(recipe.BorderWidth + recipe.PaddingBottom)).
			Height(height).
			Background(color).
			ZIndex(1))
	}
	_, _ = input.OnHoverChange(func(bool) { syncUnderline() })
	_, _ = input.OnPressedChange(func(bool) { syncUnderline() })
	_, _ = input.OnFocusChange(func(bool) { syncUnderline() })
	_, _ = input.OnEnabledChange(func(bool) { syncUnderline() })

	chevron := k.newIconElement(input, IconChevronDown, IconVariantRegular, iconSize, iconSize, p.Foreground3,
		wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop).
			Right(8-padRight).
			Width(iconSize).Height(iconSize).
			ZIndex(1),
		fonts, debugChildName(debugRoot, "chevron"))
	if props.Disabled {
		chevron.SetColor(p.ForegroundDisabled)
	}

	invalidDist := iconSize + 12
	invalidHost := wenyi.NewContainer(input, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Top((recipe.Height-16)/2).
		Right(invalidDist-padRight).
		Width(16).Height(16).
		ZIndex(1))
	if invalidHost != nil && invalidHost.Valid() {
		setElementDebugName(invalidHost, debugChildName(debugRoot, "invalid-icon"))
		if canvas, err := wenyi.NewCanvas(invalidHost, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).WidthPercent(100).HeightPercent(100)); err == nil && canvas != nil {
			_ = canvas.Update(func(d *wenyi.CanvasDraw) {
				overlayFillCircle(d, 8, 8, 8, p.PaletteRedBackground3)
				overlayFillRect(d, 7, 3.4, 2, 5.6, 1, p.ForegroundOnBrand)
				overlayFillCircle(d, 8, 11.7, 0.95, p.ForegroundOnBrand)
			})
		}
		_ = invalidHost.SetVisible(visualInvalid)
	}

	drawSwatch := func(canvas *wenyi.Canvas, sizePx float32, color wenyi.Color) {
		if canvas == nil || sizePx <= 0 {
			return
		}
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			cell := sizePx / 4.0
			light := p.Background1
			dark := p.Background3
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					col := light
					if (x+y)%2 == 1 {
						col = dark
					}
					overlayFillRect(d, float32(x)*cell, float32(y)*cell, cell, cell, 0, col)
				}
			}
			overlayFillRect(d, 0, 0, sizePx, sizePx, 0, color)
		})
	}

	// Leading swatch trigger button.
	var swatchSlot, swatchBtn *wenyi.Element
	var swatchCanvas *wenyi.Canvas
	swatchSlot = wenyi.NewContainer(input, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Top(actionTop).
		Left(6-padLeft).
		Width(actionSize).Height(actionSize).
		ZIndex(2))
	if swatchSlot != nil && swatchSlot.Valid() {
		setElementDebugName(swatchSlot, debugChildName(debugRoot, "swatch.slot"))
		swatchBase := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Width(swatchTriggerSize).Height(swatchTriggerSize).
			Padding(0).
			Background(clearFill).
			BorderWidth(1).
			BorderColor(p.Stroke1).
			Radius(4).
			FlexShrink(0)
		swatchBtn = wenyi.NewButton(swatchSlot, "", swatchBase, roleStyle(recipe.Role, p.Foreground1, fonts))
		setElementDebugName(swatchBtn, debugChildName(debugRoot, "swatch"))
		_ = swatchBtn.SetHoverStyle(swatchBase.BorderColor(p.Stroke1Hover))
		_ = swatchBtn.SetPressedStyle(swatchBase.BorderColor(p.Stroke1Pressed))
		_ = swatchBtn.SetStateStyle(wenyi.StateFocus, swatchBase.BorderColor(p.StrokeFocus2))
		if props.Disabled {
			_ = swatchBtn.SetEnabled(false)
		}
		_ = swatchBtn.SetA11y(wenyi.A11yRoleButton, swatchLabel, "")
		if props.Disabled {
			setButtonA11yFlags(swatchBtn, wenyi.A11yFlagDisabled, wenyi.A11yFlagDisabled)
		}
		inner := swatchTriggerSize - 2
		if canvas, err := wenyi.NewCanvas(swatchBtn, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).Width(inner).Height(inner)); err == nil && canvas != nil {
			swatchCanvas = canvas
		}
	}

	applyInputState := func() {
		colors := states
		hover := colors.Hover.Border
		focus := colors.Focus.Border
		underlineRest = colors.Rest.Border
		underlineHover = colors.Hover.Border
		underlinePress = colors.Pressed.Border
		underlineFocus = colors.Focus.Border
		if visualInvalid {
			hover = colors.Invalid.Border
			focus = colors.Invalid.Border
			underlineRest = colors.Invalid.Border
			underlineHover = colors.Invalid.Border
			underlineFocus = colors.Invalid.Border
		}
		base := inputBaseStyle()
		_ = input.SetStyle(base)
		_ = input.SetHoverStyle(base.BorderColor(hover))
		_ = input.SetPressedStyle(base.BorderColor(colors.Pressed.Border))
		_ = input.SetFocusStyle(base.BorderColor(focus))
		_ = input.SetDisabledStyle(base.Background(colors.Disabled.Background).BorderColor(colors.Disabled.Border))
		if invalidHost != nil && invalidHost.Valid() {
			_ = invalidHost.SetVisible(visualInvalid)
		}
		syncUnderline()
	}

	text := formatPickerColor(value, format, alphaEnabled)
	// Typing previews valid colors and validates input without emitting
	// OnColorPickerChange or recording Recent. Enter, blur, programmatic
	// SetText and picker/alpha selection commit the final color.
	parseInvalid := false
	visualInvalid = props.Invalid || parseInvalid
	committedValue := value
	suppressText := false
	setInputText := func(next string) {
		suppressText = true
		_ = input.SetText(next)
		suppressText = false
		text = next
	}
	if text != "" {
		setInputText(text)
	}
	updateTriggerSwatch := func() {
		if swatchCanvas != nil {
			drawSwatch(swatchCanvas, swatchTriggerSize-2, value)
		}
		if swatchBtn != nil && swatchBtn.Valid() {
			_ = swatchBtn.SetA11y(wenyi.A11yRoleButton, swatchLabel, formatPickerColor(value, format, alphaEnabled))
		}
	}
	updateTriggerSwatch()
	applyInputState()

	var (
		open        bool
		popup       *wenyi.Element
		outsideSub  *wenyi.Subscription
		rootEl      *wenyi.Element
		stalePopups []*wenyi.Element
		swatches    []colorPickerSwatch
		alphaEl     *wenyi.Element
		popupCols   int
	)
	setColor := func(next wenyi.Color, notify bool, addRecent bool) {
		next = normalizeColor(next, alphaEnabled)
		changed := !sameColor(committedValue, next, alphaEnabled)
		value = next
		updateTriggerSwatch()
		if notify {
			committedValue = value
			if changed && props.OnChange != nil {
				props.OnChange(value)
			}
		}
		if addRecent && changed {
			addRecentColor(value)
		}
	}
	updateInvalid := func(next bool) {
		if next == parseInvalid {
			return
		}
		parseInvalid = next
		visualInvalid = props.Invalid || parseInvalid
		applyInputState()
	}
	handleText := func(current string, commit bool) {
		if current != text {
			text = current
		}
		if props.OnTextChange != nil {
			props.OnTextChange(current)
		}
		parsed, ok := parsePickerColor(current, alphaEnabled)
		if !ok {
			updateInvalid(true)
			return
		}
		updateInvalid(false)
		if commit {
			setColor(parsed, true, true)
		} else {
			value = normalizeColor(parsed, alphaEnabled)
			updateTriggerSwatch()
		}
	}
	commitTyped := func() {
		if props.Disabled {
			return
		}
		current := input.Text()
		parsed, ok := parsePickerColor(current, alphaEnabled)
		if !ok {
			return
		}
		updateInvalid(false)
		next := normalizeColor(parsed, alphaEnabled)
		if !sameColor(value, next, alphaEnabled) {
			value = next
			updateTriggerSwatch()
		}
		if !sameColor(committedValue, value, alphaEnabled) {
			committedValue = value
			if props.OnChange != nil {
				props.OnChange(value)
			}
			addRecentColor(value)
		}
	}

	var (
		closePopup     func(fromCallback bool)
		openPopup      func(focusSwatches bool)
		updatePopupSel func()
		selectSwatch   func(wenyi.Color)
	)
	setInputA11y := func() {
		_ = input.SetA11y(wenyi.A11yRoleTextInput, label, placeholder)
		set := uint32(0)
		if open {
			set |= wenyi.A11yFlagExpanded
		}
		if props.Disabled {
			set |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(input, set, wenyi.A11yFlagExpanded|wenyi.A11yFlagDisabled)
	}
	updatePopupSel = func() {
		for i := range swatches {
			entry := &swatches[i]
			selected := sameColor(entry.color, value, alphaEnabled)
			border := p.Stroke1
			if selected {
				border = p.StrokeFocus2
			}
			_ = entry.button.SetStyle(entry.base.BorderColor(border))
			flags := uint32(0)
			if selected {
				flags |= wenyi.A11yFlagSelected
			}
			setButtonA11yFlags(entry.button, flags, wenyi.A11yFlagSelected)
		}
	}
	closePopup = func(fromCallback bool) {
		if !open && popup == nil {
			return
		}
		open = false
		if outsideSub != nil {
			_ = outsideSub.Close()
			outsideSub = nil
		}
		if popup != nil && popup.Valid() {
			if fromCallback {
				hideElementTree(popup)
				stalePopups = append(stalePopups, popup)
			} else if err := popup.Destroy(); err != nil {
				hideElementTree(popup)
				stalePopups = append(stalePopups, popup)
			}
		}
		popup = nil
		swatches = nil
		alphaEl = nil
		setInputA11y()
	}
	selectSwatch = func(color wenyi.Color) {
		if props.Disabled {
			return
		}
		color = normalizeColor(color, alphaEnabled)
		formatted := formatPickerColor(color, format, alphaEnabled)
		textChanged := input.Text() != formatted
		setInputText(formatted)
		updateInvalid(false)
		setColor(color, true, true)
		closePopup(true)
		_ = input.Focus()
		if textChanged && props.OnTextChange != nil {
			props.OnTextChange(formatted)
		}
	}

	openPopup = func(focusSwatches bool) {
		if open || props.Disabled {
			return
		}
		for _, stale := range stalePopups {
			if stale != nil && stale.Valid() {
				_ = stale.Destroy()
			}
		}
		stalePopups = stalePopups[:0]
		rootEl = findSceneRoot(input)
		if rootEl == nil {
			return
		}
		inputRect, err := input.Layout()
		if err != nil {
			return
		}
		viewport, err := rootEl.Layout()
		if err != nil {
			return
		}
		compact := k.Density() == CompactDensity
		swatchSize := float32(24)
		if compact {
			swatchSize = 20
		}
		const swatchGap float32 = 4
		cols := 8
		popupCols = cols
		gridW := float32(cols)*swatchSize + float32(cols-1)*swatchGap
		contentW := gridW
		if len(presets) == 0 && len(recent) == 0 && alphaEnabled && contentW < 180 {
			contentW = 180
		}
		const pad float32 = 8
		const sectionGap float32 = 8
		const headerH float32 = 16
		const headerGap float32 = 4
		rowCount := func(n int) int {
			if n <= 0 {
				return 0
			}
			return (n + cols - 1) / cols
		}
		sectionH := func(rows int) float32 {
			if rows <= 0 {
				return 0
			}
			return headerH + headerGap + float32(rows)*swatchSize + float32(rows-1)*swatchGap
		}
		alphaRowH := float32(32)
		if compact {
			alphaRowH = 28
		}
		presetRows := rowCount(len(presets))
		recentRows := rowCount(len(recent))
		empty := presetRows == 0 && recentRows == 0 && !alphaEnabled
		if empty && contentW < 140 {
			contentW = 140
		}
		swatchH := float32(0)
		if presetRows > 0 {
			swatchH += sectionH(presetRows)
		}
		if recentRows > 0 {
			if swatchH > 0 {
				swatchH += sectionGap
			}
			swatchH += sectionH(recentRows)
		}
		alphaH := float32(0)
		if alphaEnabled {
			alphaH = alphaRowH
		}
		const emptyH float32 = 28
		maxH := viewport.H - 2*dropdownPopupMargin
		if maxH <= 0 {
			maxH = viewport.H
		}
		innerMax := maxH - 2*pad - 2*dropdownPopupBorder
		if innerMax < 0 {
			innerMax = 0
		}
		scrollH := swatchH
		totalH := scrollH
		if alphaEnabled {
			if totalH > 0 {
				totalH += sectionGap
			}
			totalH += alphaH
		}
		if empty {
			totalH = emptyH
		}
		if totalH > innerMax {
			if swatchH > 0 {
				allow := innerMax
				if alphaEnabled {
					allow -= alphaH + sectionGap
				}
				if allow < 0 {
					allow = 0
				}
				scrollH = allow
				totalH = scrollH
				if alphaEnabled {
					if totalH > 0 {
						totalH += sectionGap
					}
					totalH += alphaH
				}
			}
			if totalH > innerMax {
				totalH = innerMax
			}
		}
		if totalH < 0 {
			totalH = 0
		}
		popupW := contentW + 2*pad + 2*dropdownPopupBorder
		popupH := totalH + 2*pad + 2*dropdownPopupBorder
		if maxH > 0 && popupH > maxH {
			popupH = maxH
		}
		maxW := viewport.W - 2*dropdownPopupMargin
		if maxW > 0 && popupW > maxW {
			popupW = maxW
		}
		x := inputRect.X
		if x+popupW > viewport.X+viewport.W-dropdownPopupMargin {
			x = viewport.X + viewport.W - dropdownPopupMargin - popupW
		}
		if x < viewport.X+dropdownPopupMargin {
			x = viewport.X + dropdownPopupMargin
		}
		spaceBelow := viewport.Y + viewport.H - (inputRect.Y + inputRect.H) - dropdownPopupGap - dropdownPopupMargin
		spaceAbove := inputRect.Y - viewport.Y - dropdownPopupGap - dropdownPopupMargin
		placeBelow := popupH <= spaceBelow || spaceBelow >= spaceAbove
		y := inputRect.Y + inputRect.H + dropdownPopupGap
		if !placeBelow {
			y = inputRect.Y - dropdownPopupGap - popupH
		}
		if y < viewport.Y+dropdownPopupMargin {
			y = viewport.Y + dropdownPopupMargin
		}
		if y+popupH > viewport.Y+viewport.H-dropdownPopupMargin {
			y = viewport.Y + viewport.H - dropdownPopupMargin - popupH
			if y < viewport.Y {
				y = viewport.Y
			}
		}
		popupStyle := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			Gap(sectionGap).
			Absolute().
			Left(x - viewport.X).
			Top(y - viewport.Y).
			Width(popupW).
			Height(popupH).
			Padding(pad).
			Background(p.Background1).
			BorderWidth(dropdownPopupBorder).
			BorderColor(p.Stroke2).
			Radius(4).
			Clip().
			ZIndex(dropdownZIndex)
		popupStyle = p.applyShadow(popupStyle, 4)
		popup = wenyi.NewColumn(rootEl, popupStyle)
		setElementDebugName(popup, debugChildName(debugRoot, "popup"))
		_ = popup.SetA11y(wenyi.A11yRoleGroup, label, "")
		swatches = nil
		swatchHost := popup
		if swatchH > 0 {
			swatchScroll := wenyi.NewScrollArea(popup, scrollH, true, wenyi.NewStyle().
				Display(wenyi.DisplayBlock).
				WidthPercent(100).
				Height(scrollH).
				FlexShrink(0))
			setElementDebugName(swatchScroll, debugChildName(debugRoot, "swatch-scroll"))
			_ = applyScrollbarStyle(swatchScroll, k.scrollbarSpec(), true)
			swatchContent := wenyi.NewColumn(swatchScroll, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStretch).
				Gap(sectionGap).
				WidthPercent(100).
				FlexShrink(0))
			setElementDebugName(swatchContent, debugChildName(debugRoot, "swatch-content"))
			swatchHost = swatchContent
		}
		if empty {
			emptyEl := wenyi.NewText(popup, "No colors available",
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(Caption1, p.Foreground2, fonts))
			setElementDebugName(emptyEl, debugChildName(debugRoot, "empty"))
			_ = emptyEl.SetA11y(wenyi.A11yRoleStatus, "No colors available", "")
		}

		addSwatchSection := func(title, debugName string, colors []wenyi.Color, prefix, sectionDebug string) {
			if len(colors) == 0 {
				return
			}
			section := wenyi.NewColumn(swatchHost, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStart).
				Gap(headerGap).
				WidthPercent(100).
				FlexShrink(0))
			setElementDebugName(section, debugChildName(debugRoot, sectionDebug))
			_ = section.SetA11y(wenyi.A11yRoleGroup, title, "")
			header := wenyi.NewText(section, title,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(Caption1, p.Foreground2, fonts))
			setElementDebugName(header, debugChildName(debugRoot, sectionDebug+".header"))
			grid := wenyi.NewColumn(section, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStart).
				Gap(swatchGap).
				FlexShrink(0))
			setElementDebugName(grid, debugChildName(debugRoot, sectionDebug+".grid"))
			rows := rowCount(len(colors))
			for row := 0; row < rows; row++ {
				rowEl := wenyi.NewRow(grid, wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					Gap(swatchGap).
					Height(swatchSize).
					FlexShrink(0))
				setElementDebugName(rowEl, debugChildName(debugRoot, sectionDebug+".row["+itoa(row)+"]"))
				for col := 0; col < cols; col++ {
					idx := row*cols + col
					if idx >= len(colors) {
						break
					}
					color := colors[idx]
					base := wenyi.NewStyle().
						Display(wenyi.DisplayRow).
						AlignItems(wenyi.AlignCenter).
						JustifyContent(wenyi.JustifyCenter).
						Gap(0).
						Width(swatchSize).
						Height(swatchSize).
						Padding(0).
						Background(clearFill).
						BorderWidth(2).
						BorderColor(p.Stroke1).
						Radius(4).
						FlexShrink(0)
					btn := wenyi.NewButton(rowEl, "", base, roleStyle(recipe.Role, p.Foreground1, fonts))
					debugSwatch := debugChildName(debugRoot, prefix+"["+itoa(idx)+"]")
					setElementDebugName(btn, debugSwatch)
					_ = btn.SetHoverStyle(base.BorderColor(p.Stroke1Hover))
					_ = btn.SetPressedStyle(base.BorderColor(p.Stroke1Pressed))
					_ = btn.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
					attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, 4, -2, -2, debugSwatch)
					_ = btn.SetA11y(wenyi.A11yRoleButton, title+" "+formatPickerColor(color, ColorFormatHex, false), "")
					inner := swatchSize - 4
					if canvas, err := wenyi.NewCanvas(btn, wenyi.NewStyle().
						Display(wenyi.DisplayBlock).Width(inner).Height(inner)); err == nil && canvas != nil {
						drawSwatch(canvas, inner, color)
					}
					swatchColor := color
					_, _ = btn.OnActivate(func(wenyi.Event) {
						selectSwatch(swatchColor)
					})
					swatches = append(swatches, colorPickerSwatch{color: color, button: btn, base: base})
				}
			}
		}
		addSwatchSection("Presets", "presets", presets, "preset", "presets")
		if len(recent) > 0 {
			addSwatchSection("Recent", "recent", recent, "recent", "recent")
		}
		if alphaEnabled {
			alphaRow := wenyi.NewRow(popup, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				Gap(8).
				Height(alphaRowH).
				WidthPercent(100).
				FlexShrink(0))
			setElementDebugName(alphaRow, debugChildName(debugRoot, "alpha-row"))
			alphaLabel := wenyi.NewText(alphaRow, "Alpha",
				wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(40).FlexShrink(0),
				roleStyle(Caption1, p.Foreground2, fonts))
			setElementDebugName(alphaLabel, debugChildName(debugRoot, "alpha-label"))
			sliderW := contentW - 48
			if sliderW < 80 {
				sliderW = 80
			}
			alphaValue := float64(value.A) * 100.0 / 255.0
			alphaEl = k.Slider(alphaRow, alphaValue,
				Min(0), Max(100), Step(1), Width(sliderW),
				DebugName(debugChildName(debugRoot, "alpha")),
				OnValueChange(func(v float64) {
					if props.Disabled {
						return
					}
					a := uint8(math.Round(v * 255.0 / 100.0))
					next := wenyi.RGBA(value.R, value.G, value.B, a)
					formatted := formatPickerColor(next, format, alphaEnabled)
					if input.Text() != formatted {
						setInputText(formatted)
						if props.OnTextChange != nil {
							props.OnTextChange(formatted)
						}
					}
					updateInvalid(false)
					setColor(next, true, false)
					updatePopupSel()
				}))
			if alphaEl != nil && alphaEl.Valid() {
				_ = alphaEl.SetA11y(wenyi.A11yRoleSlider, "Alpha", "")
				if props.Disabled {
					_ = alphaEl.SetEnabled(false)
				}
			}
		}
		if popup == nil || !popup.Valid() {
			closePopup(false)
			return
		}
		open = true
		setInputA11y()
		updatePopupSel()
		outsideSub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if ev.Phase == wenyi.EventPhaseBubble || !open {
				return
			}
			if pointInRect(ev.PointerX, ev.PointerY, inputRect) {
				return
			}
			if popup != nil && popup.Valid() {
				if pr, err := popup.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, pr) {
					return
				}
			}
			closePopup(true)
		})
		_, _ = popup.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || !open {
				return
			}
			alphaFocused := alphaEl != nil && alphaEl.Valid() && alphaEl.Focused()
			switch ev.Key {
			case 27: // Escape
				closePopup(true)
				_ = input.Focus()
			case wenyi.KeyTab:
				closePopup(true)
				_ = input.Focus()
			case 37, 39, 38, 40: // arrow navigation across swatches
				if alphaFocused {
					return
				}
				current := -1
				for i := range swatches {
					if swatches[i].button != nil && swatches[i].button.Valid() && swatches[i].button.Focused() {
						current = i
						break
					}
				}
				if current < 0 || len(swatches) == 0 {
					return
				}
				next := current
				switch ev.Key {
				case 37:
					if current%popupCols > 0 {
						next = current - 1
					}
				case 39:
					if current%popupCols < popupCols-1 && current+1 < len(swatches) {
						next = current + 1
					}
				case 38:
					if current-popupCols >= 0 {
						next = current - popupCols
					}
				case 40:
					if current+popupCols < len(swatches) {
						next = current + popupCols
					}
				}
				if next != current && next >= 0 && next < len(swatches) {
					_ = swatches[next].button.Focus()
				}
			}
		})
		// Focus the selected swatch or the first swatch (or the alpha slider
		// when no swatches exist) when the popup was not opened from a raw
		// input key event (which would activate the newly focused button).
		if focusSwatches {
			focusTarget := -1
			for i := range swatches {
				if sameColor(swatches[i].color, value, alphaEnabled) {
					focusTarget = i
					break
				}
			}
			if focusTarget < 0 && len(swatches) > 0 {
				focusTarget = 0
			}
			if focusTarget >= 0 {
				_ = swatches[focusTarget].button.Focus()
			} else if alphaEl != nil && alphaEl.Valid() {
				_ = alphaEl.Focus()
			}
		}
	}

	var clearColorText func()
	clearColorText = func() {
		// ColorPicker has no empty state; Escape reverts to the last committed
		// value, discarding any typed preview.
		value = committedValue
		text = formatPickerColor(committedValue, format, alphaEnabled)
		setInputText(text)
		updateInvalid(false)
		updateTriggerSwatch()
		_ = input.Focus()
	}

	setInputA11y()
	_, _ = input.OnTextInput(func(string) {
		if suppressText {
			return
		}
		current := input.Text()
		if current == text {
			return
		}
		if open {
			closePopup(false)
		}
		handleText(current, false)
	})
	_, _ = input.OnFocusChange(func(focused bool) {
		if !focused {
			commitTyped()
		}
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		if swatchBtn != nil && swatchBtn.Valid() && swatchBtn.Visible() {
			if sr, err := swatchBtn.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, sr) {
				if open {
					closePopup(false)
				} else {
					openPopup(true)
				}
				return
			}
		}
		clickedChevron := false
		if chevron != nil && chevron.el != nil && chevron.el.Valid() {
			if cr, err := chevron.el.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, cr) {
				clickedChevron = true
			}
		}
		if clickedChevron {
			if open {
				closePopup(false)
			} else {
				openPopup(true)
			}
			return
		}
		if !open {
			openPopup(true)
		}
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled || ev.Target != input.Handle() {
			return
		}
		switch ev.Key {
		case 13: // Enter commits typed text and toggles popup
			commitTyped()
			if open {
				closePopup(false)
			} else {
				openPopup(false)
			}
		case 27: // Escape
			if open {
				closePopup(false)
				_ = input.Focus()
			} else if text != formatPickerColor(committedValue, format, alphaEnabled) || parseInvalid || !sameColor(value, committedValue, alphaEnabled) {
				clearColorText()
			}
		case wenyi.KeyTab:
			if open {
				closePopup(false)
			}
		case 37, 39, 38, 40:
			if open && len(swatches) > 0 {
				focusTarget := -1
				for i := range swatches {
					if sameColor(swatches[i].color, value, alphaEnabled) {
						focusTarget = i
						break
					}
				}
				if focusTarget < 0 {
					focusTarget = 0
				}
				_ = swatches[focusTarget].button.Focus()
			}
		}
	})
	if swatchBtn != nil && swatchBtn.Valid() {
		_, _ = swatchBtn.OnActivate(func(wenyi.Event) {
			if props.Disabled {
				return
			}
			if open {
				closePopup(false)
			} else {
				openPopup(true)
			}
		})
	}

	if props.OnReady != nil {
		props.OnReady(&ColorPickerController{
			valueFn: func() wenyi.Color { return value },
			setValueFn: func(color wenyi.Color) {
				color = normalizeColor(color, alphaEnabled)
				changed := !sameColor(committedValue, color, alphaEnabled)
				formatted := formatPickerColor(color, format, alphaEnabled)
				textChanged := input.Text() != formatted
				setInputText(formatted)
				updateInvalid(false)
				value = color
				committedValue = color
				updateTriggerSwatch()
				if changed && props.OnChange != nil {
					props.OnChange(value)
				}
				if changed {
					addRecentColor(value)
				}
				if textChanged && props.OnTextChange != nil {
					props.OnTextChange(formatted)
				}
				if open {
					updatePopupSel()
				}
			},
			textFn: func() string { return input.Text() },
			setTextFn: func(next string) {
				if open {
					closePopup(false)
				}
				setInputText(next)
				handleText(next, true)
			},
			recentFn: func() []wenyi.Color { return append([]wenyi.Color(nil), recent...) },
			openFn:   func() bool { return open },
			setOpenFn: func(v bool) {
				if v {
					openPopup(true)
				} else {
					closePopup(false)
					_ = input.Focus()
				}
			},
		})
	}
	return input
}
