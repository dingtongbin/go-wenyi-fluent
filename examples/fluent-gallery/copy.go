// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"strconv"
	"strings"

	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

// Every user-visible string in the gallery lives in this file so a future
// i18n package can replace the lookup layer without touching page builders.
// Dynamic status text uses formatting helpers with the same lifetime as the
// section catalog.

const (
	sectionOverview    = "overview"
	sectionFoundations = "foundations"
	sectionButtons     = "buttons"
	sectionInputs      = "inputs"
	sectionSelection   = "selection"
	sectionSliders     = "sliders"
	sectionProgress    = "progress"
	sectionBadges      = "badges"
	sectionInfoBars    = "infobars"
	sectionCollections = "collections"
	sectionOverlays    = "overlays"
	sectionForm        = "form"
	sectionStatus      = "status"
)

type sectionCopy struct {
	ID          string
	Group       string
	Nav         string
	Icon        string
	Eyebrow     string
	Title       string
	Description string
}

// sectionCatalog is the single ordered information architecture for the shell,
// the sidebar, the router flag and the tests.
var sectionCatalog = []sectionCopy{
	{
		ID: sectionOverview, Group: "GET STARTED", Nav: "Overview", Icon: fluent.IconHome,
		Eyebrow: "OVERVIEW", Title: "Fluent 2 component gallery",
		Description: "A WinUI 3 design-system kit for wenyi: official Fluent 2 tokens, native controls and an AppStore-driven runtime.",
	},
	{
		ID: sectionFoundations, Group: "GET STARTED", Nav: "Foundations", Icon: fluent.IconBrightness,
		Eyebrow: "FOUNDATIONS", Title: "Foundations",
		Description: "Official Fluent 2 color tokens, Segoe UI Variable typography, system icon glyphs and WinUI 3 shape and elevation metrics.",
	},
	{
		ID: sectionButtons, Group: "COMPONENTS", Nav: "Buttons", Icon: fluent.IconLightning,
		Eyebrow: "COMPONENTS · ACTIONS", Title: "Buttons",
		Description: "Primary, secondary, subtle, outline and transparent actions across the shared 24/32/40 WinUI 3 size ramp and icon treatments.",
	},
	{
		ID: sectionInputs, Group: "COMPONENTS", Nav: "Text inputs", Icon: fluent.IconEdit,
		Eyebrow: "COMPONENTS · INPUTS", Title: "Text inputs",
		Description: "Single-line TextBox, multiline TextArea and Field recipes with WinUI 3 heights, focus underlines and inline validation.",
	},
	{
		ID: sectionSelection, Group: "COMPONENTS", Nav: "Selection", Icon: fluent.IconCheckmark,
		Eyebrow: "COMPONENTS · INPUTS", Title: "Selection",
		Description: "Checkbox, Radio, Switch and Toggle share the 24/32/40 control ramp, WinUI 3 indicators and Fluent state colors.",
	},
	{
		ID: sectionSliders, Group: "COMPONENTS", Nav: "Sliders", Icon: fluent.IconSort,
		Eyebrow: "COMPONENTS · INPUTS", Title: "Sliders",
		Description: "Native range input with Fluent rail, accent fill, ringed thumb, store bindings and the shared control sizes.",
	},
	{
		ID: sectionProgress, Group: "COMPONENTS", Nav: "Progress & spinners", Icon: fluent.IconSync,
		Eyebrow: "COMPONENTS · FEEDBACK", Title: "Progress & spinners",
		Description: "Determinate, indeterminate and vertical progress bars with tone and thickness recipes, plus the WinUI 3 spinner size ladder.",
	},
	{
		ID: sectionBadges, Group: "COMPONENTS", Nav: "Badges & dividers", Icon: fluent.IconFlag,
		Eyebrow: "COMPONENTS · FEEDBACK", Title: "Badges & dividers",
		Description: "Status badges across colors, appearances, sizes and shapes, with horizontal, vertical and inset dividers.",
	},
	{
		ID: sectionInfoBars, Group: "COMPONENTS", Nav: "InfoBars", Icon: fluent.IconInfo,
		Eyebrow: "COMPONENTS · FEEDBACK", Title: "InfoBars",
		Description: "Tinted WinUI 3 status surfaces with semantic icons, wrapped messages and optional dismiss actions.",
	},
	{
		ID: sectionCollections, Group: "COMPONENTS", Nav: "Tabs & collections", Icon: fluent.IconFolder,
		Eyebrow: "COMPONENTS · COLLECTIONS", Title: "Tabs & collections",
		Description: "Underline tabs with lazily built panels and keyed badge collections reconciled through the native runtime.",
	},
	{
		ID: sectionOverlays, Group: "COMPONENTS", Nav: "Dialogs & tooltips", Icon: fluent.IconPreview,
		Eyebrow: "COMPONENTS · OVERLAYS", Title: "Dialogs & tooltips",
		Description: "A modal ContentDialog with bound open state, body form and scrim, plus anchored default, delayed and inverted tooltips.",
	},
	{
		ID: sectionForm, Group: "PATTERNS", Nav: "Form pattern", Icon: fluent.IconPerson,
		Eyebrow: "PATTERNS · FORM", Title: "Form pattern",
		Description: "A profile settings form bound to the AppStore slice: fields, choices, slider and actions update the live preview.",
	},
	{
		ID: sectionStatus, Group: "PATTERNS", Nav: "Sync & status", Icon: fluent.IconUpload,
		Eyebrow: "PATTERNS · STATUS", Title: "Sync & status",
		Description: "A live workspace status pattern composing bound progress, a ticking spinner, status badges and dismissible messages.",
	},
}

