// SPDX-License-Identifier: Apache-2.0

package fluent

// Metrics is the explicit, data-driven WinUI 3 / Fluent 2 geometry and
// typography ramp used by every component in a Kit. Components derive their
// heights, paddings, radii, icon sizes, gaps and line boxes from these values
// instead of repeating literals. A Design embeds one Metrics value; callers can
// copy WinUIMetrics(), adjust individual fields, and pass it with WithDesign to
// create a locally customized design without any global state.
type Metrics struct {
	Density        Density
	FocusRingWidth float32

	Icon           IconMetrics
	Button         ButtonMetrics
	Input          InputMetrics
	TextArea       TextAreaMetrics
	Choice         ChoiceMetrics
	Switch         SwitchMetrics
	Slider         SliderMetrics
	Progress       ProgressMetrics
	Spinner        SpinnerMetrics
	Badge          BadgeMetrics
	Tag            TagMetrics
	Avatar         AvatarMetrics
	Skeleton       SkeletonMetrics
	Expander       ExpanderMetrics
	Card           CardMetrics
	Tabs           TabsMetrics
	Field          FieldMetrics
	InfoBar        InfoBarMetrics
	Dialog         DialogMetrics
	Tooltip        TooltipMetrics
	Divider        DividerMetrics
	ListView       ListViewMetrics
	Menu           MenuMetrics
	CommandBar     CommandBarMetrics
	Popover        PopoverMetrics
	Toast          ToastMetrics
	Drawer         DrawerMetrics
	NavigationView NavigationViewMetrics
	Breadcrumb     BreadcrumbMetrics
	TeachingTip    TeachingTipMetrics
	TreeView       TreeViewMetrics
	DataGrid       DataGridMetrics
	Scrollbar      ScrollbarMetrics
}

// SizeSpec is one step of a shared control size ramp. Height, paddings and
// radius follow the official WinUI 3 / Fluent 2 control sizes 24/32/40.
type SizeSpec struct {
	Height   float32
	MinWidth float32
	PaddingV float32
	PaddingH float32
	Radius   float32
	Role     TextRole
	IconSize float32
	IconGap  float32
}

// SizeRamp holds small, medium and large size specifications.
type SizeRamp struct {
	Small  SizeSpec
	Medium SizeSpec
	Large  SizeSpec
}

// For returns the specification for a normalized Size.
func (r SizeRamp) For(size Size) SizeSpec {
	switch normalizeSize(size) {
	case SizeSmall:
		return r.Small
	case SizeLarge:
		return r.Large
	default:
		return r.Medium
	}
}

// IconMetrics defines the standalone Icon size ramp (16/20/24px) shared with
// the control icon sizes.
type IconMetrics struct {
	Small  float32
	Medium float32
	Large  float32
}

// For returns the pixel size for a normalized Size.
func (m IconMetrics) For(size Size) float32 {
	switch normalizeSize(size) {
	case SizeSmall:
		if m.Small > 0 {
			return m.Small
		}
	case SizeLarge:
		if m.Large > 0 {
			return m.Large
		}
	default:
		if m.Medium > 0 {
			return m.Medium
		}
	}
	if m.Medium > 0 {
		return m.Medium
	}
	return 20
}

// ButtonMetrics defines the shared Button ramp (useButtonStyles.styles.ts).
type ButtonMetrics struct {
	Sizes       SizeRamp
	BorderWidth float32
}

// InputMetrics defines the shared TextBox ramp (useInputStyles.styles.ts).
type InputMetrics struct {
	Sizes          SizeRamp
	MinWidth       float32
	BorderWidth    float32
	FocusUnderline float32
}

// TextAreaMetrics defines the shared TextArea ramp (useTextareaStyles.styles.ts).
type TextAreaMetrics struct {
	Sizes           SizeRamp
	MaxHeightSmall  float32
	MaxHeightMedium float32
	MaxHeightLarge  float32
	MinWidth        float32
	BorderWidth     float32
	FocusUnderline  float32
}

// ChoiceSize is the shared geometry for Checkbox and Radio at one size step.
type ChoiceSize struct {
	Height    float32
	Indicator float32
	GlyphSize float32
	Inset     float32
	Gap       float32
	Radius    float32
	Role      TextRole
}

