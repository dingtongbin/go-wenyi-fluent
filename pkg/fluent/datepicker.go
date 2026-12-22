// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"strings"
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// DatePickerProps configures k.DatePicker and the registered
// "<namespace>.datepicker" factory. Dates are date-only values normalized to
// UTC midnight; Format is a Go time layout used for display and parsing
// (default "2006-01-02").
type DatePickerProps struct {
	Value            time.Time
	Today            time.Time
	Min              time.Time
	Max              time.Time
	DisabledDates    []time.Time
	DisabledWeekdays []time.Weekday
	FirstDayOfWeek   time.Weekday
	WeekdayLabels    []string
	MonthLabels      []string
	DateFormat       func(time.Time) string
	Format           string
	Placeholder      string
	Label            string
	ClearLabel       string
	Size             Size
	Invalid          bool
	Disabled         bool
	Width            float32
	MinWidth         float32
	MaxWidth         float32
	Height           float32
	Grow             bool
	OnChange         func(time.Time)
	OnTextChange     func(text string)
	OnReady          func(*DatePickerController)
	DebugName        string
}

// DatePickerOption configures k.DatePicker.
type DatePickerOption interface{ applyDatePicker(*DatePickerProps) }

// DatePickerController exposes programmatic control over a DatePicker.
type DatePickerController struct {
	valueFn    func() time.Time
	setValueFn func(time.Time)
	textFn     func() string
	setTextFn  func(string)
	openFn     func() bool
	setOpenFn  func(bool)
}

// Value returns the committed date or the zero time when empty/invalid.
func (c *DatePickerController) Value() time.Time {
	if c == nil || c.valueFn == nil {
		return time.Time{}
	}
	return c.valueFn()
}

// SetValue commits a date (zero clears the field) when allowed by the
// min/max/disabled rules.
func (c *DatePickerController) SetValue(date time.Time) {
	if c != nil && c.setValueFn != nil {
		c.setValueFn(date)
	}
}

// Text returns the current input text.
func (c *DatePickerController) Text() string {
	if c == nil || c.textFn == nil {
		return ""
	}
	return c.textFn()
}

// SetText updates the input text and parses/validates it like typing.
func (c *DatePickerController) SetText(text string) {
	if c != nil && c.setTextFn != nil {
		c.setTextFn(text)
	}
}

// Open reports whether the calendar popup is open.
func (c *DatePickerController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// SetOpen opens or closes the calendar popup.
func (c *DatePickerController) SetOpen(open bool) {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(open)
	}
}

// Close closes the calendar popup and restores input focus.
func (c *DatePickerController) Close() {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(false)
	}
}

type datePickerValueOption time.Time

func (o datePickerValueOption) applyDatePicker(p *DatePickerProps) { p.Value = time.Time(o) }

// DatePickerValue sets the initial selected date.
func DatePickerValue(date time.Time) datePickerValueOption { return datePickerValueOption(date) }

type datePickerTodayOption time.Time

func (o datePickerTodayOption) applyDatePicker(p *DatePickerProps) { p.Today = time.Time(o) }

// DatePickerToday overrides the today date used by the popup calendar.
func DatePickerToday(date time.Time) datePickerTodayOption { return datePickerTodayOption(date) }

type datePickerMinOption time.Time

func (o datePickerMinOption) applyDatePicker(p *DatePickerProps) { p.Min = time.Time(o) }

// DatePickerMin sets the inclusive minimum selectable date.
func DatePickerMin(date time.Time) datePickerMinOption { return datePickerMinOption(date) }

type datePickerMaxOption time.Time

func (o datePickerMaxOption) applyDatePicker(p *DatePickerProps) { p.Max = time.Time(o) }

// DatePickerMax sets the inclusive maximum selectable date.
func DatePickerMax(date time.Time) datePickerMaxOption { return datePickerMaxOption(date) }

type datePickerDisabledDatesOption []time.Time

func (o datePickerDisabledDatesOption) applyDatePicker(p *DatePickerProps) {
	p.DisabledDates = append([]time.Time(nil), []time.Time(o)...)
}

// DatePickerDisabledDates disables specific dates in parsing and the calendar.
func DatePickerDisabledDates(dates ...time.Time) datePickerDisabledDatesOption {
	return datePickerDisabledDatesOption(append([]time.Time(nil), dates...))
}

type datePickerDisabledWeekdaysOption []time.Weekday