func mustSectionIndex(id string) int {
	for i := range sectionCatalog {
		if sectionCatalog[i].ID == id {
			return i
		}
	}
	return 0
}

func resolveSectionArg(arg string) (int, bool) {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(arg); err == nil {
		if n >= 0 && n < len(sectionCatalog) {
			return n, true
		}
		return 0, false
	}
	for i := range sectionCatalog {
		if strings.EqualFold(sectionCatalog[i].ID, arg) {
			return i, true
		}
	}
	return 0, false
}

// legacyTabSectionIndex maps the pre-redesign --tab 0|1|2 flag to the closest
// section in the new navigation model: Overview, the Form pattern (formerly
// Controls) and Sync & status (formerly Feedback).
func legacyTabSectionIndex(tab int) int {
	switch tab {
	case 1:
		return mustSectionIndex(sectionForm)
	case 2:
		return mustSectionIndex(sectionStatus)
	default:
		return mustSectionIndex(sectionOverview)
	}
}

func resolveInitialSection(opts options) (int, error) {
	if opts.section != "" {
		if index, ok := resolveSectionArg(opts.section); ok {
			return index, nil
		}
		return 0, fmt.Errorf("unknown section %q (want an id or index 0..%d)", opts.section, len(sectionCatalog)-1)
	}
	if opts.tab < 0 || opts.tab > 2 {
		return legacyTabSectionIndex(0), fmt.Errorf("unknown legacy tab %d (want 0, 1 or 2)", opts.tab)
	}
	return legacyTabSectionIndex(opts.tab), nil
}

// ---- App bar and shell copy ------------------------------------------------

const (
	appBrandGlyph  = "F"
	appBrandTitle  = "Fluent 2"
	appBrandBadge  = "Go"
	appBrandTag    = "Component gallery"
	windowTitle    = "Fluent 2 Gallery · wenyi"
	statusReady    = "Ready"
	actionReset    = "Reset"
	actionNewItem  = "New item"
	navScrollName  = "gallery.nav.scroll"
	mainScrollName = "gallery.content.scroll"
)

func paletteActionLabel(dark bool) string {
	if dark {
		return "Light mode"
	}
	return "Dark mode"
}

const (
	tooltipPalette    = "Switch between the explicit light and dark Fluent 2 palettes"
	tooltipReset      = "Restore the default profile, storage quota, items and progress"
	tooltipNewItem    = "Open the Create item dialog"
	statusReset       = "Workspace reset"
	statusInfoDismiss = "Info bar dismissed"
)

// ---- Overview copy ---------------------------------------------------------

