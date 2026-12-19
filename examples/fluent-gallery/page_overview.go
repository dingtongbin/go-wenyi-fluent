// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"

	"github.com/dingtongbin/go-wenyi"
	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

func (g *gallery) buildOverviewPage(parent *wenyi.Element) {
	g.buildOverviewEntries(parent)

	principles := tileSpec{
		ID:      "overview.principles",
		Title:   overviewPrinciplesTitle,
		Purpose: overviewPrinciplesPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			p := g.kit.Palette()
			blocks := []struct{ title, body string }{
				{principleTokensTitle, principleTokensBody},
				{principleControlsTitle, principleControlsBody},
				{principleRuntimeTitle, principleRuntimeBody},
			}
			for _, block := range blocks {
				col := g.column(demo, fluent.Gap(2))
				g.text(col, block.title, fluent.Body1Strong, fluent.TextColor(p.Foreground1))
				g.text(col, block.body, fluent.Caption1, fluent.TextColor(p.Foreground2))
			}
		},
	}
	workspace := tileSpec{
		ID:      "overview.workspace",
		Title:   overviewWorkspaceTitle,
		Purpose: overviewWorkspacePurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.buildOverviewWorkspace(demo)
		},
	}
	g.weightedRow(parent, []float32{1, 1},
		func(cell *wenyi.Element, width float32) { g.tileCard(cell, principles, width) },
		func(cell *wenyi.Element, width float32) { g.tileCard(cell, workspace, width) },
	)
}

func (g *gallery) buildOverviewEntries(parent *wenyi.Element) {
	cols := g.activeCols
	if cols > 3 {
		cols = 3
	}
	if cols < 1 {
		cols = 1
	}
	cellWidth := g.contentWidth
	if cols > 1 {
		cellWidth = (g.contentWidth - gridGap*float32(cols-1)) / float32(cols)
	}
	for i := 0; i < len(overviewEntries); i += cols {
		row := g.fillRow(parent)
		for j := 0; j < cols; j++ {
			cell := g.gridCell(row, cellWidth)
			if i+j < len(overviewEntries) {
				g.overviewEntryCard(cell, overviewEntries[i+j])
			}
		}
	}
}

func (g *gallery) overviewEntryCard(parent *wenyi.Element, entry overviewEntryCopy) *wenyi.Element {
	p := g.kit.Palette()
	section := mustSectionIndex(entry.Section)
	inst, card := g.cardInstance(parent,
		fluent.CardFilled,
		fluent.SizeLarge,
		fluent.Grow(),
		fluent.Padding(tilePadding),
		fluent.Gap(fluent.SpacingS),
		fluent.Interactive(),
		fluent.OnClick(func(*wenyi.Element) { g.requestSection(section) }),
	)
	if card.Valid() {
		_ = card.SetDebugName("overview.entry." + entry.Section)
	}
	g.view.overviewEntryCards[entry.Section] = inst
	col := g.column(card, fluent.Gap(fluent.SpacingXS), fluent.Grow())
	g.text(col, entry.Eyebrow, fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
	g.text(col, entry.Title, fluent.Subtitle2, fluent.TextColor(p.Foreground1))
	g.text(col, entry.Purpose, fluent.Body1, fluent.TextColor(p.Foreground2))
	g.row(col, fluent.Grow())
	g.text(col, overviewEntryOpen, fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
	return card
}

func (g *gallery) buildOverviewWorkspace(demo *wenyi.Element) {
	p := g.kit.Palette()
	rows := g.column(demo, fluent.Gap(fluent.SpacingS))

	statusRow := g.row(rows, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.rowLabel(statusRow, workspaceLabelStatus, 110)
	status := g.textInstance(statusRow, g.initialStatusText(), fluent.Body1Strong, fluent.TextColor(p.Foreground1))
	g.view.workspaceStatus = status
	g.bindSlice(status, wenyi.PropText, keyStatus)

	quotaRow := g.row(rows, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.rowLabel(quotaRow, workspaceLabelQuota, 110)
	quotaPct := g.textInstance(quotaRow, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyQuota)))),
		fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	g.view.workspaceQuotaPct = quotaPct
	g.bindSelector(quotaPct, wenyi.PropText, g.quotaPctSel)
	quotaBar := g.progressBarInstance(rows, clampFraction(g.sliceFloat(keyQuota)/100),
		fluent.ProgressThicknessMedium, fluent.ProgressBrand)
	g.view.workspaceQuotaBar = quotaBar
	g.bindSelector(quotaBar, wenyi.PropProgress, g.quotaProgressSel)
	g.caption(rows, workspaceStorageCaption)

	paletteRow := g.row(rows, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.rowLabel(paletteRow, workspaceLabelPalette, 110)
	g.text(paletteRow, paletteName(g.dark), fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))

	runtimeRow := g.row(rows, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.rowLabel(runtimeRow, workspaceLabelRuntime, 110)
	g.text(runtimeRow, runtimeSummary(len(g.rtc.Definitions()), 2), fluent.Caption1Strong,
		fluent.TextColor(p.Foreground1), fluent.Wrap(false))

	fontRow := g.row(rows, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.rowLabel(fontRow, workspaceLabelFonts, 110)
	g.text(fontRow, fontSummary(g.kit.LoadedFontVariants()), fluent.Caption1,
		fluent.TextColor(p.Foreground2), fluent.Wrap(false))

	g.divider(demo)
	actions := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.button(actions, workspaceActionForm, fluent.ButtonPrimary, fluent.SizeSmall,
		fluent.OnClick(func(*wenyi.Element) { g.requestSection(mustSectionIndex(sectionForm)) }))
	g.button(actions, workspaceActionStatus, fluent.ButtonSecondary, fluent.SizeSmall,
		fluent.OnClick(func(*wenyi.Element) { g.requestSection(mustSectionIndex(sectionStatus)) }))
}
