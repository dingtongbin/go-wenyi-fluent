// SPDX-License-Identifier: Apache-2.0

package main

import (
	"math"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ---- Buttons ---------------------------------------------------------------

func (g *gallery) buildButtonsPage(parent *wenyi.Element) {
	matrix := tileSpec{
		ID: "buttons.matrix", Title: g.loc.buttonsMatrixTitle(), Purpose: g.loc.buttonsMatrixPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			for _, rowDef := range buttonAppearanceRows {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				label := g.loc.appearanceLabel(rowDef.Key)
				g.rowLabel(row, label, 96)
				appearance := rowDef.Appearance
				appearanceKey := "appearance." + rowDef.Key
				for _, sizeDef := range buttonSizeColumns {
					size := sizeDef.Size
					sizeKey := sizeDef.Key
					g.button(row, label, appearance, size,
						fluent.OnClick(func(*wenyi.Element) {
							g.setStatus(g.loc.statusButton(appearanceKey, sizeKey))
						}))
				}
			}
		},
	}

	icons := tileSpec{
		ID: "buttons.icons", Title: g.loc.buttonsIconsTitle(), Purpose: g.loc.buttonsIconsPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			g.captionStrong(demo, g.loc.buttonWithIconLabel())
			row1 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			newLabel := g.loc.buttonNewItem()
			g.button(row1, newLabel, fluent.ButtonPrimary, fluent.Icon(fluent.IconAdd),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(g.loc.statusButton("buttons.newItem", "medium")) }))
			editLabel := g.loc.buttonEdit()
			g.button(row1, editLabel, fluent.ButtonSecondary, fluent.Icon(fluent.IconEdit),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(g.loc.statusButton("buttons.edit", "medium")) }))
			row2 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			deleteLabel := g.loc.buttonDelete()
			g.button(row2, deleteLabel, fluent.ButtonOutline, fluent.Icon(fluent.IconDelete),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(g.loc.statusButton("buttons.delete", "medium")) }))
			saveLabel := g.loc.buttonSave()
			g.button(row2, saveLabel, fluent.ButtonSubtle, fluent.Icon(fluent.IconSave),
				fluent.OnClick(func(*wenyi.Element) { g.setStatus(g.loc.statusButton("buttons.save", "medium")) }))

			g.captionStrong(demo, g.loc.buttonIconOnlyLabel())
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
					fluent.OnClick(func(*wenyi.Element) { g.setStatus(g.loc.statusIconButton(name)) }))
			}
		},
	}

	disabled := tileSpec{
		ID: "buttons.disabled", Title: g.loc.buttonsDisabledTitle(), Purpose: g.loc.buttonsDisabledPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			row1 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(row1, g.loc.appearanceLabel(buttonAppearanceRows[0].Key), buttonAppearanceRows[0].Appearance, fluent.Disabled())
			g.button(row1, g.loc.appearanceLabel(buttonAppearanceRows[1].Key), buttonAppearanceRows[1].Appearance, fluent.Disabled())
			g.button(row1, g.loc.appearanceLabel(buttonAppearanceRows[2].Key), buttonAppearanceRows[2].Appearance, fluent.Disabled())
			row2 := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(row2, g.loc.appearanceLabel(buttonAppearanceRows[3].Key), buttonAppearanceRows[3].Appearance, fluent.Disabled())
			g.button(row2, g.loc.appearanceLabel(buttonAppearanceRows[4].Key), buttonAppearanceRows[4].Appearance, fluent.Disabled())
			g.caption(demo, g.loc.buttonsDisabledNote())
		},
	}

	g.tileWide(parent, matrix)
	g.tileFlow(parent, 2, icons, disabled)
}

// ---- Text inputs -----------------------------------------------------------