type overviewEntryCopy struct {
	Section string
	Eyebrow string
	Title   string
	Purpose string
}

var overviewEntries = []overviewEntryCopy{
	{sectionFoundations, "GET STARTED", "Foundations", "Tokens, typography, icons and shape metrics."},
	{sectionButtons, "COMPONENTS", "Buttons", "Appearances, sizes, icons and disabled states."},
	{sectionInputs, "COMPONENTS", "Text inputs", "Fields, text areas, validation and input states."},
	{sectionCollections, "COMPONENTS", "Tabs & collections", "Lazy tab panels and keyed item collections."},
	{sectionForm, "PATTERNS", "Form pattern", "Profile form with live preview and reset."},
	{sectionStatus, "PATTERNS", "Sync & status", "Bound progress, spinner and status messages."},
}

const (
	overviewEntryOpen = "Open section →"

	overviewPrinciplesTitle   = "Design principles"
	overviewPrinciplesPurpose = "The rules behind every example in this gallery."

	principleTokensTitle = "Tokens, not themes"
	principleTokensBody  = "Each Kit owns an explicit palette and metrics; light/dark switches between two Kits."

	principleControlsTitle = "Native controls with Fluent surfaces"
	principleControlsBody  = "Every control stays a native wenyi component with keyboard, focus, IME and accessibility intact."

	principleRuntimeTitle = "The runtime owns state"
	principleRuntimeBody  = "AppStore slices, transactions, selectors and native bindings drive controls; keyed children reconcile in one batch."

	overviewWorkspaceTitle   = "Live workspace"
	overviewWorkspacePurpose = "Values read from the gallery AppStore slice and the active runtime."

	workspaceLabelStatus    = "Status"
	workspaceLabelQuota     = "Storage quota"
	workspaceLabelPalette   = "Palette"
	workspaceLabelRuntime   = "Runtime"
	workspaceLabelFonts     = "Fonts"
	workspaceActionForm     = "Edit profile"
	workspaceActionStatus   = "View sync status"
	workspaceStorageCaption = "Bound storage quota"
)

func runtimeSummary(definitionCount, kitCount int) string {
	return fmt.Sprintf("%d definitions · %d kits", definitionCount, kitCount)
}

func paletteName(dark bool) string {
	if dark {
		return "webDarkTheme"
	}
	return "webLightTheme"
}

// fontSummary reports the loaded regular and icon faces, falling back to
// wenyi's bundled/default face when no system font files were available.
func fontSummary(variants []string) string {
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
		return "wenyi default font"
	}
}

// ---- Foundations copy ------------------------------------------------------

const (
	foundationBrandTitle     = "Brand palette"
	foundationBrandPurpose   = "Brand fills and interaction states from the active Fluent 2 palette."
	foundationNeutralTitle   = "Neutral & surface palette"
	foundationNeutralPurpose = "Background, surface and stroke tokens used by cards, controls and dividers."
	foundationStatusTitle    = "Status palette"
	foundationStatusPurpose  = "Success, warning and danger surfaces with their foreground ink."

	foundationHeadingsTitle   = "Display & heading roles"
	foundationHeadingsPurpose = "Fluent 2 title, subtitle and heading roles rendered with the loaded Segoe UI family."
	foundationBodiesTitle     = "Body & caption roles"
	foundationBodiesPurpose   = "Interface copy, metadata and captions use the 14/12px body and caption ramp."

	foundationIconsTitle   = "Icon library"
	foundationIconsPurpose = "Segoe Fluent Icons glyphs resolved through the Design icon set; named icons fall back deterministically when no icon font is installed."
	foundationIconsCaption = "Click an icon button to update the gallery status."

	foundationShapeTitle       = "Shape & elevation"
	foundationShapePurpose     = "WinUI 3 corner radii 2–16px and Fluent 2 elevation shadows for cards and surfaces."
	foundationRadiiLabel       = "Radii · 2 / 4 / 6 / 8 / 12 / 16px"
	foundationShadow4Label     = "Surface · elevation 4"
	foundationShadow16Label    = "Surface · elevation 16"
	foundationIconFontPrefix   = "Icon font · "
	foundationIconFallbackNote = "Deterministic fallback symbols"
)