// ChoiceMetrics defines Checkbox/Radio geometry. Medium indicators match the
// WinUI 3 20px box while keeping the 24/32/40 control height ramp.
type ChoiceMetrics struct {
	Small  ChoiceSize
	Medium ChoiceSize
	Large  ChoiceSize
}

// For returns the choice geometry for a normalized Size.
func (m ChoiceMetrics) For(size Size) ChoiceSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// SwitchSize is the shared geometry for ToggleSwitch at one size step.
type SwitchSize struct {
	Height      float32
	TrackWidth  float32
	TrackHeight float32
	ThumbSize   float32
	Inset       float32
	Gap         float32
	Role        TextRole
}

// SwitchMetrics defines ToggleSwitch geometry.
type SwitchMetrics struct {
	Small  SwitchSize
	Medium SwitchSize
	Large  SwitchSize
	Radius float32
}

// For returns the switch geometry for a normalized Size.
func (m SwitchMetrics) For(size Size) SwitchSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// SliderSize is the shared geometry for Slider at one size step.
type SliderSize struct {
	Height      float32
	Thumb       float32
	Rail        float32
	InnerRadius float32
}

// SliderMetrics defines Slider geometry.
type SliderMetrics struct {
	Small        SliderSize
	Medium       SliderSize
	Large        SliderSize
	MinWidth     float32
	DefaultWidth float32
	Radius       float32
}

// For returns the slider geometry for a normalized Size.
func (m SliderMetrics) For(size Size) SliderSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// ProgressMetrics defines ProgressBar geometry.
type ProgressMetrics struct {
	ThicknessMedium               float32
	ThicknessLarge                float32
	Radius                        float32
	VerticalDefaultHeight         float32
	IndeterminateFraction         float32
	IndeterminateVerticalFraction float32
}

// SpinnerMetrics defines the official Spinner size and stroke ladder.
type SpinnerMetrics struct {
	DefaultSize     float32
	MinSize         float32
	MaxSize         float32
	StrokeSmall     float32
	StrokeMedium    float32
	StrokeLarge     float32
	SweepDegrees    float32
	SizeMediumLimit float32
	SizeLargeLimit  float32
}

// BadgeSize is the geometry for Badge at one size step.
type BadgeSize struct {
	Height   float32
	MinWidth float32
	PaddingH float32
	IconSize float32
	Role     TextRole
}

// BadgeMetrics defines Badge geometry (useBadgeStyles.styles.ts).
type BadgeMetrics struct {
	Small       BadgeSize
	Medium      BadgeSize
	Large       BadgeSize
	ExtraLarge  BadgeSize
	IconGap     float32
	BorderWidth float32
}

// TagSize is the geometry for Tag/Chip at one size step.
type TagSize struct {
	Height   float32
	PaddingH float32
	IconSize float32
	Radius   float32
	Role     TextRole
}

// TagMetrics defines interactive Tag/Chip geometry.
type TagMetrics struct {
	Small       TagSize
	Medium      TagSize
	Large       TagSize
	IconGap     float32
	BorderWidth float32
}

// For returns the tag geometry for a normalized Size.
func (m TagMetrics) For(size Size) TagSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// AvatarMetrics defines Avatar and presence badge size ramps.
type AvatarMetrics struct {
	Small          float32
	Medium         float32
	Large          float32
	PresenceSmall  float32
	PresenceMedium float32
	PresenceLarge  float32
}

// For returns the avatar diameter for a normalized Size.
func (m AvatarMetrics) For(size Size) float32 {
	switch normalizeSize(size) {
	case SizeSmall:
		if m.Small > 0 {
			return m.Small
		}
	case SizeLarge:
		if m.Large > 0 {
			return m.Large
		}
	default:
		if m.Medium > 0 {
			return m.Medium
		}
	}
	if m.Medium > 0 {
		return m.Medium
	}
	return 32
}

// PresenceFor returns the presence badge diameter for a normalized Size.
func (m AvatarMetrics) PresenceFor(size Size) float32 {
	switch normalizeSize(size) {
	case SizeSmall:
		if m.PresenceSmall > 0 {
			return m.PresenceSmall
		}
	case SizeLarge:
		if m.PresenceLarge > 0 {
			return m.PresenceLarge
		}
	default:
		if m.PresenceMedium > 0 {
			return m.PresenceMedium
		}
	}
	if m.PresenceMedium > 0 {
		return m.PresenceMedium
	}
	return 12
}

