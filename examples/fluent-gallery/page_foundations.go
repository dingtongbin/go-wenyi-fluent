// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func hexColor(c wenyi.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func (g *gallery) buildFoundationsPage(parent *wenyi.Element) {
	p := g.kit.Palette()

	brandSwatches := []swatchSpec{
		{"brand", p.BrandBackground},
		{"brandHover", p.BrandBackgroundHover},
		{"brandPressed", p.BrandBackgroundPressed},
		{"brandTint", p.BrandBackground2},
		{"compound", p.CompoundBrandBackground},
		{"brandInk", p.BrandForeground1},
	}
	neutralSwatches := []swatchSpec{
		{"background1", p.Background1},
		{"background2", p.Background2},
		{"background3", p.Background3},
		{"background4", p.Background4},
		{"stroke1", p.Stroke1},
		{"stroke2", p.Stroke2},
	}
	statusSwatches := []swatchSpec{
		{"successBg", p.StatusSuccessBackground1},
		{"successFg", p.StatusSuccessForeground1},
		{"warningBg", p.StatusWarningBackground1},
		{"warningFg", p.StatusWarningForeground1},
		{"dangerBg", p.StatusDangerBackground1},
		{"dangerFg", p.StatusDangerForeground1},
	}

	brand := tileSpec{
		ID: "foundations.brand", Title: g.loc.foundationBrandTitle(), Purpose: g.loc.foundationBrandPurpose(),
		Build: func(demo *wenyi.Element, width float32) { g.swatchGrid(demo, brandSwatches, width) },
	}
	neutral := tileSpec{
		ID: "foundations.neutral", Title: g.loc.foundationNeutralTitle(), Purpose: g.loc.foundationNeutralPurpose(),
		Build: func(demo *wenyi.Element, width float32) { g.swatchGrid(demo, neutralSwatches, width) },
	}
	status := tileSpec{
		ID: "foundations.status", Title: g.loc.foundationStatusTitle(), Purpose: g.loc.foundationStatusPurpose(),
		Build: func(demo *wenyi.Element, width float32) { g.swatchGrid(demo, statusSwatches, width) },
	}
	g.tileFlow(parent, 3, brand, neutral, status)

	g.tileFlow(parent, 2,
		tileSpec{
			ID: "foundations.headings", Title: g.loc.foundationHeadingsTitle(), Purpose: g.loc.foundationHeadingsPurpose(),
			Build: func(demo *wenyi.Element, _ float32) { g.typographySamples(demo, headingSamples) },
		},
		tileSpec{
			ID: "foundations.bodies", Title: g.loc.foundationBodiesTitle(), Purpose: g.loc.foundationBodiesPurpose(),
			Build: func(demo *wenyi.Element, _ float32) { g.typographySamples(demo, bodySamples) },
		},
	)

	g.tileFlow(parent, 2,
		tileSpec{
			ID: "foundations.icons", Title: g.loc.foundationIconsTitle(), Purpose: g.loc.foundationIconsPurpose(),
			Build: g.buildIconLibrary,
		},
		tileSpec{
			ID: "foundations.shape", Title: g.loc.foundationShapeTitle(), Purpose: g.loc.foundationShapePurpose(),
			Build: g.buildShapeAndElevation,
		},
	)
}

type swatchSpec struct {
	NameKey string
	Color   wenyi.Color
}

func (g *gallery) swatchGrid(parent *wenyi.Element, swatches []swatchSpec, width float32) {
	p := g.kit.Palette()
	const cols = 2
	cellWidth := (width - float32(fluent.SpacingS)*(cols-1)) / cols
	for i := 0; i < len(swatches); i += cols {
		row := g.newRawRow(parent, wenyi.NewStyle().
			Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStretch).
			WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingS))
		for j := 0; j < cols; j++ {
			cell := g.newRawColumn(row, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
				Width(cellWidth).Gap(2).FlexShrink(0))
			if i+j >= len(swatches) {
				continue
			}
			sw := swatches[i+j]
			g.newRawColumn(cell, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).WidthPercent(100).Height(40).
				Background(sw.Color).Radius(fluent.RadiusLarge).
				BorderWidth(fluent.StrokeThin).BorderColor(p.Stroke2).FlexShrink(0))
			g.text(cell, g.loc.swatchName(sw.NameKey), fluent.Caption1Strong, fluent.TextColor(p.Foreground1))
			g.text(cell, hexColor(sw.Color), fluent.Caption2, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
		}
	}
}

