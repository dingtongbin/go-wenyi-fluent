// SPDX-License-Identifier: Apache-2.0

package fluent

// Density names an explicit metric density profile owned by a Design/Kit.
// Density affects geometry (control heights, paddings, gaps, row heights, tab
// heights, icon sizes, dialog/badge dimensions) only; it is a value recipe,
// not a theme or ambient setting.
type Density string

const (
	// ComfortableDensity is the default WinUI 3 24/32/40 control ramp with
	// 28/32/36 ListView rows and 240px default list viewport.
	ComfortableDensity Density = "comfortable"
	// CompactDensity is a desktop professional-tool density profile with a
	// 24/28/32 control ramp, tighter paddings/gaps, 14/16/20 icon sizes and
	// 24/28/32 ListView rows while keeping 24px minimum interactive heights.
	CompactDensity Density = "compact"
)

func normalizeDensity(d Density) Density {
	if d == CompactDensity {
		return CompactDensity
	}
	return ComfortableDensity
}

// ComfortableMetrics returns the default WinUI 3 / Fluent 2 metrics (identical
// to WinUIMetrics) tagged with ComfortableDensity.
func ComfortableMetrics() Metrics {
	return WinUIMetrics()
}

// MetricsForDensity resolves the complete explicit Metrics value for a density
// profile. Unknown density names fall back to ComfortableDensity.
func MetricsForDensity(density Density) Metrics {
	if normalizeDensity(density) == CompactDensity {
		return CompactMetrics()
	}
	return WinUIMetrics()
}

// WithDensity returns a Kit option that sets the explicit density profile on
// the Kit's Design, replacing the full Metrics value with the density recipe.
// Palette, icons, fonts and appearance are preserved.
func WithDensity(density Density) Option {
	return func(k *Kit) {
		if k != nil {
			k.design = k.design.WithDensity(density)
		}
	}
}

// WithDensity returns a copy of the Design with its Metrics replaced by the
// complete recipe for density. Palette, icons, fonts and appearance are
// preserved; the original Design is unchanged.
func (d Design) WithDensity(density Density) Design {
	d = d.clone()
	d.Metrics = MetricsForDensity(density)
	return normalizeDesign(d)
}

// Density returns the explicit density profile recorded on the Kit's Design.
func (k *Kit) Density() Density {
	if k == nil {
		return ComfortableDensity
	}
	return normalizeDensity(k.design.Metrics.Density)
}

// WithDensity returns a derived Kit with the same namespace, palette, icons,
// fonts, appearance and installed-App font registry but the complete Metrics
// recipe for density. The original Kit is unchanged.
func (k *Kit) WithDensity(density Density) *Kit {
	if k == nil {
		return New(WithDensity(density))
	}
	return k.WithDesign(k.design.WithDensity(density))
}