// SkeletonMetrics defines Skeleton placeholder defaults and rhythm.
type SkeletonMetrics struct {
	TextHeight float32
	CircleSize float32
	LineGap    float32
	Radius     float32
}

// ExpanderMetrics defines Expander/Accordion header geometry.
type ExpanderMetrics struct {
	HeaderHeight float32
	PaddingH     float32
	BodyPadding  float32
	Radius       float32
	IconSize     float32
	ChevronSize  float32
}

// CardSize is the geometry for Card at one size step.
type CardSize struct {
	Padding float32
	Radius  float32
}

// CardMetrics defines Card geometry (useCardStyles.styles.ts).
type CardMetrics struct {
	Small            CardSize
	Medium           CardSize
	Large            CardSize
	BorderWidth      float32
	DefaultElevation int
	HoverElevation   int
	SurfaceRadius    float32
	SurfacePadding   float32
	SurfaceElevation int
}

// For returns the card geometry for a normalized Size.
func (m CardMetrics) For(size Size) CardSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// TabSize is the geometry for one Tab size step (useTabStyles.styles.ts).
type TabSize struct {
	Height          float32
	PaddingV        float32
	PaddingH        float32
	UnderlineHeight float32
	UnderlineInset  float32
	IconSize        float32
	IconGap         float32
	Role            TextRole
	SelectedRole    TextRole
}

// TabsMetrics defines the Tabs underline recipe.
type TabsMetrics struct {
	Small       TabSize
	Medium      TabSize
	Large       TabSize
	StripGap    float32
	ContentGap  float32
	BorderWidth float32
	Radius      float32
	CloseSize   float32
}

// For returns the tab geometry for a normalized Size.
func (m TabsMetrics) For(size Size) TabSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// FieldMetrics defines Field label, hint and error spacing.
type FieldMetrics struct {
	LabelPadV      float32
	LabelMarginB   float32
	HintPadV       float32
	HintMarginT    float32
	SlotGap        float32
	RequiredMarker string
}

// InfoBarMetrics defines the WinUI 3 InfoBar / Fluent MessageBar recipe.
type InfoBarMetrics struct {
	MinHeight            float32
	PaddingV             float32
	PaddingH             float32
	IconSize             float32
	IconGap              float32
	TextGap              float32
	DismissSize          float32
	Radius               float32
	BorderWidth          float32
	HorizontalGap        float32
	ActionGap            float32
	HorizontalBreakpoint float32
}

// DialogMetrics defines the ContentDialog recipe.
type DialogMetrics struct {
	DefaultWidth   float32
	MaxWidth       float32
	Padding        float32
	Radius         float32
	BorderWidth    float32
	ContentGap     float32
	ActionsGap     float32
	ActionsMarginT float32
	TitleRole      TextRole
	MessageRole    TextRole
	Elevation      int
}

// TooltipMetrics defines the Tooltip recipe.
type TooltipMetrics struct {
	PaddingTop    float32
	PaddingRight  float32
	PaddingBottom float32
	PaddingLeft   float32
	MaxWidth      float32
	Radius        float32
	BorderWidth   float32
	Elevation     int
}

// DividerMetrics defines Divider geometry.
type DividerMetrics struct {
	Thickness float32
	Inset     float32
}

// ListViewSize is the resolved geometry and typography of one ListView
// density step. ItemHeight is the fixed native List row height; Role selects
// the row typography from the Kit's Design.
type ListViewSize struct {
	ItemHeight float32
	Role       TextRole
}

// ListViewMetrics defines the Fluent ListView row density ramp and the
// default visible viewport height used when no explicit Height and no Grow
// layout is requested.
type ListViewMetrics struct {
	Small         ListViewSize
	Medium        ListViewSize
	Large         ListViewSize
	DefaultHeight float32
}

// For returns the ListView row recipe for a normalized Size.
func (m ListViewMetrics) For(size Size) ListViewSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// MenuSize is the resolved geometry and typography of one Menu item row.
type MenuSize struct {
	ItemHeight float32
	PaddingH   float32
	IconSize   float32
	IconGap    float32
	Role       TextRole
}

