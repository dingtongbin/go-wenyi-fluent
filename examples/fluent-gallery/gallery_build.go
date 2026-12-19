// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/dingtongbin/go-wenyi"
	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

func (g *gallery) buildAppBar(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	bar := g.row(parent,
		fluent.Height(48),
		fluent.PaddingTRBL(0, fluent.SpacingXXL, 0, fluent.SpacingXXL),
		fluent.Gap(fluent.SpacingM),
		fluent.Background(p.Background1),
	)
	logo := g.row(bar,
		fluent.Width(28), fluent.Height(28),
		fluent.AlignItems(wenyi.AlignCenter),
		fluent.JustifyContent(wenyi.JustifyCenter),
		fluent.Background(p.BrandBackground),
		fluent.Radius(fluent.RadiusMedium),
	)
	g.text(logo, "F", fluent.Body1Strong, fluent.TextColor(p.ForegroundOnBrand), fluent.Wrap(false))
	g.text(bar, "Fluent 2", fluent.Subtitle2, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	g.badge(bar, "Go", fluent.SizeSmall, fluent.BadgeBrand, fluent.BadgeTint)
	g.text(bar, "design kit for wenyi", fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	g.row(bar, fluent.Grow())
	status := g.textInstance(bar, g.initialStatusText(), fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	g.view.statusText = status
	g.bindSlice(status, wenyi.PropText, keyStatus)
	label := "Dark mode"
	if g.dark {
		label = "Light mode"
	}
	paletteButton := g.buttonInstance(bar, label,
		fluent.ButtonSecondary,
		fluent.Icon(fluent.IconContrast),
		fluent.OnClick(func(*wenyi.Element) { g.togglePalette() }),
	)
	g.view.paletteButton = paletteButton
	g.tooltip(g.view.root, "Switch between the official webLightTheme and webDarkTheme palettes",
		fluent.Anchor(g.rootOf(paletteButton)))
	return bar
}

func (g *gallery) initialStatusText() string {
	if status := g.sliceString(keyStatus); status != "" {
		return status
	}
	return "Ready"
}

func (g *gallery) buildHeading(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	row := g.row(parent, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	texts := g.column(row, fluent.Grow(), fluent.Gap(2))
	g.text(texts, "Fluent 2 component gallery", fluent.Title2, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	themeName := "webLightTheme"
	if g.dark {
		themeName = "webDarkTheme"
	}
	g.text(texts, "Official Microsoft Fluent tokens ("+themeName+"), WinUI 3 control geometry, Segoe UI Variable and Segoe Fluent Icons.",
		fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Wrap(false))
	actions := g.row(row, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	reset := g.buttonInstance(actions, "Reset",
		fluent.ButtonOutline,
		fluent.Icon(fluent.IconRefresh),
		fluent.OnClick(func(*wenyi.Element) { g.resetAll() }),
	)
	g.view.resetButton = reset
	newItem := g.buttonInstance(actions, "New item",
		fluent.ButtonPrimary,
		fluent.Icon(fluent.IconAdd),
		fluent.OnClick(func(*wenyi.Element) { g.openDialog() }),
	)
	g.view.newItemButton = newItem
	return row
}

func (g *gallery) panel(fn func(panel *wenyi.Element)) func(panel *wenyi.Element) {
	return func(panel *wenyi.Element) {
		g.releasePanel()
		prev := g.inPanel
		g.inPanel = true
		defer func() { g.inPanel = prev }()
		fn(panel)
	}
}

func (g *gallery) buildTabs(parent *wenyi.Element) *wenyi.Element {
	items := []fluent.TabItem{
		{Label: "Overview", Content: g.panel(g.buildOverview)},
		{Label: "Controls", Content: g.panel(g.buildControlsTab)},
		{Label: "Feedback", Content: g.panel(g.buildFeedbackTab)},
	}
	tab := int(g.sliceInt(keyTabIndex))
	if tab < 0 || tab >= len(items) {
		tab = 0
	}
	inst, err := g.rtc.Tabs(parent, 0, items,
		fluent.SelectTab(tab),
		fluent.OnTabSelect(g.onTabSelected),
	)
	id := g.add(inst, err)
	g.view.tabs = id
	return g.rootOf(id)
}

func (g *gallery) card(parent *wenyi.Element, gap float32) *wenyi.Element {
	return g.cardWith(parent, fluent.CardFilled, fluent.SizeLarge, fluent.Gap(gap))
}

func (g *gallery) cardHeader(card *wenyi.Element, title string) *wenyi.Element {
	p := g.kit.Palette()
	head := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.text(head, title, fluent.Subtitle2, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	return head
}

func (g *gallery) registryBadge(parent *wenyi.Element, text string, size fluent.Size, color fluent.BadgeColor, appearance fluent.BadgeAppearance) {
	g.badge(parent, text, size, color, appearance)
}

// ---- Overview tab -----------------------------------------------------------

func (g *gallery) buildOverview(panel *wenyi.Element) {
	row := g.row(panel, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignStart))
	left := g.column(row, fluent.Grow(), fluent.Gap(fluent.SpacingL))
	right := g.column(row, fluent.Width(380), fluent.Gap(fluent.SpacingL))
	g.buildProfileCard(left)
	g.buildActionsCard(left)
	g.buildTypographyCard(left)
	infoInst, err := g.rtc.InfoBar(left, 0, "Fluent 2 in Go",
		"Every control on this page uses the public go-wenyi API with official Microsoft Fluent tokens.",
		fluent.InfoBarInfo, fluent.Dismissible(),
		fluent.OnDismiss(func(*wenyi.Element) { g.setStatus("Info bar dismissed") }))
	g.view.infoBar = g.add(infoInst, err)
	g.buildStorageCard(right)
	g.buildPreviewCard(right)
	g.buildTokensCard(right)
}

func hexColor(c wenyi.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func (g *gallery) buildTokensCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingMNudge)
	head := g.cardHeader(card, "Fluent tokens")
	g.row(head, fluent.Grow())
	themeName := "webLightTheme"
	if g.dark {
		themeName = "webDarkTheme"
	}
	g.badge(head, themeName, fluent.BadgeTint, fluent.BadgeInformative, fluent.SizeSmall)

	swatch := func(parent *wenyi.Element, c wenyi.Color, name string, swatchH float32) {
		col := wenyi.NewColumn(parent, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).Gap(4).FlexGrow(1).FlexShrink(1))
		_ = wenyi.NewRow(col, wenyi.NewStyle().
			Display(wenyi.DisplayRow).WidthPercent(100).Height(swatchH).
			Background(c).Radius(fluent.RadiusMedium).
			BorderWidth(1).BorderColor(p.Stroke2).FlexShrink(0))
		g.text(col, name, fluent.Caption2, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	}
	brandRow := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart))
	swatch(brandRow, p.BrandBackground, "Brand "+hexColor(p.BrandBackground), 28)
	swatch(brandRow, p.BrandBackgroundHover, "Hover "+hexColor(p.BrandBackgroundHover), 28)
	swatch(brandRow, p.BrandBackgroundPressed, "Pressed "+hexColor(p.BrandBackgroundPressed), 28)
	statusRow := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart))
	swatch(statusRow, p.Background1, "Bg 1", 20)
	swatch(statusRow, p.Stroke1, "Stroke 1", 20)
	swatch(statusRow, p.StatusSuccessBackground3, "Success", 20)
	swatch(statusRow, p.StatusWarningBackground3, "Warning", 20)
	swatch(statusRow, p.StatusDangerBackground3, "Danger", 20)
	iconText := "deterministic symbol fallback"
	if file := g.kit.LoadedIconFont(); file != "" {
		iconText = file
	}
	g.text(card, "Radii 2–12 · Strokes 1–4px · "+iconText, fluent.Caption1, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildProfileCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	head := g.cardHeader(card, "Profile")
	g.registryBadge(head, "Live", fluent.SizeSmall, fluent.BadgeSuccess, fluent.BadgeTint)

	fields := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
	g.field(fields, "Display name", func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyName),
			fluent.Placeholder("Your name"),
			fluent.OnTextChange(g.onNameChanged),
		)
		g.view.nameInput = inst
		g.bindSlice(inst, wenyi.PropText, keyName)
	}, fluent.Required(), fluent.Grow())
	g.field(fields, "Email", func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyEmail),
			fluent.Placeholder("name@example.com"),
			fluent.OnTextChange(g.onEmailChanged),
		)
		g.view.emailInput = inst
		g.bindSlice(inst, wenyi.PropText, keyEmail)
	}, fluent.Hint("We'll never share your address."), fluent.Grow())

	choices := g.row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	welcome := g.checkboxInstance(choices, "Welcome message", g.sliceBool(keyWelcome),
		fluent.OnChange(g.onWelcomeChanged))
	g.view.welcomeCheck = welcome
	g.bindSlice(welcome, wenyi.PropChecked, keyWelcome)
	comfort := g.radioInstance(choices, "Comfortable", g.sliceInt(keyDensity) == 0,
		fluent.RadioGroup(7),
		fluent.OnChange(func(v bool) { g.onDensityChanged(v, 0, "Comfortable") }))
	g.view.comfortRadio = comfort
	g.bindSelector(comfort, wenyi.PropChecked, g.densityComfortSel)
	compact := g.radioInstance(choices, "Compact", g.sliceInt(keyDensity) == 1,
		fluent.RadioGroup(7),
		fluent.OnChange(func(v bool) { g.onDensityChanged(v, 1, "Compact") }))
	g.view.compactRadio = compact
	g.bindSelector(compact, wenyi.PropChecked, g.densityCompactSel)

	switches := g.row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	notify := g.switchInstance(switches, "Notifications", g.sliceBool(keyNotifications),
		fluent.OnChange(g.onNotificationsChanged))
	g.view.notifySwitch = notify
	g.bindSlice(notify, wenyi.PropChecked, keyNotifications)
	small := g.switchInstance(switches, "Small switch", g.sliceBool(keySmallSwitch),
		fluent.SizeSmall,
		fluent.OnChange(g.onSmallSwitchChanged))
	g.view.smallSwitch = small
	g.bindSlice(small, wenyi.PropChecked, keySmallSwitch)

	sliderRow := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.text(sliderRow, "Storage quota", fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	quota := g.sliderInstance(sliderRow, g.sliceFloat(keyQuota),
		fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(220),
		fluent.OnValueChange(g.onQuotaChanged),
	)
	g.view.quotaSlider = quota
	g.bindSlice(quota, wenyi.PropValue, keyQuota)
	quotaPct := g.textInstance(sliderRow, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyQuota)))),
		fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
	g.view.quotaPctText = quotaPct
	g.bindSelector(quotaPct, wenyi.PropText, g.quotaPctSel)
	return card
}

