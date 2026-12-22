// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// TimePickerProps configures k.TimePicker and the registered
// "<namespace>.timepicker" factory. Values are time-of-day values normalized
// to 2000-01-01 UTC; the date component is ignored and the zero time means no
// selection.
type TimePickerProps struct {
	Value        time.Time
	Min          time.Time
	Max          time.Time
	Format       string
	Hour12       bool
	Seconds      bool
	MinuteStep   int
	SecondStep   int
	AMLabel      string
	PMLabel      string
	Placeholder  string
	Label        string
	ClearLabel   string
	Size         Size
	Invalid      bool
	Disabled     bool
	Width        float32
	MinWidth     float32
	MaxWidth     float32
	Height       float32
	Grow         bool
	OnChange     func(time.Time)
	OnTextChange func(text string)
	OnReady      func(*TimePickerController)
	DebugName    string
}

// TimePickerOption configures k.TimePicker.
type TimePickerOption interface{ applyTimePicker(*TimePickerProps) }

// TimePickerController exposes programmatic control over a TimePicker.
type TimePickerController struct {
	valueFn    func() time.Time
	setValueFn func(time.Time)
	textFn     func() string
	setTextFn  func(string)
	openFn     func() bool
	setOpenFn  func(bool)
}

// Value returns the committed time-of-day or the zero time when empty/invalid.
func (c *TimePickerController) Value() time.Time {
	if c == nil || c.valueFn == nil {
		return time.Time{}
	}
	return c.valueFn()
}

// SetValue commits a time-of-day value (zero clears) when allowed by min/max.
func (c *TimePickerController) SetValue(t time.Time) {
	if c != nil && c.setValueFn != nil {
		c.setValueFn(t)
	}
}

// Text returns the current input text.
func (c *TimePickerController) Text() string {
	if c == nil || c.textFn == nil {
		return ""
	}
	return c.textFn()
}

// SetText updates the input text and parses/validates it like typing.
func (c *TimePickerController) SetText(text string) {
	if c != nil && c.setTextFn != nil {
		c.setTextFn(text)
	}
}

// Open reports whether the clock popup is open.
func (c *TimePickerController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// SetOpen opens or closes the clock popup.
func (c *TimePickerController) SetOpen(open bool) {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(open)
	}
}

// Close closes the clock popup and restores input focus.
func (c *TimePickerController) Close() {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(false)
	}
}

type timePickerValueOption time.Time

func (o timePickerValueOption) applyTimePicker(p *TimePickerProps) { p.Value = time.Time(o) }

// TimePickerValue sets the initial time-of-day value.
func TimePickerValue(t time.Time) timePickerValueOption { return timePickerValueOption(t) }

type timePickerMinOption time.Time

func (o timePickerMinOption) applyTimePicker(p *TimePickerProps) { p.Min = time.Time(o) }

// TimePickerMin sets the inclusive minimum time-of-day.
func TimePickerMin(t time.Time) timePickerMinOption { return timePickerMinOption(t) }

type timePickerMaxOption time.Time

func (o timePickerMaxOption) applyTimePicker(p *TimePickerProps) { p.Max = time.Time(o) }

// TimePickerMax sets the inclusive maximum time-of-day.
func TimePickerMax(t time.Time) timePickerMaxOption { return timePickerMaxOption(t) }

type timePickerFormatOption string

func (o timePickerFormatOption) applyTimePicker(p *TimePickerProps) { p.Format = string(o) }

// TimePickerFormat overrides the Go time layout used for display and parsing.
// Without it the layout follows the 12/24-hour and seconds options.
func TimePickerFormat(layout string) timePickerFormatOption { return timePickerFormatOption(layout) }

type timePickerHour12Option struct{}

func (o timePickerHour12Option) applyTimePicker(p *TimePickerProps) { p.Hour12 = true }

// TimePicker12Hour selects 12-hour formatting with AM/PM handling.
func TimePicker12Hour() timePickerHour12Option { return timePickerHour12Option{} }

type timePickerSecondsOption struct{}

func (o timePickerSecondsOption) applyTimePicker(p *TimePickerProps) { p.Seconds = true }

// TimePickerShowSeconds includes seconds in formatting, parsing and popup
// columns.
func TimePickerShowSeconds() timePickerSecondsOption { return timePickerSecondsOption{} }

type timePickerMinuteStepOption int

func (o timePickerMinuteStepOption) applyTimePicker(p *TimePickerProps) { p.MinuteStep = int(o) }

// TimePickerMinuteStep sets the minute increment (1-59, default 1) used by
// Up/Down arrow stepping and the popup minute column. Step-limited popup
// lists retain a non-step-aligned current minute as an additional entry so the
// current value always remains visibly selected.
func TimePickerMinuteStep(step int) timePickerMinuteStepOption {
	return timePickerMinuteStepOption(step)
}

type timePickerSecondStepOption int

func (o timePickerSecondStepOption) applyTimePicker(p *TimePickerProps) { p.SecondStep = int(o) }