// MenuMetrics defines the generic Menu popup surface and item row geometry.
type MenuMetrics struct {
	Small              MenuSize
	Medium             MenuSize
	Large              MenuSize
	PopupPadding       float32
	BorderWidth        float32
	Radius             float32
	MinWidth           float32
	MaxWidth           float32
	SeparatorHeight    float32
	SeparatorInset     float32
	SubmenuChevronSize float32
	SubmenuGap         float32
	Elevation          int
}

// For returns the Menu item geometry for a normalized Size.
func (m MenuMetrics) For(size Size) MenuSize {
	switch normalizeSize(size) {
	case SizeSmall:
		return m.Small
	case SizeLarge:
		return m.Large
	default:
		return m.Medium
	}
}

// CommandBarMetrics defines CommandBar surface padding, child gap and separator
// geometry. Action and overflow button heights come from the shared
// ButtonRecipe for the selected size/density.
type CommandBarMetrics struct {
	PaddingH        float32
	Gap             float32
	SeparatorWidth  float32
	SeparatorHeight float32
}

// PopoverMetrics defines the Popover/Flyout surface chrome, anchor offset and
// arrow geometry.
type PopoverMetrics struct {
	Padding     float32
	Radius      float32
	BorderWidth float32
	Elevation   int
	Offset      float32
	ArrowSize   float32
}

// ToastMetrics defines Toast/NotificationManager card geometry, corner margin
// and stack spacing.
type ToastMetrics struct {
	Width          float32
	Padding        float32
	Gap            float32
	Radius         float32
	BorderWidth    float32
	Elevation      int
	IconSize       float32
	Margin         float32
	Spacing        float32
	ProgressHeight float32
	DismissSize    float32
	ActionHeight   float32
	ActionPaddingH float32
}

// DrawerMetrics defines Drawer/OverlayDrawer width bounds, chrome and slots.
type DrawerMetrics struct {
	Width           float32
	MinWidth        float32
	MaxWidth        float32
	Padding         float32
	HeaderMinHeight float32
	FooterPadding   float32
	BorderWidth     float32
	Radius          float32
	Elevation       int
	CloseSize       float32
}

// NavigationViewMetrics defines NavigationView pane widths, item rows, header,
// selection indicator and adaptive breakpoint geometry.
type NavigationViewMetrics struct {
	PaneWidth         float32
	CompactWidth      float32
	ItemHeight        float32
	ItemRadius        float32
	ItemPaddingH      float32
	IconSize          float32
	IconGap           float32
	PanePadding       float32
	HeaderHeight      float32
	GroupHeaderHeight float32
	IndicatorWidth    float32
	IndicatorInset    float32
	ToggleSize        float32
	Breakpoint        float32
}

// BreadcrumbMetrics defines Breadcrumb separator, gap and horizontal padding
// geometry used when fitting trails into compact toolbars.
type BreadcrumbMetrics struct {
	SeparatorSize float32
	Gap           float32
	PaddingH      float32
}

// TeachingTipMetrics defines TeachingTip surface width, padding, gap, icon,
// arrow, close button, border, radius and elevation geometry.
type TeachingTipMetrics struct {
	Width       float32
	MaxWidth    float32
	Padding     float32
	Gap         float32
	Radius      float32
	BorderWidth float32
	Elevation   int
	IconSize    float32
	ArrowSize   float32
	Offset      float32
	CloseSize   float32
}

// TreeViewMetrics defines TreeView virtual row height, indentation, chevron,
// icon, badge, padding and default viewport geometry.
type TreeViewMetrics struct {
	RowHeight     float32
	Indent        float32
	ChevronSize   float32
	IconSize      float32
	Gap           float32
	PaddingH      float32
	BadgeHeight   float32
	Radius        float32
	BorderWidth   float32
	DefaultHeight float32
}

