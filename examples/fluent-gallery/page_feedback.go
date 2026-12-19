// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"

	"github.com/dingtongbin/go-wenyi"
	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

// ---- Progress & spinners ---------------------------------------------------

func (g *gallery) buildProgressPage(parent *wenyi.Element) {
	p := g.kit.Palette()
	determinate := tileSpec{
		ID: "progress.determinate", Title: progressDeterminateTitle, Purpose: progressDeterminatePurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			rows := []struct {
				value     float64
				tone      fluent.ProgressTone
				thickness fluent.ProgressThickness
			}{
				{0.62, fluent.ProgressBrand, fluent.ProgressThicknessLarge},
				{1.0, fluent.ProgressSuccess, fluent.ProgressThicknessMedium},
				{0.45, fluent.ProgressWarning, fluent.ProgressThicknessMedium},
				{0.30, fluent.ProgressError, fluent.ProgressThicknessLarge},
			}
			for _, item := range rows {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, progressLabel(item.tone), 92)
				g.progressBar(row, item.value, item.tone, item.thickness, fluent.Grow())
				g.text(row, fmt.Sprintf("%d%%", int(math.Round(item.value*100))),
					fluent.Caption1Strong, fluent.TextColor(p.Foreground3),
					fluent.Width(44), fluent.Wrap(false), fluent.Align(wenyi.TextAlignRight))
			}
		},
	}

	stepped := tileSpec{
		ID: "progress.stepped", Title: progressSteppedTitle, Purpose: progressSteppedPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.rowLabel(row, progressStepLabel, 72)
			bar := g.progressBarInstance(row, g.sliceFloat(keyStepProgress),
				fluent.ProgressBrand, fluent.ProgressThicknessLarge, fluent.Grow())
			g.view.stepProgress = bar
			g.bindSlice(bar, wenyi.PropProgress, keyStepProgress)
			pct := g.textInstance(row, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyStepProgress)*100))),
				fluent.Caption1Strong, fluent.TextColor(p.Foreground3),
				fluent.Width(40), fluent.Wrap(false), fluent.Align(wenyi.TextAlignRight))
			g.view.stepPctText = pct
			g.bindSelector(pct, wenyi.PropText, g.stepPctSel)

			actions := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			btn := g.buttonInstance(actions, progressStepButton, fluent.ButtonSecondary,
				fluent.Icon(fluent.IconChevronRight),
				fluent.OnClick(func(*wenyi.Element) { g.stepProgress() }))
			g.view.stepButton = btn
		},
	}

	indeterminate := tileSpec{
		ID: "progress.indeterminate", Title: progressIndeterminateTitle, Purpose: progressIndeterminatePurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.rowLabel(row, progressIndeterminateLabel, 92)
			g.progressBar(row, 0, fluent.Indeterminate(), fluent.ProgressThicknessLarge, fluent.Grow())

			verticals := g.row(demo, fluent.Gap(fluent.SpacingXL), fluent.AlignItems(wenyi.AlignCenter))
			for _, item := range []struct {
				label string
				value float64
				tone  fluent.ProgressTone
			}{
				{"40%", 0.4, fluent.ProgressBrand},
				{"75%", 0.75, fluent.ProgressSuccess},
			} {
				col := g.column(verticals, fluent.Gap(4), fluent.AlignItems(wenyi.AlignCenter))
				g.text(col, item.label, fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
				g.progressBar(col, item.value, fluent.Vertical(), fluent.Width(4), fluent.Height(56),
					fluent.ProgressThicknessLarge, item.tone)
			}
			g.caption(demo, progressVerticalCaption)
		},
	}

	spinners := tileSpec{
		ID: "progress.spinners", Title: progressSpinnerTitle, Purpose: progressSpinnerPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			row := g.newRawRow(demo, wenyi.NewStyle().
				Display(wenyi.DisplayRow).AlignItems(wenyi.AlignEnd).
				WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingM))
			ladder := []struct {
				size  float32
				label string
			}{
				{16, "16"}, {20, "20"}, {24, "24"}, {28, "28"},
				{32, "32"}, {36, "36"}, {40, "40"}, {44, "44"},
			}
			for _, item := range ladder {
				cell := g.newRawColumn(row, wenyi.NewStyle().
					Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignCenter).
					Gap(4).FlexShrink(0))
				g.spinner(cell, fluent.SpinnerSize(item.size))
				g.text(cell, item.label, fluent.Caption2, fluent.TextColor(p.Foreground3),
					fluent.Wrap(false), fluent.Align(wenyi.TextAlignCenter))
			}

			invRow := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			chip := g.newRawColumn(invRow, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
				Width(44).Height(44).Background(p.BrandBackground).
				Radius(fluent.RadiusLarge).FlexShrink(0))
			g.spinner(chip, fluent.SpinnerMedium, fluent.Inverted(), fluent.OnSurface(p.BrandBackground))
			g.bodyMuted(invRow, progressInvertedCaption)
			g.caption(demo, progressSpinnerCaption)
		},
	}

	g.tileWide(parent, determinate)
	g.tileFlow(parent, 2, stepped, indeterminate)
	g.tileWide(parent, spinners)
}

