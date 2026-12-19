// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"

	"github.com/dingtongbin/go-wenyi"
	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

// ---- Form pattern ----------------------------------------------------------

func (g *gallery) buildFormPage(parent *wenyi.Element) {
	profile := tileSpec{
		ID: "form.profile", Title: formProfileTitle, Purpose: formProfilePurpose,
		Build: g.buildProfileForm,
	}
	preview := tileSpec{
		ID: "form.preview", Title: formPreviewTitle, Purpose: formPreviewPurpose,
		Build: func(demo *wenyi.Element, _ float32) { g.buildLivePreview(demo) },
	}
	state := tileSpec{
		ID: "form.state", Title: formStateTitle, Purpose: formStatePurpose,
		Build: func(demo *wenyi.Element, _ float32) { g.buildFormState(demo) },
	}
	if g.activeCols >= 3 {
		g.weightedRow(parent, []float32{2, 1},
			func(cell *wenyi.Element, width float32) { g.tileCard(cell, profile, width) },
			func(cell *wenyi.Element, width float32) {
				g.tileCard(cell, preview, width)
				g.tileCard(cell, state, width)
			},
		)
		return
	}
	g.tileWide(parent, profile)
	g.tileFlow(parent, 2, preview, state)
}

func (g *gallery) buildProfileForm(demo *wenyi.Element, width float32) {
	p := g.kit.Palette()
	fields := g.newRawRow(demo, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStart).
		WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingL))
	columnWidth := (width - float32(fluent.SpacingL)) / 2
	nameCol := g.gridCell(fields, columnWidth)
	emailCol := g.gridCell(fields, columnWidth)

	g.field(nameCol, fieldDisplayName, func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyName),
			fluent.Placeholder(inputSizesPlaceholder),
			fluent.OnTextChange(g.onNameChanged),
		)
		g.view.nameInput = inst
		g.bindSlice(inst, wenyi.PropText, keyName)
	}, fluent.Required())
	g.field(emailCol, formEmailLabel, func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyEmail),
			fluent.Placeholder(formEmailValue),
			fluent.OnTextChange(g.onEmailChanged),
		)
		g.view.emailInput = inst
		g.bindSlice(inst, wenyi.PropText, keyEmail)
	}, fluent.Hint(formEmailHint))

	g.field(demo, fieldAPIEndpoint, func(slot *wenyi.Element) {
		inst := g.textBoxInstance(slot, g.sliceString(keyEndpoint),
			fluent.Invalid(),
			fluent.OnTextChange(g.onEndpointChanged),
		)
		g.view.endpointInput = inst
		g.bindSlice(inst, wenyi.PropText, keyEndpoint)
	}, fluent.ErrorText(fieldAPIError))

	g.field(demo, formReleaseLabel, func(slot *wenyi.Element) {
		inst, err := g.rtc.TextArea(slot, 0, g.sliceString(keyReleaseNotes),
			fluent.Placeholder(placeholderRelease),
			fluent.OnTextChange(g.onReleaseNotesChanged),
		)
		id := g.add(inst, err)
		g.view.releaseNotesIn = id
		g.bindSlice(id, wenyi.PropText, keyReleaseNotes)
	}, fluent.Gap(0))

	g.divider(demo)

	prefs := g.newRawRow(demo, wenyi.NewStyle().
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStart).
		WidthPercent(100).FlexShrink(0).Gap(fluent.SpacingL))
	left := g.gridCell(prefs, columnWidth)
	right := g.gridCell(prefs, columnWidth)

	welcome := g.checkboxInstance(left, formWelcomeLabel, g.sliceBool(keyWelcome),
		fluent.OnChange(g.onWelcomeChanged))
	g.view.welcomeCheck = welcome
	g.bindSlice(welcome, wenyi.PropChecked, keyWelcome)

	g.caption(left, formDensityLabel)
	radioRow := g.row(left, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	comfort := g.radioInstance(radioRow, formComfortable, g.sliceInt(keyDensity) == 0,
		fluent.RadioGroup(7),
		fluent.OnChange(func(v bool) { g.onDensityChanged(v, 0, formComfortable) }),
	)
	g.view.comfortRadio = comfort
	g.bindSelector(comfort, wenyi.PropChecked, g.densityComfortSel)
	compact := g.radioInstance(radioRow, formCompact, g.sliceInt(keyDensity) == 1,
		fluent.RadioGroup(7),
		fluent.OnChange(func(v bool) { g.onDensityChanged(v, 1, formCompact) }),
	)
	g.view.compactRadio = compact
	g.bindSelector(compact, wenyi.PropChecked, g.densityCompactSel)

	notify := g.switchInstance(right, formNotifyLabel, g.sliceBool(keyNotifications),
		fluent.OnChange(g.onNotificationsChanged))
	g.view.notifySwitch = notify
	g.bindSlice(notify, wenyi.PropChecked, keyNotifications)
	small := g.switchInstance(right, formSmallSwitch, g.sliceBool(keySmallSwitch),
		fluent.SizeSmall,
		fluent.OnChange(g.onSmallSwitchChanged))
	g.view.smallSwitch = small
	g.bindSlice(small, wenyi.PropChecked, keySmallSwitch)

	g.divider(demo)

	quotaRow := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.text(quotaRow, formQuotaLabel, fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	quota := g.sliderInstance(quotaRow, g.sliceFloat(keyQuota),
		fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(220),
		fluent.OnValueChange(g.onQuotaChanged),
	)
	g.view.quotaSlider = quota
	g.bindSlice(quota, wenyi.PropValue, keyQuota)
	pct := g.textInstance(quotaRow, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyQuota)))),
		fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
	g.view.quotaPctText = pct
	g.bindSelector(pct, wenyi.PropText, g.quotaPctSel)

	actions := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	save := g.buttonInstance(actions, formSave, fluent.ButtonPrimary,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusSaved()) }))
	g.view.saveButton = save
	g.button(actions, formDiscard, fluent.ButtonSecondary,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusDiscarded()) }))
	g.button(actions, formReset, fluent.ButtonOutline, fluent.Icon(fluent.IconRefresh),
		fluent.OnClick(func(*wenyi.Element) { g.resetAll() }))
}

