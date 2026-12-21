// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Core intrinsic choice indicator sizes from the public component runtime.
// The public API does not expose these nodes directly; overlays size their
// Canvas masks to cover them and adjust the internal flex gap so the visible
// WinUI 3 indicator determines the optical spacing to the label.
const (
	coreChoiceIndicator = float32(16)
	coreSwitchTrackW    = float32(34)
	coreSwitchTrackH    = float32(18)
)

// CheckboxProps configures k.Checkbox and the registered
// "<namespace>.checkbox" factory.
type CheckboxProps struct {
	Label         string
	Checked       bool
	Indeterminate bool
	Size          Size
	Disabled      bool
	Surface       wenyi.Color
	OnChange      func(bool)
	// DebugName overrides the component root debug name.
	DebugName string
}

// CheckboxOption configures k.Checkbox.
type CheckboxOption interface{ applyCheckbox(*CheckboxProps) }

// RadioProps configures k.Radio and the registered "<namespace>.radio"
// factory.
type RadioProps struct {
	Label    string
	Checked  bool
	Group    int64
	Size     Size
	Disabled bool
	Surface  wenyi.Color
	OnChange func(bool)
	// DebugName overrides the component root debug name.
	DebugName string
}

// RadioOption configures k.Radio.
type RadioOption interface{ applyRadio(*RadioProps) }

// SwitchProps configures k.Switch / k.Toggle and the registered
// "<namespace>.switch" and "<namespace>.toggle" factories.
type SwitchProps struct {
	Label    string
	Checked  bool
	Size     Size
	Disabled bool
	Surface  wenyi.Color
	OnChange func(bool)
	// DebugName overrides the component root debug name.
	DebugName string
	// debugComponent distinguishes Toggle from Switch in debug names.
	debugComponent string
}

// SwitchOption configures k.Switch and k.Toggle.
type SwitchOption interface{ applySwitch(*SwitchProps) }

// choiceHostStyle builds the shared native host row for Checkbox/Radio. The
// focus ring width is reserved as a transparent border in every state so focus
// never shifts layout; padding is derived from the Design ChoiceRecipe so the
// visible indicator starts at the shared inset and centers vertically.
func choiceHostInsets(recipe ChoiceRecipe) (padV, padH float32) {
	padV = (recipe.Height - 2*recipe.FocusRingWidth - recipe.Indicator) / 2
	if padV < 0 {
		padV = 0
	}
	padH = recipe.Inset - recipe.FocusRingWidth
	if padH < 0 {
		padH = 0
	}
	return padV, padH
}

func choiceHostStyle(recipe ChoiceRecipe, focusRing, contentGap float32) wenyi.Style {
	padV, padH := choiceHostInsets(recipe)
	return wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(recipe.Height).
		PaddingTRBL(padV, padH, padV, padH).
		Gap(contentGap).
		BorderWidth(focusRing).
		BorderColor(clearStroke).
		Radius(recipe.Radius).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
}