func (g *gallery) typographySamples(parent *wenyi.Element, samples []typographySample) {
	p := g.kit.Palette()
	for _, sample := range samples {
		row := g.newRawColumn(parent, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
			WidthPercent(100).FlexShrink(0).Gap(2))
		g.text(row, g.loc.T(sample.MetaKey, nil), fluent.Caption1, fluent.TextColor(p.Foreground3))
		g.text(row, g.loc.T(sample.SampleKey, nil), sample.Role, fluent.TextColor(p.Foreground1))
	}
}

func (g *gallery) buildIconLibrary(demo *wenyi.Element, width float32) {
	p := g.kit.Palette()
	const cols = 5
	cellWidth := (width - float32(fluent.SpacingS)*(cols-1)) / float32(cols)
	if cellWidth < 36 {
		cellWidth = 36
	}
	for i := 0; i < len(foundationIcons); i += cols {
		row := g.newRawRow(demo, wenyi.NewStyle().
			Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStart).
			WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingS))
		for j := 0; j < cols; j++ {
			cell := g.newRawColumn(row, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignCenter).
				Width(cellWidth).Gap(4).FlexShrink(0))
			if i+j >= len(foundationIcons) {
				continue
			}
			name := foundationIcons[i+j]
			g.iconButton(cell, name, fluent.ButtonSubtle,
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(g.loc.statusIconActivated(name)) }))
			g.text(cell, g.loc.iconLabel(name), fluent.Caption2, fluent.TextColor(p.Foreground3),
				fluent.Wrap(false), fluent.Align(wenyi.TextAlignCenter))
		}
	}
	g.caption(demo, g.loc.foundationIconsCaption())
	if file := g.kit.LoadedIconFont(); file != "" {
		g.caption(demo, g.loc.foundationIconFontPrefix()+file)
	} else {
		g.caption(demo, g.loc.foundationIconFallbackNote())
	}
}

func (g *gallery) buildShapeAndElevation(demo *wenyi.Element, width float32) {
	p := g.kit.Palette()
	radii := []float32{2, 4, 6, 8, 12, 16}
	cellWidth := (width - float32(fluent.SpacingS)*float32(len(radii)-1)) / float32(len(radii))
	if cellWidth < 38 {
		cellWidth = 38
	}
	row := g.newRawRow(demo, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStart).
		WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingS))
	for _, radius := range radii {
		cell := g.newRawColumn(row, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignCenter).
			Width(cellWidth).Gap(4).FlexShrink(0))
		g.newRawColumn(cell, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).Width(40).Height(30).
			Background(p.BrandBackground2).BorderWidth(fluent.StrokeThin).BorderColor(p.BrandStroke2).
			Radius(radius).FlexShrink(0))
		g.text(cell, g.loc.numberText(float64(radius)), fluent.Caption2, fluent.TextColor(p.Foreground3),
			fluent.Wrap(false), fluent.Align(wenyi.TextAlignCenter))
	}
	g.caption(demo, g.loc.foundationRadiiLabel())
	g.divider(demo)

	elevRow := g.newRawRow(demo, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStart).
		WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingM))
	for _, sample := range []struct {
		level int
		label string
	}{
		{4, g.loc.foundationShadow4Label()},
		{16, g.loc.foundationShadow16Label()},
	} {
		surface := g.surface(elevRow,
			fluent.Width(140),
			fluent.Padding(fluent.SpacingM),
			fluent.Gap(0),
			fluent.Radius(fluent.RadiusLarge),
			fluent.Background(p.Background2),
			fluent.Elevation(sample.level),
		)
		g.text(surface, sample.label, fluent.Caption2, fluent.TextColor(p.Foreground2))
	}
}