func (g *gallery) buildLivePreview(demo *wenyi.Element) {
	p := g.kit.Palette()
	title := g.textInstance(demo, previewTitle(g.sliceString(keyName)),
		fluent.Subtitle1, fluent.TextColor(p.Foreground1))
	g.view.previewTitle = title
	g.bindSelector(title, wenyi.PropText, g.previewSel)
	g.bindSlice(title, wenyi.PropVisible, keyWelcome)
	body := g.textInstance(demo, formPreviewBody, fluent.Body1, fluent.TextColor(p.Foreground2))
	g.view.previewBody = body
	g.divider(demo)
	footer := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.button(footer, formPreviewContinue, fluent.ButtonPrimary, fluent.SizeSmall,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusPreviewContinued()) }))
	g.button(footer, formPreviewLater, fluent.ButtonSecondary, fluent.SizeSmall,
		fluent.OnClick(func(*wenyi.Element) { g.setStatus(statusRemindLater()) }))
	g.row(footer, fluent.Grow())
	help := g.buttonInstance(footer, formPreviewHelp, fluent.ButtonSubtle, fluent.SizeSmall)
	g.tooltip(g.view.root, formPreviewHelpTip, fluent.Anchor(g.rootOf(help)))
}

func (g *gallery) buildFormState(demo *wenyi.Element) {
	p := g.kit.Palette()
	add := func(label, value string) wenyi.ComponentInstance {
		row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
		g.rowLabel(row, label, 86)
		return g.textInstance(row, value, fluent.Caption1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	}
	status := add(formStatusStatus, g.initialStatusText())
	g.view.formStateStatus = status
	g.bindSlice(status, wenyi.PropText, keyStatus)
	quota := add(formStatusQuota, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyQuota)))))
	g.view.formStateQuota = quota
	g.bindSelector(quota, wenyi.PropText, g.quotaPctSel)
	density := add(formStatusDensity, formDensityComfort)
	g.view.formStateDensity = density
	g.bindSelector(density, wenyi.PropText, g.densityStateSel)
	preview := add(formStatusPreview, formPreviewShown)
	g.view.formStatePreview = preview
	g.bindSelector(preview, wenyi.PropText, g.welcomeStateSel)
}

// ---- Sync & status pattern -------------------------------------------------