func (g *gallery) buildActionsCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingM)
	row := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	save := g.buttonInstance(row, "Save", fluent.ButtonPrimary,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus("Changes saved") }))
	g.view.saveButton = save
	g.button(row, "Cancel", fluent.ButtonSecondary,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus("Changes discarded") }))
	g.button(row, "Learn more", fluent.ButtonSubtle,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus("Opening documentation") }))
	open := g.buttonInstance(row, "Open dialog", fluent.ButtonOutline,
		fluent.OnClick(func(*wenyi.Element) { g.openDialog() }))
	g.view.openDialogBtn = open
	g.button(row, "Dismiss", fluent.ButtonTransparent,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus("Dismissed") }))
	g.button(row, "Disabled", fluent.ButtonSecondary, fluent.Disabled())
	badges := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.text(badges, "Badges", fluent.Caption1, fluent.TextColor(g.kit.Palette().Foreground3), fluent.Wrap(false))
	tagsRow, _ := g.rowInstance(badges, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.view.tagsRow = tagsRow
	g.reconcileTags()
	return card
}

func (g *gallery) buildTypographyCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingXS)
	g.text(card, "Fluent 2 typography on Segoe UI Variable", fluent.Subtitle1, fluent.TextColor(p.Foreground1))
	g.text(card, "Body 1 · 14/20 regular — interface copy stays crisp, calm and optically centered in every control.",
		fluent.Body1, fluent.TextColor(p.Foreground2))
	g.text(card, "CAPTION 1 · 12/16 SEMIBOLD · SECONDARY METADATA", fluent.Caption1Strong, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildStorageCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	head := g.cardHeader(card, "Sync & storage")
	g.row(head, fluent.Grow())
	g.registryBadge(head, "Live", fluent.SizeSmall, fluent.BadgeBrand, fluent.BadgeTint)
	syncBar := g.progressBarInstance(card, clampFraction(g.sliceFloat(keyQuota)/100),
		fluent.ProgressThicknessLarge, fluent.Grow())
	g.view.syncProgress = syncBar
	g.bindSelector(syncBar, wenyi.PropProgress, g.quotaProgressSel)
	row := g.row(card, fluent.Gap(fluent.SpacingMNudge), fluent.AlignItems(wenyi.AlignCenter))
	g.spinnerInstance(row, fluent.SizeMedium)
	g.text(row, "Syncing files with OneDrive…", fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Wrap(false))
	g.row(row, fluent.Grow())
	chip := wenyi.NewRow(row, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Width(36).Height(36).
		Background(p.BrandBackground).
		Radius(fluent.RadiusLarge).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0))
	g.spinnerInstance(chip, fluent.SpinnerSmall, fluent.Inverted(), fluent.OnSurface(p.BrandBackground))
	badges := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.badge(badges, "Up to date", fluent.BadgeTint, fluent.BadgeSuccess)
	g.badge(badges, "2 pending", fluent.BadgeTint, fluent.BadgeWarning)
	return card
}