// Checkbox builds a WinUI 3 / Fluent 2 checkbox: a native wenyi.Checkbox for
// hit testing, keyboard toggling, focus and accessibility, plus a paint-only
// Canvas indicator (16/20/24px by size) and a real Segoe Fluent Icons check or
// minus glyph when an icon font is available. Without an icon font the check
// mark falls back to the deterministic vector drawing.
func (k *Kit) Checkbox(parent *wenyi.Element, label string, checked bool, opts ...CheckboxOption) *wenyi.Element {
	props := CheckboxProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCheckbox(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildCheckbox(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildCheckbox(parent *wenyi.Element, props CheckboxProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "checkbox", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.ChoiceRecipe(size)
	indicator := recipe.Indicator
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}
	contentGap := recipe.Gap + indicator - coreChoiceIndicator
	if contentGap < 0 {
		contentGap = 0
	}
	base := choiceHostStyle(recipe, recipe.FocusRingWidth, contentGap)
	ts := roleStyle(recipe.Role, p.Foreground3, fonts)
	el := wenyi.NewCheckbox(parent, props.Label, props.Checked, base, ts)
	setElementDebugName(el, debugRoot)
	if props.Indeterminate {
		_ = el.SetIndeterminate(true)
	}
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	padV, padH := choiceHostInsets(recipe)
	attachWinUIFocusRing(el, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
		-(recipe.FocusRingWidth + padH), -(recipe.FocusRingWidth + padV), debugRoot)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	maskSize := indicator + 2*overlayMaskBleed
	canvas := newNamedCanvas(el, wenyi.NewStyle().
		Absolute().Left(-overlayMaskBleed).Top(-overlayMaskBleed).
		Width(maskSize).Height(maskSize).
		ZIndex(1), debugChildName(debugRoot, "overlay"))

	// Real icon-font mark layer: a centered Text node above the Canvas face.
	// When no PUA icon font is available (or vector icons are forced), the
	// Canvas fallback draws the vector mark.
	var mark *wenyi.Element
	useGlyphs := fonts != nil && fonts.icon != 0 && fonts.iconMode == iconFontPUA && !k.design.Icons.UseVectors
	if useGlyphs {
		lineHeight := indicator
		glyphStyle := wenyi.NewTextStyle().
			Font(fonts.icon).
			Size(recipe.GlyphSize).
			LineHeight(lineHeight).
			Color(p.ForegroundInverted).
			Align(wenyi.TextAlignCenter)
		mark = wenyi.NewText(el, "", wenyi.NewStyle().
			Absolute().Left(0).Top(0).
			Width(indicator).Height(indicator).
			Display(wenyi.DisplayBlock).
			FlexShrink(0).
			ZIndex(2), glyphStyle)
		setElementDebugName(mark, debugChildName(debugRoot, "mark"))
	}
	checkGlyph := k.resolveIcon(IconCheckmark, fonts).Text
	mixedGlyph := k.resolveIcon(IconRemove, fonts).Text

	st := overlayState{enabled: !props.Disabled}
	redraw := func() {
		checked := el.Checked()
		mixed := !checked && el.Indeterminate()
		color := choiceLabelColor(p, checked || mixed, st.hover, st.pressed, st.enabled)
		_ = el.SetTextStyle(roleStyle(recipe.Role, color, fonts))
		if canvas == nil {
			return
		}
		var face, border, markColor wenyi.Color
		var drawBorder bool
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			overlayFillRect(d, 0, 0, maskSize, maskSize, 0, surface)
			face, border, markColor, drawBorder = checkboxColors(p, checked, mixed, st.hover, st.pressed, st.enabled)
			if !checked && !mixed {
				face = surface
			}
			overlayFillRect(d, overlayMaskBleed, overlayMaskBleed, indicator, indicator, RadiusSmall, face)
			if drawBorder {
				overlayStrokeRect(d, overlayMaskBleed+0.5, overlayMaskBleed+0.5, indicator-1, indicator-1, RadiusSmall, 1, border)
			}
			if !useGlyphs {
				if checked {
					drawCheckMarkAt(d, overlayMaskBleed, overlayMaskBleed, indicator, markColor)
				} else if mixed {
					drawMixedDashAt(d, overlayMaskBleed, overlayMaskBleed, indicator, markColor)
				}
			}
		})
		if mark != nil {
			content := ""
			if checked {
				content = checkGlyph
			} else if mixed {
				content = mixedGlyph
			}
			_ = mark.SetText(content)
			_ = mark.SetTextStyle(wenyi.NewTextStyle().
				Font(fonts.icon).
				Size(recipe.GlyphSize).
				LineHeight(indicator).
				Color(markColor).
				Align(wenyi.TextAlignCenter))
		}
	}
	subscribeOverlayInput(el, &st, redraw, props.OnChange)
	redraw()
	return el
}

// Radio builds a Fluent 2 radio button using native wenyi.Radio for group
// selection, keyboard navigation, focus and accessibility, with a Canvas
// overlay for the WinUI 3 ring and inner dot scaled to the shared indicator.
func (k *Kit) Radio(parent *wenyi.Element, label string, checked bool, opts ...RadioOption) *wenyi.Element {
	props := RadioProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applyRadio(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildRadio(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildRadio(parent *wenyi.Element, props RadioProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "radio", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.ChoiceRecipe(size)
	indicator := recipe.Indicator
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}
	contentGap := recipe.Gap + indicator - coreChoiceIndicator
	if contentGap < 0 {
		contentGap = 0
	}
	base := choiceHostStyle(recipe, recipe.FocusRingWidth, contentGap)
	ts := roleStyle(recipe.Role, p.Foreground3, fonts)
	el := wenyi.NewRadio(parent, props.Label, props.Checked, props.Group, base, ts)
	setElementDebugName(el, debugRoot)
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	padV, padH := choiceHostInsets(recipe)
	attachWinUIFocusRing(el, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
		-(recipe.FocusRingWidth + padH), -(recipe.FocusRingWidth + padV), debugRoot)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	maskSize := indicator + 2*overlayMaskBleed
	canvas := newNamedCanvas(el, wenyi.NewStyle().
		Absolute().Left(-overlayMaskBleed).Top(-overlayMaskBleed).
		Width(maskSize).Height(maskSize).
		ZIndex(1), debugChildName(debugRoot, "overlay"))
	st := overlayState{enabled: !props.Disabled}
	redraw := func() {
		checked := el.Checked()
		color := choiceLabelColor(p, checked, st.hover, st.pressed, st.enabled)
		_ = el.SetTextStyle(roleStyle(recipe.Role, color, fonts))
		if canvas == nil {
			return
		}
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			radius := indicator * 0.5
			c := overlayMaskBleed + radius
			overlayFillCircle(d, c, c, radius+overlayMaskBleed, surface)
			ring, dot := radioColors(p, checked, st.hover, st.pressed, st.enabled)
			overlayStrokeCircle(d, c, c, radius-0.5, 1, ring)
			if checked {
				// Fluent 2 checked radio dot is 0.625 x the indicator diameter.
				inner := indicator * 0.3125
				overlayFillCircle(d, c, c, inner, dot)
			}
		})
	}
	subscribeOverlayInput(el, &st, redraw, props.OnChange)
	redraw()
	return el
}

