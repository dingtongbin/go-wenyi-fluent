// SPDX-License-Identifier: Apache-2.0

package main

import (
	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	appBarHeight     float32 = 48
	sidebarWidth     float32 = 240
	contentPadH      float32 = 32
	contentPadTop    float32 = 24
	contentPadBottom float32 = 44
	sectionGap       float32 = 20
	gridGap          float32 = 16
	tilePadding      float32 = 16
	tileHeaderGap    float32 = 4
	tileDemoGap      float32 = 10

	navScrollName  = "gallery.nav.scroll"
	mainScrollName = "gallery.content.scroll"
)

func (g *gallery) newRawColumn(parent *wenyi.Element, style wenyi.Style) *wenyi.Element {
	el := wenyi.NewColumn(parent, style)
	if el.Err() != nil {
		g.record(el.Err())
	}
	return el
}

func (g *gallery) newRawRow(parent *wenyi.Element, style wenyi.Style) *wenyi.Element {
	el := wenyi.NewRow(parent, style)
	if el.Err() != nil {
		g.record(el.Err())
	}
	return el
}

func (g *gallery) initialStatusText() string {
	if status := g.sliceString(keyStatus); status != "" {
		return status
	}
	return g.loc.T("status.ready", nil)
}

// ---- Shell: app bar, navigation pane and scrollable content ----------------

func (g *gallery) buildShell(root *wenyi.Element, section int) {
	p := g.kit.Palette()
	g.buildAppBar(root)

	body := g.newRawRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexGrow(1).FlexShrink(1).FlexBasis(0).
		Gap(0).Background(p.Background2))
	if body.Valid() {
		_ = body.SetDebugName("gallery.body")
	}

	g.buildSidebar(body, section)

	contentHost := g.newRawColumn(body, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		FlexGrow(1).FlexShrink(1).FlexBasis(0).Gap(0).
		Overflow(wenyi.OverflowHidden))
	if contentHost.Valid() {
		_ = contentHost.SetDebugName("gallery.content.host")
	}
	scroll := wenyi.NewScrollArea(contentHost, 0, true, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		FlexGrow(1).FlexShrink(1).FlexBasis(0).Gap(0).
		Overflow(wenyi.OverflowHidden))
	if scroll.Err() != nil {
		g.record(scroll.Err())
	}
	if scroll.Valid() {
		_ = scroll.SetDebugName(mainScrollName)
	}
	if err := g.kit.ApplyScrollbarStyle(scroll); err != nil {
		g.record(err)
	}
	g.view.scrollArea = scroll

	content := g.newRawColumn(scroll, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexShrink(0).
		PaddingTRBL(contentPadTop, contentPadH, contentPadBottom, contentPadH).
		Gap(sectionGap))
	if content.Valid() {
		_ = content.SetDebugName("gallery.content")
	}
	g.view.content = content
	g.buildContent(content, section)
}