func (g *gallery) buildPreviewCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingMNudge)
	head := g.cardHeader(card, "Live preview")
	g.row(head, fluent.Grow())
	g.badge(head, "Fluent 2", fluent.BadgeTint, fluent.BadgeBrand)
	title := g.textInstance(card, previewTitleText(g.sliceString(keyName)),
		fluent.Subtitle1, fluent.TextColor(g.kit.Palette().Foreground1))
	g.view.previewTitle = title
	g.bindSelector(title, wenyi.PropText, g.previewSel)
	g.bindSlice(title, wenyi.PropVisible, keyWelcome)
	body := g.textInstance(card, "Edit the profile form and this preview updates live.",
		fluent.Body1, fluent.TextColor(g.kit.Palette().Foreground2))
	g.view.previewBody = body
	g.divider(card)
	footer := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.button(footer, "Continue", fluent.ButtonPrimary, fluent.SizeSmall,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus("Preview continued") }))
	g.button(footer, "Later", fluent.ButtonSecondary, fluent.SizeSmall,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus("Remind me later") }))
	g.row(footer, fluent.Grow())
	help := g.button(footer, "What's new?", fluent.ButtonSubtle, fluent.SizeSmall)
	g.tooltip(g.view.root, "Fluent 2 uses shared metrics, typography, icons and color tokens across every component.",
		fluent.Anchor(help))
	return card
}

