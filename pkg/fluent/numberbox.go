// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"
	"strconv"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// NumberBoxProps configures k.NumberBox and the registered
// "<namespace>.numberbox" factory.
type NumberBoxProps struct {
	Value       string
	Placeholder string
	Size        Size
	Width       float32
	MinWidth    float32
	Grow        bool
	Disabled    bool
	ReadOnly    bool
	Invalid     bool
	Min         float64
	Max         float64
	// MinSet/MaxSet mark explicit bounds for registry/factory props. Direct
	// options Min/Max set these automatically.
	MinSet bool
	MaxSet bool
	Step   float64
	// Precision sets fixed decimal places for the default formatter; zero
	// derives the precision from Step unless NumberPrecision(0) was used.
	Precision int
	// Format/Parse optionally override default numeric text conversion.
	Format func(float64) string
	Parse  func(string) (float64, error)
	// HideSpinButtons omits the increment/decrement buttons.
	HideSpinButtons bool
	// Label is the accessible name of the numeric field ("Number" by default).
	Label        string
	OnChange     func(string)
	OnValue      func(float64)
	OnReady      func(*NumberBoxController)
	DebugName    string
	precisionSet bool
	minSet       bool
	maxSet       bool
	fromOptions  bool
}

// NumberBoxOption configures k.NumberBox. Shared input options (Size, Width,
// MinWidth, Grow, Placeholder, Disabled, ReadOnly, Invalid, OnTextChange,
// OnValueChange, DebugName) and Min/Max/Step apply.
type NumberBoxOption interface{ applyNumberBox(*NumberBoxProps) }

func (s Size) applyNumberBox(p *NumberBoxProps)              { p.Size = s }
func (o widthOption) applyNumberBox(p *NumberBoxProps)       { p.Width = float32(o) }
func (o minWidthOption) applyNumberBox(p *NumberBoxProps)    { p.MinWidth = float32(o) }
func (o growOption) applyNumberBox(p *NumberBoxProps)        { p.Grow = bool(o) }
func (o disabledOption) applyNumberBox(p *NumberBoxProps)    { p.Disabled = true }
func (o readOnlyOption) applyNumberBox(p *NumberBoxProps)    { p.ReadOnly = true }
func (o invalidOption) applyNumberBox(p *NumberBoxProps)     { p.Invalid = true }
func (o placeholderOption) applyNumberBox(p *NumberBoxProps) { p.Placeholder = string(o) }
func (o textChangeOption) applyNumberBox(p *NumberBoxProps)  { p.OnChange = o.fn }
func (o valueChangeOption) applyNumberBox(p *NumberBoxProps) { p.OnValue = o.fn }
func (o sliderMinOption) applyNumberBox(p *NumberBoxProps) {
	p.Min = float64(o)
	p.minSet = true
}
func (o sliderMaxOption) applyNumberBox(p *NumberBoxProps) {
	p.Max = float64(o)
	p.maxSet = true
}
func (o sliderStepOption) applyNumberBox(p *NumberBoxProps) { p.Step = float64(o) }

type numberPrecisionOption int

func (o numberPrecisionOption) applyNumberBox(p *NumberBoxProps) {
	p.Precision = int(o)
	p.precisionSet = true
}

// NumberPrecision sets the fixed number of decimal places for default
// formatting and rounding (0..6; values outside the range are clamped).
func NumberPrecision(decimals int) numberPrecisionOption {
	return numberPrecisionOption(decimals)
}

type numberFormatOption struct{ fn func(float64) string }

func (o numberFormatOption) applyNumberBox(p *NumberBoxProps) { p.Format = o.fn }

// NumberFormat overrides the formatter used to render the committed value.
func NumberFormat(fn func(float64) string) numberFormatOption {
	return numberFormatOption{fn: fn}
}

type numberParseOption struct{ fn func(string) (float64, error) }

func (o numberParseOption) applyNumberBox(p *NumberBoxProps) { p.Parse = o.fn }

// NumberParse overrides the parser used for typed text.
func NumberParse(fn func(string) (float64, error)) numberParseOption {
	return numberParseOption{fn: fn}
}

type hideSpinButtonsOption struct{}

func (o hideSpinButtonsOption) applyNumberBox(p *NumberBoxProps) { p.HideSpinButtons = true }