func (g *gallery) buildAppBar(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	bar := g.newRawRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
		WidthPercent(100).Height(appBarHeight).FlexShrink(0).
		PaddingTRBL(0, fluent.SpacingL, 0, fluent.SpacingL).
		Gap(fluent.SpacingM).
		Background(p.Background1).
		BorderWidthTRBL(0, 0, fluent.StrokeThin, 0).
		BorderColor(p.Stroke2))
	if bar.Valid() {
		_ = bar.SetDebugName("gallery.appbar")
	}

	width := g.activeWidth
	if width <= 0 {
		width = g.layoutWidth()
	}
	narrow := width < 1000

	brand := g.row(bar, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	logo := g.newRawColumn(brand, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(28).Height(28).Background(p.BrandBackground).Radius(fluent.RadiusLarge).FlexShrink(0))
	g.text(logo, g.loc.appBrandGlyph(), fluent.Body1Strong, fluent.TextColor(p.ForegroundOnBrand), fluent.Wrap(false))
	g.text(brand, g.loc.appBrandTitle(), fluent.Subtitle2, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	g.badge(brand, g.loc.appBrandBadge(), fluent.SizeSmall, fluent.BadgeBrand, fluent.BadgeTint)
	if !narrow {
		g.text(brand, g.loc.appBrandTag(), fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	}

	g.row(bar, fluent.Grow())

	statusWidth := float32(180)
	if narrow {
		// Keep the shell actions readable in narrow windows: the brand tag
		// yields first and the status column tightens without clipping.
		statusWidth = 150
	}
	status := g.textInstance(bar, g.initialStatusText(),
		fluent.Caption1, fluent.TextColor(p.Foreground3),
		fluent.Width(statusWidth), fluent.Wrap(false), fluent.Align(wenyi.TextAlignRight))
	g.view.statusText = status
	g.bindSelector(status, wenyi.PropText, g.statusSel)

	// WinUI 3 CommandBar-like hierarchy: one accent action (New item) and
	// quiet subtle actions for the secondary commands, separated from the
	// status area by a 1px hairline.
	g.newRawColumn(bar, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).Width(fluent.StrokeThin).Height(20).
		Background(p.Stroke2).FlexShrink(0))
	reset := g.buttonInstance(bar, g.loc.actionReset(),
		fluent.ButtonSubtle,
		fluent.Icon(fluent.IconRefresh),
		fluent.OnClick(func(*wenyi.Element) { g.resetAll() }),
	)
	g.view.resetButton = reset
	newItem := g.buttonInstance(bar, g.loc.actionNewItem(),
		fluent.ButtonPrimary,
		fluent.Icon(fluent.IconAdd),
		fluent.OnClick(func(*wenyi.Element) { g.openDialog() }),
	)
	g.view.newItemButton = newItem
	palette := g.buttonInstance(bar, g.loc.paletteActionLabel(g.dark),
		fluent.ButtonSubtle,
		fluent.Icon(fluent.IconContrast),
		fluent.OnClick(func(*wenyi.Element) { g.togglePalette() }),
	)
	g.view.paletteButton = palette
	language := g.buttonInstance(bar, g.loc.languageToggleLabel(),
		fluent.ButtonSubtle,
		fluent.Icon(fluent.IconGlobe),
		fluent.OnClick(func(*wenyi.Element) { g.toggleLanguage() }),
	)
	g.view.languageButton = language

	g.tooltip(g.view.root, g.loc.tooltipReset(), fluent.Anchor(g.rootOf(reset)))
	g.tooltip(g.view.root, g.loc.tooltipNewItem(), fluent.Anchor(g.rootOf(newItem)))
	g.tooltip(g.view.root, g.loc.tooltipPalette(), fluent.Anchor(g.rootOf(palette)))
	g.view.languageTip = g.tooltipInstance(g.view.root, g.loc.tooltipLanguage(), fluent.Anchor(g.rootOf(language)))
	return bar
}

func (g *gallery) buildSidebar(parent *wenyi.Element, section int) *wenyi.Element {
	p := g.kit.Palette()
	// The pane uses the same chrome surface as the app bar so navigation and
	// command surfaces read as one shell; content sits on Background2.
	pane := g.newRawColumn(parent, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(sidebarWidth).FlexShrink(0).Gap(0).
		Background(p.Background1).
		BorderWidthTRBL(0, fluent.StrokeThin, 0, 0).
		BorderColor(p.Stroke2))
	if pane.Valid() {
		_ = pane.SetDebugName("gallery.sidebar")
	}
	scroll := wenyi.NewScrollArea(pane, 0, true, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		FlexGrow(1).FlexShrink(1).FlexBasis(0).Gap(0).
		Overflow(wenyi.OverflowHidden))
	if scroll.Err() != nil {
		g.record(scroll.Err())
	}
	if scroll.Valid() {
		_ = scroll.SetDebugName(navScrollName)
	}
	if err := g.kit.ApplyScrollbarStyle(scroll); err != nil {
		g.record(err)
	}
	g.view.navScroll = scroll

	nav := g.newRawColumn(scroll, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexShrink(0).
		PaddingTRBL(10, 6, 16, 6).Gap(12))

	var groupCol *wenyi.Element
	for i := range sectionCatalog {
		if i == 0 || sectionCatalog[i].GroupKey != sectionCatalog[i-1].GroupKey {
			groupCol = g.newRawColumn(nav, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
				WidthPercent(100).FlexShrink(0).Gap(2))
			header := g.newRawColumn(groupCol, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
				PaddingTRBL(8, 0, 2, 12).FlexShrink(0))
			g.text(header, g.loc.sectionGroup(i), fluent.Caption1Strong, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
		}
		g.navItem(groupCol, sectionCatalog[i], i, i == section)
	}
	return pane
}

func (g *gallery) navItem(parent *wenyi.Element, meta sectionCopy, index int, selected bool) *wenyi.Element {
	p := g.kit.Palette()
	// WinUI 3 NavigationView item: one full-width 36px row with a selected
	// neutral fill, a 3px accent pill inside the leading edge and left-aligned
	// icon/label content. Unselected items remain transparent (not outlined
	// buttons); hover/pressed fills come from the shared ButtonSubtle recipe.
	rowFill := wenyi.RGBA(0, 0, 0, 0)
	indicatorColor := wenyi.RGBA(0, 0, 0, 0)
	if selected {
		rowFill = p.SubtleBackgroundSelected
		indicatorColor = p.CompoundBrandBackground
	}
	row := g.newRawRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		WidthPercent(100).Height(36).Gap(0).FlexShrink(0).
		Radius(fluent.RadiusMedium).Background(rowFill))
	if row.Valid() {
		_ = row.SetDebugName("nav.item." + meta.ID)
	}
	indicator := g.newRawColumn(row, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(3).Height(16).Radius(1.5).Background(indicatorColor).FlexShrink(0))
	if indicator.Valid() {
		_ = indicator.SetDebugName("nav.indicator." + meta.ID)
	}
	idx := index
	btn := g.buttonInstance(row, g.loc.sectionNav(index), fluent.ButtonSubtle,
		fluent.Icon(meta.Icon),
		fluent.AlignStart(),
		fluent.Grow(),
		fluent.Height(36),
		fluent.OnClick(func(*wenyi.Element) { g.requestSection(idx) }),
	)
	g.view.navButtons[idx] = btn
	root := g.rootOf(btn)
	if root.Valid() {
		_ = root.SetDebugName("nav." + meta.ID)
	}
	return row
}

// ---- Content grid, page header and example tile template ------------------

func (g *gallery) fillRow(parent *wenyi.Element) *wenyi.Element {
	return g.newRawRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexShrink(0).Gap(gridGap))
}