func previewTitleText(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "Hello!"
	}
	return "Hello, " + trimmed + "!"
}

// ---- Controls tab -----------------------------------------------------------

func (g *gallery) buildControlsTab(panel *wenyi.Element) {
	row := g.row(panel, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignStart))
	left := g.column(row, fluent.Grow(), fluent.Gap(fluent.SpacingL))
	right := g.column(row, fluent.Width(380), fluent.Gap(fluent.SpacingL))
	g.buildFieldsCard(left)
	g.buildButtonsShowcaseCard(left)
	g.buildSelectionCard(right)
	g.buildSlidersCard(right)
}

func (g *gallery) buildFieldsCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Text fields")
	names := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
	g.field(names, "Full name", func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyName),
			fluent.Placeholder("Full name"),
			fluent.OnTextChange(g.onNameChanged),
		)
		g.bindSlice(inst, wenyi.PropText, keyName)
	}, fluent.Required(), fluent.Grow())
	g.field(names, "Email address", func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyEmail),
			fluent.Placeholder("name@example.com"),
			fluent.OnTextChange(g.onEmailChanged),
		)
		g.bindSlice(inst, wenyi.PropText, keyEmail)
	}, fluent.Hint("Used for account notifications."), fluent.Grow())
	g.field(card, "API endpoint", func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyEndpoint),
			fluent.Invalid(),
			fluent.OnTextChange(g.onEndpointChanged),
		)
		g.view.endpointInput = inst
		g.bindSlice(inst, wenyi.PropText, keyEndpoint)
	}, fluent.ErrorText("Enter a valid HTTPS URL."))
	readOnlyRow := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.textBox(readOnlyRow, "wenyi-fluent-2", fluent.ReadOnly(), fluent.Width(170))
	g.textBox(readOnlyRow, "Disabled field", fluent.Disabled(), fluent.Width(170))
	g.textBox(readOnlyRow, "", fluent.Placeholder("Placeholder"), fluent.Width(170))
	g.field(card, "Release notes", func(slot *wenyi.Element) {
		inst, err := g.rtc.TextArea(slot, 0, g.sliceString(keyReleaseNotes),
			fluent.Placeholder("Describe what changed in this release…"),
			fluent.OnTextChange(g.onReleaseNotesChanged),
		)
		id := g.add(inst, err)
		g.view.releaseNotesIn = id
		g.bindSlice(id, wenyi.PropText, keyReleaseNotes)
	}, fluent.Gap(0))
	return card
}

func (g *gallery) buildButtonsShowcaseCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Buttons & sizes")
	r1 := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.button(r1, "Primary", fluent.ButtonPrimary,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus("Primary action") }))
	g.button(r1, "Secondary", fluent.ButtonSecondary)
	g.button(r1, "Subtle", fluent.ButtonSubtle)
	g.button(r1, "Outline", fluent.ButtonOutline)
	g.button(r1, "Transparent", fluent.ButtonTransparent)
	g.button(r1, "Disabled", fluent.ButtonPrimary, fluent.Disabled())
	r2 := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.button(r2, "Small", fluent.ButtonPrimary, fluent.SizeSmall)
	g.button(r2, "Medium", fluent.ButtonPrimary)
	g.button(r2, "Large", fluent.ButtonPrimary, fluent.SizeLarge)
	g.text(r2, "Sizes 24 · 32 · 40", fluent.Caption1, fluent.TextColor(g.kit.Palette().Foreground3), fluent.Wrap(false))
	r3 := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.button(r3, "New item", fluent.ButtonPrimary, fluent.Icon(fluent.IconAdd))
	g.button(r3, "Edit", fluent.ButtonSecondary, fluent.Icon(fluent.IconEdit))
	g.button(r3, "Delete", fluent.ButtonOutline, fluent.Icon(fluent.IconDelete))
	g.text(r3, "With icons", fluent.Caption1, fluent.TextColor(g.kit.Palette().Foreground3), fluent.Wrap(false))
	r4 := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.iconButton(r4, fluent.IconAdd, fluent.ButtonSubtle)
	g.iconButton(r4, fluent.IconEdit, fluent.ButtonSubtle)
	g.iconButton(r4, fluent.IconMore, fluent.ButtonSubtle)
	g.iconButton(r4, fluent.IconDelete, fluent.ButtonOutline)
	g.text(r4, "Icon buttons", fluent.Caption1, fluent.TextColor(g.kit.Palette().Foreground3), fluent.Wrap(false))
	return card
}