type typographySample struct {
	Role   fluent.TextRole
	Meta   string
	Sample string
}

var headingSamples = []typographySample{
	{fluent.Title1, "Title1 · 32/40 · Semibold", "Fluent 2"},
	{fluent.Title2, "Title2 · 28/36 · Semibold", "Component gallery"},
	{fluent.Subtitle1, "Subtitle1 · 20/28 · Semibold", "Workspace settings"},
	{fluent.Subtitle2, "Subtitle2 · 16/22 · Semibold", "Profile details"},
}

var bodySamples = []typographySample{
	{fluent.Body2, "Body2 · 16/22 · Regular", "Sync automatically when online."},
	{fluent.Body1, "Body1 · 14/20 · Regular", "Manage your profile and storage preferences."},
	{fluent.Body1Strong, "Body1Strong · 14/20 · Semibold", "Storage quota"},
	{fluent.Caption1, "Caption1 · 12/16 · Regular", "Updated 2 minutes ago"},
	{fluent.Caption1Strong, "Caption1Strong · 12/16 · Semibold", "REQUIRED FIELD"},
}

var foundationIcons = []string{
	fluent.IconAdd, fluent.IconEdit, fluent.IconDelete, fluent.IconSave, fluent.IconMore,
	fluent.IconSettings, fluent.IconSearch, fluent.IconRefresh, fluent.IconInfo, fluent.IconWarning,
}

func statusIconActivated(name string) string { return "Icon: " + name }

// ---- Buttons copy ----------------------------------------------------------

const (
	buttonsMatrixTitle     = "Appearances & sizes"
	buttonsMatrixPurpose   = "Five appearances at small (24), medium (32) and large (40) heights; activate any button to update gallery status."
	buttonsIconsTitle      = "Icons & icon buttons"
	buttonsIconsPurpose    = "Leading icon glyphs in icon+label buttons and square icon-only buttons across appearances."
	buttonsDisabledTitle   = "Disabled states"
	buttonsDisabledPurpose = "Disabled appearances keep the shared control ramp while dropping to disabled foreground, background and border tokens."
	buttonsDisabledNote    = "Hover, pressed and focus visuals remain native."
)

var buttonAppearanceRows = []struct {
	Label      string
	Appearance fluent.ButtonAppearance
}{
	{"Primary", fluent.ButtonPrimary},
	{"Secondary", fluent.ButtonSecondary},
	{"Subtle", fluent.ButtonSubtle},
	{"Outline", fluent.ButtonOutline},
	{"Transparent", fluent.ButtonTransparent},
}

var buttonSizeColumns = []struct {
	Label string
	Size  fluent.Size
}{
	{"Small", fluent.SizeSmall},
	{"Medium", fluent.SizeMedium},
	{"Large", fluent.SizeLarge},
}

const (
	buttonWithIconLabel = "Icon + label"
	buttonIconOnlyLabel = "Icon only"
	buttonNewItem       = "New item"
	buttonEdit          = "Edit"
	buttonDelete        = "Delete"
	buttonSave          = "Save"
)

func statusButton(label, sizeName string) string {
	return fmt.Sprintf("%s %s activated", label, strings.ToLower(sizeName))
}

func statusIconButton(name string) string { return "Icon " + name + " activated" }

// ---- Text inputs copy ------------------------------------------------------

const (
	inputsSizesTitle    = "TextBox sizes"
	inputsSizesPurpose  = "Small, medium and large TextBox heights (24/32/40) from the shared input recipe."
	inputsStatesTitle   = "TextBox states"
	inputsStatesPurpose = "Default, placeholder, read-only and disabled TextBox states with native editing and focus."
	inputsAreaTitle     = "TextArea sizes"
	inputsAreaPurpose   = "Multiline minimum heights 40/52/64 with 200/260/320 maximum heights."
	inputsFieldsTitle   = "Fields & validation"
	inputsFieldsPurpose = "Field wraps labels, required markers, hints and error messages around native inputs."

	fieldDisplayName      = "Display name"
	fieldDisplayHint      = "Shown on your profile."
	fieldAPIEndpoint      = "API endpoint"
	fieldAPIError         = "Enter a valid HTTPS URL."
	fieldAPIInvalidVal    = "http://localhost:8080"
	placeholderSearch     = "Search components"
	placeholderRelease    = "Describe what changed in this release…"
	readOnlyValue         = "wenyi-fluent-2"
	disabledFieldLabel    = "Disabled field"
	inputStateDefault     = "Default"
	inputStatePlaceholder = "Placeholder"
	inputStateReadOnly    = "Read-only"
	inputStateDisabled    = "Disabled"
	inputSizesPlaceholder = "Your name"
)