func (o datePickerDisabledWeekdaysOption) applyDatePicker(p *DatePickerProps) {
	p.DisabledWeekdays = append([]time.Weekday(nil), []time.Weekday(o)...)
}

// DatePickerDisabledWeekdays disables weekdays in parsing and the calendar.
func DatePickerDisabledWeekdays(days ...time.Weekday) datePickerDisabledWeekdaysOption {
	return datePickerDisabledWeekdaysOption(append([]time.Weekday(nil), days...))
}

type datePickerFirstDayOption time.Weekday

func (o datePickerFirstDayOption) applyDatePicker(p *DatePickerProps) {
	p.FirstDayOfWeek = time.Weekday(o)
}

// DatePickerFirstDayOfWeek sets the popup calendar's first weekday column.
func DatePickerFirstDayOfWeek(day time.Weekday) datePickerFirstDayOption {
	return datePickerFirstDayOption(day)
}

type datePickerWeekdayLabelsOption []string

func (o datePickerWeekdayLabelsOption) applyDatePicker(p *DatePickerProps) {
	p.WeekdayLabels = append([]string(nil), []string(o)...)
}

// DatePickerWeekdayLabels overrides the popup calendar weekday labels.
func DatePickerWeekdayLabels(labels ...string) datePickerWeekdayLabelsOption {
	return datePickerWeekdayLabelsOption(append([]string(nil), labels...))
}

type datePickerMonthLabelsOption []string

func (o datePickerMonthLabelsOption) applyDatePicker(p *DatePickerProps) {
	p.MonthLabels = append([]string(nil), []string(o)...)
}

// DatePickerMonthLabels overrides the popup calendar month labels.
func DatePickerMonthLabels(labels ...string) datePickerMonthLabelsOption {
	return datePickerMonthLabelsOption(append([]string(nil), labels...))
}

type datePickerDateFormatOption struct{ fn func(time.Time) string }

func (o datePickerDateFormatOption) applyDatePicker(p *DatePickerProps) { p.DateFormat = o.fn }

// DatePickerDateFormat overrides the popup calendar accessible date formatter.
func DatePickerDateFormat(fn func(time.Time) string) datePickerDateFormatOption {
	return datePickerDateFormatOption{fn: fn}
}

type datePickerFormatOption string

func (o datePickerFormatOption) applyDatePicker(p *DatePickerProps) { p.Format = string(o) }

// DatePickerFormat sets the Go time layout used to display and parse the date
// ("2006-01-02").
func DatePickerFormat(layout string) datePickerFormatOption { return datePickerFormatOption(layout) }

type datePickerPlaceholderOption string

func (o datePickerPlaceholderOption) applyDatePicker(p *DatePickerProps) { p.Placeholder = string(o) }

// DatePickerPlaceholder overrides the input placeholder ("Select a date").
func DatePickerPlaceholder(text string) datePickerPlaceholderOption {
	return datePickerPlaceholderOption(text)
}

type datePickerLabelOption string

func (o datePickerLabelOption) applyDatePicker(p *DatePickerProps) { p.Label = string(o) }

// DatePickerLabel sets the accessible input/calendar name ("Date").
func DatePickerLabel(label string) datePickerLabelOption { return datePickerLabelOption(label) }

type datePickerClearLabelOption string

func (o datePickerClearLabelOption) applyDatePicker(p *DatePickerProps) { p.ClearLabel = string(o) }

// DatePickerClearLabel overrides the clear button accessible name
// ("Clear date").
func DatePickerClearLabel(label string) datePickerClearLabelOption {
	return datePickerClearLabelOption(label)
}

type datePickerChangeOption struct{ fn func(time.Time) }

func (o datePickerChangeOption) applyDatePicker(p *DatePickerProps) { p.OnChange = o.fn }

// OnDatePickerChange registers a callback invoked when the parsed date value
// changes (including clearing to the zero time).
func OnDatePickerChange(fn func(time.Time)) datePickerChangeOption {
	return datePickerChangeOption{fn: fn}
}

type datePickerControlOption struct{ fn func(*DatePickerController) }

func (o datePickerControlOption) applyDatePicker(p *DatePickerProps) { p.OnReady = o.fn }

// DatePickerControl receives a controller for programmatic value/text/popup
// control.
func DatePickerControl(fn func(*DatePickerController)) datePickerControlOption {
	return datePickerControlOption{fn: fn}
}