// TimePickerSecondStep sets the second increment (1-59, default 1) used by
// Ctrl+Up/Down stepping and the popup second column.
func TimePickerSecondStep(step int) timePickerSecondStepOption {
	return timePickerSecondStepOption(step)
}

type timePickerAMLabelOption string

func (o timePickerAMLabelOption) applyTimePicker(p *TimePickerProps) { p.AMLabel = string(o) }

// TimePickerAMLabel overrides the AM period label ("AM").
func TimePickerAMLabel(label string) timePickerAMLabelOption { return timePickerAMLabelOption(label) }

type timePickerPMLabelOption string

func (o timePickerPMLabelOption) applyTimePicker(p *TimePickerProps) { p.PMLabel = string(o) }

// TimePickerPMLabel overrides the PM period label ("PM").
func TimePickerPMLabel(label string) timePickerPMLabelOption { return timePickerPMLabelOption(label) }

type timePickerPlaceholderOption string

func (o timePickerPlaceholderOption) applyTimePicker(p *TimePickerProps) { p.Placeholder = string(o) }

// TimePickerPlaceholder overrides the input placeholder ("Select a time").
func TimePickerPlaceholder(text string) timePickerPlaceholderOption {
	return timePickerPlaceholderOption(text)
}

type timePickerLabelOption string

func (o timePickerLabelOption) applyTimePicker(p *TimePickerProps) { p.Label = string(o) }

// TimePickerLabel sets the accessible input/popup name ("Time").
func TimePickerLabel(label string) timePickerLabelOption { return timePickerLabelOption(label) }

type timePickerClearLabelOption string

func (o timePickerClearLabelOption) applyTimePicker(p *TimePickerProps) { p.ClearLabel = string(o) }

// TimePickerClearLabel overrides the clear button accessible name
// ("Clear time").
func TimePickerClearLabel(label string) timePickerClearLabelOption {
	return timePickerClearLabelOption(label)
}

type timePickerChangeOption struct{ fn func(time.Time) }

func (o timePickerChangeOption) applyTimePicker(p *TimePickerProps) { p.OnChange = o.fn }

// OnTimePickerChange registers a callback invoked when the parsed time value
// changes (including clearing to the zero time).
func OnTimePickerChange(fn func(time.Time)) timePickerChangeOption {
	return timePickerChangeOption{fn: fn}
}

type timePickerControlOption struct{ fn func(*TimePickerController) }

func (o timePickerControlOption) applyTimePicker(p *TimePickerProps) { p.OnReady = o.fn }

// TimePickerControl receives a controller for programmatic value/text/popup
// control.
func TimePickerControl(fn func(*TimePickerController)) timePickerControlOption {
	return timePickerControlOption{fn: fn}
}

func (s Size) applyTimePicker(p *TimePickerProps)             { p.Size = s }
func (o widthOption) applyTimePicker(p *TimePickerProps)      { p.Width = float32(o) }
func (o minWidthOption) applyTimePicker(p *TimePickerProps)   { p.MinWidth = float32(o) }
func (o maxWidthOption) applyTimePicker(p *TimePickerProps)   { p.MaxWidth = float32(o) }
func (o heightOption) applyTimePicker(p *TimePickerProps)     { p.Height = float32(o) }
func (o growOption) applyTimePicker(p *TimePickerProps)       { p.Grow = bool(o) }
func (o disabledOption) applyTimePicker(p *TimePickerProps)   { p.Disabled = true }
func (o invalidOption) applyTimePicker(p *TimePickerProps)    { p.Invalid = true }
func (o textChangeOption) applyTimePicker(p *TimePickerProps) { p.OnTextChange = o.fn }

var (
	_ TimePickerOption = SizeMedium
	_ TimePickerOption = Width(0)
	_ TimePickerOption = MinWidth(0)
	_ TimePickerOption = MaxWidth(0)
	_ TimePickerOption = Height(0)
	_ TimePickerOption = Grow()
	_ TimePickerOption = Disabled()
	_ TimePickerOption = Invalid()
	_ TimePickerOption = OnTextChange(nil)
	_ TimePickerOption = TimePickerValue(time.Time{})
	_ TimePickerOption = TimePickerMin(time.Time{})
	_ TimePickerOption = TimePickerMax(time.Time{})
	_ TimePickerOption = TimePickerFormat("")
	_ TimePickerOption = TimePicker12Hour()
	_ TimePickerOption = TimePickerShowSeconds()
	_ TimePickerOption = TimePickerMinuteStep(1)
	_ TimePickerOption = TimePickerSecondStep(1)
	_ TimePickerOption = TimePickerAMLabel("")
	_ TimePickerOption = TimePickerPMLabel("")
	_ TimePickerOption = TimePickerPlaceholder("")
	_ TimePickerOption = TimePickerLabel("")
	_ TimePickerOption = TimePickerClearLabel("")
	_ TimePickerOption = OnTimePickerChange(nil)
	_ TimePickerOption = TimePickerControl(nil)
	_ TimePickerOption = debugNameOption("")
)