// HideSpinButtons omits the increment/decrement spin buttons.
func HideSpinButtons() hideSpinButtonsOption { return hideSpinButtonsOption{} }

type numberLabelOption string

func (o numberLabelOption) applyNumberBox(p *NumberBoxProps) { p.Label = string(o) }

// NumberLabel sets the accessible name of the numeric input ("Number" by
// default).
func NumberLabel(label string) numberLabelOption { return numberLabelOption(label) }

type numberControlOption struct{ fn func(*NumberBoxController) }

func (o numberControlOption) applyNumberBox(p *NumberBoxProps) { p.OnReady = o.fn }

// NumberControl receives a controller for programmatic value/text access and
// increment/decrement actions.
func NumberControl(fn func(*NumberBoxController)) numberControlOption {
	return numberControlOption{fn: fn}
}

var (
	_ NumberBoxOption = SizeMedium
	_ NumberBoxOption = Width(0)
	_ NumberBoxOption = MinWidth(0)
	_ NumberBoxOption = Grow()
	_ NumberBoxOption = Disabled()
	_ NumberBoxOption = ReadOnly()
	_ NumberBoxOption = Invalid()
	_ NumberBoxOption = Placeholder("")
	_ NumberBoxOption = OnTextChange(nil)
	_ NumberBoxOption = OnValueChange(nil)
	_ NumberBoxOption = Min(0)
	_ NumberBoxOption = Max(0)
	_ NumberBoxOption = Step(0)
	_ NumberBoxOption = NumberPrecision(0)
	_ NumberBoxOption = NumberFormat(nil)
	_ NumberBoxOption = NumberParse(nil)
	_ NumberBoxOption = HideSpinButtons()
	_ NumberBoxOption = NumberLabel("")
	_ NumberBoxOption = NumberControl(nil)
)

// NumberBoxController exposes programmatic access to a NumberBox instance.
type NumberBoxController struct {
	valueFn func() float64
	textFn  func() string
	setVal  func(float64)
	setText func(string)
	inc     func()
	dec     func()
	format  func(float64) string
}

// Value returns the last valid clamped numeric value.
func (c *NumberBoxController) Value() float64 {
	if c == nil || c.valueFn == nil {
		return 0
	}
	return c.valueFn()
}

// Text returns the current formatted field text.
func (c *NumberBoxController) Text() string {
	if c == nil || c.textFn == nil {
		return ""
	}
	return c.textFn()
}

// SetValue clamps, rounds, formats and commits v, emitting change callbacks
// when the value changes.
func (c *NumberBoxController) SetValue(v float64) {
	if c != nil && c.setVal != nil {
		c.setVal(v)
	}
}

// SetText replaces the field text using the normal parse/validation rules.
func (c *NumberBoxController) SetText(text string) {
	if c != nil && c.setText != nil {
		c.setText(text)
	}
}

// Increment increases the value by one Step and commits it.
func (c *NumberBoxController) Increment() {
	if c != nil && c.inc != nil {
		c.inc()
	}
}

// Decrement decreases the value by one Step and commits it.
func (c *NumberBoxController) Decrement() {
	if c != nil && c.dec != nil {
		c.dec()
	}
}

// Format formats v with the NumberBox precision/formatter.
func (c *NumberBoxController) Format(v float64) string {
	if c == nil || c.format == nil {
		return ""
	}
	return c.format(v)
}

func decimalPlaces(v float64) int {
	if v == 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	s := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		n := len(s) - i - 1
		if n > 6 {
			n = 6
		}
		return n
	}
	return 0
}

// NumberBox builds a Fluent numeric input with min/max/step clamping,
// deterministic precision formatting, optional spin buttons, Up/Down keyboard
// and wheel stepping, disabled/read-only/invalid states, compact density
// support and accessible labels. Omitted Min/Max are unbounded; explicit
// Min/Max options or MinSet/MaxSet props bound the value, and an explicit
// Max <= Min marks the field invalid and clamps deterministically to Min.
// Invalid or empty text during editing marks the field invalid without
// changing the last valid value; committing (blur, Enter or a step action)
// restores the formatted last valid value.
func (k *Kit) NumberBox(parent *wenyi.Element, value float64, opts ...NumberBoxOption) *wenyi.Element {
	props := NumberBoxProps{Value: formatDefaultFloat(value), fromOptions: true}
	for _, opt := range opts {
		if opt != nil {
			opt.applyNumberBox(&props)
		}
	}
	props.Value = formatDefaultFloat(value)
	return k.buildNumberBox(parent, props, k.fontsFor(parent), value)
}

func formatDefaultFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func (k *Kit) buildNumberBox(parent *wenyi.Element, props NumberBoxProps, fonts *runtimeFonts, initial ...float64) *wenyi.Element {
	debugRoot := componentDebugName(k, "numberbox", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	colors := recipe.States
	minV, maxV, step := props.Min, props.Max, props.Step
	minSet := props.minSet || props.MinSet || props.Min != 0
	maxSet := props.maxSet || props.MaxSet || props.Max != 0
	// Registry/struct callers cannot set the unexported option-presence flags.
	// Preserve the legacy 0 lower bound when a positive upper bound is supplied
	// with Min: 0, while completely omitted bounds stay unbounded. Direct
	// option-API callers with only Max(...) keep an unbounded lower bound.
	if !props.fromOptions && !props.minSet && !props.MinSet && props.Min == 0 && props.Max > 0 {
		minSet = true
	}
	invalidRange := false
	if !minSet {
		minV = math.Inf(-1)
	}
	if !maxSet {
		maxV = math.Inf(1)
	}
	if minSet && maxSet && maxV <= minV {
		// Explicit contradictory bounds are deterministic: report the field as
		// invalid and clamp to Min instead of silently rewriting Max.
		invalidRange = true
		maxV = minV
	}
	if step <= 0 {
		step = 1
	}
	precision := props.Precision
	if !props.precisionSet && precision == 0 {
		precision = decimalPlaces(step)
	}
	if precision < 0 {
		precision = 0
	}
	if precision > 6 {
		precision = 6
	}
	scale := math.Pow10(precision)
	round := func(v float64) float64 {
		return math.Round(v*scale) / scale
	}
	clamp := func(v float64) float64 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		if v < minV {
			v = minV
		}
		if v > maxV {
			v = maxV
		}
		if math.IsInf(v, 0) {
			return 0
		}
		return round(v)
	}
	format := func(v float64) string {
		v = round(v)
		if props.Format != nil {
			return props.Format(v)
		}
		return strconv.FormatFloat(v, 'f', precision, 64)
	}
	parseRaw := func(s string) (float64, bool) {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			return 0, false
		}
		var (
			v   float64
			err error
		)
		if props.Parse != nil {
			v, err = props.Parse(trimmed)
		} else {
			v, err = strconv.ParseFloat(trimmed, 64)
		}
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return v, true
	}
	parse := func(s string) (float64, bool) {
		v, ok := parseRaw(s)
		if !ok {
			return 0, false
		}
		return clamp(v), true
	}

	initialValue := 0.0
	if len(initial) > 0 {
		initialValue = initial[0]
	} else if parsed, ok := parse(props.Value); ok {
		initialValue = parsed
	}
	value := clamp(initialValue)
	text := format(value)
	parseInvalid := false
	enabled := !props.Disabled
	readOnly := props.ReadOnly
	focused, hovered, pressed := false, false, false

	borderWidth := recipe.BorderWidth
	hostStyle := func() wenyi.Style {
		borderColor := colors.Rest.Border
		bg := colors.Rest.Background
		invalid := props.Invalid || parseInvalid || invalidRange
		switch {
		case !enabled:
			borderColor = colors.Disabled.Border
			bg = colors.Disabled.Background
		case invalid:
			borderColor = colors.Invalid.Border
		case focused:
			borderColor = colors.Focus.Border
		case pressed:
			borderColor = colors.Pressed.Border
		case hovered:
			borderColor = colors.Hover.Border
		}
		style := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Height(recipe.Height).
			MinWidth(recipe.MinWidth).
			PaddingTRBL(0, 0, borderWidth, 0).
			Background(bg).
			BorderWidthTRBL(borderWidth, borderWidth, 0, borderWidth).
			BorderColor(borderColor).
			Radius(recipe.Radius).
			FlexShrink(0)
		if props.Width > 0 {
			style = style.Width(props.Width)
		}
		if props.MinWidth > 0 {
			style = style.MinWidth(props.MinWidth)
		}
		if props.Grow {
			style = style.FlexGrow(1).FlexShrink(1)
		}
		return style
	}
	host := wenyi.NewContainer(parent, hostStyle())
	setElementDebugName(host, debugRoot)

	inputStyle := func() wenyi.Style {
		return wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			FlexGrow(1).FlexShrink(1).
			Height(recipe.Height-2*borderWidth).
			PaddingTRBL(0, 4, 0, recipe.PaddingLeft).
			Background(clearFill).
			BorderWidth(borderWidth).
			BorderColor(clearStroke)
	}
	initialColor := colors.Rest.Foreground
	if props.Disabled {
		initialColor = colors.Disabled.Foreground
	}
	inputTS := func(color wenyi.Color) wenyi.TextStyle {
		return roleStyle(recipe.Role, color, fonts)
	}
	input := wenyi.NewInput(host, props.Placeholder, text, inputStyle(), inputTS(initialColor))
	setElementDebugName(input, debugChildName(debugRoot, "input"))
	_ = input.SetTextStyle(inputTS(initialColor))
	_ = input.SetStyle(inputStyle())
	if props.Disabled {
		_ = input.SetEnabled(false)
	}
	if props.ReadOnly {
		_ = input.SetReadOnly(true)
	}
	label := props.Label
	if label == "" {
		label = "Number"
	}
	_ = input.SetA11y(wenyi.A11yRoleTextInput, label, "")

	// Bottom focus underline joins the side borders, mirroring the Fluent
	// input recipe while spanning the full NumberBox width including spin
	// buttons.
	underline := wenyi.NewContainer(host, wenyi.NewStyle())
	setElementDebugName(underline, debugChildName(debugRoot, "underline"))

	actionSize := recipe.Height - 2*borderWidth
	if actionSize < 20 {
		actionSize = 20
	}
	var spinCol, incBtn, decBtn *wenyi.Element
	var stepBy func(float64)
	buttonHeight := (recipe.Height - 2*borderWidth) / 2
	if buttonHeight < 10 {
		buttonHeight = 10
	}
	if !props.HideSpinButtons {
		spinCol = wenyi.NewColumn(host, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			Width(actionSize).
			Height(recipe.Height-2*borderWidth).
			FlexShrink(0))
		setElementDebugName(spinCol, debugChildName(debugRoot, "spin"))
		incBtn = k.IconButton(spinCol, IconChevronUp, ButtonSubtle, SizeSmall,
			Width(actionSize), Height(buttonHeight),
			DebugName(debugChildName(debugRoot, "increment")),
			OnClick(func(*wenyi.Element) { stepBy(1) }))
		_ = incBtn.SetA11y(wenyi.A11yRoleButton, "Increment", "")
		decBtn = k.IconButton(spinCol, IconChevronDown, ButtonSubtle, SizeSmall,
			Width(actionSize), Height(buttonHeight),
			DebugName(debugChildName(debugRoot, "decrement")),
			OnClick(func(*wenyi.Element) { stepBy(-1) }))
		_ = decBtn.SetA11y(wenyi.A11yRoleButton, "Decrement", "")
	}

	updateButtons := func() {
		canStep := enabled && !readOnly
		setEnabled := func(btn *wenyi.Element, on bool) {
			if btn == nil {
				return
			}
			_ = btn.SetEnabled(on)
			if info, err := btn.A11y(); err == nil {
				flags := info.Flags
				if on {
					flags &^= wenyi.A11yFlagDisabled
				} else {
					flags |= wenyi.A11yFlagDisabled
				}
				_ = btn.SetMany(map[wenyi.Property]wenyi.Value{
					wenyi.PropA11yFlags: wenyi.UintValue(uint64(flags)),
				})
			}
		}
		if incBtn != nil {
			setEnabled(incBtn, canStep && value < maxV-1e-9)
		}
		if decBtn != nil {
			setEnabled(decBtn, canStep && value > minV+1e-9)
		}
	}
	updateChrome := func() {
		_ = host.SetStyle(hostStyle())
		_ = input.SetStyle(inputStyle())
		color := colors.Rest.Foreground
		if !enabled {
			color = colors.Disabled.Foreground
		}
		_ = input.SetTextStyle(inputTS(color))
		invalid := props.Invalid || parseInvalid || invalidRange
		underlineColor := colors.Rest.Border
		underlineH := float32(1)
		switch {
		case !enabled:
			underlineColor = colors.Disabled.Border
		case focused:
			if invalid {
				underlineColor = colors.Invalid.Border
			} else {
				underlineColor = colors.Focus.Border
			}
			underlineH = k.design.Metrics.Input.FocusUnderline
		case invalid:
			underlineColor = colors.Invalid.Border
		case pressed:
			underlineColor = colors.Pressed.Border
		case hovered:
			underlineColor = colors.Hover.Border
		}
		_ = underline.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().
			Left(recipe.Radius - borderWidth).
			Right(recipe.Radius - borderWidth).
			Bottom(0).
			Height(underlineH).
			Background(underlineColor).
			ZIndex(1))
		updateButtons()
		if invalidRange {
			_ = input.SetA11y(wenyi.A11yRoleTextInput, label, "Invalid range: Max must be greater than Min")
		} else {
			_ = input.SetA11y(wenyi.A11yRoleTextInput, label, "")
		}
		_ = input.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
	}
	emitValue := func() {
		if props.OnValue != nil {
			props.OnValue(value)
		}
		_ = input.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
	}
	emitText := func() {
		if props.OnChange != nil {
			props.OnChange(text)
		}
	}
	commitText := func() {
		if parseInvalid || strings.TrimSpace(text) == "" {
			parseInvalid = false
			text = format(value)
			_ = input.SetText(text)
			emitText()
		} else if formatted := format(value); formatted != text {
			text = formatted
			_ = input.SetText(text)
			emitText()
		}
		updateChrome()
	}
	stepBy = func(direction float64) {
		if !enabled || readOnly {
			return
		}
		if parseInvalid || strings.TrimSpace(text) == "" {
			parseInvalid = false
			text = format(value)
		}
		next := clamp(value + direction*step)
		if next != value {
			value = next
			emitValue()
		}
		text = format(value)
		_ = input.SetText(text)
		parseInvalid = false
		emitText()
		updateChrome()
		_ = input.Focus()
	}
	controller := &NumberBoxController{
		valueFn: func() float64 { return value },
		textFn:  func() string { return text },
		setVal: func(v float64) {
			if !enabled || readOnly {
				return
			}
			next := clamp(v)
			if next != value {
				value = next
				emitValue()
			}
			parseInvalid = false
			text = format(value)
			_ = input.SetText(text)
			emitText()
			updateChrome()
		},
		setText: func(s string) {
			if !enabled || readOnly {
				return
			}
			text = s
			_ = input.SetText(s)
			if parsed, ok := parseRaw(s); ok {
				parseInvalid = false
				clamped := clamp(parsed)
				if clamped != parsed {
					text = format(clamped)
					_ = input.SetText(text)
				}
				if clamped != value {
					value = clamped
					emitValue()
				}
			} else {
				parseInvalid = true
			}
			emitText()
			updateChrome()
		},
		inc:    func() { stepBy(1) },
		dec:    func() { stepBy(-1) },
		format: format,
	}

	_, _ = input.OnTextInput(func(string) {
		text = input.Text()
		if parsed, ok := parseRaw(text); ok {
			parseInvalid = false
			clamped := clamp(parsed)
			if clamped != parsed {
				text = format(clamped)
				_ = input.SetText(text)
			}
			if clamped != value {
				value = clamped
				emitValue()
			}
		} else {
			parseInvalid = true
		}
		emitText()
		updateChrome()
	})
	_, _ = input.OnFocusChange(func(v bool) {
		focused = v
		if !v {
			commitText()
		}
		updateChrome()
	})
	_, _ = input.OnHoverChange(func(v bool) { hovered = v; updateChrome() })
	_, _ = input.OnPressedChange(func(v bool) { pressed = v; updateChrome() })
	_, _ = input.OnEnabledChange(func(v bool) { enabled = v; updateChrome() })
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) {
			return
		}
		switch ev.Key {
		case 38: // Up
			stepBy(1)
		case 40: // Down
			stepBy(-1)
		case 13: // Enter
			commitText()
		}
	})
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventWheel, func(ev wenyi.Event) {
		if isCapturePhase(ev) {
			return
		}
		if ev.DeltaY < 0 {
			stepBy(1)
		} else if ev.DeltaY > 0 {
			stepBy(-1)
		}
	})
	updateChrome()
	if props.OnReady != nil {
		props.OnReady(controller)
	}
	return host
}