// ---- Badges & dividers -----------------------------------------------------

func (g *gallery) buildBadgesPage(parent *wenyi.Element) {
	p := g.kit.Palette()
	matrix := tileSpec{
		ID: "badges.matrix", Title: badgesMatrixTitle, Purpose: badgesMatrixPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			for _, app := range badgeAppearanceRows {
				group := g.column(demo, fluent.Gap(6))
				g.caption(group, app.Label)
				row := g.row(group, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
				for _, col := range badgeColorColumns {
					g.badge(row, col.Label, col.Color, app.Appearance)
				}
			}
		},
	}
	details := tileSpec{
		ID: "badges.details", Title: badgesDetailsTitle, Purpose: badgesDetailsPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.captionStrong(demo, badgesSizesLabel)
			row := g.row(demo, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
			for _, item := range []struct {
				label string
				size  fluent.Size
			}{
				{"Small", fluent.SizeSmall},
				{"Medium", fluent.SizeMedium},
				{"Large", fluent.SizeLarge},
				{"XL", fluent.SizeExtraLarge},
			} {
				g.badge(row, item.label, item.size, fluent.BadgeBrand, fluent.BadgeTint)
			}

			g.captionStrong(demo, badgesShapesLabel)
			shapeRow := g.row(demo, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
			g.badge(shapeRow, "Circular", fluent.BadgeBrand, fluent.BadgeTint)
			g.badge(shapeRow, "Rounded", fluent.BadgeBrand, fluent.BadgeTint, fluent.BadgeRounded)
			g.badge(shapeRow, "Square", fluent.BadgeBrand, fluent.BadgeTint, fluent.BadgeSquare)

			g.captionStrong(demo, badgesIconsLabel)
			iconRow := g.row(demo, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
			g.badge(iconRow, badgesSynced, fluent.BadgeSuccess, fluent.BadgeTint, fluent.Icon(fluent.IconCheckmark))
			g.badge(iconRow, badgesPending, fluent.BadgeWarning, fluent.BadgeTint, fluent.Icon(fluent.IconWarning))
			g.badge(iconRow, "Info", fluent.BadgeInformative, fluent.BadgeOutline, fluent.Icon(fluent.IconInfo))
		},
	}
	dividers := tileSpec{
		ID: "badges.dividers", Title: dividersTitle, Purpose: dividersPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			for _, rowDef := range dividerRows {
				row := g.newRawRow(demo, wenyi.NewStyle().
					Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
					WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingM))
				g.rowLabel(row, rowDef.Label, 64)
				line := g.newRawColumn(row, wenyi.NewStyle().
					Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
					FlexGrow(1).FlexShrink(1).FlexBasis(0).Gap(0))
				opts := []fluent.DividerOption{rowDef.Appearance}
				if rowDef.Inset {
					opts = append(opts, fluent.Inset())
				}
				g.divider(line, opts...)
			}
			vert := g.newRawRow(demo, wenyi.NewStyle().
				Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
				WidthPercent(100).Height(36).FlexShrink(0).Gap(fluent.SpacingM))
			g.text(vert, dividersVerticalA, fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Wrap(false))
			g.divider(vert, fluent.Vertical())
			g.text(vert, dividersVerticalB, fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Wrap(false))
			g.caption(demo, dividersCaption)
		},
	}
	g.tileWide(parent, matrix)
	g.tileFlow(parent, 2, details, dividers)
}