func (s Size) applyDatePicker(p *DatePickerProps)             { p.Size = s }
func (o widthOption) applyDatePicker(p *DatePickerProps)      { p.Width = float32(o) }
func (o minWidthOption) applyDatePicker(p *DatePickerProps)   { p.MinWidth = float32(o) }
func (o maxWidthOption) applyDatePicker(p *DatePickerProps)   { p.MaxWidth = float32(o) }
func (o heightOption) applyDatePicker(p *DatePickerProps)     { p.Height = float32(o) }
func (o growOption) applyDatePicker(p *DatePickerProps)       { p.Grow = bool(o) }
func (o disabledOption) applyDatePicker(p *DatePickerProps)   { p.Disabled = true }
func (o invalidOption) applyDatePicker(p *DatePickerProps)    { p.Invalid = true }
func (o textChangeOption) applyDatePicker(p *DatePickerProps) { p.OnTextChange = o.fn }

var (
	_ DatePickerOption = SizeMedium
	_ DatePickerOption = Width(0)
	_ DatePickerOption = MinWidth(0)
	_ DatePickerOption = MaxWidth(0)
	_ DatePickerOption = Height(0)
	_ DatePickerOption = Grow()
	_ DatePickerOption = Disabled()
	_ DatePickerOption = Invalid()
	_ DatePickerOption = OnTextChange(nil)
	_ DatePickerOption = DatePickerValue(time.Time{})
	_ DatePickerOption = DatePickerToday(time.Time{})
	_ DatePickerOption = DatePickerMin(time.Time{})
	_ DatePickerOption = DatePickerMax(time.Time{})
	_ DatePickerOption = DatePickerDisabledDates()
	_ DatePickerOption = DatePickerDisabledWeekdays()
	_ DatePickerOption = DatePickerFirstDayOfWeek(time.Sunday)
	_ DatePickerOption = DatePickerWeekdayLabels()
	_ DatePickerOption = DatePickerMonthLabels()
	_ DatePickerOption = DatePickerDateFormat(nil)
	_ DatePickerOption = DatePickerFormat("")
	_ DatePickerOption = DatePickerPlaceholder("")
	_ DatePickerOption = DatePickerLabel("")
	_ DatePickerOption = DatePickerClearLabel("")
	_ DatePickerOption = OnDatePickerChange(nil)
	_ DatePickerOption = DatePickerControl(nil)
	_ DatePickerOption = debugNameOption("")
)

func hideElementTree(el *wenyi.Element) {
	if el == nil || !el.Valid() {
		return
	}
	_ = el.SetVisible(false)
	if children, err := el.Children(); err == nil {
		for _, child := range children {
			hideElementTree(child)
		}
	}
}