// ---- Selection copy --------------------------------------------------------

const (
	selectionCheckboxTitle   = "Checkbox"
	selectionCheckboxPurpose = "Checked, unchecked, mixed and disabled states with 16/20/24px WinUI 3 indicators."
	selectionRadioTitle      = "Radio"
	selectionRadioPurpose    = "Single-choice groups with checked, unchecked and disabled options; selecting an option updates the gallery status."
	selectionSwitchTitle     = "Switches & toggles"
	selectionSwitchPurpose   = "Switch with size and disabled states; Toggle is the runtime alias definition with the same WinUI 3 track and thumb geometry."
	selectionRampTitle       = "Shared control ramp"
	selectionRampPurpose     = "Checkbox, Radio and Switch at small (24), medium (32) and large (40) sizes."
	selectionSizesLabel      = "Sizes"
	selectionCheckEmail      = "Email updates"
	selectionCheckDigest     = "Weekly digest"
	selectionCheckMixed      = "Select all"
	selectionCheckLockedOn   = "Locked on"
	selectionCheckLockedOff  = "Locked off"
	selectionChannelStable   = "Stable"
	selectionChannelPreview  = "Preview"
	selectionChannelInsider  = "Insider"
	selectionLockedOn        = "Disabled on"
	selectionLockedOff       = "Disabled off"
	selectionSwitchNotify    = "Notifications"
	selectionSwitchCompact   = "Compact layout"
	selectionToggleAutosave  = "Auto-save drafts"
	selectionSwitchDisabled  = "Disabled"
	selectionRampCheck       = "Check"
	selectionRampRadio       = "Radio"
	selectionRampSwitch      = "Switch"
)

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func statusViewing(label string) string { return "Viewing " + label }

func previewHello() string { return "Hello!" }

func previewTitle(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return previewHello()
	}
	return "Hello, " + trimmed + "!"
}

func statusToggle(label string, v bool) string {
	return fmt.Sprintf("%s: %s", label, onOff(v))
}

func statusRadio(label string) string { return "Channel: " + label }

func statusRamp(control, size string, v bool) string {
	return fmt.Sprintf("%s · %s: %s", control, size, onOff(v))
}

// ---- Sliders copy ----------------------------------------------------------

const (
	slidersBoundTitle    = "Interactive slider"
	slidersBoundPurpose  = "A native Slider bound to the AppStore slice: dragging or using the arrow keys updates the percentage, status and sync progress."
	slidersSizesTitle    = "Sizes"
	slidersSizesPurpose  = "Small, medium and large thumbs (16/20/24px) and rails (2/4/4px)."
	slidersStatesTitle   = "States & steps"
	slidersStatesPurpose = "Disabled and stepped ranges keep native keyboard control and Fluent rail geometry."
	slidersSteppedLabel  = "Stepped"
	slidersSteppedStatus = "Stepped slider"
	slidersSteppedNote   = "0–4 in steps of 1"
)

func statusSlider(label string, v float64) string {
	return fmt.Sprintf("%s: %.0f", label, v)
}

// ---- Progress copy ---------------------------------------------------------