func (g *gallery) gridCell(parent *wenyi.Element, width float32) *wenyi.Element {
	return g.newRawColumn(parent, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(width).FlexShrink(0).Gap(gridGap))
}

func (g *gallery) stackCell(parent *wenyi.Element) *wenyi.Element {
	return g.newRawColumn(parent, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(g.contentWidth).FlexShrink(0).Gap(gridGap))
}

func (g *gallery) buildPageHeader(parent *wenyi.Element, section int) {
	p := g.kit.Palette()
	head := g.newRawColumn(parent, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexShrink(0).Gap(4))
	if head.Valid() {
		_ = head.SetDebugName("page.header")
	}
	g.text(head, g.loc.sectionEyebrow(section), fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
	g.text(head, g.loc.sectionTitle(section), fluent.Title2, fluent.TextColor(p.Foreground1))
	g.text(head, g.loc.sectionDescription(section), fluent.Body1, fluent.TextColor(p.Foreground2))
}

func (g *gallery) buildContent(parent *wenyi.Element, section int) {
	if section < 0 || section >= len(sectionCatalog) {
		section = 0
	}
	meta := sectionCatalog[section]
	g.buildPageHeader(parent, section)
	switch meta.ID {
	case sectionOverview:
		g.buildOverviewPage(parent)
	case sectionFoundations:
		g.buildFoundationsPage(parent)
	case sectionButtons:
		g.buildButtonsPage(parent)
	case sectionInputs:
		g.buildInputsPage(parent)
	case sectionSelection:
		g.buildSelectionPage(parent)
	case sectionSliders:
		g.buildSlidersPage(parent)
	case sectionProgress:
		g.buildProgressPage(parent)
	case sectionBadges:
		g.buildBadgesPage(parent)
	case sectionInfoBars:
		g.buildInfoBarsPage(parent)
	case sectionCollections:
		g.buildCollectionsPage(parent)
	case sectionCatalogPage:
		g.buildCatalogPage(parent)
	case sectionOverlays:
		g.buildOverlaysPage(parent)
	case sectionForm:
		g.buildFormPage(parent)
	case sectionStatus:
		g.buildStatusPage(parent)
	case sectionData:
		g.buildDataPage(parent)
	case sectionNavigation:
		g.buildNavigationPage(parent)
	case sectionPickers:
		g.buildPickersPage(parent)
	case sectionFeedback:
		g.buildFeedbackPage(parent)
	case sectionEngine:
		g.buildEnginePage(parent)
	}
}

type tileSpec struct {
	ID      string
	Title   string
	Purpose string
	Build   func(demo *wenyi.Element, width float32)
}

// tileCard is the single example template: Fluent Card, Subtitle2 title,
// Body1 purpose and a controlled demo column. Every example on every page
// uses this structure. width is the card's outer width inside its grid cell;
// the demo builder receives the exact content width for nested grids.
func (g *gallery) tileCard(parent *wenyi.Element, spec tileSpec, width float32) *wenyi.Element {
	p := g.kit.Palette()
	// Windows 11 Settings-style flat card: Background1 surface, 8px overlay
	// radius, 1px WinUI CardStrokeColorDefaultSolid hairline and no resting
	// shadow (elevation is reserved for floating surfaces and the elevation
	// samples on Foundations).
	_, card := g.cardInstance(parent,
		fluent.CardFilled,
		fluent.SizeLarge,
		fluent.Grow(),
		fluent.Padding(tilePadding),
		fluent.Gap(fluent.SpacingM),
		fluent.Radius(fluent.RadiusXLarge),
		fluent.Border(fluent.StrokeThin, p.WinUI().CardStrokeSolid),
		fluent.Elevation(0),
	)
	if card.Valid() && spec.ID != "" {
		_ = card.SetDebugName("tile." + spec.ID)
	}
	head := g.column(card, fluent.Gap(tileHeaderGap))
	if spec.Title != "" {
		g.text(head, spec.Title, fluent.Subtitle2, fluent.TextColor(p.Foreground1))
	}
	if spec.Purpose != "" {
		g.text(head, spec.Purpose, fluent.Body1, fluent.TextColor(p.Foreground2))
	}
	demo := g.newRawColumn(card, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexShrink(0).Gap(tileDemoGap))
	if demo.Valid() && spec.ID != "" {
		_ = demo.SetDebugName("tile." + spec.ID + ".demo")
	}
	if spec.Build != nil {
		inner := width - 2*tilePadding - 2*fluent.StrokeThin
		if inner < 80 {
			inner = 80
		}
		spec.Build(demo, inner)
	}
	return card
}

// tileFlow lays examples out in equal-width responsive rows. Rows always use
// the same gutter; an incomplete trailing row keeps its column width.
func (g *gallery) tileFlow(parent *wenyi.Element, preferredCols int, specs ...tileSpec) {
	cols := g.activeCols
	if cols < 1 {
		cols = 1
	}
	if preferredCols > 0 && preferredCols < cols {
		cols = preferredCols
	}
	rowWidth := g.contentWidth
	cellWidth := float32(0)
	if cols > 1 {
		cellWidth = (rowWidth - gridGap*float32(cols-1)) / float32(cols)
	} else {
		cellWidth = rowWidth
	}
	for i := 0; i < len(specs); i += cols {
		row := g.fillRow(parent)
		for j := 0; j < cols; j++ {
			cell := g.gridCell(row, cellWidth)
			if i+j < len(specs) {
				g.tileCard(cell, specs[i+j], cellWidth)
			}
		}
	}
}

func (g *gallery) tileWide(parent *wenyi.Element, spec tileSpec) {
	g.tileFlow(parent, 1, spec)
}

// weightedRow builds an unequal column split (for example a 2:1 pattern with
// the form on the left and stacked preview tiles on the right). Below the
// two-column breakpoint each cell stacks vertically at full width.
func (g *gallery) weightedRow(parent *wenyi.Element, weights []float32, fills ...func(cell *wenyi.Element, width float32)) {
	if len(fills) == 0 {
		return
	}
	if g.activeCols == 1 || len(fills) == 1 {
		for _, fill := range fills {
			cell := g.stackCell(parent)
			fill(cell, g.contentWidth)
		}
		return
	}
	totalWeight := float32(0)
	for i := range fills {
		weight := float32(1)
		if i < len(weights) && weights[i] > 0 {
			weight = weights[i]
		}
		totalWeight += weight
	}
	available := g.contentWidth - gridGap*float32(len(fills)-1)
	if available < 100 {
		available = 100
	}
	row := g.fillRow(parent)
	for i, fill := range fills {
		weight := float32(1)
		if i < len(weights) && weights[i] > 0 {
			weight = weights[i]
		}
		cellWidth := available * weight / totalWeight
		cell := g.gridCell(row, cellWidth)
		fill(cell, cellWidth)
	}
}

// ---- Small text helpers shared by page builders ---------------------------

func (g *gallery) caption(parent *wenyi.Element, text string) *wenyi.Element {
	return g.text(parent, text, fluent.Caption1, fluent.TextColor(g.kit.Palette().Foreground3))
}

func (g *gallery) captionStrong(parent *wenyi.Element, text string) *wenyi.Element {
	return g.text(parent, text, fluent.Caption1Strong, fluent.TextColor(g.kit.Palette().Foreground2))
}

func (g *gallery) bodyMuted(parent *wenyi.Element, text string) *wenyi.Element {
	return g.text(parent, text, fluent.Body1, fluent.TextColor(g.kit.Palette().Foreground2))
}

func (g *gallery) rowLabel(parent *wenyi.Element, text string, width float32) *wenyi.Element {
	return g.text(parent, text, fluent.Caption1, fluent.TextColor(g.kit.Palette().Foreground2),
		fluent.Width(width), fluent.Wrap(false))
}