// DataGridMetrics defines DataGrid header/row heights, column width bounds,
// cell padding, resize handle and default viewport geometry.
type DataGridMetrics struct {
	RowHeight                 float32
	HeaderHeight              float32
	DefaultColumnWidth        float32
	MinColumnWidth            float32
	MaxColumnWidth            float32
	CellPaddingH              float32
	CellPaddingV              float32
	DefaultHeight             float32
	BorderWidth               float32
	Radius                    float32
	ResizeHandleWidth         float32
	SortIconSize              float32
	FilterButtonSize          float32
	FilterPopupWidth          float32
	ColumnResizeStep          float32
	HorizontalScrollbarHeight float32
}

// WinUIMetrics returns the official WinUI 3 / Fluent 2 metric set used by
// WinUIDesign. Values come from @fluentui/tokens and the Fluent UI React v9
// component style sources documented in docs/fluent-design.md.
func WinUIMetrics() Metrics {
	return Metrics{
		Density:        ComfortableDensity,
		FocusRingWidth: StrokeThick,
		Icon:           IconMetrics{Small: 16, Medium: 20, Large: 24},

		Button: ButtonMetrics{
			Sizes: SizeRamp{
				Small: SizeSpec{
					Height: buttonHeightSmall, MinWidth: buttonMinWidthSmall,
					PaddingV: 3, PaddingH: SpacingS, Radius: RadiusMedium,
					Role:     Caption1, // regular 12/16 per useButtonStyles
					IconSize: 16, IconGap: SpacingXS,
				},
				Medium: SizeSpec{
					Height: buttonHeightMedium, MinWidth: buttonMinWidthMedium,
					PaddingV: 5, PaddingH: SpacingM, Radius: RadiusMedium,
					Role:     Body1Strong,
					IconSize: 20, IconGap: SpacingSNudge,
				},
				Large: SizeSpec{
					Height: buttonHeightLarge, MinWidth: buttonMinWidthLarge,
					PaddingV: SpacingS, PaddingH: SpacingL, Radius: RadiusMedium,
					Role:     Subtitle2,
					IconSize: 24, IconGap: SpacingSNudge,
				},
			},
			BorderWidth: StrokeThin,
		},

		Input: InputMetrics{
			Sizes: SizeRamp{
				Small: SizeSpec{
					Height: inputHeightSmall, MinWidth: 160,
					PaddingV: 0, PaddingH: SpacingS, Radius: RadiusMedium,
					Role: Caption1, IconSize: 16,
				},
				Medium: SizeSpec{
					Height: inputHeightMedium, MinWidth: 160,
					PaddingV: 0, PaddingH: SpacingM, Radius: RadiusMedium,
					Role: Body1, IconSize: 20,
				},
				Large: SizeSpec{
					Height: inputHeightLarge, MinWidth: 160,
					PaddingV: 0, PaddingH: 18, Radius: RadiusMedium,
					Role: Body2, IconSize: 24,
				},
			},
			MinWidth:       160,
			BorderWidth:    StrokeThin,
			FocusUnderline: StrokeThick,
		},

		TextArea: TextAreaMetrics{
			Sizes: SizeRamp{
				Small: SizeSpec{
					Height: textareaMinHeightSmall, MinWidth: 160,
					PaddingV: SpacingXS, PaddingH: SpacingS, Radius: RadiusMedium,
					Role: Caption1, IconSize: 16,
				},
				Medium: SizeSpec{
					Height: textareaMinHeightMedium, MinWidth: 160,
					PaddingV: SpacingSNudge, PaddingH: SpacingM, Radius: RadiusMedium,
					Role: Body1, IconSize: 20,
				},
				Large: SizeSpec{
					Height: textareaMinHeightLarge, MinWidth: 160,
					PaddingV: SpacingS, PaddingH: 14, Radius: RadiusMedium,
					Role: Body2, IconSize: 24,
				},
			},
			MaxHeightSmall:  200,
			MaxHeightMedium: 260,
			MaxHeightLarge:  320,
			MinWidth:        160,
			BorderWidth:     StrokeThin,
			FocusUnderline:  StrokeThick,
		},

		Choice: ChoiceMetrics{
			Small: ChoiceSize{
				Height: 24, Indicator: 16, GlyphSize: 12, Inset: SpacingS, Gap: SpacingS,
				Radius: RadiusMedium, Role: Caption1,
			},
			Medium: ChoiceSize{
				Height: 32, Indicator: 20, GlyphSize: 14, Inset: SpacingS, Gap: SpacingS,
				Radius: RadiusMedium, Role: Body1,
			},
			Large: ChoiceSize{
				Height: 40, Indicator: 24, GlyphSize: 16, Inset: SpacingS, Gap: SpacingS,
				Radius: RadiusMedium, Role: Body2,
			},
		},

		Switch: SwitchMetrics{
			Small: SwitchSize{
				Height: 24, TrackWidth: switchTrackWidthSmall, TrackHeight: switchTrackHeightSmall,
				ThumbSize: switchThumbSmall, Inset: SpacingS, Gap: SpacingS, Role: Caption1,
			},
			Medium: SwitchSize{
				Height: 32, TrackWidth: switchTrackWidthMedium, TrackHeight: switchTrackHeightMedium,
				ThumbSize: switchThumbMedium, Inset: SpacingS, Gap: SpacingS, Role: Body1,
			},
			Large: SwitchSize{
				Height: 40, TrackWidth: 48, TrackHeight: 24,
				ThumbSize: 22, Inset: SpacingS, Gap: SpacingS, Role: Body2,
			},
			Radius: RadiusMedium,
		},

		Slider: SliderMetrics{
			Small:        SliderSize{Height: 24, Thumb: 16, Rail: 2, InnerRadius: 5},
			Medium:       SliderSize{Height: 32, Thumb: 20, Rail: 4, InnerRadius: 6},
			Large:        SliderSize{Height: 40, Thumb: 24, Rail: 4, InnerRadius: 7},
			MinWidth:     120,
			DefaultWidth: 240,
			Radius:       RadiusMedium,
		},

		Progress: ProgressMetrics{
			ThicknessMedium:               progressThicknessMedium,
			ThicknessLarge:                progressThicknessLarge,
			Radius:                        RadiusMedium,
			VerticalDefaultHeight:         160,
			IndeterminateFraction:         0.32,
			IndeterminateVerticalFraction: 0.30,
		},

		Spinner: SpinnerMetrics{
			DefaultSize:     spinnerMedium,
			MinSize:         8,
			MaxSize:         128,
			StrokeSmall:     StrokeThick,
			StrokeMedium:    StrokeThicker,
			StrokeLarge:     StrokeThickest,
			SweepDegrees:    235,
			SizeMediumLimit: spinnerSmall,
			SizeLargeLimit:  spinnerExtraLarge,
		},

		Badge: BadgeMetrics{
			Small: BadgeSize{
				Height: badgeHeightSmall, MinWidth: 16, PaddingH: SpacingXS,
				IconSize: 10, Role: Caption2Strong,
			},
			Medium: BadgeSize{
				Height: badgeHeightMedium, MinWidth: 20, PaddingH: SpacingSNudge,
				IconSize: 12, Role: Caption1Strong,
			},
			Large: BadgeSize{
				Height: badgeHeightLarge, MinWidth: 24, PaddingH: SpacingSNudge,
				IconSize: 16, Role: Caption1Strong,
			},
			ExtraLarge: BadgeSize{
				Height: badgeHeightExtraLarge, MinWidth: 32, PaddingH: SpacingS,
				IconSize: 20, Role: Body1Strong,
			},
			IconGap:     SpacingXXS,
			BorderWidth: StrokeThin,
		},

		Tag: TagMetrics{
			Small:       TagSize{Height: 24, PaddingH: 8, IconSize: 14, Radius: RadiusMedium, Role: Caption1},
			Medium:      TagSize{Height: 28, PaddingH: 10, IconSize: 16, Radius: RadiusMedium, Role: Body1},
			Large:       TagSize{Height: 32, PaddingH: 12, IconSize: 20, Radius: RadiusMedium, Role: Body1},
			IconGap:     SpacingXS,
			BorderWidth: StrokeThin,
		},

		Avatar: AvatarMetrics{
			Small: 24, Medium: 32, Large: 40,
			PresenceSmall: 10, PresenceMedium: 12, PresenceLarge: 16,
		},

		Skeleton: SkeletonMetrics{
			TextHeight: 12, CircleSize: 32, LineGap: 8, Radius: RadiusMedium,
		},

		Expander: ExpanderMetrics{
			HeaderHeight: 48, PaddingH: SpacingM, BodyPadding: SpacingL,
			Radius: RadiusMedium, IconSize: 20, ChevronSize: 16,
		},

		Card: CardMetrics{
			Small:            CardSize{Padding: cardPaddingSmall, Radius: RadiusSmall},
			Medium:           CardSize{Padding: cardPaddingMedium, Radius: RadiusMedium},
			Large:            CardSize{Padding: cardPaddingLarge, Radius: RadiusLarge},
			BorderWidth:      StrokeThin,
			DefaultElevation: ShadowLevel4,
			HoverElevation:   ShadowLevel8,
			SurfaceRadius:    RadiusXLarge,
			SurfacePadding:   SpacingL,
			SurfaceElevation: ShadowLevel4,
		},

		Tabs: TabsMetrics{
			Small: TabSize{
				Height: 28, PaddingV: SpacingSNudge, PaddingH: SpacingSNudge,
				UnderlineHeight: StrokeThick, UnderlineInset: SpacingSNudge,
				IconSize: 16, IconGap: SpacingXXS,
				Role: Caption1, SelectedRole: Caption1Strong,
			},
			Medium: TabSize{
				Height: 44, PaddingV: SpacingM, PaddingH: SpacingMNudge,
				UnderlineHeight: StrokeThicker, UnderlineInset: SpacingM,
				IconSize: 20, IconGap: SpacingSNudge,
				Role: Body1, SelectedRole: Body1Strong,
			},
			Large: TabSize{
				Height: 54, PaddingV: SpacingL, PaddingH: SpacingMNudge,
				UnderlineHeight: StrokeThicker, UnderlineInset: SpacingM,
				IconSize: 24, IconGap: SpacingSNudge,
				Role: Body2, SelectedRole: Subtitle2,
			},
			StripGap:    0,
			ContentGap:  SpacingM,
			BorderWidth: StrokeThin,
			Radius:      RadiusMedium,
			CloseSize:   20,
		},

		Field: FieldMetrics{
			LabelPadV:      SpacingXXS,
			LabelMarginB:   SpacingXXS,
			HintPadV:       SpacingXXS,
			HintMarginT:    SpacingXXS,
			SlotGap:        SpacingXS,
			RequiredMarker: " *",
		},

		InfoBar: InfoBarMetrics{
			MinHeight:            48,
			PaddingV:             SpacingM,
			PaddingH:             SpacingL,
			IconSize:             16,
			IconGap:              14,
			TextGap:              SpacingXXS,
			DismissSize:          28,
			Radius:               RadiusMedium,
			BorderWidth:          StrokeThin,
			HorizontalGap:        8,
			ActionGap:            12,
			HorizontalBreakpoint: 480,
		},

		Dialog: DialogMetrics{
			DefaultWidth:   480,
			MaxWidth:       dialogMaxWidth,
			Padding:        dialogPadding,
			Radius:         RadiusXLarge,
			BorderWidth:    dialogBorderWidth,
			ContentGap:     SpacingM,
			ActionsGap:     SpacingS,
			ActionsMarginT: 0,
			TitleRole:      Subtitle1,
			MessageRole:    Body1,
			Elevation:      ShadowLevel64,
		},

		Tooltip: TooltipMetrics{
			PaddingTop:    tooltipPaddingTop,
			PaddingRight:  tooltipPaddingRight,
			PaddingBottom: tooltipPaddingBottom,
			PaddingLeft:   tooltipPaddingLeft,
			MaxWidth:      tooltipMaxWidth,
			Radius:        RadiusMedium,
			BorderWidth:   StrokeThin,
			Elevation:     ShadowLevel8,
		},

		Divider: DividerMetrics{
			Thickness: StrokeThin,
			Inset:     SpacingM,
		},

		ListView: ListViewMetrics{
			// Kit density ramp centered on the 32px compact WinUI 3
			// ListViewItem height (WinUI 3 default MinHeight is 40px; see
			// docs/fluent-design.md).
			Small:         ListViewSize{ItemHeight: listViewItemHeightSmall, Role: Body1},
			Medium:        ListViewSize{ItemHeight: listViewItemHeightMedium, Role: Body1},
			Large:         ListViewSize{ItemHeight: listViewItemHeightLarge, Role: Body1},
			DefaultHeight: listViewDefaultHeight,
		},

		Menu: MenuMetrics{
			Small:              MenuSize{ItemHeight: 24, PaddingH: 8, IconSize: 14, IconGap: 8, Role: Caption1},
			Medium:             MenuSize{ItemHeight: 32, PaddingH: 10, IconSize: 16, IconGap: 8, Role: Body1},
			Large:              MenuSize{ItemHeight: 40, PaddingH: 12, IconSize: 20, IconGap: 8, Role: Body2},
			PopupPadding:       4,
			BorderWidth:        StrokeThin,
			Radius:             RadiusMedium,
			MinWidth:           120,
			MaxWidth:           400,
			SeparatorHeight:    9,
			SeparatorInset:     8,
			SubmenuChevronSize: 12,
			SubmenuGap:         2,
			Elevation:          ShadowLevel8,
		},

		CommandBar: CommandBarMetrics{
			PaddingH:        8,
			Gap:             4,
			SeparatorWidth:  9,
			SeparatorHeight: 20,
		},

		Popover: PopoverMetrics{
			Padding:     12,
			Radius:      8,
			BorderWidth: StrokeThin,
			Elevation:   ShadowLevel16,
			Offset:      8,
			ArrowSize:   10,
		},

		Toast: ToastMetrics{
			Width:          360,
			Padding:        12,
			Gap:            10,
			Radius:         8,
			BorderWidth:    StrokeThin,
			Elevation:      ShadowLevel16,
			IconSize:       20,
			Margin:         16,
			Spacing:        8,
			ProgressHeight: 3,
			DismissSize:    28,
			ActionHeight:   24,
			ActionPaddingH: 8,
		},

		Drawer: DrawerMetrics{
			Width:           320,
			MinWidth:        240,
			MaxWidth:        480,
			Padding:         16,
			HeaderMinHeight: 48,
			FooterPadding:   12,
			BorderWidth:     StrokeThin,
			Radius:          0,
			Elevation:       ShadowLevel16,
			CloseSize:       32,
		},

		NavigationView: NavigationViewMetrics{
			PaneWidth:         280,
			CompactWidth:      48,
			ItemHeight:        36,
			ItemRadius:        RadiusMedium,
			ItemPaddingH:      8,
			IconSize:          16,
			IconGap:           12,
			PanePadding:       4,
			HeaderHeight:      40,
			GroupHeaderHeight: 28,
			IndicatorWidth:    3,
			IndicatorInset:    2,
			ToggleSize:        32,
			Breakpoint:        640,
		},

		Breadcrumb: BreadcrumbMetrics{
			SeparatorSize: 16,
			Gap:           2,
			PaddingH:      4,
		},

		TeachingTip: TeachingTipMetrics{
			Width:       320,
			MaxWidth:    480,
			Padding:     16,
			Gap:         12,
			Radius:      8,
			BorderWidth: StrokeThin,
			Elevation:   ShadowLevel16,
			IconSize:    20,
			ArrowSize:   10,
			Offset:      8,
			CloseSize:   32,
		},

		TreeView: TreeViewMetrics{
			RowHeight:     32,
			Indent:        16,
			ChevronSize:   12,
			IconSize:      16,
			Gap:           6,
			PaddingH:      8,
			BadgeHeight:   20,
			Radius:        4,
			BorderWidth:   StrokeThin,
			DefaultHeight: 240,
		},

		DataGrid: DataGridMetrics{
			RowHeight:                 32,
			HeaderHeight:              36,
			DefaultColumnWidth:        140,
			MinColumnWidth:            48,
			MaxColumnWidth:            0,
			CellPaddingH:              8,
			CellPaddingV:              4,
			DefaultHeight:             240,
			BorderWidth:               StrokeThin,
			Radius:                    4,
			ResizeHandleWidth:         6,
			SortIconSize:              12,
			FilterButtonSize:          20,
			FilterPopupWidth:          220,
			ColumnResizeStep:          16,
			HorizontalScrollbarHeight: 12,
		},

		Scrollbar: ScrollbarMetrics{
			Thickness: 12,
			Radius:    6,
		},
	}
}
