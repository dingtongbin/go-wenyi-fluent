// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// PickerToken is one selected token/chip in a TagPicker or PeoplePicker.
type PickerToken struct {
	ID          string
	Label       string
	Description string
	Icon        string
	Color       wenyi.Color
}

// PickerItem is one suggestion row in a TagPicker or PeoplePicker.
type PickerItem struct {
	ID          string
	Label       string
	Description string
	Icon        string
	Color       wenyi.Color
	Disabled    bool
}

// TagPickerProps configures k.TagPicker, k.PeoplePicker and their registered
// "<namespace>.tagpicker"/"<namespace>.peoplepicker" factories. PeoplePickerProps
// is an alias of this type.
type TagPickerProps struct {
	Tokens        []PickerToken
	Items         []PickerItem
	Loading       bool
	Placeholder   string
	Label         string
	MaxCount      int
	AllowCustom   bool
	Filter        func(item PickerItem, query string) bool
	EmptyText     string
	LoadingText   string
	Size          Size
	Invalid       bool
	Disabled      bool
	Width         float32
	MinWidth      float32
	MaxWidth      float32
	Height        float32
	Grow          bool
	RTL           bool
	OnChange      func(tokens []PickerToken)
	OnQueryChange func(query string)
	OnReady       func(*PickerController)
	DebugName     string
}

// PeoplePickerProps is an alias of TagPickerProps.
type PeoplePickerProps = TagPickerProps

// PickerOption configures k.TagPicker and k.PeoplePicker.
type PickerOption interface{ applyPicker(*TagPickerProps) }

// TagPickerOption and PeoplePickerOption are aliases of PickerOption.
type TagPickerOption = PickerOption
type PeoplePickerOption = PickerOption

// PickerController exposes programmatic control over a TagPicker or
// PeoplePicker.
type PickerController struct {
	tokensFn     func() []PickerToken
	setTokensFn  func([]PickerToken)
	addTokenFn   func(PickerToken) bool
	removeAtFn   func(int) bool
	clearFn      func()
	queryFn      func() string
	setQueryFn   func(string)
	itemsFn      func() []PickerItem
	setItemsFn   func([]PickerItem)
	loadingFn    func() bool
	setLoadingFn func(bool)
	openFn       func() bool
	setOpenFn    func(bool)
}

// TagPickerController and PeoplePickerController are aliases of
// PickerController.
type TagPickerController = PickerController
type PeoplePickerController = PickerController

// Tokens returns a copy of the selected tokens.
func (c *PickerController) Tokens() []PickerToken {
	if c == nil || c.tokensFn == nil {
		return nil
	}
	return c.tokensFn()
}

// SetTokens replaces the selected tokens, enforcing duplicate and max-count
// policies.
func (c *PickerController) SetTokens(tokens []PickerToken) {
	if c != nil && c.setTokensFn != nil {
		c.setTokensFn(tokens)
	}
}

// AddToken adds a token when it is not a duplicate and max-count allows it.
func (c *PickerController) AddToken(token PickerToken) bool {
	if c == nil || c.addTokenFn == nil {
		return false
	}
	return c.addTokenFn(token)
}

// RemoveTokenAt removes the token at index.
func (c *PickerController) RemoveTokenAt(index int) bool {
	if c == nil || c.removeAtFn == nil {
		return false
	}
	return c.removeAtFn(index)
}

// Clear removes all tokens.
func (c *PickerController) Clear() {
	if c != nil && c.clearFn != nil {
		c.clearFn()
	}
}

// Count returns the number of selected tokens.
func (c *PickerController) Count() int {
	if c == nil || c.tokensFn == nil {
		return 0
	}
	return len(c.tokensFn())
}

// Query returns the current input query text.
func (c *PickerController) Query() string {
	if c == nil || c.queryFn == nil {
		return ""
	}
	return c.queryFn()
}

// SetQuery updates the input query text, notifies OnQueryChange and refreshes
// suggestions.
func (c *PickerController) SetQuery(query string) {
	if c != nil && c.setQueryFn != nil {
		c.setQueryFn(query)
	}
}

// Items returns a copy of the configured suggestion items.
func (c *PickerController) Items() []PickerItem {
	if c == nil || c.itemsFn == nil {
		return nil
	}
	return c.itemsFn()
}

// SetItems replaces the suggestion items (for example after async loading).
func (c *PickerController) SetItems(items []PickerItem) {
	if c != nil && c.setItemsFn != nil {
		c.setItemsFn(items)
	}
}

// Loading reports whether suggestions are loading.
func (c *PickerController) Loading() bool {
	if c == nil || c.loadingFn == nil {
		return false
	}
	return c.loadingFn()
}

// SetLoading toggles the suggestion loading state and refreshes the popup.
func (c *PickerController) SetLoading(loading bool) {
	if c != nil && c.setLoadingFn != nil {
		c.setLoadingFn(loading)
	}
}

// Open reports whether the suggestion popup is open.
func (c *PickerController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// SetOpen opens or closes the suggestion popup.
func (c *PickerController) SetOpen(open bool) {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(open)
	}
}

// Close closes the suggestion popup and restores input focus.
func (c *PickerController) Close() {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(false)
	}
}

type pickerTokensOption []PickerToken

func (o pickerTokensOption) applyPicker(p *TagPickerProps) {
	p.Tokens = append([]PickerToken(nil), []PickerToken(o)...)
}

// PickerTokens seeds the selected tokens.
func PickerTokens(tokens ...PickerToken) pickerTokensOption {
	return pickerTokensOption(append([]PickerToken(nil), tokens...))
}

type pickerItemsOption []PickerItem

func (o pickerItemsOption) applyPicker(p *TagPickerProps) {
	p.Items = append([]PickerItem(nil), []PickerItem(o)...)
}

// PickerItems seeds the suggestion items.
func PickerItems(items ...PickerItem) pickerItemsOption {
	return pickerItemsOption(append([]PickerItem(nil), items...))
}

type pickerPlaceholderOption string

func (o pickerPlaceholderOption) applyPicker(p *TagPickerProps) { p.Placeholder = string(o) }

// PickerPlaceholder overrides the input placeholder ("Add tag"/"Add people").
func PickerPlaceholder(text string) pickerPlaceholderOption {
	return pickerPlaceholderOption(text)
}

type pickerLabelOption string

func (o pickerLabelOption) applyPicker(p *TagPickerProps) { p.Label = string(o) }

// PickerLabel sets the accessible group/input/list name.
func PickerLabel(label string) pickerLabelOption { return pickerLabelOption(label) }

type pickerMaxCountOption int

func (o pickerMaxCountOption) applyPicker(p *TagPickerProps) { p.MaxCount = int(o) }

// PickerMaxCount caps the selected token count (0 = unlimited).
func PickerMaxCount(n int) pickerMaxCountOption { return pickerMaxCountOption(n) }

type pickerAllowCustomOption bool

func (o pickerAllowCustomOption) applyPicker(p *TagPickerProps) { p.AllowCustom = bool(o) }

// PickerAllowCustom allows Enter to create a token from non-matching query
// text.
func PickerAllowCustom(v bool) pickerAllowCustomOption { return pickerAllowCustomOption(v) }

type pickerFilterOption struct{ fn func(PickerItem, string) bool }

func (o pickerFilterOption) applyPicker(p *TagPickerProps) { p.Filter = o.fn }

// PickerFilter overrides the default case-insensitive label/description
// contains filter.
func PickerFilter(fn func(item PickerItem, query string) bool) pickerFilterOption {
	return pickerFilterOption{fn: fn}
}