const (
	progressDeterminateTitle     = "Determinate progress"
	progressDeterminatePurpose   = "Tone and thickness recipes: brand and error at 4px, success and warning at 2px."
	progressSteppedTitle         = "Stepped progress"
	progressSteppedPurpose       = "Activate Step progress to advance the bound storage bar through 20, 46, 72 and 94 percent."
	progressIndeterminateTitle   = "Indeterminate & vertical"
	progressIndeterminatePurpose = "Indeterminate bars use a deterministic 32% brand segment; vertical bars grow upward from the bottom edge."
	progressSpinnerTitle         = "Spinners"
	progressSpinnerPurpose       = "WinUI 3 spinner extents 16–44px with brand stroke arcs; the inverted spinner uses stroke-on-brand colors."
	progressStepLabel            = "Storage"
	progressStepButton           = "Step progress"
	progressIndeterminateLabel   = "Indeterminate"
	progressSpinnerCaption       = "Spinners advance through Tick(dt) on each rendered frame."
	progressInvertedCaption      = "Inverted spinner on a brand surface"
	progressVerticalCaption      = "Vertical bars share the 4px thickness and grow upward from the bottom edge."
)

func progressLabel(tone fluent.ProgressTone) string {
	switch tone {
	case fluent.ProgressSuccess:
		return "Success"
	case fluent.ProgressWarning:
		return "Warning"
	case fluent.ProgressError:
		return "Error"
	default:
		return "Brand"
	}
}

// ---- Badges & dividers copy ------------------------------------------------

const (
	badgesMatrixTitle    = "Badge tones & appearances"
	badgesMatrixPurpose  = "Filled, tint, outline and ghost appearances across the seven official Fluent badge colors."
	badgesDetailsTitle   = "Badge sizes, shapes & icons"
	badgesDetailsPurpose = "Small to extra-large heights, circular, rounded and square shapes, plus optional leading icons."
	badgesSizesLabel     = "Sizes"
	badgesShapesLabel    = "Shapes"
	badgesIconsLabel     = "With icons"
	badgesSynced         = "Synced"
	badgesPending        = "2 pending"
	dividersTitle        = "Dividers"
	dividersPurpose      = "Default, brand, subtle and strong horizontal dividers plus inset and vertical usage."
	dividersVerticalA    = "Section A"
	dividersVerticalB    = "Section B"
	dividersCaption      = "Horizontal dividers span the container; vertical dividers require a fixed-height row."
)

type badgeColorCopy struct {
	Label string
	Color fluent.BadgeColor
}

var badgeColorColumns = []badgeColorCopy{
	{"Brand", fluent.BadgeBrand},
	{"Danger", fluent.BadgeDanger},
	{"Success", fluent.BadgeSuccess},
	{"Warning", fluent.BadgeWarning},
	{"Severe", fluent.BadgeSevere},
	{"Important", fluent.BadgeImportant},
	{"Informative", fluent.BadgeInformative},
}

type badgeAppearanceRow struct {
	Label      string
	Appearance fluent.BadgeAppearance
}

var badgeAppearanceRows = []badgeAppearanceRow{
	{"Filled", fluent.BadgeFilled},
	{"Tint", fluent.BadgeTint},
	{"Outline", fluent.BadgeOutline},
	{"Ghost", fluent.BadgeGhost},
}

var dividerRows = []struct {
	Label      string
	Appearance fluent.DividerAppearance
	Inset      bool
}{
	{"Default", fluent.DividerDefault, false},
	{"Brand", fluent.DividerBrand, false},
	{"Subtle", fluent.DividerSubtle, false},
	{"Strong", fluent.DividerStrong, false},
	{"Inset", fluent.DividerDefault, true},
}

// ---- InfoBars copy ---------------------------------------------------------