// Switch builds a Fluent 2 toggle switch using native wenyi.Toggle for hit
// testing, keyboard toggling, focus and accessibility, with a Canvas overlay
// that paints the WinUI 3 40x20 (32x16 small, 48x24 large) track and inset
// thumb inside a 32/24/40px shared control row.
func (k *Kit) Switch(parent *wenyi.Element, label string, checked bool, opts ...SwitchOption) *wenyi.Element {
	props := SwitchProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applySwitch(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildSwitch(parent, props, k.fontsFor(parent))
}

// Toggle is an alias for Switch using the native control's name.
func (k *Kit) Toggle(parent *wenyi.Element, label string, checked bool, opts ...SwitchOption) *wenyi.Element {
	props := SwitchProps{Label: label, Checked: checked, debugComponent: "toggle"}
	for _, opt := range opts {
		if opt != nil {
			opt.applySwitch(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildSwitch(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildSwitch(parent *wenyi.Element, props SwitchProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	component := props.debugComponent
	if component == "" {
		component = "switch"
	}
	debugRoot := componentDebugName(k, component, props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.SwitchRecipe(size)
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}
	// Canvas must cover the core's fixed 34x18 intrinsic track so no neutral
	// pixels leak when the WinUI 3 track is larger or smaller.
	canvasW := recipe.TrackWidth
	if canvasW < coreSwitchTrackW {
		canvasW = coreSwitchTrackW
	}
	canvasH := recipe.TrackHeight
	if canvasH < coreSwitchTrackH {
		canvasH = coreSwitchTrackH
	}
	trackX := (canvasW - recipe.TrackWidth) / 2
	trackY := (canvasH - recipe.TrackHeight) / 2
	canvasTop := (recipe.TrackHeight - canvasH) / 2
	contentGap := recipe.Gap + canvasW - trackX - coreSwitchTrackW
	if contentGap < 0 {
		contentGap = 0
	}
	focusRing := recipe.FocusRingWidth
	padV := (recipe.Height - 2*focusRing - recipe.TrackHeight) / 2
	if padV < 0 {
		padV = 0
	}
	padH := recipe.Inset - focusRing
	if padH < 0 {
		padH = 0
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(recipe.Height).
		PaddingTRBL(padV, padH, padV, padH).
		Gap(contentGap).
		BorderWidth(focusRing).
		BorderColor(clearStroke).
		Radius(recipe.Radius).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
	ts := roleStyle(recipe.Role, p.Foreground1, fonts)
	el := wenyi.NewToggle(parent, props.Label, props.Checked, base, ts)
	setElementDebugName(el, debugRoot)
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	attachWinUIFocusRing(el, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
		-(focusRing + padH), -(focusRing + padV), debugRoot)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	maskW := canvasW + 2*overlayMaskBleed
	maskH := canvasH + 2*overlayMaskBleed
	canvas := newNamedCanvas(el, wenyi.NewStyle().
		Absolute().Left(-overlayMaskBleed).Top(canvasTop-overlayMaskBleed).
		Width(maskW).Height(maskH).
		ZIndex(1), debugChildName(debugRoot, "overlay"))
	st := overlayState{enabled: !props.Disabled}
	redraw := func() {
		labelColor := p.Foreground1
		if !st.enabled {
			labelColor = p.ForegroundDisabled
		}
		_ = el.SetTextStyle(roleStyle(recipe.Role, labelColor, fonts))
		if canvas == nil {
			return
		}
		checked := el.Checked()
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			overlayFillRect(d, 0, 0, maskW, maskH, 0, surface)
			bg, border, thumb, drawBorder := switchColors(p, checked, st.hover, st.pressed, st.enabled)
			r := recipe.TrackHeight * 0.5
			if bg.A == 0 {
				bg = surface
			}
			tx := overlayMaskBleed + trackX
			ty := overlayMaskBleed + trackY
			overlayFillRect(d, tx, ty, recipe.TrackWidth, recipe.TrackHeight, r, bg)
			if drawBorder {
				overlayStrokeRect(d, tx+0.5, ty+0.5, recipe.TrackWidth-1, recipe.TrackHeight-1, r-0.5, 1, border)
			}
			thumbRadius := recipe.ThumbSize * 0.5
			thumbX := tx + 1 + thumbRadius
			if checked {
				thumbX = tx + recipe.TrackWidth - 1 - thumbRadius
			}
			overlayFillCircle(d, thumbX, ty+recipe.TrackHeight*0.5, thumbRadius, thumb)
		})
	}
	subscribeOverlayInput(el, &st, redraw, props.OnChange)
	redraw()
	return el
}