// CompactMetrics returns the complete explicit compact desktop-tool metrics
// profile. Control heights stay on a 24/28/32 ramp (never below the 24px
// accessible target), icon sizes are 14/16/20, ListView rows are 24/28/32 with
// a 200px default viewport, tabs are 24/36/44, badges are 16/20/24/28 and
// dialog/tooltip/infobar chrome is tightened coherently.
func CompactMetrics() Metrics {
	m := WinUIMetrics()
	m.Density = CompactDensity
	m.Icon = IconMetrics{Small: 14, Medium: 16, Large: 20}
	m.Button = ButtonMetrics{
		Sizes: SizeRamp{
			Small: SizeSpec{
				Height: 24, MinWidth: 48, PaddingV: 3, PaddingH: SpacingSNudge, Radius: RadiusMedium,
				Role: Caption1, IconSize: 14, IconGap: SpacingXS,
			},
			Medium: SizeSpec{
				Height: 28, MinWidth: 64, PaddingV: 3, PaddingH: SpacingS, Radius: RadiusMedium,
				Role: Body1Strong, IconSize: 16, IconGap: SpacingXS,
			},
			Large: SizeSpec{
				Height: 32, MinWidth: 80, PaddingV: SpacingXS, PaddingH: SpacingMNudge, Radius: RadiusMedium,
				Role: Subtitle2, IconSize: 20, IconGap: SpacingSNudge,
			},
		},
		BorderWidth: StrokeThin,
	}
	m.Input = InputMetrics{
		Sizes: SizeRamp{
			Small: SizeSpec{
				Height: 24, MinWidth: 140, PaddingV: 0, PaddingH: SpacingSNudge, Radius: RadiusMedium,
				Role: Caption1, IconSize: 14,
			},
			Medium: SizeSpec{
				Height: 28, MinWidth: 140, PaddingV: 0, PaddingH: SpacingS, Radius: RadiusMedium,
				Role: Body1, IconSize: 16,
			},
			Large: SizeSpec{
				Height: 32, MinWidth: 140, PaddingV: 0, PaddingH: SpacingM, Radius: RadiusMedium,
				Role: Body2, IconSize: 20,
			},
		},
		MinWidth:       140,
		BorderWidth:    StrokeThin,
		FocusUnderline: StrokeThick,
	}
	m.TextArea = TextAreaMetrics{
		Sizes: SizeRamp{
			Small: SizeSpec{
				Height: 32, MinWidth: 140, PaddingV: SpacingXXS, PaddingH: SpacingSNudge, Radius: RadiusMedium,
				Role: Caption1, IconSize: 14,
			},
			Medium: SizeSpec{
				Height: 40, MinWidth: 140, PaddingV: 3, PaddingH: SpacingS, Radius: RadiusMedium,
				Role: Body1, IconSize: 16,
			},
			Large: SizeSpec{
				Height: 48, MinWidth: 140, PaddingV: SpacingXS, PaddingH: SpacingMNudge, Radius: RadiusMedium,
				Role: Body2, IconSize: 20,
			},
		},
		MaxHeightSmall:  160,
		MaxHeightMedium: 220,
		MaxHeightLarge:  280,
		MinWidth:        140,
		BorderWidth:     StrokeThin,
		FocusUnderline:  StrokeThick,
	}
	m.Choice = ChoiceMetrics{
		Small: ChoiceSize{
			Height: 24, Indicator: 16, GlyphSize: 12, Inset: SpacingSNudge, Gap: SpacingSNudge,
			Radius: RadiusMedium, Role: Caption1,
		},
		Medium: ChoiceSize{
			Height: 28, Indicator: 18, GlyphSize: 13, Inset: SpacingSNudge, Gap: SpacingSNudge,
			Radius: RadiusMedium, Role: Body1,
		},
		Large: ChoiceSize{
			Height: 32, Indicator: 20, GlyphSize: 14, Inset: SpacingSNudge, Gap: SpacingSNudge,
			Radius: RadiusMedium, Role: Body2,
		},
	}
	m.Switch = SwitchMetrics{
		Small: SwitchSize{
			Height: 24, TrackWidth: 32, TrackHeight: 16, ThumbSize: 14,
			Inset: SpacingSNudge, Gap: SpacingSNudge, Role: Caption1,
		},
		Medium: SwitchSize{
			Height: 28, TrackWidth: 36, TrackHeight: 18, ThumbSize: 16,
			Inset: SpacingSNudge, Gap: SpacingSNudge, Role: Body1,
		},
		Large: SwitchSize{
			Height: 32, TrackWidth: 40, TrackHeight: 20, ThumbSize: 18,
			Inset: SpacingSNudge, Gap: SpacingSNudge, Role: Body2,
		},
		Radius: RadiusMedium,
	}
	m.Slider = SliderMetrics{
		Small:        SliderSize{Height: 24, Thumb: 16, Rail: 2, InnerRadius: 5},
		Medium:       SliderSize{Height: 28, Thumb: 18, Rail: 3, InnerRadius: 5},
		Large:        SliderSize{Height: 32, Thumb: 20, Rail: 4, InnerRadius: 6},
		MinWidth:     100,
		DefaultWidth: 200,
		Radius:       RadiusMedium,
	}
	m.Progress = ProgressMetrics{
		ThicknessMedium:               progressThicknessMedium,
		ThicknessLarge:                3,
		Radius:                        RadiusMedium,
		VerticalDefaultHeight:         120,
		IndeterminateFraction:         0.32,
		IndeterminateVerticalFraction: 0.30,
	}
	m.Spinner = SpinnerMetrics{
		DefaultSize:     28,
		MinSize:         8,
		MaxSize:         128,
		StrokeSmall:     StrokeThick,
		StrokeMedium:    StrokeThicker,
		StrokeLarge:     StrokeThickest,
		SweepDegrees:    235,
		SizeMediumLimit: spinnerSmall,
		SizeLargeLimit:  spinnerExtraLarge,
	}
	m.Badge = BadgeMetrics{
		Small: BadgeSize{
			Height: 16, MinWidth: 16, PaddingH: 3,
			IconSize: 8, Role: Caption2Strong,
		},
		Medium: BadgeSize{
			Height: 20, MinWidth: 20, PaddingH: SpacingXS,
			IconSize: 10, Role: Caption1Strong,
		},
		Large: BadgeSize{
			Height: 24, MinWidth: 24, PaddingH: 5,
			IconSize: 14, Role: Caption1Strong,
		},
		ExtraLarge: BadgeSize{
			Height: 28, MinWidth: 28, PaddingH: SpacingSNudge,
			IconSize: 16, Role: Body1Strong,
		},
		IconGap:     SpacingXXS,
		BorderWidth: StrokeThin,
	}
	m.Tag = TagMetrics{
		Small:       TagSize{Height: 20, PaddingH: 6, IconSize: 12, Radius: RadiusMedium, Role: Caption1},
		Medium:      TagSize{Height: 24, PaddingH: 8, IconSize: 14, Radius: RadiusMedium, Role: Body1},
		Large:       TagSize{Height: 28, PaddingH: 10, IconSize: 16, Radius: RadiusMedium, Role: Body1},
		IconGap:     SpacingXXS,
		BorderWidth: StrokeThin,
	}
	m.Avatar = AvatarMetrics{
		Small: 20, Medium: 24, Large: 32,
		PresenceSmall: 8, PresenceMedium: 10, PresenceLarge: 12,
	}
	m.Skeleton = SkeletonMetrics{
		TextHeight: 10, CircleSize: 24, LineGap: 6, Radius: RadiusMedium,
	}
	m.Expander = ExpanderMetrics{
		HeaderHeight: 40, PaddingH: SpacingMNudge, BodyPadding: SpacingM,
		Radius: RadiusMedium, IconSize: 16, ChevronSize: 14,
	}
	m.Card = CardMetrics{
		Small:            CardSize{Padding: SpacingSNudge, Radius: RadiusSmall},
		Medium:           CardSize{Padding: SpacingS, Radius: RadiusMedium},
		Large:            CardSize{Padding: SpacingM, Radius: RadiusLarge},
		BorderWidth:      StrokeThin,
		DefaultElevation: ShadowLevel4,
		HoverElevation:   ShadowLevel8,
		SurfaceRadius:    RadiusLarge,
		SurfacePadding:   SpacingM,
		SurfaceElevation: ShadowLevel4,
	}
	m.Tabs = TabsMetrics{
		Small: TabSize{
			Height: 24, PaddingV: SpacingXXS, PaddingH: SpacingSNudge,
			UnderlineHeight: StrokeThick, UnderlineInset: SpacingXS,
			IconSize: 14, IconGap: SpacingXXS,
			Role: Caption1, SelectedRole: Caption1Strong,
		},
		Medium: TabSize{
			Height: 36, PaddingV: SpacingSNudge, PaddingH: SpacingMNudge,
			UnderlineHeight: StrokeThick, UnderlineInset: SpacingS,
			IconSize: 16, IconGap: SpacingXS,
			Role: Body1, SelectedRole: Body1Strong,
		},
		Large: TabSize{
			Height: 44, PaddingV: SpacingS, PaddingH: SpacingMNudge,
			UnderlineHeight: StrokeThicker, UnderlineInset: SpacingS,
			IconSize: 20, IconGap: SpacingXS,
			Role: Body2, SelectedRole: Subtitle2,
		},
		StripGap:    0,
		ContentGap:  SpacingS,
		BorderWidth: StrokeThin,
		Radius:      RadiusMedium,
		CloseSize:   16,
	}
	m.Field = FieldMetrics{
		LabelPadV:      SpacingXXS,
		LabelMarginB:   SpacingXXS,
		HintPadV:       SpacingXXS,
		HintMarginT:    SpacingXXS,
		SlotGap:        SpacingXS,
		RequiredMarker: " *",
	}
	m.InfoBar = InfoBarMetrics{
		MinHeight:            40,
		PaddingV:             SpacingS,
		PaddingH:             SpacingM,
		IconSize:             16,
		IconGap:              12,
		TextGap:              SpacingXXS,
		DismissSize:          24,
		Radius:               RadiusMedium,
		BorderWidth:          StrokeThin,
		HorizontalGap:        6,
		ActionGap:            8,
		HorizontalBreakpoint: 420,
	}
	m.Dialog = DialogMetrics{
		DefaultWidth:   420,
		MaxWidth:       480,
		Padding:        SpacingL,
		Radius:         RadiusXLarge,
		BorderWidth:    dialogBorderWidth,
		ContentGap:     SpacingM,
		ActionsGap:     SpacingS,
		ActionsMarginT: 0,
		TitleRole:      Subtitle1,
		MessageRole:    Body1,
		Elevation:      ShadowLevel64,
	}
	m.Tooltip = TooltipMetrics{
		PaddingTop:    SpacingXS,
		PaddingRight:  SpacingS,
		PaddingBottom: SpacingSNudge,
		PaddingLeft:   SpacingS,
		MaxWidth:      320,
		Radius:        RadiusMedium,
		BorderWidth:   StrokeThin,
		Elevation:     ShadowLevel8,
	}
	m.Divider = DividerMetrics{
		Thickness: StrokeThin,
		Inset:     SpacingS,
	}
	m.ListView = ListViewMetrics{
		Small:         ListViewSize{ItemHeight: 24, Role: Body1},
		Medium:        ListViewSize{ItemHeight: 28, Role: Body1},
		Large:         ListViewSize{ItemHeight: 32, Role: Body1},
		DefaultHeight: 200,
	}
	m.Menu = MenuMetrics{
		Small:              MenuSize{ItemHeight: 24, PaddingH: 6, IconSize: 14, IconGap: 6, Role: Caption1},
		Medium:             MenuSize{ItemHeight: 28, PaddingH: 8, IconSize: 16, IconGap: 6, Role: Body1},
		Large:              MenuSize{ItemHeight: 32, PaddingH: 10, IconSize: 20, IconGap: 8, Role: Body2},
		PopupPadding:       2,
		BorderWidth:        StrokeThin,
		Radius:             RadiusMedium,
		MinWidth:           100,
		MaxWidth:           340,
		SeparatorHeight:    7,
		SeparatorInset:     6,
		SubmenuChevronSize: 10,
		SubmenuGap:         2,
		Elevation:          ShadowLevel8,
	}
	m.CommandBar = CommandBarMetrics{
		PaddingH:        6,
		Gap:             2,
		SeparatorWidth:  7,
		SeparatorHeight: 16,
	}
	m.Popover = PopoverMetrics{
		Padding:     8,
		Radius:      6,
		BorderWidth: StrokeThin,
		Elevation:   ShadowLevel16,
		Offset:      6,
		ArrowSize:   8,
	}
	m.Toast = ToastMetrics{
		Width:          320,
		Padding:        8,
		Gap:            8,
		Radius:         6,
		BorderWidth:    StrokeThin,
		Elevation:      ShadowLevel16,
		IconSize:       16,
		Margin:         12,
		Spacing:        6,
		ProgressHeight: 3,
		DismissSize:    24,
		ActionHeight:   24,
		ActionPaddingH: 6,
	}
	m.Drawer = DrawerMetrics{
		Width:           280,
		MinWidth:        200,
		MaxWidth:        420,
		Padding:         12,
		HeaderMinHeight: 40,
		FooterPadding:   8,
		BorderWidth:     StrokeThin,
		Radius:          0,
		Elevation:       ShadowLevel16,
		CloseSize:       28,
	}
	m.NavigationView = NavigationViewMetrics{
		PaneWidth:         240,
		CompactWidth:      40,
		ItemHeight:        28,
		ItemRadius:        RadiusMedium,
		ItemPaddingH:      6,
		IconSize:          16,
		IconGap:           8,
		PanePadding:       2,
		HeaderHeight:      32,
		GroupHeaderHeight: 24,
		IndicatorWidth:    3,
		IndicatorInset:    2,
		ToggleSize:        28,
		Breakpoint:        640,
	}
	m.Breadcrumb = BreadcrumbMetrics{
		SeparatorSize: 14,
		Gap:           1,
		PaddingH:      2,
	}
	m.TeachingTip = TeachingTipMetrics{
		Width:       280,
		MaxWidth:    420,
		Padding:     12,
		Gap:         8,
		Radius:      6,
		BorderWidth: StrokeThin,
		Elevation:   ShadowLevel16,
		IconSize:    16,
		ArrowSize:   8,
		Offset:      6,
		CloseSize:   28,
	}
	m.TreeView = TreeViewMetrics{
		RowHeight:     28,
		Indent:        14,
		ChevronSize:   10,
		IconSize:      14,
		Gap:           4,
		PaddingH:      6,
		BadgeHeight:   18,
		Radius:        4,
		BorderWidth:   StrokeThin,
		DefaultHeight: 200,
	}
	m.DataGrid = DataGridMetrics{
		RowHeight:                 28,
		HeaderHeight:              32,
		DefaultColumnWidth:        120,
		MinColumnWidth:            40,
		MaxColumnWidth:            0,
		CellPaddingH:              6,
		CellPaddingV:              2,
		DefaultHeight:             200,
		BorderWidth:               StrokeThin,
		Radius:                    4,
		ResizeHandleWidth:         6,
		SortIconSize:              12,
		FilterButtonSize:          18,
		FilterPopupWidth:          200,
		ColumnResizeStep:          12,
		HorizontalScrollbarHeight: 10,
	}
	m.Scrollbar = ScrollbarMetrics{
		Thickness: 10,
		Radius:    5,
	}
	return m
}