// DatePicker builds a WinUI 3 / Fluent 2 date picker: a formatted editable
// native Input with a trailing calendar icon and conditional clear button,
// validation/error styling for parse or min/max/disabled-date violations, and
// a scene-root absolute Calendar popup (the documented public absolute-layout
// fallback until wenyi exposes a generic overlay primitive). The popup clamps
// and flips inside the work area; Escape/selection restore input focus and
// outside clicks dismiss it.
func (k *Kit) DatePicker(parent *wenyi.Element, opts ...DatePickerOption) *wenyi.Element {
	props := DatePickerProps{
		Placeholder: "Select a date",
		Label:       "Date",
		ClearLabel:  "Clear date",
		Size:        SizeMedium,
		Format:      "2006-01-02",
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDatePicker(&props)
		}
	}
	return k.buildDatePicker(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildDatePicker(parent *wenyi.Element, props DatePickerProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "datepicker", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	spec := k.design.Metrics.Input.Sizes.For(size)
	iconSize := spec.IconSize
	if iconSize <= 0 {
		iconSize = k.design.Metrics.Icon.For(size)
	}
	format := props.Format
	if format == "" {
		format = "2006-01-02"
	}
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "Select a date"
	}
	label := props.Label
	if label == "" {
		label = "Date"
	}
	clearLabel := props.ClearLabel
	if clearLabel == "" {
		clearLabel = "Clear date"
	}
	firstDay := props.FirstDayOfWeek
	if firstDay < time.Sunday || firstDay > time.Saturday {
		firstDay = time.Sunday
	}
	today := normalizeCalendarDate(props.Today)
	if today.IsZero() {
		today = normalizeCalendarDate(time.Now())
	}
	minDate := normalizeCalendarDate(props.Min)
	maxDate := normalizeCalendarDate(props.Max)
	disabledDates := make(map[int]bool, len(props.DisabledDates))
	for _, d := range props.DisabledDates {
		if nd := normalizeCalendarDate(d); !nd.IsZero() {
			disabledDates[calendarDateKey(nd)] = true
		}
	}
	disabledWeekdays := make(map[time.Weekday]bool, len(props.DisabledWeekdays))
	for _, d := range props.DisabledWeekdays {
		disabledWeekdays[d] = true
	}
	dateAllowed := func(date time.Time) bool {
		if date.IsZero() {
			return false
		}
		if !minDate.IsZero() && date.Before(minDate) {
			return false
		}
		if !maxDate.IsZero() && date.After(maxDate) {
			return false
		}
		if disabledDates[calendarDateKey(date)] {
			return false
		}
		if disabledWeekdays[date.Weekday()] {
			return false
		}
		return true
	}

	// Trailing geometry: clear action + calendar icon + optional invalid icon.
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

	// Dynamic bottom focus underline (mutable invalid colors).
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

	// Calendar icon (decorative).
	calendarIcon := k.newIconElement(input, IconCalendar, IconVariantRegular, iconSize, iconSize, p.Foreground3,
		wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop).
			Right(8-padRight).
			Width(iconSize).Height(iconSize).
			ZIndex(1),
		fonts, debugChildName(debugRoot, "calendar-icon"))
	if props.Disabled {
		calendarIcon.SetColor(p.ForegroundDisabled)
	}

	// Invalid indicator, toggled with parse/external validation.
	var invalidHost *wenyi.Element
	invalidDist := actionSize + iconSize + 16
	invalidStyle := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Top((recipe.Height - 16) / 2).
		Right(invalidDist - padRight).
		Width(16).Height(16).
		ZIndex(1)
	invalidHost = wenyi.NewContainer(input, invalidStyle)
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

	// Conditional clear action inside the input.
	var clearSlot, clearBtn *wenyi.Element
	clearButtonSize := SizeSmall
	if actionSize >= 28 {
		clearButtonSize = SizeMedium
	}
	clearSlotStyle := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Top(actionTop).
		Right(12 + iconSize - padRight).
		Width(actionSize).Height(actionSize).
		ZIndex(2)
	clearSlot = wenyi.NewContainer(input, clearSlotStyle)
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

	// Date rules and state.
	value := normalizeCalendarDate(props.Value)
	text := ""
	parseInvalid := false
	if !value.IsZero() {
		if dateAllowed(value) {
			text = value.Format(format)
		} else {
			parseInvalid = true
			text = value.Format(format)
			value = time.Time{}
		}
	}
	visualInvalid = props.Invalid || parseInvalid
	if props.Disabled {
		clearBtn.SetEnabled(false)
	}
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
		calendarEl  *wenyi.Element
		outsideSub  *wenyi.Subscription
		rootEl      *wenyi.Element
		stalePopups []*wenyi.Element
	)

	setValue := func(next time.Time, notify bool) {
		next = normalizeCalendarDate(next)
		changed := !sameCalendarDate(value, next)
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
	parseInput := func(current string) (time.Time, bool, bool) {
		trimmed := strings.TrimSpace(current)
		if trimmed == "" {
			return time.Time{}, false, false
		}
		parsed, err := time.Parse(format, trimmed)
		if err != nil {
			return time.Time{}, false, true
		}
		date := normalizeCalendarDate(parsed)
		if !dateAllowed(date) {
			return time.Time{}, false, true
		}
		return date, true, false
	}
	handleText := func(current string, emitChange bool) {
		if current != text {
			text = current
		}
		if props.OnTextChange != nil {
			props.OnTextChange(current)
		}
		updateClearVisibility()
		date, valid, invalid := parseInput(current)
		if invalid {
			updateInvalid(true)
			return
		}
		updateInvalid(false)
		if valid {
			if emitChange {
				setValue(date, true)
			} else {
				value = date
			}
		} else {
			if emitChange {
				setValue(time.Time{}, true)
			} else {
				value = time.Time{}
			}
		}
	}

	var (
		closePopup func(fromCallback bool)
		openPopup  func(focusGrid bool)
		selectDate func(time.Time, bool)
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
		calendarEl = nil
		setInputA11y()
	}

	selectDate = func(date time.Time, fromCalendar bool) {
		date = normalizeCalendarDate(date)
		if date.IsZero() || !dateAllowed(date) {
			return
		}
		formatted := date.Format(format)
		textChanged := input.Text() != formatted
		setInputText(formatted)
		updateInvalid(false)
		updateClearVisibility()
		setValue(date, true)
		closePopup(fromCalendar)
		_ = input.Focus()
		if textChanged && props.OnTextChange != nil {
			props.OnTextChange(formatted)
		}
	}

	openPopup = func(focusGrid bool) {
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
		metrics := calendarLayoutMetrics(k)
		popupW := metrics.width + 2*dropdownPopupBorder
		popupH := metrics.height + 2*dropdownPopupBorder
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
			Absolute().
			Left(x - viewport.X).
			Top(y - viewport.Y).
			Width(popupW).
			Height(popupH).
			Padding(0).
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
		displayYear, displayMonth := today.Year(), int(today.Month())
		if !value.IsZero() {
			displayYear, displayMonth = value.Year(), int(value.Month())
		}
		calOpts := []CalendarOption{
			CalendarValue(value),
			CalendarToday(today),
			CalendarDisplay(displayYear, displayMonth),
			CalendarFirstDayOfWeek(firstDay),
			CalendarLabel(label),
			DebugName(debugChildName(debugRoot, "calendar")),
			OnCalendarSelect(func(date time.Time) { selectDate(date, true) }),
		}
		if !minDate.IsZero() {
			calOpts = append(calOpts, CalendarMin(minDate))
		}
		if !maxDate.IsZero() {
			calOpts = append(calOpts, CalendarMax(maxDate))
		}
		if len(props.DisabledDates) > 0 {
			calOpts = append(calOpts, CalendarDisabledDates(props.DisabledDates...))
		}
		if len(props.DisabledWeekdays) > 0 {
			calOpts = append(calOpts, CalendarDisabledWeekdays(props.DisabledWeekdays...))
		}
		if len(props.WeekdayLabels) > 0 {
			calOpts = append(calOpts, CalendarWeekdayLabels(props.WeekdayLabels...))
		}
		if len(props.MonthLabels) > 0 {
			calOpts = append(calOpts, CalendarMonthLabels(props.MonthLabels...))
		}
		if props.DateFormat != nil {
			calOpts = append(calOpts, CalendarDateFormat(props.DateFormat))
		}
		calendarEl = k.Calendar(popup, calOpts...)
		if calendarEl == nil || !calendarEl.Valid() || popup == nil || !popup.Valid() {
			closePopup(false)
			return
		}
		open = true
		setInputA11y()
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
			case 27: // Escape
				closePopup(true)
				_ = input.Focus()
			case wenyi.KeyTab:
				closePopup(false)
				_ = input.Focus()
			}
		})
		if focusGrid {
			var focusables []*wenyi.Element
			popoverCollectFocusables(calendarEl, nil, &focusables)
			for _, el := range focusables {
				if el != nil && el.Valid() && el.Focusable() && strings.Contains(el.DebugName(), ".day[") {
					_ = el.Focus()
					break
				}
			}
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
		setValue(time.Time{}, true)
		_ = input.Focus()
		if textChanged && props.OnTextChange != nil {
			props.OnTextChange("")
		}
	}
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
		if calendarIcon != nil && calendarIcon.el != nil && calendarIcon.el.Valid() {
			if ir, err := calendarIcon.el.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, ir) {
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
		case 40, 38: // Down/Up open the calendar popup and focus its day grid
			if !open {
				openPopup(true)
			}
		case 13: // Enter
			if open {
				closePopup(false)
			} else {
				openPopup(true)
			}
		case 27: // Escape
			if open {
				closePopup(false)
				_ = input.Focus()
			}
		case wenyi.KeyTab:
			if open {
				closePopup(false)
			}
		}
	})
	if clearBtn != nil && clearBtn.Valid() {
		_, _ = clearBtn.OnActivate(func(wenyi.Event) {
			clearDate()
		})
	}

	if props.OnReady != nil {
		props.OnReady(&DatePickerController{
			valueFn: func() time.Time { return value },
			setValueFn: func(date time.Time) {
				date = normalizeCalendarDate(date)
				if date.IsZero() {
					textChanged := input.Text() != ""
					setInputText("")
					updateInvalid(false)
					updateClearVisibility()
					setValue(time.Time{}, true)
					closePopup(false)
					if textChanged && props.OnTextChange != nil {
						props.OnTextChange("")
					}
					return
				}
				if !dateAllowed(date) {
					return
				}
				selectDate(date, false)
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