func (g *gallery) buildSelectionCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingMNudge)
	head := g.cardHeader(card, "Selection controls")
	g.row(head, fluent.Grow())
	g.registryBadge(head, "Registry", fluent.SizeSmall, fluent.BadgeInformative, fluent.BadgeTint)
	checks := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.checkbox(checks, "Checked", true, fluent.OnChange(func(v bool) { g.setStatus(fmt.Sprintf("Checkbox: %v", v)) }))
	g.checkbox(checks, "Unchecked", false)
	checks2 := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.checkbox(checks2, "Disabled", true, fluent.Disabled())
	g.checkbox(checks2, "Mixed", false, fluent.Indeterminate())
	radios := g.column(card, fluent.Gap(2))
	g.radio(radios, "Light appearance", true, fluent.RadioGroup(11), fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Appearance: Light")
		}
	}))
	g.radio(radios, "Dark appearance", false, fluent.RadioGroup(11), fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Appearance: Dark")
		}
	}))
	g.radio(radios, "High contrast", false, fluent.RadioGroup(11))
	switches := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.switchControl(switches, "On", true, fluent.OnChange(func(v bool) { g.setStatus(fmt.Sprintf("Switch: %v", v)) }))
	g.switchControl(switches, "Small", false, fluent.SizeSmall)
	switches2 := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.switchControl(switches2, "Disabled", true, fluent.Disabled())
	return card
}

func (g *gallery) buildSlidersCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingMNudge)
	g.cardHeader(card, "Sliders")
	row := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.text(row, "Volume", fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Width(56), fluent.Wrap(false))
	g.slider(row, 35, fluent.Width(210), fluent.OnValueChange(func(v float64) {
		g.setStatus(fmt.Sprintf("Volume %d", int(math.Round(v))))
	}))
	row2 := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.text(row2, "Small", fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Width(56), fluent.Wrap(false))
	g.slider(row2, 70, fluent.SizeSmall, fluent.Width(210))
	row3 := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.text(row3, "Disabled", fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Width(56), fluent.Wrap(false))
	g.slider(row3, 40, fluent.Disabled(), fluent.Width(210))
	return card
}

// ---- Feedback tab -----------------------------------------------------------

func (g *gallery) buildFeedbackTab(panel *wenyi.Element) {
	row := g.row(panel, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignStart))
	left := g.column(row, fluent.Grow(), fluent.Gap(fluent.SpacingL))
	right := g.column(row, fluent.Width(380), fluent.Gap(fluent.SpacingL))
	g.buildProgressCard(left)
	g.buildBadgeGallery(left)
	g.buildSpinnerCard(right)
	g.buildInfoBarsCard(right)
}