// ---- InfoBars --------------------------------------------------------------

func (g *gallery) buildInfoBarsPage(parent *wenyi.Element) {
	tones := tileSpec{
		ID: "infobars.tones", Title: infoBarsTonesTitle, Purpose: infoBarsTonesPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			dismiss := func(*wenyi.Element) { g.setStatus(statusInfoDismiss) }
			g.infoBar(demo, infoBarHeadsUpTitle, infoBarHeadsUpMessage,
				fluent.InfoBarInfo, fluent.Dismissible(), fluent.OnDismiss(dismiss))
			g.infoBar(demo, infoBarSavedTitle, infoBarSavedMessage,
				fluent.InfoBarSuccess, fluent.Dismissible(), fluent.OnDismiss(dismiss))
			g.infoBar(demo, infoBarWarningTitle, infoBarWarningMessage,
				fluent.InfoBarWarning, fluent.Dismissible(), fluent.OnDismiss(dismiss))
			g.infoBar(demo, infoBarDangerTitle, infoBarDangerMessage,
				fluent.InfoBarDanger, fluent.Dismissible(), fluent.OnDismiss(dismiss))
		},
	}
	wrapping := tileSpec{
		ID: "infobars.wrapping", Title: infoBarsWrapTitle, Purpose: infoBarsWrapPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.infoBar(demo, infoBarWrapTitle, infoBarWrapMessage,
				fluent.InfoBarWarning, fluent.Dismissible(),
				fluent.OnDismiss(func(*wenyi.Element) { g.setStatus(statusInfoDismiss) }))
		},
	}
	persistent := tileSpec{
		ID: "infobars.persistent", Title: infoBarsPersistTitle, Purpose: infoBarsPersistPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.infoBar(demo, infoBarPersistOkTitle, infoBarPersistOkBody, fluent.InfoBarSuccess)
			g.infoBar(demo, infoBarPersistInfoTitle, infoBarPersistInfoBody, fluent.InfoBarInfo)
		},
	}
	g.tileWide(parent, tones)
	g.tileFlow(parent, 2, wrapping, persistent)
}

// ---- Tabs & collections ----------------------------------------------------

func (g *gallery) buildCollectionsPage(parent *wenyi.Element) {
	tabsTile := tileSpec{
		ID: "collections.tabs", Title: collectionsTabsTitle, Purpose: collectionsTabsPurpose,
		Build: g.buildTabsDemo,
	}
	keyedTile := tileSpec{
		ID: "collections.keyed", Title: collectionsKeyedTitle, Purpose: collectionsKeyedPurpose,
		Build: g.buildKeyedCollection,
	}
	g.tileWide(parent, tabsTile)
	g.tileWide(parent, keyedTile)
}

func (g *gallery) buildTabsDemo(demo *wenyi.Element, _ float32) {
	items := []fluent.TabItem{
		{
			Label: tabPreview, Icon: fluent.IconPreview,
			Content: g.tabPanel(func(panel *wenyi.Element) {
				p := g.kit.Palette()
				col := g.column(panel, fluent.Gap(4))
				g.caption(col, tabOwnerLabel)
				owner := g.textInstance(col, g.sliceString(keyName),
					fluent.Body1Strong, fluent.TextColor(p.Foreground1))
				g.view.tabOwnerText = owner
				g.bindSlice(owner, wenyi.PropText, keyName)
				g.caption(col, tabPreviewHint)
			}),
		},
		{
			Label: tabDetails, Icon: fluent.IconDocument,
			Content: g.tabPanel(func(panel *wenyi.Element) {
				p := g.kit.Palette()
				col := g.column(panel, fluent.Gap(4))
				g.caption(col, tabDetailsLabel)
				quota := g.textInstance(col, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyQuota)))),
					fluent.Body1Strong, fluent.TextColor(p.Foreground1))
				g.bindSelector(quota, wenyi.PropText, g.quotaPctSel)
				g.caption(col, tabDetailsHint)
			}),
		},
		{
			Label: tabActivity, Icon: fluent.IconClock,
			Content: g.tabPanel(func(panel *wenyi.Element) {
				p := g.kit.Palette()
				col := g.column(panel, fluent.Gap(4))
				g.caption(col, tabActivityLabel)
				count := g.textInstance(col, itemCountLabel(int(g.sliceInt(keyTagCount))),
					fluent.Body1Strong, fluent.TextColor(p.Foreground1))
				g.bindSelector(count, wenyi.PropText, g.tagCountSel)
				g.infoBar(panel, tabLifecycleTitle, tabLifecycleMessage, fluent.InfoBarInfo)
			}),
		},
	}
	selected := int(g.sliceInt(keyTabIndex))
	if selected < 0 || selected >= len(items) {
		selected = 0
	}
	g.noteComponent(fluent.RuntimeTabs)
	inst, err := g.rtc.Tabs(demo, 0, items,
		fluent.SelectTab(selected),
		fluent.OnTabSelect(g.onTabSelected),
	)
	g.view.tabs = g.add(inst, err)
}

