// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/i18n"
)

// statusValue is an instance-owned, store-persisted description of the current
// gallery status message. Rendering it through the localizer lets the status
// selector re-translate the message when the active locale changes without
// replaying user actions or storing pre-rendered prose.
type statusValue struct {
	Key  string
	Arg1 string
	Arg2 string
	Num  float64
}

// localizer owns catalog access for one gallery instance. It has no
// package-global locale or copy state; every translation goes through the
// gallery's owned i18n.Service and therefore follows the service's active
// native-store locale.
type localizer struct {
	svc     *i18n.Service
	missing map[string]struct{}
}

func newLocalizer(svc *i18n.Service) *localizer {
	return &localizer{svc: svc, missing: make(map[string]struct{})}
}

func (l *localizer) recordMissing(key string) {
	if l == nil {
		return
	}
	if l.missing == nil {
		l.missing = make(map[string]struct{})
	}
	l.missing[key] = struct{}{}
}

func (l *localizer) missingKeys() []string {
	if l == nil || len(l.missing) == 0 {
		return nil
	}
	out := make([]string, 0, len(l.missing))
	for key := range l.missing {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// T translates key with the active locale and interpolation args. Missing
// keys are recorded for test audits and return the service's configured
// fallback text.
func (l *localizer) T(key string, args i18n.Args) string {
	if l == nil || l.svc == nil {
		return key
	}
	text, err := l.svc.Translate(key, args)
	if err == nil {
		return text
	}
	var missing *i18n.MissingKeyError
	if errors.As(err, &missing) {
		l.recordMissing(key)
		return missing.FallbackText
	}
	l.recordMissing(key)
	return key
}

// P translates a plural message using the active locale's plural rule and
// number formatter.
func (l *localizer) P(key string, count float64, args i18n.Args) string {
	if l == nil || l.svc == nil {
		return key
	}
	text, err := l.svc.TranslatePlural(key, count, args)
	if err == nil {
		return text
	}
	var missing *i18n.MissingKeyError
	if errors.As(err, &missing) {
		l.recordMissing(key)
		return missing.FallbackText
	}
	l.recordMissing(key)
	return key
}

// ---- Section catalog ------------------------------------------------------

func (l *localizer) sectionGroup(index int) string {
	if index < 0 || index >= len(sectionCatalog) {
		index = 0
	}
	return l.T(sectionCatalog[index].GroupKey, nil)
}

func (l *localizer) sectionNav(index int) string {
	if index < 0 || index >= len(sectionCatalog) {
		index = 0
	}
	return l.T("section."+sectionCatalog[index].ID+".nav", nil)
}

func (l *localizer) sectionEyebrow(index int) string {
	if index < 0 || index >= len(sectionCatalog) {
		index = 0
	}
	return l.T("section."+sectionCatalog[index].ID+".eyebrow", nil)
}

func (l *localizer) sectionTitle(index int) string {
	if index < 0 || index >= len(sectionCatalog) {
		index = 0
	}
	return l.T("section."+sectionCatalog[index].ID+".title", nil)
}

func (l *localizer) sectionDescription(index int) string {
	if index < 0 || index >= len(sectionCatalog) {
		index = 0
	}
	return l.T("section."+sectionCatalog[index].ID+".description", nil)
}

func (l *localizer) sectionNavByID(id string) string {
	return l.sectionNav(mustSectionIndex(id))
}

// ---- Shell and dynamic formatting ----------------------------------------

func (l *localizer) appBrandGlyph() string { return l.T("shell.brandGlyph", nil) }
func (l *localizer) appBrandTitle() string { return l.T("shell.brandTitle", nil) }
func (l *localizer) appBrandBadge() string { return l.T("shell.brandBadge", nil) }
func (l *localizer) appBrandTag() string   { return l.T("shell.brandTag", nil) }
func (l *localizer) windowTitle() string   { return l.T("window.title", nil) }
func (l *localizer) actionReset() string   { return l.T("action.reset", nil) }
func (l *localizer) actionNewItem() string { return l.T("action.newItem", nil) }
func (l *localizer) languageToggleLabel() string {
	return l.T("action.language", nil)
}
func (l *localizer) tooltipPalette() string  { return l.T("tooltip.palette", nil) }
func (l *localizer) tooltipReset() string    { return l.T("tooltip.reset", nil) }
func (l *localizer) tooltipNewItem() string  { return l.T("tooltip.newItem", nil) }
func (l *localizer) tooltipLanguage() string { return l.T("tooltip.language", nil) }
func (l *localizer) paletteActionLabel(dark bool) string {
	if dark {
		return l.T("action.palette.light", nil)
	}
	return l.T("action.palette.dark", nil)
}
func (l *localizer) paletteName(dark bool) string {
	if dark {
		return l.T("palette.webDarkTheme", nil)
	}
	return l.T("palette.webLightTheme", nil)
}
func (l *localizer) runtimeSummary(definitions, kits int) string {
	return l.T("overview.runtimeSummary", i18n.Args{"definitions": definitions, "kits": kits})
}
func (l *localizer) fontSummary(variants []string) string {
	regular, icons := "", ""
	for _, variant := range variants {
		parts := strings.SplitN(variant, "=", 2)
		if len(parts) != 2 {
			continue
		}
		switch parts[0] {
		case "regular":
			regular = parts[1]
		case "icons":
			icons = parts[1]
		}
	}
	switch {
	case regular != "" && icons != "":
		return regular + " · " + icons
	case regular != "":
		return regular
	case icons != "":
		return icons
	default:
		return l.T("workspace.fonts.default", nil)
	}
}

func (l *localizer) numberText(value float64) string {
	if l != nil && l.svc != nil {
		if text, err := l.svc.FormatNumber(value); err == nil {
			return text
		}
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func (l *localizer) percent(n int) string {
	return l.T("format.percent", i18n.Args{"value": n})
}

func (l *localizer) previewTitle(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return l.T("preview.hello", nil)
	}
	return l.T("preview.greeting", i18n.Args{"name": trimmed})
}

func (l *localizer) itemCountLabel(n int) string {
	return l.P("items.count", float64(n), nil)
}

func (l *localizer) initialTagTexts(count int) []string {
	if count < 0 {
		count = 0
	}
	if count > maxGalleryTags {
		count = maxGalleryTags
	}
	out := make([]string, count)
	for i := 0; i < count; i++ {
		if i < len(initialTagKeys) {
			out[i] = l.T(initialTagKeys[i], nil)
		} else {
			out[i] = l.T("tags.item", i18n.Args{"index": i + 1})
		}
	}
	return out
}

func (l *localizer) tabLabelAt(index int) string {
	if index < 0 || index >= len(tabLabelKeys) {
		return l.T(tabLabelKeys[0], nil)
	}
	return l.T(tabLabelKeys[index], nil)
}

func (l *localizer) appearanceLabel(key string) string {
	return l.T("appearance."+key, nil)
}

func (l *localizer) sizeLabel(key string) string {
	return l.T("size."+key, nil)
}

func (l *localizer) sizeStatusLabel(key string) string {
	return l.T("size.status."+key, nil)
}

func (l *localizer) progressLabel(tone fluent.ProgressTone) string {
	switch tone {
	case fluent.ProgressSuccess:
		return l.T("color.success", nil)
	case fluent.ProgressWarning:
		return l.T("color.warning", nil)
	case fluent.ProgressError:
		return l.T("color.error", nil)
	default:
		return l.T("color.brand", nil)
	}
}

func (l *localizer) iconLabel(name string) string {
	key := ""
	switch name {
	case fluent.IconAdd:
		key = "icon.add"
	case fluent.IconEdit:
		key = "icon.edit"
	case fluent.IconDelete:
		key = "icon.delete"
	case fluent.IconSave:
		key = "icon.save"
	case fluent.IconMore:
		key = "icon.more"
	case fluent.IconSettings:
		key = "icon.settings"
	case fluent.IconSearch:
		key = "icon.search"
	case fluent.IconRefresh:
		key = "icon.refresh"
	case fluent.IconInfo:
		key = "icon.info"
	case fluent.IconWarning:
		key = "icon.warning"
	}
	if key == "" {
		return name
	}
	return l.T(key, nil)
}

// ---- Overview -------------------------------------------------------------

func (l *localizer) overviewEntryPurpose(section string) string {
	return l.T("overview.entry."+section+".purpose", nil)
}
func (l *localizer) overviewEntryOpen() string       { return l.T("overview.entry.open", nil) }
func (l *localizer) overviewPrinciplesTitle() string { return l.T("overview.principles.title", nil) }
func (l *localizer) overviewPrinciplesPurpose() string {
	return l.T("overview.principles.purpose", nil)
}
func (l *localizer) principleTokensTitle() string { return l.T("overview.principle.tokens.title", nil) }
func (l *localizer) principleTokensBody() string  { return l.T("overview.principle.tokens.body", nil) }
func (l *localizer) principleControlsTitle() string {
	return l.T("overview.principle.controls.title", nil)
}
func (l *localizer) principleControlsBody() string {
	return l.T("overview.principle.controls.body", nil)
}
func (l *localizer) principleRuntimeTitle() string {
	return l.T("overview.principle.runtime.title", nil)
}
func (l *localizer) principleRuntimeBody() string     { return l.T("overview.principle.runtime.body", nil) }
func (l *localizer) overviewWorkspaceTitle() string   { return l.T("overview.workspace.title", nil) }
func (l *localizer) overviewWorkspacePurpose() string { return l.T("overview.workspace.purpose", nil) }
func (l *localizer) workspaceLabelStatus() string     { return l.T("overview.workspace.status", nil) }
func (l *localizer) workspaceLabelQuota() string      { return l.T("overview.workspace.quota", nil) }
func (l *localizer) workspaceLabelPalette() string    { return l.T("overview.workspace.palette", nil) }
func (l *localizer) workspaceLabelRuntime() string    { return l.T("overview.workspace.runtime", nil) }
func (l *localizer) workspaceLabelFonts() string      { return l.T("overview.workspace.fonts", nil) }
func (l *localizer) workspaceActionForm() string      { return l.T("overview.workspace.actionForm", nil) }
func (l *localizer) workspaceActionStatus() string {
	return l.T("overview.workspace.actionStatus", nil)
}
func (l *localizer) workspaceStorageCaption() string {
	return l.T("overview.workspace.storageCaption", nil)
}

// ---- Foundations ----------------------------------------------------------

func (l *localizer) foundationBrandTitle() string     { return l.T("foundations.brand.title", nil) }
func (l *localizer) foundationBrandPurpose() string   { return l.T("foundations.brand.purpose", nil) }
func (l *localizer) foundationNeutralTitle() string   { return l.T("foundations.neutral.title", nil) }
func (l *localizer) foundationNeutralPurpose() string { return l.T("foundations.neutral.purpose", nil) }
func (l *localizer) foundationStatusTitle() string    { return l.T("foundations.status.title", nil) }
func (l *localizer) foundationStatusPurpose() string  { return l.T("foundations.status.purpose", nil) }
func (l *localizer) foundationHeadingsTitle() string  { return l.T("foundations.headings.title", nil) }
func (l *localizer) foundationHeadingsPurpose() string {
	return l.T("foundations.headings.purpose", nil)
}
func (l *localizer) foundationBodiesTitle() string    { return l.T("foundations.bodies.title", nil) }
func (l *localizer) foundationBodiesPurpose() string  { return l.T("foundations.bodies.purpose", nil) }
func (l *localizer) foundationIconsTitle() string     { return l.T("foundations.icons.title", nil) }
func (l *localizer) foundationIconsPurpose() string   { return l.T("foundations.icons.purpose", nil) }
func (l *localizer) foundationIconsCaption() string   { return l.T("foundations.icons.caption", nil) }
func (l *localizer) foundationShapeTitle() string     { return l.T("foundations.shape.title", nil) }
func (l *localizer) foundationShapePurpose() string   { return l.T("foundations.shape.purpose", nil) }
func (l *localizer) foundationRadiiLabel() string     { return l.T("foundations.radii.label", nil) }
func (l *localizer) foundationShadow4Label() string   { return l.T("foundations.shadow4.label", nil) }
func (l *localizer) foundationShadow16Label() string  { return l.T("foundations.shadow16.label", nil) }
func (l *localizer) foundationIconFontPrefix() string { return l.T("foundations.iconFontPrefix", nil) }
func (l *localizer) foundationIconFallbackNote() string {
	return l.T("foundations.iconFallbackNote", nil)
}
func (l *localizer) swatchName(key string) string {
	return l.T("foundations.swatch."+key, nil)
}

// ---- Buttons --------------------------------------------------------------

func (l *localizer) buttonsMatrixTitle() string     { return l.T("buttons.matrix.title", nil) }
func (l *localizer) buttonsMatrixPurpose() string   { return l.T("buttons.matrix.purpose", nil) }
func (l *localizer) buttonsIconsTitle() string      { return l.T("buttons.icons.title", nil) }
func (l *localizer) buttonsIconsPurpose() string    { return l.T("buttons.icons.purpose", nil) }
func (l *localizer) buttonsDisabledTitle() string   { return l.T("buttons.disabled.title", nil) }
func (l *localizer) buttonsDisabledPurpose() string { return l.T("buttons.disabled.purpose", nil) }
func (l *localizer) buttonsDisabledNote() string    { return l.T("buttons.disabled.note", nil) }
func (l *localizer) buttonWithIconLabel() string    { return l.T("buttons.withIcon", nil) }
func (l *localizer) buttonIconOnlyLabel() string    { return l.T("buttons.iconOnly", nil) }
func (l *localizer) buttonNewItem() string          { return l.T("buttons.newItem", nil) }
func (l *localizer) buttonEdit() string             { return l.T("buttons.edit", nil) }
func (l *localizer) buttonDelete() string           { return l.T("buttons.delete", nil) }
func (l *localizer) buttonSave() string             { return l.T("buttons.save", nil) }

// ---- Inputs ---------------------------------------------------------------

func (l *localizer) inputsSizesTitle() string      { return l.T("inputs.sizes.title", nil) }
func (l *localizer) inputsSizesPurpose() string    { return l.T("inputs.sizes.purpose", nil) }
func (l *localizer) inputsStatesTitle() string     { return l.T("inputs.states.title", nil) }
func (l *localizer) inputsStatesPurpose() string   { return l.T("inputs.states.purpose", nil) }
func (l *localizer) inputsAreaTitle() string       { return l.T("inputs.area.title", nil) }
func (l *localizer) inputsAreaPurpose() string     { return l.T("inputs.area.purpose", nil) }
func (l *localizer) inputsFieldsTitle() string     { return l.T("inputs.fields.title", nil) }
func (l *localizer) inputsFieldsPurpose() string   { return l.T("inputs.fields.purpose", nil) }
func (l *localizer) fieldDisplayName() string      { return l.T("inputs.field.displayName", nil) }
func (l *localizer) fieldDisplayHint() string      { return l.T("inputs.field.displayHint", nil) }
func (l *localizer) fieldAPIEndpoint() string      { return l.T("inputs.field.apiEndpoint", nil) }
func (l *localizer) fieldAPIError() string         { return l.T("inputs.field.apiError", nil) }
func (l *localizer) fieldAPIInvalidValue() string  { return l.T("inputs.invalidValue", nil) }
func (l *localizer) placeholderSearch() string     { return l.T("inputs.placeholder.search", nil) }
func (l *localizer) placeholderRelease() string    { return l.T("inputs.placeholder.release", nil) }
func (l *localizer) readOnlyValue() string         { return l.T("inputs.readOnlyValue", nil) }
func (l *localizer) disabledFieldLabel() string    { return l.T("inputs.disabledFieldLabel", nil) }
func (l *localizer) inputStateDefault() string     { return l.T("inputs.state.default", nil) }
func (l *localizer) inputStatePlaceholder() string { return l.T("inputs.state.placeholder", nil) }
func (l *localizer) inputStateReadOnly() string    { return l.T("inputs.state.readOnly", nil) }
func (l *localizer) inputStateDisabled() string    { return l.T("inputs.state.disabled", nil) }
func (l *localizer) inputSizesPlaceholder() string { return l.T("inputs.sizes.placeholder", nil) }

// ---- Selection ------------------------------------------------------------

func (l *localizer) selectionCheckboxTitle() string   { return l.T("selection.checkbox.title", nil) }
func (l *localizer) selectionCheckboxPurpose() string { return l.T("selection.checkbox.purpose", nil) }
func (l *localizer) selectionRadioTitle() string      { return l.T("selection.radio.title", nil) }
func (l *localizer) selectionRadioPurpose() string    { return l.T("selection.radio.purpose", nil) }
func (l *localizer) selectionSwitchTitle() string     { return l.T("selection.switches.title", nil) }
func (l *localizer) selectionSwitchPurpose() string   { return l.T("selection.switches.purpose", nil) }
func (l *localizer) selectionRampTitle() string       { return l.T("selection.ramp.title", nil) }
func (l *localizer) selectionRampPurpose() string     { return l.T("selection.ramp.purpose", nil) }
func (l *localizer) selectionSizesLabel() string      { return l.T("selection.sizes.label", nil) }
func (l *localizer) selectionCheckEmail() string      { return l.T("selection.checkEmail", nil) }
func (l *localizer) selectionCheckDigest() string     { return l.T("selection.checkDigest", nil) }
func (l *localizer) selectionCheckMixed() string      { return l.T("selection.checkMixed", nil) }
func (l *localizer) selectionCheckLockedOn() string   { return l.T("selection.checkLockedOn", nil) }
func (l *localizer) selectionCheckLockedOff() string  { return l.T("selection.checkLockedOff", nil) }
func (l *localizer) selectionChannelStable() string   { return l.T("selection.channelStable", nil) }
func (l *localizer) selectionChannelPreview() string  { return l.T("selection.channelPreview", nil) }
func (l *localizer) selectionChannelInsider() string  { return l.T("selection.channelInsider", nil) }
func (l *localizer) selectionLockedOn() string        { return l.T("selection.lockedOn", nil) }
func (l *localizer) selectionLockedOff() string       { return l.T("selection.lockedOff", nil) }
func (l *localizer) selectionSwitchNotify() string    { return l.T("selection.switchNotify", nil) }
func (l *localizer) selectionSwitchCompact() string   { return l.T("selection.switchCompact", nil) }
func (l *localizer) selectionToggleAutosave() string  { return l.T("selection.toggleAutosave", nil) }
func (l *localizer) selectionSwitchDisabled() string  { return l.T("selection.switchDisabled", nil) }
func (l *localizer) selectionRampCheck() string       { return l.T("selection.rampCheck", nil) }
func (l *localizer) selectionRampRadio() string       { return l.T("selection.rampRadio", nil) }
func (l *localizer) selectionRampSwitch() string      { return l.T("selection.rampSwitch", nil) }

// ---- Sliders --------------------------------------------------------------

func (l *localizer) slidersBoundTitle() string    { return l.T("sliders.bound.title", nil) }
func (l *localizer) slidersBoundPurpose() string  { return l.T("sliders.bound.purpose", nil) }
func (l *localizer) slidersSizesTitle() string    { return l.T("sliders.sizes.title", nil) }
func (l *localizer) slidersSizesPurpose() string  { return l.T("sliders.sizes.purpose", nil) }
func (l *localizer) slidersStatesTitle() string   { return l.T("sliders.states.title", nil) }
func (l *localizer) slidersStatesPurpose() string { return l.T("sliders.states.purpose", nil) }
func (l *localizer) slidersSteppedLabel() string  { return l.T("sliders.stepped.label", nil) }
func (l *localizer) slidersSteppedStatus() string { return l.T("sliders.stepped.status", nil) }
func (l *localizer) slidersSteppedNote() string   { return l.T("sliders.stepped.note", nil) }
func (l *localizer) slidersSizeSlider(sizeKey string) string {
	return l.T("sliders.sizeSlider", i18n.Args{"size": l.sizeLabel(sizeKey)})
}

// ---- Progress -------------------------------------------------------------

func (l *localizer) progressDeterminateTitle() string { return l.T("progress.determinate.title", nil) }
func (l *localizer) progressDeterminatePurpose() string {
	return l.T("progress.determinate.purpose", nil)
}
func (l *localizer) progressSteppedTitle() string   { return l.T("progress.stepped.title", nil) }
func (l *localizer) progressSteppedPurpose() string { return l.T("progress.stepped.purpose", nil) }
func (l *localizer) progressIndeterminateTitle() string {
	return l.T("progress.indeterminate.title", nil)
}
func (l *localizer) progressIndeterminatePurpose() string {
	return l.T("progress.indeterminate.purpose", nil)
}
func (l *localizer) progressSpinnerTitle() string   { return l.T("progress.spinners.title", nil) }
func (l *localizer) progressSpinnerPurpose() string { return l.T("progress.spinners.purpose", nil) }
func (l *localizer) progressStepLabel() string      { return l.T("progress.step.label", nil) }
func (l *localizer) progressStepButton() string     { return l.T("progress.step.button", nil) }
func (l *localizer) progressIndeterminateLabel() string {
	return l.T("progress.indeterminate.label", nil)
}
func (l *localizer) progressSpinnerCaption() string  { return l.T("progress.spinners.caption", nil) }
func (l *localizer) progressInvertedCaption() string { return l.T("progress.inverted.caption", nil) }
func (l *localizer) progressVerticalCaption() string { return l.T("progress.vertical.caption", nil) }

// ---- Badges & dividers -----------------------------------------------------

func (l *localizer) badgesMatrixTitle() string    { return l.T("badges.matrix.title", nil) }
func (l *localizer) badgesMatrixPurpose() string  { return l.T("badges.matrix.purpose", nil) }
func (l *localizer) badgesDetailsTitle() string   { return l.T("badges.details.title", nil) }
func (l *localizer) badgesDetailsPurpose() string { return l.T("badges.details.purpose", nil) }
func (l *localizer) badgesSizesLabel() string     { return l.T("badges.sizes.label", nil) }
func (l *localizer) badgesShapesLabel() string    { return l.T("badges.shapes.label", nil) }
func (l *localizer) badgesIconsLabel() string     { return l.T("badges.icons.label", nil) }
func (l *localizer) badgesSynced() string         { return l.T("badges.synced", nil) }
func (l *localizer) badgesPending() string        { return l.T("badges.pending", nil) }
func (l *localizer) badgesInfo() string           { return l.T("badges.info", nil) }
func (l *localizer) dividersTitle() string        { return l.T("dividers.title", nil) }
func (l *localizer) dividersPurpose() string      { return l.T("dividers.purpose", nil) }
func (l *localizer) dividersVerticalA() string    { return l.T("dividers.verticalA", nil) }
func (l *localizer) dividersVerticalB() string    { return l.T("dividers.verticalB", nil) }
func (l *localizer) dividersCaption() string      { return l.T("dividers.caption", nil) }
func (l *localizer) badgeColorLabel(key string) string {
	return l.T("color."+key, nil)
}
func (l *localizer) badgeAppearanceLabel(key string) string {
	return l.T("badge.appearance."+key, nil)
}
func (l *localizer) badgeShapeLabel(key string) string {
	return l.T("badge.shape."+key, nil)
}
func (l *localizer) dividerLabel(key string) string {
	return l.T("divider."+key, nil)
}

// ---- InfoBars -------------------------------------------------------------

func (l *localizer) infoBarsTonesTitle() string      { return l.T("infobars.tones.title", nil) }
func (l *localizer) infoBarsTonesPurpose() string    { return l.T("infobars.tones.purpose", nil) }
func (l *localizer) infoBarsWrapTitle() string       { return l.T("infobars.wrapping.title", nil) }
func (l *localizer) infoBarsWrapPurpose() string     { return l.T("infobars.wrapping.purpose", nil) }
func (l *localizer) infoBarsPersistTitle() string    { return l.T("infobars.persistent.title", nil) }
func (l *localizer) infoBarsPersistPurpose() string  { return l.T("infobars.persistent.purpose", nil) }
func (l *localizer) infoBarHeadsUpTitle() string     { return l.T("infobars.headsUp.title", nil) }
func (l *localizer) infoBarHeadsUpMessage() string   { return l.T("infobars.headsUp.message", nil) }
func (l *localizer) infoBarSavedTitle() string       { return l.T("infobars.saved.title", nil) }
func (l *localizer) infoBarSavedMessage() string     { return l.T("infobars.saved.message", nil) }
func (l *localizer) infoBarWarningTitle() string     { return l.T("infobars.warning.title", nil) }
func (l *localizer) infoBarWarningMessage() string   { return l.T("infobars.warning.message", nil) }
func (l *localizer) infoBarDangerTitle() string      { return l.T("infobars.danger.title", nil) }
func (l *localizer) infoBarDangerMessage() string    { return l.T("infobars.danger.message", nil) }
func (l *localizer) infoBarWrapTitle() string        { return l.T("infobars.wrap.title", nil) }
func (l *localizer) infoBarWrapMessage() string      { return l.T("infobars.wrap.message", nil) }
func (l *localizer) infoBarPersistOkTitle() string   { return l.T("infobars.persistOk.title", nil) }
func (l *localizer) infoBarPersistOkBody() string    { return l.T("infobars.persistOk.message", nil) }
func (l *localizer) infoBarPersistInfoTitle() string { return l.T("infobars.persistInfo.title", nil) }
func (l *localizer) infoBarPersistInfoBody() string  { return l.T("infobars.persistInfo.message", nil) }

// ---- Tabs & collections ----------------------------------------------------

func (l *localizer) collectionsTabsTitle() string    { return l.T("collections.tabs.title", nil) }
func (l *localizer) collectionsTabsPurpose() string  { return l.T("collections.tabs.purpose", nil) }
func (l *localizer) collectionsKeyedTitle() string   { return l.T("collections.keyed.title", nil) }
func (l *localizer) collectionsKeyedPurpose() string { return l.T("collections.keyed.purpose", nil) }
func (l *localizer) collectionAddItem() string       { return l.T("collections.addItem", nil) }
func (l *localizer) collectionResetNote(count int) string {
	return l.P("collections.resetNote", float64(count), nil)
}
func (l *localizer) tabOwnerLabel() string    { return l.T("collections.tabOwnerLabel", nil) }
func (l *localizer) tabDetailsLabel() string  { return l.T("collections.tabDetailsLabel", nil) }
func (l *localizer) tabActivityLabel() string { return l.T("collections.tabActivityLabel", nil) }
func (l *localizer) tabPreviewHint() string   { return l.T("collections.tabPreviewHint", nil) }
func (l *localizer) tabDetailsHint() string   { return l.T("collections.tabDetailsHint", nil) }
func (l *localizer) tabLifecycleTitle() string {
	return l.T("collections.tabLifecycleTitle", nil)
}
func (l *localizer) tabLifecycleMessage() string {
	return l.T("collections.tabLifecycleMessage", nil)
}
func (l *localizer) tabPreview() string  { return l.T("collections.tab.preview", nil) }
func (l *localizer) tabDetails() string  { return l.T("collections.tab.details", nil) }
func (l *localizer) tabActivity() string { return l.T("collections.tab.activity", nil) }

// ---- Overlays & dialog -----------------------------------------------------

func (l *localizer) overlaysDialogTitle() string     { return l.T("overlays.dialog.title", nil) }
func (l *localizer) overlaysDialogPurpose() string   { return l.T("overlays.dialog.purpose", nil) }
func (l *localizer) overlaysDialogState() string     { return l.T("overlays.dialog.stateLabel", nil) }
func (l *localizer) overlaysOpenDialog() string      { return l.T("overlays.dialog.openButton", nil) }
func (l *localizer) overlaysDialogHint() string      { return l.T("overlays.dialog.hint", nil) }
func (l *localizer) overlaysTooltipTitle() string    { return l.T("overlays.tooltip.title", nil) }
func (l *localizer) overlaysTooltipPurpose() string  { return l.T("overlays.tooltip.purpose", nil) }
func (l *localizer) overlaysTooltipDefault() string  { return l.T("overlays.tooltip.default", nil) }
func (l *localizer) overlaysTooltipDelayed() string  { return l.T("overlays.tooltip.delayed", nil) }
func (l *localizer) overlaysTooltipInverted() string { return l.T("overlays.tooltip.inverted", nil) }
func (l *localizer) overlaysTooltipDefaultText() string {
	return l.T("overlays.tooltip.defaultText", nil)
}
func (l *localizer) overlaysTooltipDelayedText() string {
	return l.T("overlays.tooltip.delayedText", nil)
}
func (l *localizer) overlaysTooltipInvertedText() string {
	return l.T("overlays.tooltip.invertedText", nil)
}
func (l *localizer) overlaysTooltipHint() string   { return l.T("overlays.tooltip.hint", nil) }
func (l *localizer) dialogStateOpen() string       { return l.T("dialog.state.open", nil) }
func (l *localizer) dialogStateClosed() string     { return l.T("dialog.state.closed", nil) }
func (l *localizer) dialogTitle() string           { return l.T("dialog.title", nil) }
func (l *localizer) dialogMessage() string         { return l.T("dialog.message", nil) }
func (l *localizer) dialogConfirm() string         { return l.T("dialog.confirm", nil) }
func (l *localizer) dialogCancel() string          { return l.T("dialog.cancel", nil) }
func (l *localizer) dialogItemLabel() string       { return l.T("dialog.itemLabel", nil) }
func (l *localizer) dialogItemPlaceholder() string { return l.T("dialog.itemPlaceholder", nil) }
func (l *localizer) dialogPinLabel() string        { return l.T("dialog.pinLabel", nil) }
func (l *localizer) dialogNotifyLabel() string     { return l.T("dialog.notifyLabel", nil) }
func (l *localizer) dialogDefaultName() string     { return l.T("dialog.defaultName", nil) }
func (l *localizer) dialogFallbackName() string    { return l.T("dialog.fallbackName", nil) }

// ---- Form pattern ----------------------------------------------------------

func (l *localizer) formProfileTitle() string    { return l.T("form.profile.title", nil) }
func (l *localizer) formProfilePurpose() string  { return l.T("form.profile.purpose", nil) }
func (l *localizer) formPreviewTitle() string    { return l.T("form.preview.title", nil) }
func (l *localizer) formPreviewPurpose() string  { return l.T("form.preview.purpose", nil) }
func (l *localizer) formStateTitle() string      { return l.T("form.state.title", nil) }
func (l *localizer) formStatePurpose() string    { return l.T("form.state.purpose", nil) }
func (l *localizer) formEmailLabel() string      { return l.T("form.email.label", nil) }
func (l *localizer) formEmailHint() string       { return l.T("form.email.hint", nil) }
func (l *localizer) formNameValue() string       { return l.T("form.value.name", nil) }
func (l *localizer) formEmailValue() string      { return l.T("form.value.email", nil) }
func (l *localizer) formEndpointValue() string   { return l.T("form.value.endpoint", nil) }
func (l *localizer) formReleaseLabel() string    { return l.T("form.release.label", nil) }
func (l *localizer) formWelcomeLabel() string    { return l.T("form.welcome.label", nil) }
func (l *localizer) formDensityLabel() string    { return l.T("form.density.label", nil) }
func (l *localizer) formComfortable() string     { return l.T("form.comfortable", nil) }
func (l *localizer) formCompact() string         { return l.T("form.compact", nil) }
func (l *localizer) formNotifyLabel() string     { return l.T("form.notifications.label", nil) }
func (l *localizer) formSmallSwitch() string     { return l.T("form.smallSwitch.label", nil) }
func (l *localizer) formQuotaLabel() string      { return l.T("form.quota.label", nil) }
func (l *localizer) formSave() string            { return l.T("form.save", nil) }
func (l *localizer) formDiscard() string         { return l.T("form.discard", nil) }
func (l *localizer) formReset() string           { return l.T("form.reset", nil) }
func (l *localizer) formPreviewBody() string     { return l.T("form.preview.body", nil) }
func (l *localizer) formPreviewContinue() string { return l.T("form.preview.continue", nil) }
func (l *localizer) formPreviewLater() string    { return l.T("form.preview.later", nil) }
func (l *localizer) formPreviewHelp() string     { return l.T("form.preview.help", nil) }
func (l *localizer) formPreviewHelpTip() string  { return l.T("form.preview.helpTip", nil) }
func (l *localizer) formStatusDensity() string   { return l.T("form.status.density", nil) }
func (l *localizer) formStatusPreview() string   { return l.T("form.status.preview", nil) }
func (l *localizer) formStatusQuota() string     { return l.T("form.status.quota", nil) }
func (l *localizer) formStatusStatus() string    { return l.T("form.status.status", nil) }
func (l *localizer) formPreviewShown() string    { return l.T("form.preview.shown", nil) }
func (l *localizer) formPreviewHidden() string   { return l.T("form.preview.hidden", nil) }
func (l *localizer) formDensityComfort() string  { return l.T("form.density.comfortable", nil) }
func (l *localizer) formDensityCompact() string  { return l.T("form.density.compact", nil) }

// ---- Sync & status pattern --------------------------------------------------

func (l *localizer) statusSyncTitle() string      { return l.T("statuspage.sync.title", nil) }
func (l *localizer) statusSyncPurpose() string    { return l.T("statuspage.sync.purpose", nil) }
func (l *localizer) statusUpdateTitle() string    { return l.T("statuspage.update.title", nil) }
func (l *localizer) statusUpdatePurpose() string  { return l.T("statuspage.update.purpose", nil) }
func (l *localizer) statusNoticeTitle() string    { return l.T("statuspage.notice.title", nil) }
func (l *localizer) statusNoticePurpose() string  { return l.T("statuspage.notice.purpose", nil) }
func (l *localizer) statusSyncMessage() string    { return l.T("statuspage.sync.message", nil) }
func (l *localizer) statusUpToDate() string       { return l.T("statuspage.upToDate", nil) }
func (l *localizer) statusPending() string        { return l.T("statuspage.pending", nil) }
func (l *localizer) statusQuotaResetNote() string { return l.T("statuspage.quotaResetNote", nil) }
func (l *localizer) statusUpdateLabel() string    { return l.T("statuspage.update.label", nil) }
func (l *localizer) statusTimerNote() string      { return l.T("statuspage.timerNote", nil) }
func (l *localizer) statusNoticeHead() string     { return l.T("statuspage.notice.head", nil) }
func (l *localizer) statusNoticeBody() string     { return l.T("statuspage.notice.body", nil) }

// ---- Status descriptors and rendering -------------------------------------

func simpleStatus(key string) statusValue { return statusValue{Key: key} }

func (l *localizer) statusReady() statusValue          { return simpleStatus("status.ready") }
func (l *localizer) statusReset() statusValue          { return simpleStatus("status.reset") }
func (l *localizer) statusInfoDismiss() statusValue    { return simpleStatus("status.infoDismissed") }
func (l *localizer) statusProfileUpdated() statusValue { return simpleStatus("status.profileUpdated") }
func (l *localizer) statusEndpointUpdated() statusValue {
	return simpleStatus("status.endpointUpdated")
}
func (l *localizer) statusReleaseNotesUpdated() statusValue {
	return simpleStatus("status.releaseNotesUpdated")
}
func (l *localizer) statusWelcomeShown() statusValue  { return simpleStatus("status.welcomeShown") }
func (l *localizer) statusWelcomeHidden() statusValue { return simpleStatus("status.welcomeHidden") }
func (l *localizer) statusSaved() statusValue         { return simpleStatus("status.saved") }
func (l *localizer) statusDiscarded() statusValue     { return simpleStatus("status.discarded") }
func (l *localizer) statusPreviewContinued() statusValue {
	return simpleStatus("status.previewContinued")
}
func (l *localizer) statusRemindLater() statusValue    { return simpleStatus("status.remindLater") }
func (l *localizer) statusDialogCanceled() statusValue { return simpleStatus("status.dialogCanceled") }

func (l *localizer) statusNotifications(on bool) statusValue {
	if on {
		return simpleStatus("status.notificationsOn")
	}
	return simpleStatus("status.notificationsOff")
}

func (l *localizer) statusSmallSwitch(on bool) statusValue {
	if on {
		return simpleStatus("status.smallSwitchOn")
	}
	return simpleStatus("status.smallSwitchOff")
}

func (l *localizer) statusViewing(sectionID string) statusValue {
	return statusValue{Key: "status.viewing", Arg1: sectionID}
}

func (l *localizer) statusTab(index int) statusValue {
	return statusValue{Key: "status.viewingTab", Num: float64(index)}
}

func (l *localizer) statusIconActivated(icon string) statusValue {
	return statusValue{Key: "status.iconActivated", Arg1: icon}
}

func (l *localizer) statusIconButton(icon string) statusValue {
	return statusValue{Key: "status.iconButton", Arg1: icon}
}

func (l *localizer) statusButton(labelKey, sizeKey string) statusValue {
	return statusValue{Key: "status.button", Arg1: labelKey, Arg2: sizeKey}
}

func (l *localizer) statusToggle(labelKey string, on bool) statusValue {
	num := 0.0
	if on {
		num = 1
	}
	return statusValue{Key: "status.toggle", Arg1: labelKey, Num: num}
}

func (l *localizer) statusRadio(labelKey string) statusValue {
	return statusValue{Key: "status.radio", Arg1: labelKey}
}

func (l *localizer) statusRamp(controlKey, sizeKey string, on bool) statusValue {
	num := 0.0
	if on {
		num = 1
	}
	return statusValue{Key: "status.ramp", Arg1: controlKey, Arg2: sizeKey, Num: num}
}

func (l *localizer) statusSlider(labelKey, sizeKey string, value float64) statusValue {
	return statusValue{Key: "status.slider", Arg1: labelKey, Arg2: sizeKey, Num: value}
}

func (l *localizer) statusQuota(percent int) statusValue {
	return statusValue{Key: "status.quota", Num: float64(percent)}
}

func (l *localizer) statusStep(percent int) statusValue {
	return statusValue{Key: "status.step", Num: float64(percent)}
}

func (l *localizer) statusCreated(name string) statusValue {
	return statusValue{Key: "status.created", Arg1: name}
}

func (l *localizer) statusDensity(labelKey string) statusValue {
	return statusValue{Key: "status.density", Arg1: labelKey}
}

func (l *localizer) stateLabel(on bool) string {
	if on {
		return l.T("state.on", nil)
	}
	return l.T("state.off", nil)
}

// statusText renders a persisted status descriptor in the active locale.
func (l *localizer) statusText(s statusValue) string {
	switch s.Key {
	case "status.viewing":
		return l.T(s.Key, i18n.Args{"section": l.sectionNavByID(s.Arg1)})
	case "status.viewingTab":
		return l.T(s.Key, i18n.Args{"tab": l.tabLabelAt(int(math.Round(s.Num)))})
	case "status.iconActivated", "status.iconButton":
		return l.T(s.Key, i18n.Args{"icon": l.iconLabel(s.Arg1)})
	case "status.button":
		return l.T(s.Key, i18n.Args{
			"appearance": l.T(s.Arg1, nil),
			"size":       l.sizeStatusLabel(s.Arg2),
		})
	case "status.toggle":
		return l.T(s.Key, i18n.Args{
			"label": l.T(s.Arg1, nil),
			"state": l.stateLabel(s.Num != 0),
		})
	case "status.radio":
		return l.T(s.Key, i18n.Args{"label": l.T(s.Arg1, nil)})
	case "status.ramp":
		return l.T(s.Key, i18n.Args{
			"control": l.T(s.Arg1, nil),
			"size":    l.sizeLabel(s.Arg2),
			"state":   l.stateLabel(s.Num != 0),
		})
	case "status.slider":
		label := l.T(s.Arg1, nil)
		if s.Arg2 != "" {
			label = l.T(s.Arg1, i18n.Args{"size": l.sizeLabel(s.Arg2)})
		}
		return l.T(s.Key, i18n.Args{
			"label": label,
			"value": l.numberText(math.Round(s.Num)),
		})
	case "status.quota", "status.step":
		return l.T(s.Key, i18n.Args{"percent": l.percent(int(math.Round(s.Num)))})
	case "status.created":
		return l.T(s.Key, i18n.Args{"name": s.Arg1})
	case "status.density":
		return l.T(s.Key, i18n.Args{"density": l.T(s.Arg1, nil)})
	default:
		return l.T(s.Key, nil)
	}
}