func (g *gallery) buildProgressCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Progress")

	barRow := func(label string, value float64, tone fluent.ProgressTone, thickness fluent.ProgressThickness) (*wenyi.Element, wenyi.ComponentInstance, wenyi.ComponentInstance) {
		r := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
		g.text(r, label, fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Width(96), fluent.Wrap(false))
		bar := g.progressBarInstance(r, value, tone, thickness, fluent.Grow())
		pct := g.textInstance(r, fmt.Sprintf("%d%%", int(math.Round(value*100))),
			fluent.Caption1Strong, fluent.TextColor(p.Foreground3), fluent.Width(40), fluent.Wrap(false))
		return r, bar, pct
	}

	stepValue := g.sliceFloat(keyStepProgress)
	_, stepBar, stepPct := barRow("Storage", stepValue, fluent.ProgressBrand, fluent.ProgressThicknessLarge)
	g.view.stepProgress = stepBar
	g.view.stepPctText = stepPct
	g.bindSlice(stepBar, wenyi.PropProgress, keyStepProgress)
	g.bindSelector(stepPct, wenyi.PropText, g.stepPctSel)

	updateValue := g.sliceFloat(keyUpdateProgress)
	_, updateBar, updatePct := barRow("Update", updateValue, fluent.ProgressWarning, fluent.ProgressThicknessMedium)
	g.view.updateProgress = updateBar
	g.view.updatePctText = updatePct
	g.bindSlice(updateBar, wenyi.PropProgress, keyUpdateProgress)
	g.bindSelector(updatePct, wenyi.PropText, g.updatePctSel)

	barRow("Backup", 1.0, fluent.ProgressSuccess, fluent.ProgressThicknessMedium)
	barRow("Upload", 0.30, fluent.ProgressError, fluent.ProgressThicknessLarge)

	indRow := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.text(indRow, "Indeterminate", fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Width(96), fluent.Wrap(false))
	g.progressBar(indRow, 0, fluent.Indeterminate(), fluent.ProgressThicknessLarge, fluent.Grow())
	g.divider(card)

	actions := g.row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	stepBtn := g.buttonInstance(actions, "Step progress", fluent.ButtonSecondary,
		fluent.Icon(fluent.IconChevronRight),
		fluent.OnClick(func(*wenyi.Element) { g.stepProgress() }))
	g.view.stepButton = stepBtn
	verticalGroup := func(label string, value float64, tone fluent.ProgressTone) {
		col := g.column(actions, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
		g.text(col, label, fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
		g.progressBar(col, value, fluent.Vertical(), fluent.Width(4), fluent.Height(56),
			fluent.ProgressThicknessLarge, tone)
	}
	verticalGroup("40%", 0.4, fluent.ProgressBrand)
	verticalGroup("75%", 0.75, fluent.ProgressSuccess)
	g.text(actions, "Vertical bars share the 4px thickness and grow upward from the bottom edge.",
		fluent.Caption1, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildBadgeGallery(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingMNudge)
	g.cardHeader(card, "Badges & dividers")
	tones := []struct {
		text  string
		color fluent.BadgeColor
	}{
		{"Brand", fluent.BadgeBrand},
		{"Danger", fluent.BadgeDanger},
		{"Success", fluent.BadgeSuccess},
		{"Warning", fluent.BadgeWarning},
		{"Severe", fluent.BadgeSevere},
		{"Important", fluent.BadgeImportant},
		{"Informative", fluent.BadgeInformative},
	}
	for _, look := range []fluent.BadgeAppearance{fluent.BadgeFilled, fluent.BadgeTint, fluent.BadgeOutline, fluent.BadgeGhost} {
		r := g.row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
		g.text(r, string(look), fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Width(72), fluent.Wrap(false))
		for _, tone := range tones {
			g.badge(r, tone.text, tone.color, look)
		}
	}
	g.divider(card)
	g.text(card, "Dividers · default · brand · subtle · strong", fluent.Caption1, fluent.TextColor(p.Foreground3))
	g.divider(card)
	g.divider(card, fluent.DividerBrand)
	g.divider(card, fluent.DividerSubtle)
	g.divider(card, fluent.DividerStrong)
	return card
}

func (g *gallery) buildSpinnerCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Spinners")
	row := g.row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	for _, size := range []fluent.SpinnerSize{
		fluent.SpinnerExtraTiny, fluent.SpinnerTiny, fluent.SpinnerExtraSmall,
		fluent.SpinnerSmall, fluent.SpinnerMedium, fluent.SpinnerLarge, fluent.SpinnerExtraLarge,
	} {
		g.spinner(row, size)
	}
	r2 := g.row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	chip := wenyi.NewRow(r2, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Width(44).Height(44).
		Background(p.BrandBackground).
		Radius(fluent.RadiusLarge).
		FlexShrink(0))
	g.spinner(chip, fluent.SpinnerMedium, fluent.Inverted(), fluent.OnSurface(p.BrandBackground))
	g.text(r2, "Inverted spinner on a brand surface", fluent.Body1, fluent.TextColor(p.Foreground2))
	g.text(card, "Spinner sizes 16 / 20 / 24 / 28 / 32 / 36 / 40px with brand stroke arcs. Call Tick(dt) to advance rotation.",
		fluent.Caption1, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildInfoBarsCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingMNudge)
	g.cardHeader(card, "Info bars")
	g.infoBar(card, "Heads up", "A new Fluent 2 kit version is available to install.",
		fluent.InfoBarInfo, fluent.Dismissible(),
		fluent.OnDismiss(func(*wenyi.Element) { g.setStatus("Info bar dismissed") }))
	g.infoBar(card, "Saved", "Your workspace changes were saved successfully.",
		fluent.InfoBarSuccess, fluent.Dismissible())
	g.infoBar(card, "Storage almost full", "Only 200 MB remains on this device.",
		fluent.InfoBarWarning, fluent.Dismissible())
	g.infoBar(card, "Deployment failed", "Build 42 exited with an error. Review the logs and retry.",
		fluent.InfoBarDanger, fluent.Dismissible())
	return card
}

// ---- Dialog -----------------------------------------------------------------

func (g *gallery) onDialogNameChanged(value string) {
	cur, err := g.store.Get(g.slice, keyDialogName)
	if err != nil || cur.String == value {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogName, wenyi.StringValue(value))
	})
}