func (g *gallery) buildInputsPage(parent *wenyi.Element) {
	sizes := tileSpec{
		ID: "inputs.sizes", Title: g.loc.inputsSizesTitle(), Purpose: g.loc.inputsSizesPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			for _, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, g.loc.sizeLabel(def.Key), 88)
				g.textBox(row, g.loc.formNameValue(), def.Size, fluent.Placeholder(g.loc.inputSizesPlaceholder()), fluent.Grow())
			}
		},
	}
	states := tileSpec{
		ID: "inputs.states", Title: g.loc.inputsStatesTitle(), Purpose: g.loc.inputsStatesPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			add := func(label string, value string, opts ...fluent.TextBoxOption) {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, label, 88)
				opts = append(opts, fluent.Grow())
				g.textBox(row, value, opts...)
			}
			add(g.loc.inputStateDefault(), g.loc.formEmailValue())
			add(g.loc.inputStatePlaceholder(), "", fluent.Placeholder(g.loc.placeholderSearch()))
			add(g.loc.inputStateReadOnly(), g.loc.readOnlyValue(), fluent.ReadOnly())
			add(g.loc.inputStateDisabled(), g.loc.disabledFieldLabel(), fluent.Disabled())
		},
	}
	g.tileFlow(parent, 2, sizes, states)

	areas := tileSpec{
		ID: "inputs.areas", Title: g.loc.inputsAreaTitle(), Purpose: g.loc.inputsAreaPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			for _, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
				g.rowLabel(row, g.loc.sizeLabel(def.Key), 88)
				g.textArea(row, "", def.Size, fluent.Placeholder(g.loc.placeholderRelease()), fluent.Grow())
			}
		},
	}
	fields := tileSpec{
		ID: "inputs.fields", Title: g.loc.inputsFieldsTitle(), Purpose: g.loc.inputsFieldsPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			g.field(demo, g.loc.fieldDisplayName(), func(slot *wenyi.Element) {
				g.textBoxInstance(slot, g.loc.formNameValue())
			}, fluent.Required(), fluent.Hint(g.loc.fieldDisplayHint()))
			g.field(demo, g.loc.fieldAPIEndpoint(), func(slot *wenyi.Element) {
				g.textBoxInstance(slot, g.loc.fieldAPIInvalidValue(), fluent.Invalid())
			}, fluent.ErrorText(g.loc.fieldAPIError()))
		},
	}
	g.tileFlow(parent, 2, areas, fields)
}

// ---- Selection controls ----------------------------------------------------

func (g *gallery) buildSelectionPage(parent *wenyi.Element) {
	checkboxes := tileSpec{
		ID: "selection.checkbox", Title: g.loc.selectionCheckboxTitle(), Purpose: g.loc.selectionCheckboxPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			add := func(labelKey string, checked bool, opts ...fluent.CheckboxOption) {
				opts = append(opts, fluent.OnChange(func(v bool) {
					g.setStatus(g.loc.statusToggle(labelKey, v))
				}))
				g.checkbox(demo, g.loc.T(labelKey, nil), checked, opts...)
			}
			add("selection.checkEmail", true)
			add("selection.checkDigest", false)
			add("selection.checkMixed", false, fluent.Indeterminate())
			add("selection.checkLockedOn", true, fluent.Disabled())
			add("selection.checkLockedOff", false, fluent.Disabled())

			g.caption(demo, g.loc.selectionSizesLabel())
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			for _, def := range buttonSizeColumns {
				labelKey := "size." + def.Key
				g.checkbox(row, g.loc.T(labelKey, nil), true, def.Size,
					fluent.OnChange(func(v bool) { g.setStatus(g.loc.statusToggle(labelKey, v)) }))
			}
		},
	}
	radios := tileSpec{
		ID: "selection.radio", Title: g.loc.selectionRadioTitle(), Purpose: g.loc.selectionRadioPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			group := g.column(demo, fluent.Gap(2))
			channelKeys := []string{"selection.channelStable", "selection.channelPreview", "selection.channelInsider"}
			for i, labelKey := range channelKeys {
				checked := i == 0
				g.radio(group, g.loc.T(labelKey, nil), checked, fluent.RadioGroup(21),
					fluent.OnChange(func(v bool) {
						if v {
							g.setStatus(g.loc.statusRadio(labelKey))
						}
					}))
			}
			disabledGroup := g.column(demo, fluent.Gap(2))
			g.radio(disabledGroup, g.loc.selectionLockedOn(), true, fluent.RadioGroup(22), fluent.Disabled())
			g.radio(disabledGroup, g.loc.selectionLockedOff(), false, fluent.RadioGroup(22), fluent.Disabled())
		},
	}
	g.tileFlow(parent, 2, checkboxes, radios)

	switches := tileSpec{
		ID: "selection.switches", Title: g.loc.selectionSwitchTitle(), Purpose: g.loc.selectionSwitchPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			notifyKey := "selection.switchNotify"
			g.switchInstance(demo, g.loc.T(notifyKey, nil), true,
				fluent.OnChange(func(v bool) { g.setStatus(g.loc.statusToggle(notifyKey, v)) }))
			compactKey := "selection.switchCompact"
			g.switchInstance(demo, g.loc.T(compactKey, nil), false, fluent.SizeSmall,
				fluent.OnChange(func(v bool) { g.setStatus(g.loc.statusToggle(compactKey, v)) }))
			autosaveKey := "selection.toggleAutosave"
			g.toggleInstance(demo, g.loc.T(autosaveKey, nil), true,
				fluent.OnChange(func(v bool) { g.setStatus(g.loc.statusToggle(autosaveKey, v)) }))
			g.switchInstance(demo, g.loc.selectionSwitchDisabled(), true, fluent.Disabled())
		},
	}
	ramp := tileSpec{
		ID: "selection.ramp", Title: g.loc.selectionRampTitle(), Purpose: g.loc.selectionRampPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			for groupIndex, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, g.loc.sizeLabel(def.Key), 56)
				size := def.Size
				sizeKey := def.Key
				g.checkbox(row, g.loc.selectionRampCheck(), true, size,
					fluent.OnChange(func(v bool) {
						g.setStatus(g.loc.statusRamp("selection.rampCheck", sizeKey, v))
					}))
				g.radio(row, g.loc.selectionRampRadio(), true, size, fluent.RadioGroup(int64(31+groupIndex)),
					fluent.OnChange(func(v bool) {
						g.setStatus(g.loc.statusRamp("selection.rampRadio", sizeKey, v))
					}))
				g.switchControl(row, g.loc.selectionRampSwitch(), true, size,
					fluent.OnChange(func(v bool) {
						g.setStatus(g.loc.statusRamp("selection.rampSwitch", sizeKey, v))
					}))
			}
		},
	}
	g.tileFlow(parent, 2, switches, ramp)
}