func (g *gallery) buildKeyedCollection(demo *wenyi.Element, _ float32) {
	p := g.kit.Palette()
	header := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	count := g.textInstance(header, itemCountLabel(int(g.sliceInt(keyTagCount))),
		fluent.Caption1Strong, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	g.view.tagCountText = count
	g.bindSelector(count, wenyi.PropText, g.tagCountSel)
	g.row(header, fluent.Grow())
	add := g.buttonInstance(header, collectionAddItem,
		fluent.ButtonSecondary, fluent.Icon(fluent.IconAdd), fluent.SizeSmall,
		fluent.OnClick(func(*wenyi.Element) { g.openDialog() }))
	g.view.addItemButton = add

	rowInst, _ := g.rowInstance(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.view.tagsRow = rowInst
	g.reconcileTags()
	g.caption(demo, collectionResetNote)
}

// ---- Overlays: ContentDialog & tooltips -----------------------------------

func (g *gallery) buildOverlaysPage(parent *wenyi.Element) {
	dialogTile := tileSpec{
		ID: "overlays.dialog", Title: overlaysDialogTitle, Purpose: overlaysDialogPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			p := g.kit.Palette()
			stateRow := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.rowLabel(stateRow, overlaysDialogState, 96)
			initial := dialogStateClosed
			if g.sliceBool(keyDialogOpen) {
				initial = dialogStateOpen
			}
			stateText := g.textInstance(stateRow, initial, fluent.Body1Strong,
				fluent.TextColor(p.Foreground1), fluent.Wrap(false))
			g.view.dialogStateText = stateText
			g.bindSelector(stateText, wenyi.PropText, g.dialogStateSel)

			openRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			open := g.buttonInstance(openRow, overlaysOpenDialog,
				fluent.ButtonPrimary, fluent.Icon(fluent.IconOpenPane),
				fluent.OnClick(func(*wenyi.Element) { g.openDialog() }))
			g.view.openDialogBtn = open
			g.caption(demo, overlaysDialogHint)
		},
	}
	tooltipTile := tileSpec{
		ID: "overlays.tooltips", Title: overlaysTooltipTitle, Purpose: overlaysTooltipPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			add := func(parent *wenyi.Element, label string, appearance fluent.ButtonAppearance, tip string, tipOpts ...fluent.TooltipOption) {
				btn := g.buttonInstance(parent, label, appearance)
				opts := []fluent.TooltipOption{fluent.Anchor(g.rootOf(btn))}
				opts = append(opts, tipOpts...)
				tipInst := g.tooltipInstance(g.view.root, tip, opts...)
				if g.view.tooltipSample == 0 {
					g.view.tooltipSample = tipInst
				}
			}
			row1 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			add(row1, overlaysTooltipDefault, fluent.ButtonSecondary, overlaysTooltipDefaultText)
			add(row1, overlaysTooltipDelayed, fluent.ButtonOutline, overlaysTooltipDelayedText, fluent.TooltipDelay(400))
			row2 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			add(row2, overlaysTooltipInverted, fluent.ButtonSecondary, overlaysTooltipInvertedText, fluent.Inverted())
			g.caption(demo, overlaysTooltipHint)
		},
	}
	g.tileFlow(parent, 2, dialogTile, tooltipTile)
}
