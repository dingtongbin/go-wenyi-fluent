// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"

	"github.com/dingtongbin/go-wenyi"
	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

// ---- Buttons ---------------------------------------------------------------

func (g *gallery) buildButtonsPage(parent *wenyi.Element) {
	matrix := tileSpec{
		ID: "buttons.matrix", Title: buttonsMatrixTitle, Purpose: buttonsMatrixPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			for _, rowDef := range buttonAppearanceRows {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, rowDef.Label, 96)
				appearance := rowDef.Appearance
				label := rowDef.Label
				for _, sizeDef := range buttonSizeColumns {
					size := sizeDef.Size
					sizeName := sizeDef.Label
					g.button(row, label, appearance, size,
						fluent.OnClick(func(*wenyi.Element) {
							g.setStatus(statusButton(label, sizeName))
						}))
				}
			}
		},
	}

	icons := tileSpec{
		ID: "buttons.icons", Title: buttonsIconsTitle, Purpose: buttonsIconsPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.captionStrong(demo, buttonWithIconLabel)
			row1 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(row1, buttonNewItem, fluent.ButtonPrimary, fluent.Icon(fluent.IconAdd),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusButton(buttonNewItem, "medium")) }))
			g.button(row1, buttonEdit, fluent.ButtonSecondary, fluent.Icon(fluent.IconEdit),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusButton(buttonEdit, "medium")) }))
			row2 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(row2, buttonDelete, fluent.ButtonOutline, fluent.Icon(fluent.IconDelete),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusButton(buttonDelete, "medium")) }))
			g.button(row2, buttonSave, fluent.ButtonSubtle, fluent.Icon(fluent.IconSave),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusButton(buttonSave, "medium")) }))

			g.captionStrong(demo, buttonIconOnlyLabel)
			iconRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			iconSpecs := []struct {
				name       string
				appearance fluent.ButtonAppearance
			}{
				{fluent.IconAdd, fluent.ButtonSubtle},
				{fluent.IconEdit, fluent.ButtonSubtle},
				{fluent.IconMore, fluent.ButtonSubtle},
				{fluent.IconDelete, fluent.ButtonOutline},
				{fluent.IconCheckmark, fluent.ButtonPrimary},
			}
			for _, iconSpec := range iconSpecs {
				name := iconSpec.name
				g.iconButton(iconRow, name, iconSpec.appearance,
					fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusIconButton(name)) }))
			}
		},
	}

	disabled := tileSpec{
		ID: "buttons.disabled", Title: buttonsDisabledTitle, Purpose: buttonsDisabledPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			row1 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(row1, buttonAppearanceRows[0].Label, buttonAppearanceRows[0].Appearance, fluent.Disabled())
			g.button(row1, buttonAppearanceRows[1].Label, buttonAppearanceRows[1].Appearance, fluent.Disabled())
			g.button(row1, buttonAppearanceRows[2].Label, buttonAppearanceRows[2].Appearance, fluent.Disabled())
			row2 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(row2, buttonAppearanceRows[3].Label, buttonAppearanceRows[3].Appearance, fluent.Disabled())
			g.button(row2, buttonAppearanceRows[4].Label, buttonAppearanceRows[4].Appearance, fluent.Disabled())
			g.caption(demo, buttonsDisabledNote)
		},
	}

	g.tileWide(parent, matrix)
	g.tileFlow(parent, 2, icons, disabled)
}

// ---- Text inputs -----------------------------------------------------------

func (g *gallery) buildInputsPage(parent *wenyi.Element) {
	sizes := tileSpec{
		ID: "inputs.sizes", Title: inputsSizesTitle, Purpose: inputsSizesPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			for _, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, def.Label, 88)
				g.textBox(row, formNameValue, def.Size, fluent.Placeholder(inputSizesPlaceholder), fluent.Grow())
			}
		},
	}
	states := tileSpec{
		ID: "inputs.states", Title: inputsStatesTitle, Purpose: inputsStatesPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			add := func(label string, value string, opts ...fluent.TextBoxOption) {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, label, 88)
				opts = append(opts, fluent.Grow())
				g.textBox(row, value, opts...)
			}
			add(inputStateDefault, formEmailValue)
			add(inputStatePlaceholder, "", fluent.Placeholder(placeholderSearch))
			add(inputStateReadOnly, readOnlyValue, fluent.ReadOnly())
			add(inputStateDisabled, disabledFieldLabel, fluent.Disabled())
		},
	}
	g.tileFlow(parent, 2, sizes, states)

	areas := tileSpec{
		ID: "inputs.areas", Title: inputsAreaTitle, Purpose: inputsAreaPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			for _, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
				g.rowLabel(row, def.Label, 88)
				g.textArea(row, "", def.Size, fluent.Placeholder(placeholderRelease), fluent.Grow())
			}
		},
	}
	fields := tileSpec{
		ID: "inputs.fields", Title: inputsFieldsTitle, Purpose: inputsFieldsPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.field(demo, fieldDisplayName, func(slot *wenyi.Element) {
				g.textBoxInstance(slot, formNameValue)
			}, fluent.Required(), fluent.Hint(fieldDisplayHint))
			g.field(demo, fieldAPIEndpoint, func(slot *wenyi.Element) {
				g.textBoxInstance(slot, fieldAPIInvalidVal, fluent.Invalid())
			}, fluent.ErrorText(fieldAPIError))
		},
	}
	g.tileFlow(parent, 2, areas, fields)
}

// ---- Selection controls ----------------------------------------------------

