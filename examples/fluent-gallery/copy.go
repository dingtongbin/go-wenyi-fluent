// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"strconv"
	"strings"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
)

// This file owns the structural gallery catalog only: section IDs, icon
// assignments, grouping keys, option keys and sample-key metadata. All
// user-visible prose lives in the embedded i18n catalogs and is accessed
// through an instance-owned localizer; no package-global English copy state
// exists.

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
	sectionCatalogPage = "catalog"
	sectionOverlays    = "overlays"
	sectionForm        = "form"
	sectionStatus      = "status"
	sectionData        = "data"
	sectionNavigation  = "navigation"
	sectionPickers     = "pickers"
	sectionFeedback    = "feedback"
	sectionEngine      = "engine"
)

const (
	localeEnglish = "en"
	localeChinese = "zh-Hans"
)

type sectionCopy struct {
	ID       string
	GroupKey string
	Icon     string
}

// sectionCatalog is the single ordered information architecture for the shell,
// the sidebar, the router flag and the tests.
var sectionCatalog = []sectionCopy{
	{ID: sectionOverview, GroupKey: "nav.group.getStarted", Icon: fluent.IconHome},
	{ID: sectionFoundations, GroupKey: "nav.group.getStarted", Icon: fluent.IconBrightness},
	{ID: sectionButtons, GroupKey: "nav.group.components", Icon: fluent.IconLightning},
	{ID: sectionInputs, GroupKey: "nav.group.components", Icon: fluent.IconEdit},
	{ID: sectionSelection, GroupKey: "nav.group.components", Icon: fluent.IconCheckmark},
	{ID: sectionSliders, GroupKey: "nav.group.components", Icon: fluent.IconSort},
	{ID: sectionProgress, GroupKey: "nav.group.components", Icon: fluent.IconSync},
	{ID: sectionBadges, GroupKey: "nav.group.components", Icon: fluent.IconFlag},
	{ID: sectionInfoBars, GroupKey: "nav.group.components", Icon: fluent.IconInfo},
	{ID: sectionCollections, GroupKey: "nav.group.components", Icon: fluent.IconFolder},
	{ID: sectionCatalogPage, GroupKey: "nav.group.components", Icon: fluent.IconDocument},
	{ID: sectionOverlays, GroupKey: "nav.group.components", Icon: fluent.IconPreview},
	{ID: sectionForm, GroupKey: "nav.group.patterns", Icon: fluent.IconPerson},
	{ID: sectionStatus, GroupKey: "nav.group.patterns", Icon: fluent.IconUpload},
	{ID: sectionData, GroupKey: "nav.group.showcases", Icon: fluent.IconFavoriteList},
	{ID: sectionNavigation, GroupKey: "nav.group.showcases", Icon: fluent.IconPreview},
	{ID: sectionPickers, GroupKey: "nav.group.showcases", Icon: fluent.IconFilter},
	{ID: sectionFeedback, GroupKey: "nav.group.showcases", Icon: fluent.IconInfo},
	{ID: sectionEngine, GroupKey: "nav.group.showcases", Icon: fluent.IconCode},
}

func isKnownSectionID(id string) bool {
	for i := range sectionCatalog {
		if sectionCatalog[i].ID == id {
			return true
		}
	}
	return false
}