const (
	infoBarsTonesTitle      = "Tone variants"
	infoBarsTonesPurpose    = "Info, success, warning and danger tones use matching status surfaces, borders and semantic icons; dismiss updates gallery status."
	infoBarsWrapTitle       = "Wrapping messages"
	infoBarsWrapPurpose     = "InfoBar messages wrap inside the tinted surface and grow its height while the semantic icon stays on the title line."
	infoBarsPersistTitle    = "Persistent status"
	infoBarsPersistPurpose  = "Omit Dismissible for persistent inline status that stays until the underlying state changes."
	infoBarHeadsUpTitle     = "Heads up"
	infoBarHeadsUpMessage   = "A new Fluent 2 kit version is available to install."
	infoBarSavedTitle       = "Saved"
	infoBarSavedMessage     = "Your workspace changes were saved successfully."
	infoBarWarningTitle     = "Storage almost full"
	infoBarWarningMessage   = "Only 200 MB remains on this device."
	infoBarDangerTitle      = "Deployment failed"
	infoBarDangerMessage    = "Build 42 exited with an error. Review the logs and retry."
	infoBarWrapTitle        = "Workspace sync paused"
	infoBarWrapMessage      = "Your workspace has unsynced changes from another device. Review them before continuing to avoid overwriting newer edits."
	infoBarPersistOkTitle   = "All changes saved"
	infoBarPersistOkBody    = "Your profile and notification settings are up to date."
	infoBarPersistInfoTitle = "Runtime connected"
	infoBarPersistInfoBody  = "Native bindings and keyed reconciliation are active on this page."
)

// ---- Tabs & collections copy -----------------------------------------------

const (
	collectionsTabsTitle    = "Tabs"
	collectionsTabsPurpose  = "Underline tabs track selection in runtime local state and build only the active panel; switching releases the previous panel."
	collectionsKeyedTitle   = "Keyed collection"
	collectionsKeyedPurpose = "ReconcileChildren adds and removes keyed badges in single batches while retaining existing child identities; Create in the dialog appends an item."
	collectionAddItem       = "Add item"
	collectionResetNote     = "Reset in the app bar restores the six initial items."
	tabOwnerLabel           = "Workspace owner"
	tabDetailsLabel         = "Storage quota"
	tabActivityLabel        = "Workspace items"
	tabPreviewHint          = "The selected tab panel is built on demand and released when another tab is selected."
	tabDetailsHint          = "The percentage is projected by a lazy selector bound to the AppStore slice."
	tabLifecycleTitle       = "Panel lifecycle"
	tabLifecycleMessage     = "Runtime Tabs stores the active index in local state and rebuilds only the selected panel."
	tabPreview              = "Preview"
	tabDetails              = "Details"
	tabActivity             = "Activity"
)

var tabLabels = []string{tabPreview, tabDetails, tabActivity}

func tabLabelAt(index int) string {
	if index < 0 || index >= len(tabLabels) {
		return tabLabels[0]
	}
	return tabLabels[index]
}

func itemCountLabel(n int) string {
	if n == 1 {
		return "1 item"
	}
	return fmt.Sprintf("%d items", n)
}

// ---- Overlays copy ---------------------------------------------------------

const (
	overlaysDialogTitle         = "ContentDialog"
	overlaysDialogPurpose       = "A modal dialog with a full-window scrim, bound open state, body form and confirm/cancel actions; Create adds a keyed item."
	overlaysDialogState         = "Dialog state"
	overlaysOpenDialog          = "Open dialog"
	overlaysDialogHint          = "Confirm creates the item; Cancel or Escape closes without changes."
	overlaysTooltipTitle        = "Tooltips"
	overlaysTooltipPurpose      = "Anchored tooltips open on hover or focus; the delayed variant waits 400ms and the inverted variant uses the dark surface."
	overlaysTooltipDefault      = "Default"
	overlaysTooltipDelayed      = "Delayed 400ms"
	overlaysTooltipInverted     = "Inverted"
	overlaysTooltipDefaultText  = "Anchored tooltip with default elevation."
	overlaysTooltipDelayedText  = "Opens after a short hover delay."
	overlaysTooltipInvertedText = "Inverted tooltip on a dark surface."
	overlaysTooltipHint         = "The anchor stays on the triggering button; hover or focus it to open."
	dialogStateOpen             = "Open"
	dialogStateClosed           = "Closed"
	dialogTitle                 = "Create a new item"
	dialogMessage               = "Add this Fluent 2 component to your workspace. You can change the details at any time."
	dialogConfirm               = "Create"
	dialogCancel                = "Cancel"
	dialogItemLabel             = "Item name"
	dialogItemPlaceholder       = "Item name"
	dialogPinLabel              = "Pin to sidebar"
	dialogNotifyLabel           = "Notify team"
	dialogDefaultName           = "Fluent 2 workspace"
	dialogFallbackName          = "Untitled item"
)