func (g *gallery) buildStatusPage(parent *wenyi.Element) {
	syncTile := tileSpec{
		ID: "status.sync", Title: statusSyncTitle, Purpose: statusSyncPurpose,
		Build: func(demo *wenyi.Element, _ float32) { g.buildSyncStorageTile(demo) },
	}
	updateTile := tileSpec{
		ID: "status.update", Title: statusUpdateTitle, Purpose: statusUpdatePurpose,
		Build: func(demo *wenyi.Element, _ float32) { g.buildUpdateChannelTile(demo) },
	}
	noticeTile := tileSpec{
		ID: "status.notice", Title: statusNoticeTitle, Purpose: statusNoticePurpose,
		Build: func(demo *wenyi.Element, _ float32) {
			g.infoBar(demo, statusNoticeHead, statusNoticeBody,
				fluent.InfoBarInfo, fluent.Dismissible(),
				fluent.OnDismiss(func(*wenyi.Element) { g.setStatus(statusInfoDismiss) }))
		},
	}
	if g.activeCols >= 3 {
		g.weightedRow(parent, []float32{2, 1},
			func(cell *wenyi.Element, width float32) { g.tileCard(cell, syncTile, width) },
			func(cell *wenyi.Element, width float32) {
				g.tileCard(cell, updateTile, width)
				g.tileCard(cell, noticeTile, width)
			},
		)
		return
	}
	g.tileWide(parent, syncTile)
	g.tileFlow(parent, 2, updateTile, noticeTile)
}

func (g *gallery) buildSyncStorageTile(demo *wenyi.Element) {
	p := g.kit.Palette()
	quotaRow := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.text(quotaRow, formQuotaLabel, fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	slider := g.sliderInstance(quotaRow, g.sliceFloat(keyQuota),
		fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(220),
		fluent.OnValueChange(g.onQuotaChanged),
	)
	g.view.quotaSlider = slider
	g.bindSlice(slider, wenyi.PropValue, keyQuota)
	pct := g.textInstance(quotaRow, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyQuota)))),
		fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
	g.view.quotaPctText = pct
	g.bindSelector(pct, wenyi.PropText, g.quotaPctSel)

	syncBar := g.progressBarInstance(demo, clampFraction(g.sliceFloat(keyQuota)/100),
		fluent.ProgressThicknessLarge, fluent.ProgressBrand)
	g.view.syncProgress = syncBar
	g.bindSelector(syncBar, wenyi.PropProgress, g.quotaProgressSel)

	syncRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.spinnerInstance(syncRow, fluent.SpinnerMedium)
	g.text(syncRow, statusSyncMessage, fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Wrap(false))
	g.row(syncRow, fluent.Grow())
	chip := g.newRawColumn(syncRow, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(36).Height(36).Background(p.BrandBackground).
		Radius(fluent.RadiusLarge).FlexShrink(0))
	g.spinnerInstance(chip, fluent.SpinnerSmall, fluent.Inverted(), fluent.OnSurface(p.BrandBackground))

	badges := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.badge(badges, statusUpToDate, fluent.BadgeTint, fluent.BadgeSuccess)
	g.badge(badges, statusPending, fluent.BadgeTint, fluent.BadgeWarning)
	g.caption(demo, statusQuotaResetNote)
}

func (g *gallery) buildUpdateChannelTile(demo *wenyi.Element) {
	p := g.kit.Palette()
	row := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.rowLabel(row, statusUpdateLabel, 96)
	bar := g.progressBarInstance(row, clampFraction(g.sliceFloat(keyUpdateProgress)),
		fluent.ProgressWarning, fluent.ProgressThicknessMedium, fluent.Grow())
	g.view.updateProgress = bar
	g.bindSlice(bar, wenyi.PropProgress, keyUpdateProgress)
	pct := g.textInstance(row, fmt.Sprintf("%d%%", int(math.Round(g.sliceFloat(keyUpdateProgress)*100))),
		fluent.Caption1Strong, fluent.TextColor(p.Foreground3), fluent.Width(40),
		fluent.Wrap(false), fluent.Align(wenyi.TextAlignRight))
	g.view.updatePctText = pct
	g.bindSelector(pct, wenyi.PropText, g.updatePctSel)
	g.caption(demo, statusTimerNote)
}