func (g *gallery) onDialogPinChanged(value bool) {
	cur, err := g.store.Get(g.slice, keyDialogPin)
	if err != nil || cur.Bool == value {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogPin, wenyi.BoolValue(value))
	})
}

func (g *gallery) onDialogNotifyChanged(value bool) {
	cur, err := g.store.Get(g.slice, keyDialogNotify)
	if err != nil || cur.Bool == value {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogNotify, wenyi.BoolValue(value))
	})
}

func (g *gallery) buildDialog(parent *wenyi.Element) {
	inst, err := g.rtc.Dialog(parent, 0, "Create a new item",
		"Add this Fluent 2 component to your workspace. You can change the details at any time.",
		fluent.ConfirmLabel("Create"),
		fluent.CancelLabel("Cancel"),
		fluent.DialogBody(func(body *wenyi.Element) {
			g.field(body, "Item name", func(slot *wenyi.Element) {
				input := g.textBoxInstance(slot, g.sliceString(keyDialogName),
					fluent.Placeholder("Item name"),
					fluent.OnTextChange(g.onDialogNameChanged),
				)
				g.view.dialogInput = input
				g.bindSlice(input, wenyi.PropText, keyDialogName)
			})
			row := g.row(body, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			pin := g.checkboxInstance(row, "Pin to sidebar", g.sliceBool(keyDialogPin),
				fluent.OnChange(g.onDialogPinChanged))
			g.view.dialogPin = pin
			g.bindSlice(pin, wenyi.PropChecked, keyDialogPin)
			notify := g.switchInstance(row, "Notify team", g.sliceBool(keyDialogNotify),
				fluent.SizeSmall,
				fluent.OnChange(g.onDialogNotifyChanged))
			g.view.dialogNotify = notify
			g.bindSlice(notify, wenyi.PropChecked, keyDialogNotify)
		}),
		fluent.OnConfirm(func(*wenyi.Element) { g.confirmCreate() }),
		fluent.OnCancel(func(*wenyi.Element) { g.cancelDialog() }),
	)
	id := g.add(inst, err)
	g.view.dialog = id
	if id == 0 {
		return
	}
	g.bindSlice(id, wenyi.PropOpen, keyDialogOpen)
	if root, ok := g.rtc.Root(id); ok && root.Valid() {
		const (
			eventClosed         = uint32(0x0107)
			eventClassLifecycle = uint32(13)
		)
		_, _ = root.Subscribe(wenyi.EventClassMask(eventClassLifecycle), eventClosed, func(wenyi.Event) {
			g.onDialogNativeClosed()
		})
	}
}