func (g *gallery) buildSelectionPage(parent *wenyi.Element) {
	checkboxes := tileSpec{
		ID: "selection.checkbox", Title: selectionCheckboxTitle, Purpose: selectionCheckboxPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			add := func(label string, checked bool, opts ...fluent.CheckboxOption) {
				opts = append(opts, fluent.OnChange(func(v bool) { g.setStatus(statusToggle(label, v)) }))
				g.checkbox(demo, label, checked, opts...)
			}
			add(selectionCheckEmail, true)
			add(selectionCheckDigest, false)
			add(selectionCheckMixed, false, fluent.Indeterminate())
			add(selectionCheckLockedOn, true, fluent.Disabled())
			add(selectionCheckLockedOff, false, fluent.Disabled())

			g.caption(demo, selectionSizesLabel)
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			for _, def := range buttonSizeColumns {
				label := def.Label
				g.checkbox(row, label, true, def.Size,
					fluent.OnChange(func(v bool) { g.setStatus(statusToggle(label, v)) }))
			}
		},
	}
	radios := tileSpec{
		ID: "selection.radio", Title: selectionRadioTitle, Purpose: selectionRadioPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			group := g.column(demo, fluent.Gap(2))
			for i, label := range []string{selectionChannelStable, selectionChannelPreview, selectionChannelInsider} {
				label := label
				checked := i == 0
				g.radio(group, label, checked, fluent.RadioGroup(21),
					fluent.OnChange(func(v bool) {
						if v {
							g.setStatus(statusRadio(label))
						}
					}))
			}
			disabledGroup := g.column(demo, fluent.Gap(2))
			g.radio(disabledGroup, selectionLockedOn, true, fluent.RadioGroup(22), fluent.Disabled())
			g.radio(disabledGroup, selectionLockedOff, false, fluent.RadioGroup(22), fluent.Disabled())
		},
	}
	g.tileFlow(parent, 2, checkboxes, radios)

	switches := tileSpec{
		ID: "selection.switches", Title: selectionSwitchTitle, Purpose: selectionSwitchPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.switchInstance(demo, selectionSwitchNotify, true,
				fluent.OnChange(func(v bool) { g.setStatus(statusToggle(selectionSwitchNotify, v)) }))
			g.switchInstance(demo, selectionSwitchCompact, false, fluent.SizeSmall,
				fluent.OnChange(func(v bool) { g.setStatus(statusToggle(selectionSwitchCompact, v)) }))
			g.toggleInstance(demo, selectionToggleAutosave, true,
				fluent.OnChange(func(v bool) { g.setStatus(statusToggle(selectionToggleAutosave, v)) }))
			g.switchInstance(demo, selectionSwitchDisabled, true, fluent.Disabled())
		},
	}
	ramp := tileSpec{
		ID: "selection.ramp", Title: selectionRampTitle, Purpose: selectionRampPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			for groupIndex, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, def.Label, 56)
				size := def.Size
				sizeName := def.Label
				g.checkbox(row, selectionRampCheck, true, size,
					fluent.OnChange(func(v bool) { g.setStatus(statusRamp("Checkbox", sizeName, v)) }))
				g.radio(row, selectionRampRadio, true, size, fluent.RadioGroup(int64(31+groupIndex)),
					fluent.OnChange(func(v bool) { g.setStatus(statusRamp("Radio", sizeName, v)) }))
				g.switchControl(row, selectionRampSwitch, true, size,
					fluent.OnChange(func(v bool) { g.setStatus(statusRamp("Switch", sizeName, v)) }))
			}
		},
	}
	g.tileFlow(parent, 2, switches, ramp)
}

// ---- Sliders ---------------------------------------------------------------

func (g *gallery) buildSlidersPage(parent *wenyi.Element) {
	p := g.kit.Palette()
	bound := tileSpec{
		ID: "sliders.quota", Title: slidersBoundTitle, Purpose: slidersBoundPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.text(row, formQuotaLabel, fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
			slider := g.sliderInstance(row, g.sliceFloat(keyQuota),
				fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(260),
				fluent.OnValueChange(g.onQuotaChanged))
			g.view.quotaSlider = slider
			g.bindSlice(slider, wenyi.PropValue, keyQuota)
			pct := g.textInstance(row, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyQuota)))),
				fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
			g.view.quotaPctText = pct
			g.bindSelector(pct, wenyi.PropText, g.quotaPctSel)
		},
	}
	sizes := tileSpec{
		ID: "sliders.sizes", Title: slidersSizesTitle, Purpose: slidersSizesPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			for _, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, def.Label, 56)
				label := def.Label + " slider"
				g.slider(row, 35, def.Size, fluent.Width(220),
					fluent.OnValueChange(func(v float64) { g.setStatus(statusSlider(label, v)) }))
			}
		},
	}
	states := tileSpec{
		ID: "sliders.states", Title: slidersStatesTitle, Purpose: slidersStatesPurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.rowLabel(row, inputStateDisabled, 72)
			g.slider(row, 40, fluent.Disabled(), fluent.Width(200))
			row2 := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.rowLabel(row2, slidersSteppedLabel, 72)
			g.slider(row2, 2, fluent.Min(0), fluent.Max(4), fluent.Step(1), fluent.Width(200),
				fluent.OnValueChange(func(v float64) { g.setStatus(statusSlider(slidersSteppedStatus, v)) }))
			g.caption(demo, slidersSteppedNote)
		},
	}
	g.tileWide(parent, bound)
	g.tileFlow(parent, 2, sizes, states)
}