func statusQuota(percent int) string {
	return fmt.Sprintf("Storage quota set to %d%%", percent)
}

func statusStep(percent int) string {
	return fmt.Sprintf("Progress stepped to %d%%", percent)
}

func statusCreated(name string) string { return "Created “" + name + "”" }

// ---- Form pattern copy -----------------------------------------------------

const (
	formProfileTitle   = "Profile form"
	formProfilePurpose = "Bound to one AppStore slice: edits update the live preview, form state and app-bar status."
	formPreviewTitle   = "Live preview"
	formPreviewPurpose = "The preview title reflects the bound display name and hides when Welcome message is off."
	formStateTitle     = "Form state"
	formStatePurpose   = "Live values read from the AppStore slice while native bindings update controls inside commits."

	formEmailLabel      = "Email"
	formEmailHint       = "We'll never share your address."
	formEmailValue      = "ada@example.com"
	formNameValue       = "Ada Lovelace"
	formEndpointValue   = "http://localhost:8080"
	formReleaseLabel    = "Release notes"
	formWelcomeLabel    = "Welcome message"
	formDensityLabel    = "Density"
	formComfortable     = "Comfortable"
	formCompact         = "Compact"
	formNotifyLabel     = "Notifications"
	formSmallSwitch     = "Small switch"
	formQuotaLabel      = "Storage quota"
	formSave            = "Save"
	formDiscard         = "Discard"
	formReset           = "Reset form"
	formPreviewBody     = "Edit the profile form and this preview updates live."
	formPreviewContinue = "Continue"
	formPreviewLater    = "Later"
	formPreviewHelp     = "What's new?"
	formPreviewHelpTip  = "Fluent 2 uses shared metrics, typography, icons and color tokens across every component."
	formStatusDensity   = "Density"
	formStatusPreview   = "Preview"
	formStatusQuota     = "Storage quota"
	formStatusStatus    = "Status"
	formPreviewShown    = "Shown"
	formPreviewHidden   = "Hidden"
	formDensityComfort  = "Comfortable"
	formDensityCompact  = "Compact"
)

func statusProfileUpdated() string      { return "Profile updated" }
func statusEndpointUpdated() string     { return "Endpoint updated" }
func statusReleaseNotesUpdated() string { return "Release notes updated" }
func statusWelcomeShown() string        { return "Welcome message shown" }
func statusWelcomeHidden() string       { return "Welcome message hidden" }
func statusNotifications(on bool) string {
	if on {
		return "Notifications enabled"
	}
	return "Notifications muted"
}
func statusSmallSwitch(on bool) string {
	if on {
		return "Small switch on"
	}
	return "Small switch off"
}
func statusDensity(label string) string { return "Density: " + label }
func statusSaved() string               { return "Changes saved" }
func statusDiscarded() string           { return "Changes discarded" }
func statusPreviewContinued() string    { return "Preview continued" }
func statusRemindLater() string         { return "Remind me later" }
func statusDialogCanceled() string      { return "Dialog canceled" }

// ---- Sync & status pattern copy --------------------------------------------

const (
	statusSyncTitle      = "Sync & storage"
	statusSyncPurpose    = "A composed workspace status panel: the quota slider and progress bar share one bound value while a spinner ticks each frame."
	statusUpdateTitle    = "Update channel"
	statusUpdatePurpose  = "A page-scoped timer advances this bound update bar every 350 ms while the page is active."
	statusNoticeTitle    = "Workspace notice"
	statusNoticePurpose  = "A dismissible InfoBar reports background activity and updates the shared gallery status."
	statusSyncMessage    = "Syncing files with OneDrive…"
	statusUpToDate       = "Up to date"
	statusPending        = "2 pending"
	statusQuotaResetNote = "Bound to the AppStore slice; reset restores 62%."
	statusUpdateLabel    = "Update download"
	statusTimerNote      = "Page task timer · 350 ms"
	statusNoticeHead     = "Sync in progress"
	statusNoticeBody     = "Changes are saved locally and will sync when online."
)