const timePickerModifierCtrl uint64 = 1 << 1

var timePickerBaseDate = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func normalizeTimeOfDay(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return time.Date(2000, 1, 1, t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
}

func sameTimeOfDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	return a.Hour() == b.Hour() && a.Minute() == b.Minute() && a.Second() == b.Second()
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func clampTimeStep(step int) int {
	if step < 1 {
		return 1
	}
	if step > 59 {
		return 59
	}
	return step
}

func timePickerColumnWidth(k *Kit) float32 {
	if k != nil && k.Density() == CompactDensity {
		return 56
	}
	return 64
}

// TimePicker builds a WinUI 3 / Fluent 2 time picker: a formatted editable
// native Input with a trailing clock icon, conditional clear action, dynamic
// validation underline/icon, 12/24-hour formatting with configurable AM/PM
// labels, optional seconds, minute/second step and min/max bounds, Up/Down
// (and Ctrl+Up/Down seconds) stepping with midnight rollover, and a scene-root
// absolute multi-column popup (the documented public absolute-layout fallback
// until wenyi exposes a generic overlay primitive).
func (k *Kit) TimePicker(parent *wenyi.Element, opts ...TimePickerOption) *wenyi.Element {
	props := TimePickerProps{
		MinuteStep:  1,
		SecondStep:  1,
		AMLabel:     "AM",
		PMLabel:     "PM",
		Placeholder: "Select a time",
		Label:       "Time",
		ClearLabel:  "Clear time",
		Size:        SizeMedium,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTimePicker(&props)
		}
	}
	return k.buildTimePicker(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildTimePicker(parent *wenyi.Element, props TimePickerProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "timepicker", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	spec := k.design.Metrics.Input.Sizes.For(size)
	iconSize := spec.IconSize
	if iconSize <= 0 {
		iconSize = k.design.Metrics.Icon.For(size)
	}
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "Select a time"
	}
	label := props.Label
	if label == "" {
		label = "Time"
	}
	clearLabel := props.ClearLabel
	if clearLabel == "" {
		clearLabel = "Clear time"
	}
	amLabel := props.AMLabel
	if amLabel == "" {
		amLabel = "AM"
	}
	pmLabel := props.PMLabel
	if pmLabel == "" {
		pmLabel = "PM"
	}
	minuteStep := clampTimeStep(props.MinuteStep)
	secondStep := clampTimeStep(props.SecondStep)
	minTime := normalizeTimeOfDay(props.Min)
	maxTime := normalizeTimeOfDay(props.Max)
	if !minTime.IsZero() && !maxTime.IsZero() && maxTime.Before(minTime) {
		minTime, maxTime = maxTime, minTime
	}
	timeAllowed := func(t time.Time) bool {
		if t.IsZero() {
			return false
		}
		if !minTime.IsZero() && t.Before(minTime) {
			return false
		}
		if !maxTime.IsZero() && t.After(maxTime) {
			return false
		}
		return true
	}

	formatClock := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		if props.Format != "" {
			return t.Format(props.Format)
		}
		h, m, s := t.Hour(), t.Minute(), t.Second()
		if props.Hour12 {
			h12 := h % 12
			if h12 == 0 {
				h12 = 12
			}
			text := twoDigits(h12) + ":" + twoDigits(m)
			if props.Seconds {
				text += ":" + twoDigits(s)
			}
			period := amLabel
			if h >= 12 {
				period = pmLabel
			}
			return text + " " + period
		}
		text := twoDigits(h) + ":" + twoDigits(m)
		if props.Seconds {
			text += ":" + twoDigits(s)
		}
		return text
	}
	parseClock := func(input string) (time.Time, bool, bool) {
		trimmed := strings.TrimSpace(input)
		if trimmed == "" {
			return time.Time{}, false, false
		}
		if props.Format != "" {
			parsed, err := time.Parse(props.Format, trimmed)
			if err != nil {
				return time.Time{}, false, true
			}
			t := normalizeTimeOfDay(parsed)
			if !timeAllowed(t) {
				return time.Time{}, false, true
			}
			return t, true, false
		}
		parts := strings.Fields(trimmed)
		if len(parts) == 0 {
			return time.Time{}, false, true
		}
		clockPart := parts[0]
		period := -1 // -1 unknown, 0 AM, 1 PM
		if props.Hour12 {
			if len(parts) != 2 {
				return time.Time{}, false, true
			}
			token := strings.ToLower(parts[1])
			switch {
			case token == strings.ToLower(amLabel) || token == "am":
				period = 0
			case token == strings.ToLower(pmLabel) || token == "pm":
				period = 1
			default:
				return time.Time{}, false, true
			}
		} else if len(parts) != 1 {
			return time.Time{}, false, true
		}
		fields := strings.Split(clockPart, ":")
		if len(fields) != 2 && !(props.Seconds && len(fields) == 3) {
			return time.Time{}, false, true
		}
		hour, err := strconv.Atoi(fields[0])
		if err != nil {
			return time.Time{}, false, true
		}
		minute, err := strconv.Atoi(fields[1])
		if err != nil || minute < 0 || minute > 59 {
			return time.Time{}, false, true
		}
		second := 0
		if len(fields) == 3 {
			second, err = strconv.Atoi(fields[2])
			if err != nil || second < 0 || second > 59 {
				return time.Time{}, false, true
			}
		}
		if props.Hour12 {
			if hour < 1 || hour > 12 {
				return time.Time{}, false, true
			}
			if period == 1 {
				if hour != 12 {
					hour += 12
				}
			} else if hour == 12 {
				hour = 0
			}
		} else if hour < 0 || hour > 23 {
			return time.Time{}, false, true
		}
		t := time.Date(2000, 1, 1, hour, minute, second, 0, time.UTC)
		if !timeAllowed(t) {
			return time.Time{}, false, true
		}
		return t, true, false
	}

	// Input geometry with trailing clear action + clock icon + invalid space.
	baseRight := recipe.PaddingRight
	actionSize := recipe.Height - 2*recipe.BorderWidth
	if actionSize < 20 {
		actionSize = 20
	}
	clearReserve := actionSize + 4
	iconReserve := iconSize + 6
	padLeft := recipe.PaddingLeft
	padRight := baseRight + clearReserve + iconReserve + 20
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

	clockIcon := k.newIconElement(input, IconClock, IconVariantRegular, iconSize, iconSize, p.Foreground3,
		wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop).
			Right(8-padRight).
			Width(iconSize).Height(iconSize).
			ZIndex(1),
		fonts, debugChildName(debugRoot, "clock-icon"))
	if props.Disabled {
		clockIcon.SetColor(p.ForegroundDisabled)
	}

	invalidDist := actionSize + iconSize + 16
	invalidStyle := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Top((recipe.Height - 16) / 2).
		Right(invalidDist - padRight).
		Width(16).Height(16).
		ZIndex(1)
	invalidHost := wenyi.NewContainer(input, invalidStyle)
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

	var clearSlot, clearBtn *wenyi.Element
	clearButtonSize := SizeSmall
	if actionSize >= 28 {
		clearButtonSize = SizeMedium
	}
	clearSlot = wenyi.NewContainer(input, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Top(actionTop).
		Right(12+iconSize-padRight).
		Width(actionSize).Height(actionSize).
		ZIndex(2))
	if clearSlot != nil && clearSlot.Valid() {
		setElementDebugName(clearSlot, debugChildName(debugRoot, "clear.slot"))
		clearBtn = k.IconButton(clearSlot, IconDismiss, ButtonSubtle, clearButtonSize,
			Width(actionSize), Height(actionSize),
			DebugName(debugChildName(debugRoot, "clear")))
	}
	if clearBtn != nil && clearBtn.Valid() {
		_ = clearBtn.SetA11y(wenyi.A11yRoleButton, clearLabel, "")
		if props.Disabled {
			_ = clearBtn.SetEnabled(false)
		}
		_ = clearBtn.SetVisible(false)
	}
	if clearSlot != nil && clearSlot.Valid() {
		_ = clearSlot.SetVisible(false)
	}

	value := normalizeTimeOfDay(props.Value)
	text := ""
	parseInvalid := false
	if !value.IsZero() {
		formatted := formatClock(value)
		if timeAllowed(value) {
			text = formatted
		} else {
			text = formatted
			parseInvalid = true
			value = time.Time{}
		}
	}
	visualInvalid = props.Invalid || parseInvalid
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
	updateClearVisibility := func() {
		visible := !props.Disabled && input.Text() != ""
		if clearSlot != nil && clearSlot.Valid() {
			_ = clearSlot.SetVisible(visible)
		}
		if clearBtn != nil && clearBtn.Valid() {
			_ = clearBtn.SetVisible(visible)
		}
	}
	updateClearVisibility()
	applyInputState()

	var (
		open        bool
		popup       *wenyi.Element
		outsideSub  *wenyi.Subscription
		rootEl      *wenyi.Element
		stalePopups []*wenyi.Element
		columnInner []*wenyi.Element
		columnOpts  [][]*wenyi.Element
		columnBase  [][]wenyi.Style
		columnSel   [][]bool
		columnVal   [][]int
		popupRowH   float32
		popupListH  float32
		popupScroll []float32
	)

	setClockValue := func(next time.Time, notify bool) {
		next = normalizeTimeOfDay(next)
		changed := !sameTimeOfDay(value, next)
		value = next
		if notify && changed && props.OnChange != nil {
			props.OnChange(value)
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
	handleText := func(current string, emitChange bool) {
		if current != text {
			text = current
		}
		if props.OnTextChange != nil {
			props.OnTextChange(current)
		}
		updateClearVisibility()
		parsed, valid, invalid := parseClock(current)
		if invalid {
			updateInvalid(true)
			return
		}
		updateInvalid(false)
		if valid {
			if emitChange {
				setClockValue(parsed, true)
			} else {
				value = parsed
			}
		} else {
			if emitChange {
				setClockValue(time.Time{}, true)
			} else {
				value = time.Time{}
			}
		}
	}
	applyParsedValue := func(t time.Time, emit bool) {
		formatted := formatClock(t)
		textChanged := input.Text() != formatted
		setInputText(formatted)
		updateInvalid(false)
		updateClearVisibility()
		setClockValue(t, emit)
		if textChanged && props.OnTextChange != nil {
			props.OnTextChange(formatted)
		}
	}

	var (
		closePopup      func(fromCallback bool)
		openPopup       func(focusPopup bool)
		updatePopup     func()
		selectColumn    func(col, value int) bool
		focusColumn     func(col int) bool
		stepColumn      func(col, delta int) bool
		popupStartValue time.Time
		activeCol       int
		pendingFocusCol = -1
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
		columnInner = nil
		columnOpts = nil
		columnBase = nil
		columnSel = nil
		columnVal = nil
		popupScroll = nil
		pendingFocusCol = -1
		setInputA11y()
	}

	scrollColumn := func(col int) {
		if col < 0 || col >= len(columnInner) || col >= len(columnVal) {
			return
		}
		selectedPos := -1
		for i, v := range columnVal[col] {
			if i < len(columnSel[col]) && columnSel[col][i] {
				selectedPos = i
				_ = v
				break
			}
		}
		offset := popupScroll[col]
		if selectedPos >= 0 && popupListH > 0 && popupRowH > 0 {
			visibleRows := int(popupListH / popupRowH)
			if visibleRows < 1 {
				visibleRows = 1
			}
			start := selectedPos - visibleRows/2
			if start < 0 {
				start = 0
			}
			maxStart := len(columnVal[col]) - visibleRows
			if maxStart < 0 {
				maxStart = 0
			}
			if start > maxStart {
				start = maxStart
			}
			offset = float32(start) * popupRowH
		}
		popupScroll[col] = offset
		if columnInner[col] != nil && columnInner[col].Valid() {
			_ = columnInner[col].SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStretch).
				WidthPercent(100).
				FlexShrink(0).
				Transform(1, 0, 0, 1, 0, -offset))
		}
	}
	updatePopup = func() {
		if !open || popup == nil || !popup.Valid() {
			return
		}
		hour := 0
		minute := 0
		second := 0
		if !value.IsZero() {
			hour, minute, second = value.Hour(), value.Minute(), value.Second()
		}
		h12 := hour % 12
		if h12 == 0 {
			h12 = 12
		}
		pm := hour >= 12
		for col := range columnOpts {
			for i, el := range columnOpts[col] {
				if el == nil || !el.Valid() {
					continue
				}
				v := columnVal[col][i]
				selected := false
				switch {
				case col == 0: // hour
					if props.Hour12 {
						selected = v == h12
					} else {
						selected = v == hour
					}
				case col == 1: // minute
					selected = v == minute
				case props.Seconds && col == 2: // second
					selected = v == second
				case (props.Seconds && col == 3) || (!props.Seconds && col == 2): // period
					selected = (v == 1) == pm
				}
				columnSel[col][i] = selected
				bg := clearFill
				if selected {
					bg = p.SubtleBackgroundSelected
				}
				_ = el.SetStyle(columnBase[col][i].Background(bg))
				_ = el.SetFocusable(selected)
				flags := uint32(0)
				if selected {
					flags |= wenyi.A11yFlagSelected | wenyi.A11yFlagFocusable
				}
				setButtonA11yFlags(el, flags, wenyi.A11yFlagSelected|wenyi.A11yFlagFocusable)
			}
			scrollColumn(col)
		}
	}
	focusColumn = func(col int) bool {
		if col < 0 || col >= len(columnOpts) {
			return false
		}
		activeCol = col
		for i, el := range columnOpts[col] {
			if el == nil || !el.Valid() || i >= len(columnSel[col]) || !columnSel[col][i] {
				continue
			}
			if err := el.Focus(); err == nil && el.Focused() {
				return true
			}
			return false
		}
		return false
	}
	selectColumn = func(col, v int) bool {
		if props.Disabled {
			return false
		}
		base := value
		if base.IsZero() {
			base = timePickerBaseDate
		}
		hour, minute, second := base.Hour(), base.Minute(), base.Second()
		switch {
		case col == 0:
			if props.Hour12 {
				pm := hour >= 12
				if v == 12 {
					if pm {
						hour = 12
					} else {
						hour = 0
					}
				} else if pm {
					hour = v + 12
				} else {
					hour = v
				}
			} else {
				hour = v
			}
		case col == 1:
			minute = v
		case props.Seconds && col == 2:
			second = v
		default:
			if v == 1 {
				if hour < 12 {
					hour += 12
				}
			} else if hour >= 12 {
				hour -= 12
			}
		}
		next := time.Date(2000, 1, 1, hour, minute, second, 0, time.UTC)
		if !timeAllowed(next) {
			return false
		}
		applyParsedValue(next, true)
		updatePopup()
		return true
	}
	stepColumn = func(col, delta int) bool {
		if col < 0 || col >= len(columnVal) || delta == 0 {
			return false
		}
		cur := -1
		for i := range columnVal[col] {
			if i < len(columnSel[col]) && columnSel[col][i] {
				cur = i
				break
			}
		}
		if cur < 0 {
			cur = 0
		}
		if delta > 0 {
			start := cur + delta
			if start >= len(columnVal[col]) {
				start = len(columnVal[col]) - 1
			}
			for i := start; i >= 0; i-- {
				if selectColumn(col, columnVal[col][i]) {
					focusColumn(col)
					return true
				}
			}
			return false
		}
		start := cur + delta
		if start < 0 {
			start = 0
		}
		for i := start; i < len(columnVal[col]); i++ {
			if selectColumn(col, columnVal[col][i]) {
				focusColumn(col)
				return true
			}
		}
		return false
	}

	openPopup = func(focusPopup bool) {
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
		popupRowH = recipe.Height
		visibleRows := float32(5)
		popupListH = visibleRows * popupRowH
		colW := timePickerColumnWidth(k)
		colCount := 2
		if props.Seconds {
			colCount++
		}
		if props.Hour12 {
			colCount++
		}
		const colGap float32 = 4
		popupW := float32(colCount)*colW + float32(colCount-1)*colGap + 2*dropdownPopupPad + 2*dropdownPopupBorder
		popupH := popupListH + 2*dropdownPopupPad + 2*dropdownPopupBorder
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
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignStart).
			Gap(colGap).
			Absolute().
			Left(x - viewport.X).
			Top(y - viewport.Y).
			Width(popupW).
			Height(popupH).
			Padding(dropdownPopupPad).
			Background(p.Background1).
			BorderWidth(dropdownPopupBorder).
			BorderColor(p.Stroke2).
			Radius(4).
			Clip().
			ZIndex(dropdownZIndex)
		popupStyle = p.applyShadow(popupStyle, 4)
		popup = wenyi.NewRow(rootEl, popupStyle)
		setElementDebugName(popup, debugChildName(debugRoot, "popup"))
		_ = popup.SetA11y(wenyi.A11yRoleList, label, "")

		columnInner = nil
		columnOpts = nil
		columnBase = nil
		columnSel = nil
		columnVal = nil
		popupScroll = nil
		addColumn := func(debugName, groupLabel string, values []int, labels []string, names []string) {
			col := len(columnInner)
			colWrap := wenyi.NewContainer(popup, wenyi.NewStyle().
				Display(wenyi.DisplayBlock).
				Width(colW).
				Height(popupListH).
				FlexShrink(0).
				Clip())
			setElementDebugName(colWrap, debugChildName(debugRoot, "column."+debugName))
			_ = colWrap.SetA11y(wenyi.A11yRoleGroup, groupLabel, "")
			inner := wenyi.NewColumn(colWrap, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStretch).
				WidthPercent(100).
				FlexShrink(0))
			setElementDebugName(inner, debugChildName(debugRoot, "column."+debugName+".list"))
			columnInner = append(columnInner, inner)
			columnOpts = append(columnOpts, make([]*wenyi.Element, 0, len(values)))
			columnBase = append(columnBase, make([]wenyi.Style, 0, len(values)))
			columnSel = append(columnSel, make([]bool, len(values)))
			columnVal = append(columnVal, append([]int(nil), values...))
			popupScroll = append(popupScroll, 0)
			for i, v := range values {
				idx := i
				val := v
				baseStyle := wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					JustifyContent(wenyi.JustifyCenter).
					Gap(0).
					Width(colW).
					Height(popupRowH).
					Padding(0).
					Background(clearFill).
					BorderWidth(1).
					BorderColor(clearStroke).
					Radius(4).
					FlexShrink(0)
				rowTS := roleStyle(recipe.Role, p.Foreground1, fonts)
				btn := wenyi.NewButton(inner, labels[i], baseStyle, rowTS)
				setElementDebugName(btn, debugChildName(debugRoot, "option."+debugName+"["+itoa(idx)+"]"))
				_ = btn.SetTextStyle(rowTS)
				_ = btn.SetHoverStyle(baseStyle.Background(p.SubtleBackgroundHover))
				_ = btn.SetPressedStyle(baseStyle.Background(p.SubtleBackgroundPressed))
				_ = btn.SetStateStyle(wenyi.StateFocus, baseStyle.BorderColor(p.StrokeFocus2))
				_ = btn.SetFocusable(false)
				_ = btn.SetA11y(wenyi.A11yRoleListItem, names[i], "")
				_, _ = btn.OnActivate(func(wenyi.Event) {
					if !open {
						return
					}
					selectColumn(col, val)
					_ = input.Focus()
				})
				_, _ = btn.OnFocusChange(func(focused bool) {
					if focused {
						activeCol = col
					}
				})
				columnOpts[col] = append(columnOpts[col], btn)
				columnBase[col] = append(columnBase[col], baseStyle)
			}
		}
		// Hour column.
		hourValues := make([]int, 0, 24)
		hourLabels := make([]string, 0, 24)
		hourNames := make([]string, 0, 24)
		if props.Hour12 {
			for h := 1; h <= 12; h++ {
				hourValues = append(hourValues, h)
				hourLabels = append(hourLabels, itoa(h))
				hourNames = append(hourNames, "Hour "+itoa(h))
			}
		} else {
			for h := 0; h < 24; h++ {
				hourValues = append(hourValues, h)
				hourLabels = append(hourLabels, twoDigits(h))
				hourNames = append(hourNames, "Hour "+itoa(h))
			}
		}
		addColumn("hour", "Hour", hourValues, hourLabels, hourNames)
		minuteValues := make([]int, 0, 60)
		minuteLabels := make([]string, 0, 60)
		minuteNames := make([]string, 0, 60)
		for m := 0; m < 60; m += minuteStep {
			minuteValues = append(minuteValues, m)
			minuteLabels = append(minuteLabels, twoDigits(m))
			minuteNames = append(minuteNames, "Minute "+itoa(m))
		}
		// Step-limited lists retain a non-step-aligned current value so the
		// current time always has a visible selected row (documented policy).
		if !value.IsZero() {
			curMin := value.Minute()
			found := false
			for _, m := range minuteValues {
				if m == curMin {
					found = true
					break
				}
			}
			if !found {
				pos := sort.SearchInts(minuteValues, curMin)
				minuteValues = append(minuteValues, 0)
				copy(minuteValues[pos+1:], minuteValues[pos:])
				minuteValues[pos] = curMin
				minuteLabels = append(minuteLabels, "")
				copy(minuteLabels[pos+1:], minuteLabels[pos:])
				minuteLabels[pos] = twoDigits(curMin)
				minuteNames = append(minuteNames, "")
				copy(minuteNames[pos+1:], minuteNames[pos:])
				minuteNames[pos] = "Minute " + itoa(curMin)
			}
		}
		addColumn("minute", "Minute", minuteValues, minuteLabels, minuteNames)
		if props.Seconds {
			secondValues := make([]int, 0, 60)
			secondLabels := make([]string, 0, 60)
			secondNames := make([]string, 0, 60)
			for s := 0; s < 60; s += secondStep {
				secondValues = append(secondValues, s)
				secondLabels = append(secondLabels, twoDigits(s))
				secondNames = append(secondNames, "Second "+itoa(s))
			}
			if !value.IsZero() {
				curSec := value.Second()
				found := false
				for _, s := range secondValues {
					if s == curSec {
						found = true
						break
					}
				}
				if !found {
					pos := sort.SearchInts(secondValues, curSec)
					secondValues = append(secondValues, 0)
					copy(secondValues[pos+1:], secondValues[pos:])
					secondValues[pos] = curSec
					secondLabels = append(secondLabels, "")
					copy(secondLabels[pos+1:], secondLabels[pos:])
					secondLabels[pos] = twoDigits(curSec)
					secondNames = append(secondNames, "")
					copy(secondNames[pos+1:], secondNames[pos:])
					secondNames[pos] = "Second " + itoa(curSec)
				}
			}
			addColumn("second", "Second", secondValues, secondLabels, secondNames)
		}
		if props.Hour12 {
			addColumn("period", "Period", []int{0, 1}, []string{amLabel, pmLabel}, []string{amLabel, pmLabel})
		}
		if popup == nil || !popup.Valid() {
			closePopup(false)
			return
		}
		open = true
		popupStartValue = value
		activeCol = 0
		pendingFocusCol = -1
		setInputA11y()
		updatePopup()
		_, _ = popup.OnLayoutChanged(func(wenyi.Rect) {
			if pendingFocusCol >= 0 && open {
				col := pendingFocusCol
				pendingFocusCol = -1
				focusColumn(col)
			}
		})
		if focusPopup {
			_ = focusColumn(0)
			pendingFocusCol = 0
		}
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
			switch ev.Key {
			case 27: // Escape cancels popup edits and restores input focus
				if !sameTimeOfDay(value, popupStartValue) {
					value = popupStartValue
					setInputText(formatClock(value))
					updateInvalid(false)
					updateClearVisibility()
				}
				closePopup(true)
				_ = input.Focus()
			case 13: // Enter commits and closes
				closePopup(false)
				_ = input.Focus()
			case wenyi.KeyTab: // Tab commits and moves forward from input
				closePopup(false)
				_ = input.Focus()
			case 37: // Left moves to previous column
				if activeCol > 0 {
					focusColumn(activeCol - 1)
				}
			case 39: // Right moves to next column
				if activeCol+1 < len(columnOpts) {
					focusColumn(activeCol + 1)
				}
			case 38: // Up increments selected value in active column
				stepColumn(activeCol, -1)
			case 40: // Down decrements selected value in active column
				stepColumn(activeCol, 1)
			case 36: // Home selects first allowed entry in active column
				stepColumn(activeCol, -len(columnVal[activeCol])-1)
			case 35: // End selects last allowed entry in active column
				stepColumn(activeCol, len(columnVal[activeCol])+1)
			case 33: // PageUp moves back five entries
				stepColumn(activeCol, -5)
			case 34: // PageDown moves forward five entries
				stepColumn(activeCol, 5)
			}
		})
	}

	var shiftClock func(deltaMinutes, deltaSeconds, deltaHours int)
	shiftClock = func(deltaMinutes, deltaSeconds, deltaHours int) {
		if props.Disabled {
			return
		}
		base := value
		if base.IsZero() {
			base = timePickerBaseDate
		}
		total := base.Hour()*3600 + base.Minute()*60 + base.Second() +
			deltaHours*3600 + deltaMinutes*60 + deltaSeconds
		total = ((total % 86400) + 86400) % 86400
		next := time.Date(2000, 1, 1, total/3600, (total%3600)/60, total%60, 0, time.UTC)
		positive := deltaHours > 0 || (deltaHours == 0 && (deltaMinutes > 0 || (deltaMinutes == 0 && deltaSeconds > 0)))
		if !minTime.IsZero() || !maxTime.IsZero() {
			if !minTime.IsZero() && next.Before(minTime) {
				if value.IsZero() || positive {
					next = minTime
				} else if !maxTime.IsZero() && value.Equal(maxTime) {
					next = value
				} else {
					next = minTime
				}
			}
			if !maxTime.IsZero() && next.After(maxTime) {
				if value.IsZero() || !positive {
					next = maxTime
				} else if !minTime.IsZero() && value.Equal(minTime) {
					next = value
				} else {
					next = maxTime
				}
			}
			if !timeAllowed(next) {
				return
			}
		}
		if value.IsZero() {
			if positive && !minTime.IsZero() {
				next = minTime
			} else if !positive && !maxTime.IsZero() {
				next = maxTime
			}
		}
		applyParsedValue(next, true)
		if open {
			updatePopup()
		}
	}

	var clearDate func()
	clearDate = func() {
		if props.Disabled {
			return
		}
		if open {
			closePopup(false)
		}
		textChanged := input.Text() != ""
		setInputText("")
		updateInvalid(false)
		updateClearVisibility()
		setClockValue(time.Time{}, true)
		_ = input.Focus()
		if textChanged && props.OnTextChange != nil {
			props.OnTextChange("")
		}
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
		handleText(current, true)
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		if clearBtn != nil && clearBtn.Valid() && clearBtn.Visible() {
			if cr, err := clearBtn.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, cr) {
				clearDate()
				return
			}
		}
		clickedIcon := false
		if clockIcon != nil && clockIcon.el != nil && clockIcon.el.Valid() {
			if ir, err := clockIcon.el.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, ir) {
				clickedIcon = true
			}
		}
		if clickedIcon {
			if open {
				closePopup(false)
			} else {
				openPopup(false)
			}
			return
		}
		if !open {
			openPopup(false)
		}
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		switch ev.Key {
		case 38: // Up
			if props.Seconds && ev.Modifiers&timePickerModifierCtrl != 0 {
				shiftClock(0, secondStep, 0)
			} else {
				shiftClock(minuteStep, 0, 0)
			}
		case 40: // Down
			if props.Seconds && ev.Modifiers&timePickerModifierCtrl != 0 {
				shiftClock(0, -secondStep, 0)
			} else {
				shiftClock(-minuteStep, 0, 0)
			}
		case 33: // PageUp -> next hour
			shiftClock(0, 0, 1)
		case 34: // PageDown -> previous hour
			shiftClock(0, 0, -1)
		case 13: // Enter toggles popup
			if open {
				closePopup(false)
			} else {
				openPopup(true)
			}
		case 27: // Escape closes and reverts uncommitted text/popup edits
			if open {
				if !sameTimeOfDay(value, popupStartValue) {
					value = popupStartValue
				}
				closePopup(false)
			}
			setInputText(formatClock(value))
			updateInvalid(false)
			updateClearVisibility()
			_ = input.Focus()
		case wenyi.KeyTab:
			if open {
				closePopup(false)
			}
		}
	})
	if clearBtn != nil && clearBtn.Valid() {
		_, _ = clearBtn.OnActivate(func(wenyi.Event) { clearDate() })
	}

	if props.OnReady != nil {
		props.OnReady(&TimePickerController{
			valueFn: func() time.Time { return value },
			setValueFn: func(t time.Time) {
				t = normalizeTimeOfDay(t)
				if t.IsZero() {
					if open {
						closePopup(false)
					}
					textChanged := input.Text() != ""
					setInputText("")
					updateInvalid(false)
					updateClearVisibility()
					setClockValue(time.Time{}, true)
					if textChanged && props.OnTextChange != nil {
						props.OnTextChange("")
					}
					return
				}
				if !timeAllowed(t) {
					return
				}
				applyParsedValue(t, true)
				if open {
					updatePopup()
				}
				if open {
					closePopup(false)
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
			openFn: func() bool { return open },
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