type pickerEmptyTextOption string

func (o pickerEmptyTextOption) applyPicker(p *TagPickerProps) { p.EmptyText = string(o) }

// PickerEmptyText overrides the empty-results message ("No results").
func PickerEmptyText(text string) pickerEmptyTextOption { return pickerEmptyTextOption(text) }

type pickerLoadingTextOption string

func (o pickerLoadingTextOption) applyPicker(p *TagPickerProps) { p.LoadingText = string(o) }

// PickerLoadingText overrides the loading message ("Loading…").
func PickerLoadingText(text string) pickerLoadingTextOption {
	return pickerLoadingTextOption(text)
}

type pickerChangeOption struct{ fn func([]PickerToken) }

func (o pickerChangeOption) applyPicker(p *TagPickerProps) { p.OnChange = o.fn }

// OnPickerChange registers a callback invoked with a copy of the tokens after
// additions or removals.
func OnPickerChange(fn func(tokens []PickerToken)) pickerChangeOption {
	return pickerChangeOption{fn: fn}
}

type pickerQueryOption struct{ fn func(string) }

func (o pickerQueryOption) applyPicker(p *TagPickerProps) { p.OnQueryChange = o.fn }

// OnPickerQueryChange registers a callback invoked when the query text changes
// (for async suggestion loading hooks).
func OnPickerQueryChange(fn func(query string)) pickerQueryOption {
	return pickerQueryOption{fn: fn}
}

type pickerControlOption struct{ fn func(*PickerController) }

func (o pickerControlOption) applyPicker(p *TagPickerProps) { p.OnReady = o.fn }

// PickerControl receives a controller for programmatic token/query/items/
// loading/popup control.
func PickerControl(fn func(*PickerController)) pickerControlOption {
	return pickerControlOption{fn: fn}
}

func (s Size) applyPicker(p *TagPickerProps)           { p.Size = s }
func (o widthOption) applyPicker(p *TagPickerProps)    { p.Width = float32(o) }
func (o minWidthOption) applyPicker(p *TagPickerProps) { p.MinWidth = float32(o) }
func (o maxWidthOption) applyPicker(p *TagPickerProps) { p.MaxWidth = float32(o) }
func (o heightOption) applyPicker(p *TagPickerProps)   { p.Height = float32(o) }
func (o growOption) applyPicker(p *TagPickerProps)     { p.Grow = bool(o) }
func (o disabledOption) applyPicker(p *TagPickerProps) { p.Disabled = true }
func (o invalidOption) applyPicker(p *TagPickerProps)  { p.Invalid = true }
func (o loadingOption) applyPicker(p *TagPickerProps)  { p.Loading = bool(o) }

var (
	_ PickerOption = SizeMedium
	_ PickerOption = Width(0)
	_ PickerOption = MinWidth(0)
	_ PickerOption = MaxWidth(0)
	_ PickerOption = Height(0)
	_ PickerOption = Grow()
	_ PickerOption = Disabled()
	_ PickerOption = Invalid()
	_ PickerOption = Loading(false)
	_ PickerOption = PickerTokens()
	_ PickerOption = PickerItems()
	_ PickerOption = PickerPlaceholder("")
	_ PickerOption = PickerLabel("")
	_ PickerOption = PickerMaxCount(0)
	_ PickerOption = PickerAllowCustom(false)
	_ PickerOption = PickerFilter(nil)
	_ PickerOption = PickerEmptyText("")
	_ PickerOption = PickerLoadingText("")
	_ PickerOption = OnPickerChange(nil)
	_ PickerOption = OnPickerQueryChange(nil)
	_ PickerOption = PickerControl(nil)
	_ PickerOption = debugNameOption("")
)

func pickerTokenKey(token PickerToken) string {
	if id := strings.TrimSpace(token.ID); id != "" {
		return "id:" + id
	}
	return "label:" + strings.ToLower(strings.TrimSpace(token.Label))
}

func pickerItemToken(item PickerItem) PickerToken {
	return PickerToken{
		ID:          item.ID,
		Label:       item.Label,
		Description: item.Description,
		Icon:        item.Icon,
		Color:       item.Color,
	}
}

type pickerChipSlot struct {
	el       *wenyi.Element
	base     wenyi.Style
	leading  *wenyi.Element
	avatar   *wenyi.Element
	avatarTx *wenyi.Element
	label    *wenyi.Element
	remove   *wenyi.Element
	token    PickerToken
	active   bool
}

type pickerOptionRow struct {
	itemIndex int
	el        *wenyi.Element
	base      wenyi.Style
	disabled  bool
}

// TagPicker builds a WinUI 3 / Fluent 2 tag picker: a single-line composite
// field with removable focusable token chips, an editable query input, a
// clamped/flipped scene-root absolute suggestion popup (the documented public
// absolute-layout fallback until wenyi exposes a generic overlay primitive),
// filtering, async loading/empty states, duplicate and max-count enforcement,
// optional custom token creation and keyboard/a11y token semantics.
func (k *Kit) TagPicker(parent *wenyi.Element, opts ...PickerOption) *wenyi.Element {
	props := TagPickerProps{
		Placeholder: "Add tag",
		Label:       "Tag picker",
		AllowCustom: true,
		EmptyText:   "No results",
		LoadingText: "Loading…",
		Size:        SizeMedium,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyPicker(&props)
		}
	}
	return k.buildPicker(parent, props, k.fontsFor(parent), false)
}

// PeoplePicker builds a Fluent people picker using the shared token-input
// primitive with initials-avatar chips and suggestion rows.
func (k *Kit) PeoplePicker(parent *wenyi.Element, opts ...PickerOption) *wenyi.Element {
	props := TagPickerProps{
		Placeholder: "Add people",
		Label:       "People picker",
		EmptyText:   "No results",
		LoadingText: "Loading…",
		Size:        SizeMedium,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyPicker(&props)
		}
	}
	return k.buildPicker(parent, props, k.fontsFor(parent), true)
}