// ---- Sliders ---------------------------------------------------------------

func (g *gallery) buildSlidersPage(parent *wenyi.Element) {
	p := g.kit.Palette()
	bound := tileSpec{
		ID: "sliders.quota", Title: g.loc.slidersBoundTitle(), Purpose: g.loc.slidersBoundPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.text(row, g.loc.formQuotaLabel(), fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
			slider := g.sliderInstance(row, g.sliceFloat(keyQuota),
				fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(260),
				fluent.OnValueChange(g.onQuotaChanged))
			g.view.quotaSlider = slider
			g.bindSlice(slider, wenyi.PropValue, keyQuota)
			pct := g.textInstance(row, g.loc.percent(int(math.Round(g.sliceFloat(keyQuota)))),
				fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
			g.view.quotaPctText = pct
			g.bindSelector(pct, wenyi.PropText, g.quotaPctSel)
		},
	}
	sizes := tileSpec{
		ID: "sliders.sizes", Title: g.loc.slidersSizesTitle(), Purpose: g.loc.slidersSizesPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			for _, def := range buttonSizeColumns {
				row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
				g.rowLabel(row, g.loc.sizeLabel(def.Key), 56)
				sizeKey := def.Key
				g.slider(row, 35, def.Size, fluent.Width(220),
					fluent.OnValueChange(func(v float64) {
						g.setStatus(g.loc.statusSlider("sliders.sizeSlider", sizeKey, v))
					}))
			}
		},
	}
	states := tileSpec{
		ID: "sliders.states", Title: g.loc.slidersStatesTitle(), Purpose: g.loc.slidersStatesPurpose(),
		Build: func(demo *wenyi.Element, _ float32) {
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.rowLabel(row, g.loc.inputStateDisabled(), 72)
			g.slider(row, 40, fluent.Disabled(), fluent.Width(200))
			row2 := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.rowLabel(row2, g.loc.slidersSteppedLabel(), 72)
			g.slider(row2, 2, fluent.Min(0), fluent.Max(4), fluent.Step(1), fluent.Width(200),
				fluent.OnValueChange(func(v float64) {
					g.setStatus(g.loc.statusSlider("sliders.stepped.status", "", v))
				}))
			g.caption(demo, g.loc.slidersSteppedNote())
		},
	}
	g.tileWide(parent, bound)
	g.tileFlow(parent, 2, sizes, states)
}