func sectionID(index int) string {
	if index < 0 || index >= len(sectionCatalog) {
		return sectionCatalog[0].ID
	}
	return sectionCatalog[index].ID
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
// section in the current navigation model: Overview, the Form pattern
// (formerly Controls) and Sync & status (formerly Feedback).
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

func legacyTabExplicit(opts options) bool {
	return opts.tabSet || opts.tab != 0
}

// resolveInitialSection resolves only the legacy CLI option fields without a
// config service. Runtime startup resolves the section through the config
// service instead; this helper remains the pure flag-mapping contract.
func resolveInitialSection(opts options) (int, error) {
	return resolveInitialSectionFrom(opts, "")
}

func resolveInitialSectionFrom(opts options, configSection string) (int, error) {
	if opts.section != "" {
		if index, ok := resolveSectionArg(opts.section); ok {
			return index, nil
		}
		return 0, fmt.Errorf("unknown section %q (want an id or index 0..%d)", opts.section, len(sectionCatalog)-1)
	}
	if legacyTabExplicit(opts) {
		if opts.tab < 0 || opts.tab > 2 {
			return 0, fmt.Errorf("unknown legacy tab %d (want 0, 1 or 2)", opts.tab)
		}
		return legacyTabSectionIndex(opts.tab), nil
	}
	if configSection != "" {
		if index, ok := resolveSectionArg(configSection); ok {
			return index, nil
		}
		return 0, fmt.Errorf("unknown section %q (want a known section id)", configSection)
	}
	return legacyTabSectionIndex(0), nil
}

// overviewEntrySections lists the quick-entry cards in display order. Their
// eyebrow and title come from the section catalog; only the purpose is unique.
var overviewEntrySections = []string{
	sectionFoundations,
	sectionButtons,
	sectionInputs,
	sectionCollections,
	sectionForm,
	sectionStatus,
}

type buttonAppearanceRow struct {
	Key        string
	Appearance fluent.ButtonAppearance
}

var buttonAppearanceRows = []buttonAppearanceRow{
	{Key: "primary", Appearance: fluent.ButtonPrimary},
	{Key: "secondary", Appearance: fluent.ButtonSecondary},
	{Key: "subtle", Appearance: fluent.ButtonSubtle},
	{Key: "outline", Appearance: fluent.ButtonOutline},
	{Key: "transparent", Appearance: fluent.ButtonTransparent},
}

type buttonSizeColumn struct {
	Key  string
	Size fluent.Size
}

var buttonSizeColumns = []buttonSizeColumn{
	{Key: "small", Size: fluent.SizeSmall},
	{Key: "medium", Size: fluent.SizeMedium},
	{Key: "large", Size: fluent.SizeLarge},
}

type typographySample struct {
	Role      fluent.TextRole
	MetaKey   string
	SampleKey string
}

var headingSamples = []typographySample{
	{fluent.Title1, "foundations.heading.title1.meta", "foundations.heading.title1.sample"},
	{fluent.Title2, "foundations.heading.title2.meta", "foundations.heading.title2.sample"},
	{fluent.Subtitle1, "foundations.heading.subtitle1.meta", "foundations.heading.subtitle1.sample"},
	{fluent.Subtitle2, "foundations.heading.subtitle2.meta", "foundations.heading.subtitle2.sample"},
}

var bodySamples = []typographySample{
	{fluent.Body2, "foundations.body.body2.meta", "foundations.body.body2.sample"},
	{fluent.Body1, "foundations.body.body1.meta", "foundations.body.body1.sample"},
	{fluent.Body1Strong, "foundations.body.body1strong.meta", "foundations.body.body1strong.sample"},
	{fluent.Caption1, "foundations.body.caption1.meta", "foundations.body.caption1.sample"},
	{fluent.Caption1Strong, "foundations.body.caption1strong.meta", "foundations.body.caption1strong.sample"},
}

var foundationIcons = []string{
	fluent.IconAdd, fluent.IconEdit, fluent.IconDelete, fluent.IconSave, fluent.IconMore,
	fluent.IconSettings, fluent.IconSearch, fluent.IconRefresh, fluent.IconInfo, fluent.IconWarning,
}

var badgeColorColumns = []struct {
	Key   string
	Color fluent.BadgeColor
}{
	{"brand", fluent.BadgeBrand},
	{"danger", fluent.BadgeDanger},
	{"success", fluent.BadgeSuccess},
	{"warning", fluent.BadgeWarning},
	{"severe", fluent.BadgeSevere},
	{"important", fluent.BadgeImportant},
	{"informative", fluent.BadgeInformative},
}

var badgeAppearanceRows = []struct {
	Key        string
	Appearance fluent.BadgeAppearance
}{
	{"filled", fluent.BadgeFilled},
	{"tint", fluent.BadgeTint},
	{"outline", fluent.BadgeOutline},
	{"ghost", fluent.BadgeGhost},
}

var dividerRows = []struct {
	Key        string
	Appearance fluent.DividerAppearance
	Inset      bool
}{
	{"default", fluent.DividerDefault, false},
	{"brand", fluent.DividerBrand, false},
	{"subtle", fluent.DividerSubtle, false},
	{"strong", fluent.DividerStrong, false},
	{"inset", fluent.DividerDefault, true},
}

var initialTagKeys = []string{
	"tags.initial.0",
	"tags.initial.1",
	"tags.initial.2",
	"tags.initial.3",
	"tags.initial.4",
	"tags.initial.5",
}

var tabLabelKeys = []string{
	"collections.tab.preview",
	"collections.tab.details",
	"collections.tab.activity",
}