func (k *Kit) buildPicker(parent *wenyi.Element, props TagPickerProps, fonts *runtimeFonts, people bool) *wenyi.Element {
	p := k.design.Palette
	component := "tagpicker"
	if people {
		component = "peoplepicker"
	}
	debugRoot := componentDebugName(k, component, props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	spec := k.design.Metrics.Input.Sizes.For(size)
	iconSize := spec.IconSize
	if iconSize <= 0 {
		iconSize = k.design.Metrics.Icon.For(size)
	}
	if iconSize > 16 {
		iconSize = 16
	}
	placeholder := props.Placeholder
	if placeholder == "" {
		if people {
			placeholder = "Add people"
		} else {
			placeholder = "Add tag"
		}
	}
	label := props.Label
	if label == "" {
		if people {
			label = "People picker"
		} else {
			label = "Tag picker"
		}
	}
	emptyText := props.EmptyText
	if emptyText == "" {
		emptyText = "No results"
	}
	loadingText := props.LoadingText
	if loadingText == "" {
		loadingText = "Loading…"
	}
	maxCount := props.MaxCount
	if maxCount < 0 {
		maxCount = 0
	}
	filterFn := props.Filter
	if filterFn == nil {
		filterFn = func(item PickerItem, query string) bool {
			q := strings.ToLower(query)
			return strings.Contains(strings.ToLower(item.Label), q) ||
				strings.Contains(strings.ToLower(item.Description), q)
		}
	}
	chipH := recipe.Height - 8
	if chipH < 18 {
		chipH = 18
	}
	avatarSize := chipH - 4
	if avatarSize < 14 {
		avatarSize = 14
	}
	removeSize := chipH - 4
	if removeSize < 16 {
		removeSize = 16
	}

	states := recipe.States
	borderColor := states.Rest.Border
	if props.Invalid {
		borderColor = states.Invalid.Border
	}
	rootHeight := recipe.Height
	if props.Height > 0 {
		rootHeight = props.Height
	}
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(4).
		Height(rootHeight).
		PaddingTRBL(0, recipe.PaddingRight, 0, recipe.PaddingLeft).
		MinWidth(recipe.MinWidth).
		Background(states.Rest.Background).
		BorderWidth(recipe.BorderWidth).
		BorderColor(borderColor).
		Radius(recipe.Radius).
		FlexShrink(0).
		Relative()
	if props.RTL {
		rootStyle = rootStyle.JustifyContent(wenyi.JustifyEnd)
	}
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	}
	if props.MinWidth > 0 {
		rootStyle = rootStyle.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		rootStyle = rootStyle.MaxWidth(props.MaxWidth)
	}
	if props.Grow {
		rootStyle = rootStyle.FlexGrow(1).FlexShrink(1)
	}
	root := wenyi.NewRow(parent, rootStyle)
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleGroup, label, "")

	underlineBar := wenyi.NewContainer(root, wenyi.NewStyle())
	setElementDebugName(underlineBar, debugChildName(debugRoot, "underline"))

	chipsRowStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(4).
		Height(chipH).
		FlexShrink(0)
	if props.RTL {
		chipsRowStyle = chipsRowStyle.JustifyContent(wenyi.JustifyEnd)
	}
	chipsRow := wenyi.NewRow(root, chipsRowStyle)
	setElementDebugName(chipsRow, debugChildName(debugRoot, "chips"))
	var (
		overflowChip      *wenyi.Element
		overflowLabel     *wenyi.Element
		overflowMenu      *Menu
		overflowOpen      bool
		overflowHiddenN   int
		overflowHiddenKey []string
		syncOverflowA11y  func()
	)
	var removeTokenByKey func(key string, focusInput bool) bool
	ensureOverflowChip := func() {
		if overflowChip != nil && overflowChip.Valid() {
			return
		}
		overflowBase := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Height(chipH).
			PaddingTRBL(0, 6, 0, 6).
			Background(p.Background3).
			BorderWidth(1).
			BorderColor(p.Stroke2).
			Radius(4).
			FlexShrink(0)
		overflowChip = wenyi.NewButton(chipsRow, "", overflowBase, roleStyle(Caption1, p.Foreground1, fonts))
		overflowDebug := debugChildName(debugRoot, "overflow")
		setElementDebugName(overflowChip, overflowDebug)
		_ = overflowChip.SetFocusable(true)
		attachWinUIFocusRing(overflowChip, p.StrokeFocus2, p.StrokeFocus1, 4, -1, -1, overflowDebug)
		overflowLabel = wenyi.NewText(overflowChip, "",
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			roleStyle(Caption1, p.Foreground1, fonts))
		setElementDebugName(overflowLabel, debugChildName(debugRoot, "overflow.label"))
		overflowMenu = k.Menu(overflowChip,
			MenuItems(),
			MenuAnchor(overflowChip),
			MenuLabel("More tokens"),
			MenuOnItemActivated(func(path []int) {
				if len(path) == 0 || path[0] < 0 || path[0] >= len(overflowHiddenKey) {
					return
				}
				removeTokenByKey(overflowHiddenKey[path[0]], true)
			}),
			MenuOnOpenChange(func(open bool) {
				overflowOpen = open
				if syncOverflowA11y != nil {
					syncOverflowA11y()
				}
			}),
			DebugName(debugChildName(debugRoot, "overflow-menu")))
		toggleOverflow := func() {
			if props.Disabled || overflowMenu == nil {
				return
			}
			if overflowMenu.Open() {
				_ = overflowMenu.Close()
				return
			}
			_ = overflowMenu.OpenBelow(overflowChip)
		}
		_, _ = overflowChip.OnActivate(func(wenyi.Event) {
			if props.Disabled {
				return
			}
			toggleOverflow()
		})
		_, _ = overflowChip.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || props.Disabled {
				return
			}
			if ev.Key == 27 && overflowMenu != nil && overflowMenu.Open() {
				_ = overflowMenu.Close()
			}
		})
		syncOverflowA11y = func() {
			if overflowChip == nil || !overflowChip.Valid() {
				return
			}
			flags := uint32(0)
			if overflowOpen {
				flags |= wenyi.A11yFlagExpanded
			}
			if props.Disabled {
				flags |= wenyi.A11yFlagDisabled
			}
			_ = overflowChip.SetA11y(wenyi.A11yRoleButton, itoa(overflowHiddenN)+" more tokens", "Show collapsed tokens")
			setButtonA11yFlags(overflowChip, flags, wenyi.A11yFlagExpanded|wenyi.A11yFlagDisabled)
			_ = overflowChip.SetFocusable(!props.Disabled && overflowHiddenN > 0)
			_ = overflowChip.SetEnabled(!props.Disabled)
		}
		_ = overflowChip.SetVisible(false)
		_ = overflowChip.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone))
	}

	initialColor := states.Rest.Foreground
	if props.Disabled {
		initialColor = states.Disabled.Foreground
	}
	inputTS := roleStyle(recipe.Role, initialColor, fonts)
	if props.RTL {
		inputTS = inputTS.Align(wenyi.TextAlignRight)
	}
	input := wenyi.NewInput(root, placeholder, "",
		wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Height(recipe.Height-2*recipe.BorderWidth).
			PaddingTRBL(0, 4, 0, 4).
			MinWidth(60).
			FlexGrow(1).
			FlexShrink(1).
			Background(clearFill).
			BorderWidth(0).
			BorderColor(clearStroke),
		inputTS)
	setElementDebugName(input, debugChildName(debugRoot, "input"))
	_ = input.SetTextStyle(inputTS)
	if props.Disabled {
		_ = input.SetEnabled(false)
	}
	_, _ = input.OnEnabledChange(func(v bool) {
		color := states.Rest.Foreground
		if !v {
			color = states.Disabled.Foreground
		}
		ts := roleStyle(recipe.Role, color, fonts)
		if props.RTL {
			ts = ts.Align(wenyi.TextAlignRight)
		}
		_ = input.SetTextStyle(ts)
	})

	var invalidHost *wenyi.Element
	if props.Invalid {
		invalidHost = wenyi.NewContainer(root, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(16).Height(16).
			FlexShrink(0))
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
		}
	}
	if props.RTL {
		// Mirror the field order: invalid icon/input on the left, chips row on
		// the right. Add reparents to the end, so re-add in desired order.
		if invalidHost != nil && invalidHost.Valid() {
			_ = root.Add(invalidHost)
		}
		_ = root.Add(input)
		_ = root.Add(chipsRow)
	}

	tokens := make([]PickerToken, 0, len(props.Tokens))
	items := append([]PickerItem(nil), props.Items...)
	loading := props.Loading
	query := ""
	hovered, focused := false, false
	suppressText := false
	var slots []*pickerChipSlot

	var (
		closePopup   func(fromCallback bool)
		openPopup    func()
		refreshPopup func()
		clearQuery   func(notify bool)
		addToken     func(token PickerToken, focusInput bool) bool
	)

	tokenExists := func(key string) bool {
		for _, t := range tokens {
			if pickerTokenKey(t) == key {
				return true
			}
		}
		return false
	}
	updateRootStyle := func() {
		colors := states
		border := colors.Rest.Border
		underline := colors.Rest.Border
		underlineH := recipe.BorderWidth
		switch {
		case props.Disabled:
			border = colors.Disabled.Border
			underline = colors.Disabled.Border
		case props.Invalid:
			border = colors.Invalid.Border
			underline = colors.Invalid.Border
		case focused:
			border = colors.Focus.Border
			underline = colors.Focus.Border
			underlineH = k.design.Metrics.Input.FocusUnderline
		case hovered:
			border = colors.Hover.Border
			underline = colors.Hover.Border
		}
		style := rootStyle.BorderColor(border)
		if props.Width > 0 {
			style = style.Width(props.Width)
		}
		if props.MinWidth > 0 {
			style = style.MinWidth(props.MinWidth)
		}
		if props.MaxWidth > 0 {
			style = style.MaxWidth(props.MaxWidth)
		}
		_ = root.SetStyle(style)
		_ = underlineBar.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().
			Left(recipe.Radius - recipe.BorderWidth).
			Right(recipe.Radius - recipe.BorderWidth).
			Bottom(0).
			Height(underlineH).
			Background(underline).
			ZIndex(1))
	}
	_, _ = input.OnHoverChange(func(v bool) {
		hovered = v
		updateRootStyle()
	})
	_, _ = input.OnFocusChange(func(v bool) {
		focused = v
		updateRootStyle()
	})
	updateRootStyle()
	if props.Disabled {
		_ = root.SetEnabled(false)
	}

	var (
		open           bool
		popup          *wenyi.Element
		popupList      *wenyi.Element
		popupScrollbar *wenyi.Element
		optionRows     []pickerOptionRow
		visibleItemIdx []int
		rowTops        []float32
		rowHeights     []float32
		activePos      = -1
		listHeight     float32
		scrollOffset   float32
		outsideSub     *wenyi.Subscription
		rootEl         *wenyi.Element
		stalePopups    []*wenyi.Element
	)
	filteredItems := func() []int {
		q := strings.TrimSpace(query)
		out := make([]int, 0, len(items))
		for i, item := range items {
			key := pickerTokenKey(pickerItemToken(item))
			if tokenExists(key) {
				continue
			}
			if q == "" || filterFn(item, q) {
				out = append(out, i)
			}
		}
		return out
	}
	updateChipSlot := func(slot *pickerChipSlot, index int, token PickerToken) {
		slot.token = token
		slot.active = true
		slotDebug := debugChildName(debugRoot, "token["+itoa(index)+"]")
		setElementDebugName(slot.el, slotDebug)
		slot.active = true
		_ = slot.el.SetVisible(true)
		_ = slot.el.SetStyle(slot.base)
		_ = slot.el.SetFocusable(!props.Disabled)
		_ = slot.el.SetA11y(wenyi.A11yRoleGroup, token.Label, "")
		flags := uint32(0)
		if props.Disabled {
			flags |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(slot.el, flags, wenyi.A11yFlagDisabled)
		_ = slot.label.SetText(token.Label)
		_ = slot.label.SetTextStyle(roleStyle(Caption1, p.Foreground1, fonts))
		if people {
			bg := avatarFallbackColor(p, token.Label, token.Color)
			_ = slot.avatar.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Width(avatarSize).Height(avatarSize).
				Background(bg).
				Radius(avatarSize * 0.5).
				FlexShrink(0))
			_ = slot.avatarTx.SetText(avatarInitials(token.Label))
			_ = slot.avatarTx.SetTextStyle(roleStyle(Caption1, contrastColorFor(bg), fonts))
			_ = slot.leading.SetVisible(true)
		} else {
			if children, err := slot.leading.Children(); err == nil {
				for _, child := range children {
					_ = child.Destroy()
				}
			}
			if token.Icon != "" {
				k.newIconElement(slot.leading, token.Icon, IconVariantRegular, iconSize, Typography(Caption1).LineHeight,
					p.Foreground2,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					fonts, debugChildName(slotDebug, "icon"))
				_ = slot.leading.SetVisible(true)
			} else {
				_ = slot.leading.SetVisible(false)
			}
		}
		removeLabel := "Remove " + token.Label
		_ = slot.remove.SetA11y(wenyi.A11yRoleButton, removeLabel, "")
		_ = slot.remove.SetEnabled(!props.Disabled)
		removeFlags := uint32(0)
		if props.Disabled {
			removeFlags |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(slot.remove, removeFlags, wenyi.A11yFlagDisabled)
	}
	updatingChips := false
	var lastChipOrder []*wenyi.Element
	updateChips := func() {
		if updatingChips {
			return
		}
		updatingChips = true
		defer func() { updatingChips = false }()
		for len(slots) < len(tokens) {
			index := len(slots)
			chipDebug := debugChildName(debugRoot, "token["+itoa(index)+"]")
			chipBase := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				Gap(4).
				Height(chipH).
				PaddingTRBL(0, 6, 0, 2).
				Background(p.Background3).
				BorderWidth(1).
				BorderColor(p.Stroke2).
				Radius(4).
				FlexShrink(0)
			if !props.RTL {
				chipBase = wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					Gap(4).
					Height(chipH).
					PaddingTRBL(0, 2, 0, 6).
					Background(p.Background3).
					BorderWidth(1).
					BorderColor(p.Stroke2).
					Radius(4).
					FlexShrink(0)
			}
			chip := wenyi.NewContainer(chipsRow, chipBase)
			setElementDebugName(chip, chipDebug)
			_ = chip.SetFocusable(true)
			attachWinUIFocusRing(chip, p.StrokeFocus2, p.StrokeFocus1, 4, -1, -1, chipDebug)
			slot := &pickerChipSlot{el: chip, base: chipBase}
			createLeading := func() {
				slot.leading = wenyi.NewContainer(chip, wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					JustifyContent(wenyi.JustifyCenter).
					FlexShrink(0))
				if people {
					setElementDebugName(slot.leading, debugChildName(chipDebug, "avatar"))
					slot.avatar = wenyi.NewContainer(slot.leading, wenyi.NewStyle().
						Display(wenyi.DisplayRow).
						AlignItems(wenyi.AlignCenter).
						JustifyContent(wenyi.JustifyCenter).
						Width(avatarSize).Height(avatarSize).
						Background(p.BrandBackground).
						Radius(avatarSize*0.5).
						FlexShrink(0))
					slot.avatarTx = wenyi.NewText(slot.avatar, "",
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						roleStyle(Caption1, p.ForegroundOnBrand, fonts))
					_ = slot.avatarTx.SetA11y(wenyi.A11yRoleNone, "", "")
				} else {
					setElementDebugName(slot.leading, debugChildName(chipDebug, "icon"))
				}
			}
			createLabel := func() {
				slot.label = wenyi.NewText(chip, "",
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(Caption1, p.Foreground1, fonts))
				setElementDebugName(slot.label, debugChildName(chipDebug, "label"))
			}
			createRemove := func() {
				slot.remove = k.IconButton(chip, IconDismiss, ButtonSubtle, SizeSmall,
					Width(removeSize), Height(removeSize),
					DebugName(debugChildName(chipDebug, "remove")))
				if slot.remove != nil && slot.remove.Valid() {
					_, _ = slot.remove.OnActivate(func(wenyi.Event) {
						if props.Disabled {
							return
						}
						removeTokenByKey(pickerTokenKey(slot.token), true)
					})
				}
			}
			if props.RTL {
				createRemove()
				createLabel()
				createLeading()
			} else {
				createLeading()
				createLabel()
				createRemove()
			}
			_, _ = chip.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
				if isCapturePhase(ev) || props.Disabled {
					return
				}
				if ev.Key == 46 || ev.Key == 8 { // Delete or Backspace
					removeTokenByKey(pickerTokenKey(slot.token), true)
				}
			})
			slots = append(slots, slot)
		}
		// Compute how many chips fit in one line; collapse the remainder into a
		// visible +N overflow chip while keeping the input and visible remove
		// buttons reachable. Use the tightest available width constraint:
		// explicit Width, MaxWidth, actual laid-out root width (flex share) and
		// parent content width after padding.
		shownCount := len(tokens)
		available := float32(0)
		consider := func(w float32) {
			if w > 0 && (available <= 0 || w < available) {
				available = w
			}
		}
		consider(props.Width)
		if props.Width <= 0 {
			consider(parentContentWidth(root))
		}
		if props.MaxWidth > 0 {
			consider(props.MaxWidth)
		}
		if props.Width > 0 || props.MaxWidth > 0 || props.Grow {
			if rect, err := root.Layout(); err == nil && rect.W > 0 {
				consider(rect.W)
			}
		}
		if props.Grow {
			consider(parentContentWidth(root))
		}
		if available > 0 && len(tokens) > 0 {
			innerAvail := available - recipe.PaddingLeft - recipe.PaddingRight - 4 - 60
			if props.Invalid {
				innerAvail -= 20
			}
			if innerAvail < 0 {
				innerAvail = 0
			}
			labelSize := Typography(Caption1).FontSize
			chipWidths := make([]float32, len(tokens))
			totalAll := float32(0)
			for i, t := range tokens {
				w := float32(6+2+2) + estimateTextWidth(t.Label, labelSize) + removeSize + 4
				if people {
					w += avatarSize + 4
				} else if t.Icon != "" {
					w += iconSize + 4
				}
				chipWidths[i] = w
				if i > 0 {
					totalAll += 4
				}
				totalAll += w
			}
			if totalAll > innerAvail+0.5 {
				overflowW := float32(6+2+2) + estimateTextWidth("+"+itoa(len(tokens)), labelSize)
				shownCount = 0
				used := float32(0)
				for i := 0; i < len(tokens); i++ {
					need := chipWidths[i]
					if i > 0 {
						need += 4
					}
					remaining := len(tokens) - (i + 1)
					reserve := float32(0)
					if remaining > 0 {
						reserve = 4 + overflowW
					}
					if used+need+reserve <= innerAvail+0.5 {
						used += need
						shownCount = i + 1
					} else {
						break
					}
				}
				if shownCount >= len(tokens) {
					shownCount = len(tokens)
				}
			}
		}
		for i, slot := range slots {
			if i < len(tokens) {
				updateChipSlot(slot, i, tokens[i])
				show := i < shownCount
				if show {
					_ = slot.el.SetVisible(true)
					_ = slot.el.SetStyle(slot.base)
				} else {
					_ = slot.el.SetVisible(false)
					_ = slot.el.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone))
				}
				_ = slot.el.SetFocusable(show && !props.Disabled)
				_ = slot.remove.SetEnabled(show && !props.Disabled)
			} else {
				slot.active = false
				_ = slot.el.SetVisible(false)
				_ = slot.el.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone))
				_ = slot.el.SetFocusable(false)
				_ = slot.remove.SetEnabled(false)
			}
		}
		hidden := len(tokens) - shownCount
		if hidden > 0 {
			ensureOverflowChip()
			_ = overflowChip.SetVisible(true)
			_ = overflowChip.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Height(chipH).
				PaddingTRBL(0, 6, 0, 6).
				Background(p.Background3).
				BorderWidth(1).
				BorderColor(p.Stroke2).
				Radius(4).
				FlexShrink(0))
			overflowHiddenN = hidden
			overflowHiddenKey = overflowHiddenKey[:0]
			items := make([]MenuItem, 0, hidden)
			for i := shownCount; i < len(tokens); i++ {
				overflowHiddenKey = append(overflowHiddenKey, pickerTokenKey(tokens[i]))
				items = append(items, MenuItem{
					Label:    tokens[i].Label,
					A11yName: "Remove " + tokens[i].Label,
					Icon:     IconDismiss,
				})
			}
			if overflowMenu != nil {
				_ = overflowMenu.SetItems(items)
			}
			_ = overflowLabel.SetText("+" + itoa(hidden))
			syncOverflowA11y()
		} else {
			if overflowMenu != nil && overflowMenu.Open() {
				_ = overflowMenu.Close()
			}
			overflowHiddenN = 0
			overflowHiddenKey = overflowHiddenKey[:0]
			if overflowChip != nil && overflowChip.Valid() {
				_ = overflowChip.SetVisible(false)
				_ = overflowChip.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone))
				_ = overflowChip.SetFocusable(false)
				syncOverflowA11y()
			}
		}
		if props.RTL && chipsRow != nil && chipsRow.Valid() {
			// Mirror chip child order: overflow leftmost, then tokens in reverse
			// visual order so token[0] sits at the right edge.
			desired := make([]*wenyi.Element, 0, shownCount+1)
			if hidden > 0 && overflowChip != nil && overflowChip.Valid() {
				desired = append(desired, overflowChip)
			}
			for i := shownCount - 1; i >= 0; i-- {
				if i < len(slots) && slots[i] != nil && slots[i].el != nil && slots[i].el.Valid() {
					desired = append(desired, slots[i].el)
				}
			}
			same := len(desired) == len(lastChipOrder)
			if same {
				for i := range desired {
					if desired[i] != lastChipOrder[i] {
						same = false
						break
					}
				}
			}
			if !same {
				for _, child := range desired {
					_ = chipsRow.Add(child)
				}
				lastChipOrder = append(lastChipOrder[:0], desired...)
			}
		}
	}
	removeTokenByKey = func(key string, focusInput bool) bool {
		for i, t := range tokens {
			if pickerTokenKey(t) != key {
				continue
			}
			tokens = append(tokens[:i], tokens[i+1:]...)
			updateChips()
			if props.OnChange != nil {
				props.OnChange(append([]PickerToken(nil), tokens...))
			}
			if focusInput && !props.Disabled {
				_ = input.Focus()
			}
			if open {
				refreshPopup()
			}
			return true
		}
		return false
	}
	addToken = func(token PickerToken, focusInput bool) bool {
		if props.Disabled {
			return false
		}
		token.Label = strings.TrimSpace(token.Label)
		if token.Label == "" {
			return false
		}
		key := pickerTokenKey(token)
		if tokenExists(key) {
			return false
		}
		if maxCount > 0 && len(tokens) >= maxCount {
			return false
		}
		tokens = append(tokens, token)
		updateChips()
		if props.OnChange != nil {
			props.OnChange(append([]PickerToken(nil), tokens...))
		}
		if focusInput && !props.Disabled {
			_ = input.Focus()
		}
		if open {
			refreshPopup()
		}
		return true
	}

	// Initial tokens enforce duplicate/max-count policies silently.
	for _, token := range props.Tokens {
		label := strings.TrimSpace(token.Label)
		if label == "" {
			continue
		}
		token.Label = label
		key := pickerTokenKey(token)
		if tokenExists(key) || (maxCount > 0 && len(tokens) >= maxCount) {
			continue
		}
		tokens = append(tokens, token)
	}
	updateChips()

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
	setInputA11y()
	_ = invalidHost

	applyPickerScroll := func(offset float32) {
		total := float32(0)
		if len(rowTops) > 0 && len(rowHeights) > 0 {
			total = rowTops[len(rowTops)-1] + rowHeights[len(rowHeights)-1]
		}
		maxOffset := total - listHeight
		if maxOffset < 0 {
			maxOffset = 0
		}
		if offset < 0 {
			offset = 0
		}
		if offset > maxOffset {
			offset = maxOffset
		}
		scrollOffset = offset
		if popupList != nil && popupList.Valid() {
			style := wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStretch).
				WidthPercent(100).
				FlexShrink(0)
			if total > listHeight {
				style = style.Height(total)
			}
			_ = popupList.SetStyle(style.Transform(1, 0, 0, 1, 0, -scrollOffset))
		}
		syncPopupScrollbar(popupScrollbar, scrollOffset, maxOffset)
	}
	updateActiveOption := func() {
		for i := range optionRows {
			row := &optionRows[i]
			if row.el == nil || !row.el.Valid() {
				continue
			}
			bg := clearFill
			if i == activePos {
				bg = p.SubtleBackgroundHover
			}
			_ = row.el.SetStyle(row.base.Background(bg))
			_ = row.el.SetStateStyle(wenyi.StateFocus, row.base.Background(bg).BorderColor(p.StrokeFocus2))
			flags := uint32(0)
			if row.disabled {
				flags |= wenyi.A11yFlagDisabled
			}
			if i == activePos {
				flags |= wenyi.A11yFlagSelected
			}
			setButtonA11yFlags(row.el, flags, wenyi.A11yFlagDisabled|wenyi.A11yFlagSelected)
		}
		if activePos >= 0 && activePos < len(visibleItemIdx) {
			pos := activePos
			if pos < len(rowTops) && len(rowHeights) == len(rowTops) {
				top := rowTops[pos]
				bottom := top + rowHeights[pos]
				if top < scrollOffset {
					scrollOffset = top
				}
				if bottom > scrollOffset+listHeight {
					scrollOffset = bottom - listHeight
				}
			}
		}
		applyPickerScroll(scrollOffset)
	}
	focusedOptionPos := func() int {
		for pos := range optionRows {
			row := &optionRows[pos]
			if row.el != nil && row.el.Valid() && row.el.Focused() {
				return pos
			}
		}
		return -1
	}
	activeOptionPos := func() int {
		if pos := focusedOptionPos(); pos >= 0 {
			return pos
		}
		return activePos
	}
	moveActive := func(direction int) {
		if len(visibleItemIdx) == 0 {
			return
		}
		pos := activeOptionPos()
		if pos < 0 {
			if direction > 0 {
				pos = -1
			} else {
				pos = len(visibleItemIdx)
			}
		}
		for {
			pos += direction
			if pos < 0 || pos >= len(visibleItemIdx) {
				return
			}
			if !optionRows[pos].disabled {
				activePos = pos
				updateActiveOption()
				return
			}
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
		popupList = nil
		popupScrollbar = nil
		optionRows = nil
		visibleItemIdx = nil
		rowTops = nil
		rowHeights = nil
		activePos = -1
		listHeight = 0
		scrollOffset = 0
		setInputA11y()
	}
	refreshPopup = func() {
		if !open {
			return
		}
		closePopup(true)
		openPopup()
	}
	openPopup = func() {
		if open || props.Disabled {
			return
		}
		for _, stale := range stalePopups {
			if stale != nil && stale.Valid() {
				_ = stale.Destroy()
			}
		}
		stalePopups = stalePopups[:0]
		rootEl = findSceneRoot(root)
		if rootEl == nil {
			return
		}
		rootRect, err := root.Layout()
		if err != nil {
			return
		}
		viewport, err := rootEl.Layout()
		if err != nil {
			return
		}
		popupW := rootRect.W
		if popupW < 200 {
			popupW = 200
		}
		maxW := viewport.W - 2*dropdownPopupMargin
		if maxW > 0 && popupW > maxW {
			popupW = maxW
		}
		x := rootRect.X
		if x+popupW > viewport.X+viewport.W-dropdownPopupMargin {
			x = viewport.X + viewport.W - dropdownPopupMargin - popupW
		}
		if x < viewport.X+dropdownPopupMargin {
			x = viewport.X + dropdownPopupMargin
		}
		visibleItemIdx = nil
		if !loading {
			visibleItemIdx = filteredItems()
		}
		rowHeights = make([]float32, 0, len(visibleItemIdx)+1)
		rowTops = make([]float32, 0, len(visibleItemIdx)+1)
		totalRows := float32(0)
		if loading || len(visibleItemIdx) == 0 {
			rowHeights = append(rowHeights, recipe.Height)
			rowTops = append(rowTops, 0)
			totalRows = recipe.Height
		} else {
			for _, idx := range visibleItemIdx {
				h := recipe.Height
				if items[idx].Description != "" {
					h += 24
				}
				rowHeights = append(rowHeights, h)
				rowTops = append(rowTops, totalRows)
				totalRows += h
			}
		}
		contentOuter := totalRows + 2*dropdownPopupPad + 2*dropdownPopupBorder
		spaceBelow := viewport.Y + viewport.H - (rootRect.Y + rootRect.H) - dropdownPopupGap - dropdownPopupMargin
		spaceAbove := rootRect.Y - viewport.Y - dropdownPopupGap - dropdownPopupMargin
		placeBelow := contentOuter <= spaceBelow || spaceBelow >= spaceAbove
		available := spaceBelow
		if !placeBelow {
			available = spaceAbove
		}
		minPopupH := recipe.Height + 2*dropdownPopupPad + 2*dropdownPopupBorder
		if available < minPopupH {
			available = minPopupH
		}
		maxListH := available - 2*dropdownPopupPad - 2*dropdownPopupBorder
		if maxListH < recipe.Height {
			maxListH = recipe.Height
		}
		listHeight = totalRows
		if listHeight > maxListH {
			listHeight = maxListH
		}
		outerH := listHeight + 2*dropdownPopupPad + 2*dropdownPopupBorder
		y := rootRect.Y + rootRect.H + dropdownPopupGap
		if !placeBelow {
			y = rootRect.Y - dropdownPopupGap - outerH
		}
		if y < viewport.Y+dropdownPopupMargin {
			y = viewport.Y + dropdownPopupMargin
		}
		if y+outerH > viewport.Y+viewport.H-dropdownPopupMargin {
			y = viewport.Y + viewport.H - dropdownPopupMargin - outerH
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
			Height(outerH).
			Padding(dropdownPopupPad).
			Background(p.Background1).
			BorderWidth(dropdownPopupBorder).
			BorderColor(p.Stroke2).
			Radius(4).
			Clip().
			ZIndex(dropdownZIndex)
		popupStyle = p.applyShadow(popupStyle, 4)
		popup = wenyi.NewColumn(rootEl, popupStyle)
		setElementDebugName(popup, debugChildName(debugRoot, "popup"))
		_ = popup.SetA11y(wenyi.A11yRoleList, label, "")
		popupList = wenyi.NewColumn(popup, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			FlexShrink(0))
		setElementDebugName(popupList, debugChildName(debugRoot, "list"))
		optionRows = nil
		activePos = -1
		scrollOffset = 0
		if loading || len(visibleItemIdx) == 0 {
			row := wenyi.NewRow(popupList, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(8).
				WidthPercent(100).
				Height(recipe.Height).
				PaddingTRBL(0, 10, 0, 10).
				FlexShrink(0))
			if loading {
				setElementDebugName(row, debugChildName(debugRoot, "popup-loading"))
				arc := newNamedCanvas(row, wenyi.NewStyle().
					Display(wenyi.DisplayBlock).Width(16).Height(16).FlexShrink(0),
					debugChildName(debugRoot, "popup-loading.arc"))
				if arc != nil {
					_ = arc.Update(func(d *wenyi.CanvasDraw) {
						overlayArc(d, 8, 8, 6, -1.5708, 4.712, 1.6, p.BrandForeground1)
					})
				}
				txt := wenyi.NewText(row, loadingText,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(recipe.Role, p.Foreground3, fonts))
				setElementDebugName(txt, debugChildName(debugRoot, "popup-loading.label"))
				_ = row.SetA11y(wenyi.A11yRoleStatus, loadingText, "")
			} else {
				setElementDebugName(row, debugChildName(debugRoot, "popup-empty"))
				txt := wenyi.NewText(row, emptyText,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(recipe.Role, p.Foreground3, fonts))
				setElementDebugName(txt, debugChildName(debugRoot, "popup-empty.label"))
				_ = row.SetA11y(wenyi.A11yRoleStatus, emptyText, "")
			}
		} else {
			for pos, idx := range visibleItemIdx {
				item := items[idx]
				itemDebug := debugChildName(debugRoot, "option["+itoa(idx)+"]")
				base := wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					JustifyContent(wenyi.JustifyStart).
					Gap(0).
					WidthPercent(100).
					Height(rowHeights[pos]).
					PaddingTRBL(0, 10, 0, 10).
					Background(clearFill).
					BorderWidth(1).
					BorderColor(clearStroke).
					Radius(4).
					FlexShrink(0)
				btn := wenyi.NewButton(popupList, "", base, roleStyle(recipe.Role, p.Foreground1, fonts))
				setElementDebugName(btn, itemDebug)
				_ = btn.SetHoverStyle(base.Background(p.SubtleBackgroundHover))
				_ = btn.SetPressedStyle(base.Background(p.SubtleBackgroundPressed))
				_ = btn.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
				_ = btn.SetFocusable(!item.Disabled)
				if item.Disabled {
					_ = btn.SetEnabled(false)
					_ = btn.SetDisabledStyle(base.Background(clearFill))
				}
				content := wenyi.NewRow(btn, wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					JustifyContent(wenyi.JustifyStart).
					Gap(8).
					FlexGrow(1).
					FlexShrink(1))
				setElementDebugName(content, debugChildName(itemDebug, "content"))
				rowIconSize := iconSize
				lineH := Typography(recipe.Role).LineHeight
				fg := p.Foreground1
				descFg := p.Foreground2
				if item.Disabled {
					fg = p.ForegroundDisabled
					descFg = p.ForegroundDisabled
				}
				if people {
					av := wenyi.NewContainer(content, wenyi.NewStyle().
						Display(wenyi.DisplayRow).
						AlignItems(wenyi.AlignCenter).
						JustifyContent(wenyi.JustifyCenter).
						Width(rowIconSize+4).Height(rowIconSize+4).
						Background(avatarFallbackColor(p, item.Label, item.Color)).
						Radius((rowIconSize+4)*0.5).
						FlexShrink(0))
					setElementDebugName(av, debugChildName(itemDebug, "avatar"))
					initials := wenyi.NewText(av, avatarInitials(item.Label),
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						roleStyle(Caption1, contrastColorFor(avatarFallbackColor(p, item.Label, item.Color)), fonts))
					_ = initials.SetA11y(wenyi.A11yRoleNone, "", "")
				} else if item.Icon != "" {
					k.newIconElement(content, item.Icon, IconVariantRegular, rowIconSize, lineH, fg,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						fonts, debugChildName(itemDebug, "icon"))
				}
				if item.Description != "" {
					col := wenyi.NewColumn(content, wenyi.NewStyle().
						Display(wenyi.DisplayColumn).
						AlignItems(wenyi.AlignStart).
						JustifyContent(wenyi.JustifyCenter).
						FlexGrow(1).
						FlexShrink(1))
					setElementDebugName(col, debugChildName(itemDebug, "text"))
					labelEl := wenyi.NewText(col, item.Label,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						roleStyle(recipe.Role, fg, fonts))
					setElementDebugName(labelEl, debugChildName(itemDebug, "label"))
					sec := wenyi.NewText(col, item.Description,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						roleStyle(Caption1, descFg, fonts))
					setElementDebugName(sec, debugChildName(itemDebug, "secondary"))
				} else {
					labelEl := wenyi.NewText(content, item.Label,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexGrow(1).FlexShrink(1),
						roleStyle(recipe.Role, fg, fonts))
					setElementDebugName(labelEl, debugChildName(itemDebug, "label"))
				}
				_ = btn.SetA11y(wenyi.A11yRoleListItem, item.Label, item.Description)
				flags := uint32(0)
				if item.Disabled {
					flags |= wenyi.A11yFlagDisabled
				}
				setButtonA11yFlags(btn, flags, wenyi.A11yFlagDisabled)
				itemCopy := item
				_, _ = btn.OnActivate(func(wenyi.Event) {
					if itemCopy.Disabled {
						return
					}
					closePopup(true)
					if addToken(pickerItemToken(itemCopy), false) {
						clearQuery(true)
					}
					_ = input.Focus()
				})
				optionRows = append(optionRows, pickerOptionRow{
					itemIndex: idx,
					el:        btn,
					base:      base,
					disabled:  item.Disabled,
				})
				if !item.Disabled {
					rowPos := len(optionRows) - 1
					_, _ = btn.OnFocusChange(func(focused bool) {
						if !focused || activePos == rowPos {
							return
						}
						activePos = rowPos
						updateActiveOption()
					})
				}
			}
			for pos := range optionRows {
				if !optionRows[pos].disabled {
					activePos = pos
					break
				}
			}
		}
		if popup == nil || !popup.Valid() {
			closePopup(false)
			return
		}
		if !loading && len(visibleItemIdx) > 0 && listHeight < totalRows {
			maxOffset := totalRows - listHeight
			if maxOffset < 0 {
				maxOffset = 0
			}
			popupScrollbar = k.popupScrollbar(popup, debugChildName(debugRoot, "scrollbar"),
				listHeight, dropdownPopupPad, 2, maxOffset, scrollOffset, func(v float32) {
					applyPickerScroll(v)
				})
		} else {
			popupScrollbar = nil
		}
		open = true
		setInputA11y()
		updateActiveOption()
		_, _ = popup.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventWheel, func(ev wenyi.Event) {
			if isCapturePhase(ev) || listHeight <= 0 || len(rowHeights) == 0 {
				return
			}
			scrollOffset += ev.DeltaY * 24
			applyPickerScroll(scrollOffset)
			// Keep the highlighted option aligned with the top visible row.
			for pos := range optionRows {
				if pos >= len(rowTops) || pos >= len(rowHeights) {
					break
				}
				if rowTops[pos]+rowHeights[pos] <= scrollOffset {
					continue
				}
				if !optionRows[pos].disabled {
					activePos = pos
					updateActiveOption()
					break
				}
			}
		})
		outsideSub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if ev.Phase == wenyi.EventPhaseBubble || !open {
				return
			}
			if pointInRect(ev.PointerX, ev.PointerY, rootRect) {
				return
			}
			if popup != nil && popup.Valid() {
				if pr, err := popup.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, pr) {
					return
				}
			}
			closePopup(true)
			if query != "" {
				clearQuery(true)
			}
		})
		_, _ = popup.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || !open {
				return
			}
			focusActive := func() {
				if activePos >= 0 && activePos < len(optionRows) && optionRows[activePos].el != nil && optionRows[activePos].el.Valid() {
					_ = optionRows[activePos].el.Focus()
				}
			}
			switch ev.Key {
			case 40: // Down
				moveActive(1)
				focusActive()
			case 38: // Up
				moveActive(-1)
				focusActive()
			case 34: // PageDown
				for i := 0; i < 5; i++ {
					moveActive(1)
				}
				focusActive()
			case 33: // PageUp
				for i := 0; i < 5; i++ {
					moveActive(-1)
				}
				focusActive()
			case 36: // Home
				for i := 0; i < len(optionRows); i++ {
					moveActive(-1)
				}
				focusActive()
			case 35: // End
				for i := 0; i < len(optionRows); i++ {
					moveActive(1)
				}
				focusActive()
			case 13: // Enter selects the focused/active suggestion
				pos := activeOptionPos()
				if pos >= 0 && pos < len(optionRows) && !optionRows[pos].disabled {
					idx := optionRows[pos].itemIndex
					if idx >= 0 && idx < len(items) && !items[idx].Disabled {
						closePopup(true)
						if addToken(pickerItemToken(items[idx]), false) {
							clearQuery(true)
						}
						_ = input.Focus()
					}
				}
			case 27: // Escape
				closePopup(true)
				clearQuery(true)
				_ = input.Focus()
			case wenyi.KeyTab:
				closePopup(true)
				_ = input.Focus()
			}
		})
	}
	clearQuery = func(notify bool) {
		if query == "" && input.Text() == "" {
			if open {
				refreshPopup()
			}
			return
		}
		query = ""
		suppressText = true
		_ = input.SetText("")
		suppressText = false
		if notify && props.OnQueryChange != nil {
			props.OnQueryChange("")
		}
		if open {
			refreshPopup()
		}
	}
	setInputText := func(next string) {
		suppressText = true
		_ = input.SetText(next)
		suppressText = false
		query = next
	}
	_, _ = input.OnTextInput(func(string) {
		if suppressText || props.Disabled {
			return
		}
		current := input.Text()
		if current == query {
			return
		}
		query = current
		if props.OnQueryChange != nil {
			props.OnQueryChange(query)
		}
		if open {
			closePopup(false)
		}
		openPopup()
	})
	_, _ = root.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if ev.Target != root.Handle() {
			return
		}
		_ = input.Focus()
		if !open {
			openPopup()
		}
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		if !open {
			openPopup()
		}
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled || ev.Target != input.Handle() {
			return
		}
		switch ev.Key {
		case 40: // Down opens or moves active down
			if !open {
				openPopup()
			} else {
				moveActive(1)
			}
		case 34: // PageDown
			if open {
				for i := 0; i < 5; i++ {
					moveActive(1)
				}
			}
		case 33: // PageUp
			if open {
				for i := 0; i < 5; i++ {
					moveActive(-1)
				}
			}
		case 36: // Home
			if open {
				for i := 0; i < len(optionRows); i++ {
					moveActive(-1)
				}
			}
		case 35: // End
			if open {
				for i := 0; i < len(optionRows); i++ {
					moveActive(1)
				}
			}
		case 38: // Up moves active or focuses last chip when closed
			if open {
				moveActive(-1)
			} else if len(tokens) > 0 && len(slots) >= len(tokens) {
				last := slots[len(tokens)-1]
				if last != nil && last.el != nil && last.el.Valid() {
					_ = last.el.Focus()
				}
			}
		case 13: // Enter selects active/focused suggestion or creates a custom token
			if !open {
				openPopup()
				break
			}
			if pos := activeOptionPos(); pos >= 0 && pos < len(optionRows) && !optionRows[pos].disabled {
				idx := optionRows[pos].itemIndex
				if idx >= 0 && idx < len(items) && !items[idx].Disabled {
					if addToken(pickerItemToken(items[idx]), true) {
						clearQuery(true)
					}
				}
				break
			}
			trimmed := strings.TrimSpace(query)
			if props.AllowCustom && trimmed != "" {
				if addToken(PickerToken{Label: trimmed}, true) {
					clearQuery(true)
				}
			}
		case 8: // Backspace with empty query removes the last token
			if query == "" && len(tokens) > 0 {
				removeTokenByKey(pickerTokenKey(tokens[len(tokens)-1]), true)
			}
		case 27: // Escape closes and clears the query
			if open {
				closePopup(false)
			}
			clearQuery(true)
			_ = input.Focus()
		case wenyi.KeyTab:
			if open {
				closePopup(false)
			}
		}
	})

	_, _ = root.OnLayoutChanged(func(wenyi.Rect) {
		updateChips()
	})
	if props.OnReady != nil {
		props.OnReady(&PickerController{
			tokensFn: func() []PickerToken { return append([]PickerToken(nil), tokens...) },
			setTokensFn: func(next []PickerToken) {
				replacement := make([]PickerToken, 0, len(next))
				seen := make(map[string]bool, len(next))
				for _, token := range next {
					label := strings.TrimSpace(token.Label)
					if label == "" {
						continue
					}
					token.Label = label
					key := pickerTokenKey(token)
					if seen[key] || (maxCount > 0 && len(replacement) >= maxCount) {
						continue
					}
					seen[key] = true
					replacement = append(replacement, token)
				}
				changed := len(replacement) != len(tokens)
				if !changed {
					for i := range replacement {
						if replacement[i] != tokens[i] {
							changed = true
							break
						}
					}
				}
				tokens = replacement
				updateChips()
				if changed && props.OnChange != nil {
					props.OnChange(append([]PickerToken(nil), tokens...))
				}
				if open {
					refreshPopup()
				}
			},
			addTokenFn: func(token PickerToken) bool { return addToken(token, false) },
			removeAtFn: func(index int) bool {
				if index < 0 || index >= len(tokens) {
					return false
				}
				return removeTokenByKey(pickerTokenKey(tokens[index]), false)
			},
			clearFn: func() {
				if len(tokens) == 0 {
					return
				}
				tokens = nil
				updateChips()
				if props.OnChange != nil {
					props.OnChange([]PickerToken{})
				}
				if open {
					refreshPopup()
				}
			},
			queryFn: func() string { return input.Text() },
			setQueryFn: func(next string) {
				if next == input.Text() {
					query = next
					return
				}
				setInputText(next)
				if props.OnQueryChange != nil {
					props.OnQueryChange(next)
				}
				if props.Disabled {
					return
				}
				if open {
					closePopup(false)
				}
				openPopup()
			},
			itemsFn: func() []PickerItem { return append([]PickerItem(nil), items...) },
			setItemsFn: func(next []PickerItem) {
				items = append([]PickerItem(nil), next...)
				if open {
					refreshPopup()
				}
			},
			loadingFn: func() bool { return loading },
			setLoadingFn: func(next bool) {
				if loading == next {
					return
				}
				loading = next
				if open {
					refreshPopup()
				}
			},
			openFn: func() bool { return open },
			setOpenFn: func(v bool) {
				if v {
					openPopup()
				} else {
					closePopup(false)
					_ = input.Focus()
				}
			},
		})
	}
	return root
}
