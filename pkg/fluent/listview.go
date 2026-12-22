// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// ListViewRow describes one declarative ListView row template. Leading and
// Trailing are optional builders invoked on the materialized row host; Icon
// and Secondary provide common Fluent leading-icon and two-line row patterns
// without custom callbacks. Disabled rows use the native List disabled flag.
type ListViewRow struct {
	ID        string
	Text      string
	Secondary string
	Icon      string
	Leading   func(host *wenyi.Element)
	Trailing  func(host *wenyi.Element)
	Disabled  bool
}

// ListViewItem is an alias of ListViewRow.
type ListViewItem = ListViewRow

// ListViewProps configures k.ListView and the registered
// "<namespace>.listview" factory. Direct callers may continue to use the
// returned element's public AppendItem, RemoveItem, ClearItems, SetItemText,
// Select, SelectedIndex, ScrollTo and OnSelect methods.
type ListViewProps struct {
	// Items seeds the list with fixed-height text rows in order.
	Items []string
	// Rows seeds custom row templates (leading/trailing content, icon,
	// secondary text, disabled state). When non-empty, Rows takes precedence
	// over Items and installs a native List DataProvider row builder.
	Rows []ListViewRow
	// RowTemplate optionally builds the entire row content for each materialized
	// row; RowBuilder is the lower-level index-only builder form.
	RowTemplate func(row ListViewRow, index int, host *wenyi.Element)
	RowBuilder  func(index int, host *wenyi.Element)
	// SelectedIndex selects an initial row when non-zero; use the SelectItem
	// option to select row 0 explicitly. Zero (with no SelectItem option)
	// leaves the list unselected.
	SelectedIndex int
	selectedSet   bool
	Size          Size
	// ItemHeight overrides the metrics row height when positive.
	ItemHeight float32
	Width      float32
	MinWidth   float32
	MaxWidth   float32
	Height     float32
	MinHeight  float32
	MaxHeight  float32
	Grow       bool
	Padding    float32
	paddingSet bool
	paddingBox paddingOption
	// Background overrides the default Background1 list surface when alpha
	// is non-zero.
	Background  wenyi.Color
	BorderWidth float32
	BorderColor wenyi.Color
	Radius      float32
	OnSelect    func(int64)
	// DebugName overrides the component root debug name.
	DebugName string
}

// ListViewOption configures k.ListView.
type ListViewOption interface{ applyListView(*ListViewProps) }

// ListView builds a Fluent 2 ListView over the public wenyi List control
// (wenyi.NewList). Rows are virtualized by the native List implementation:
// only the visible fixed-height text rows are materialized, pointer activation
// and programmatic Select use the native selection event, and OnSelect
// receives the selected row index. Geometry, Body1 typography and state colors
// come from the Kit's explicit Design ListViewRecipe (item heights 28/32/36 by
// default, Background1 surface, full-width). The list supports AppendItem,
// RemoveItem, ClearItems, SetItemText, Select, ScrollTo and related public
// element methods.
func (k *Kit) ListView(parent *wenyi.Element, opts ...ListViewOption) *wenyi.Element {
	props := ListViewProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyListView(&props)
		}
	}
	return k.buildListView(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildListView(parent *wenyi.Element, props ListViewProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "listview", props.DebugName)
	recipe := k.design.ListViewRecipe(props.Size)
	itemHeight := recipe.ItemHeight
	if props.ItemHeight > 0 {
		itemHeight = props.ItemHeight
	}
	if itemHeight <= 0 {
		itemHeight = WinUIMetrics().ListView.Medium.ItemHeight
	}
	height := props.Height
	if height <= 0 {
		height = recipe.DefaultHeight
		if height <= 0 {
			height = WinUIMetrics().ListView.DefaultHeight
		}
	}
	background := recipe.Background
	if props.Background.A != 0 {
		background = props.Background
	}

	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Height(height).
		Background(background).
		FlexShrink(0)
	if props.Width > 0 {
		base = base.Width(props.Width)
	} else {
		base = base.WidthPercent(100)
	}
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		base = base.MaxWidth(props.MaxWidth)
	}
	if props.MinHeight > 0 {
		base = base.MinHeight(props.MinHeight)
	}
	if props.MaxHeight > 0 {
		base = base.MaxHeight(props.MaxHeight)
	}
	if props.paddingSet {
		base = base.PaddingTRBL(props.paddingBox.top, props.paddingBox.right, props.paddingBox.bottom, props.paddingBox.left)
	} else if props.Padding > 0 {
		base = base.Padding(props.Padding)
	}
	if props.BorderWidth > 0 {
		base = base.BorderWidth(props.BorderWidth).BorderColor(props.BorderColor)
	}
	if props.Radius > 0 {
		base = base.Radius(props.Radius)
	}
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
	}

	ts := roleStyle(recipe.Role, recipe.Foreground, fonts)
	el := wenyi.NewList(parent, height, itemHeight, base, ts)
	setElementDebugName(el, debugRoot)
	rows := append([]ListViewRow(nil), props.Rows...)
	customRows := len(rows) > 0 || props.RowTemplate != nil || props.RowBuilder != nil
	if customRows {
		if len(rows) == 0 {
			for _, item := range props.Items {
				rows = append(rows, ListViewRow{Text: item})
			}
		}
		rowHeightFor := func(row ListViewRow) float32 {
			h := itemHeight
			if row.Secondary != "" {
				twoLine := Typography(recipe.Role).LineHeight + Typography(Caption1).LineHeight + 8
				if twoLine > h {
					h = twoLine
				}
			}
			return h
		}
		hasVariable := props.RowTemplate != nil || props.RowBuilder != nil
		for _, row := range rows {
			if row.Secondary != "" {
				hasVariable = true
				break
			}
		}
		if hasVariable {
			_ = el.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropVariableHeight: wenyi.BoolValue(true),
			})
		}
		buildRow := func(index int, host *wenyi.Element) {
			if index < 0 || index >= len(rows) || host == nil || !host.Valid() {
				return
			}
			row := rows[index]
			rowDebug := debugRoot + ".row[" + itoa(index) + "]"
			setElementDebugName(host, rowDebug)
			if props.RowTemplate != nil {
				props.RowTemplate(row, index, host)
				return
			}
			if props.RowBuilder != nil {
				props.RowBuilder(index, host)
				return
			}
			fg := recipe.Foreground
			secFg := p.Foreground2
			if row.Disabled {
				fg = p.ForegroundDisabled
				secFg = p.ForegroundDisabled
			}
			content := wenyi.NewRow(host, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(SpacingM).
				WidthPercent(100).
				Height(rowHeightFor(row)).
				FlexShrink(0))
			setElementDebugName(content, rowDebug+".content")
			if row.Leading != nil {
				lead := wenyi.NewRow(content, wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					FlexShrink(0))
				setElementDebugName(lead, rowDebug+".leading")
				row.Leading(lead)
			} else if row.Icon != "" {
				lineH := Typography(recipe.Role).LineHeight
				k.newIconElement(content, row.Icon, IconVariantRegular, 16, lineH, fg,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, rowDebug+".icon")
			}
			if row.Text != "" || row.Secondary != "" {
				texts := wenyi.NewColumn(content, wenyi.NewStyle().
					Display(wenyi.DisplayColumn).
					AlignItems(wenyi.AlignStart).
					JustifyContent(wenyi.JustifyCenter).
					FlexGrow(1).
					FlexShrink(1))
				setElementDebugName(texts, rowDebug+".texts")
				if row.Text != "" {
					primary := wenyi.NewText(texts, row.Text,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						roleStyle(recipe.Role, fg, fonts))
					setElementDebugName(primary, rowDebug+".primary")
				}
				if row.Secondary != "" {
					secondary := wenyi.NewText(texts, row.Secondary,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						roleStyle(Caption1, secFg, fonts))
					setElementDebugName(secondary, rowDebug+".secondary")
				}
			}
			if row.Trailing != nil {
				trail := wenyi.NewRow(content, wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					FlexShrink(0))
				setElementDebugName(trail, rowDebug+".trailing")
				row.Trailing(trail)
			}
		}
		_ = el.SetDataProvider(wenyi.DataProvider{
			Count: func() int { return len(rows) },
			Text: func(index int) string {
				if index < 0 || index >= len(rows) {
					return ""
				}
				return rows[index].Text
			},
			Item: func(index int) wenyi.DataItem {
				if index < 0 || index >= len(rows) {
					return wenyi.DataItem{}
				}
				row := rows[index]
				flags := uint32(0)
				if row.Disabled {
					flags |= wenyi.DataItemFlagDisabled
				}
				return wenyi.DataItem{
					Text:     row.Text,
					A11yName: row.Text,
					Flags:    flags,
					Height:   rowHeightFor(row),
				}
			},
			RowBuilder: buildRow,
		})
	} else {
		for _, item := range props.Items {
			if err := el.AppendItem(item); err != nil {
				break
			}
		}
	}
	if (props.selectedSet || props.SelectedIndex > 0) && el.ItemCount() > 0 {
		index := props.SelectedIndex
		if index < 0 {
			index = 0
		}
		if int64(index) >= el.ItemCount() {
			index = int(el.ItemCount() - 1)
		}
		_ = el.Select(index)
	}

	// Opt into per-row state recipes: hover/pressed/selected/focus recipes
	// apply to rows while the List host keeps its explicit base surface and
	// focus border override.
	_ = el.SetRowStateStyles(true)
	rowHover := k.withMotion(base.Background(recipe.HoverBackground).Radius(4),
		wenyi.StyleTransitionBackground, k.design.Motion.ShortMS, k.design.Motion.Standard)
	rowPressed := k.withMotion(base.Background(recipe.PressedBackground).Radius(4),
		wenyi.StyleTransitionBackground, k.design.Motion.ShortMS, k.design.Motion.Standard)
	rowSelected := k.withMotion(base.Background(recipe.SelectedBackground).Radius(4),
		wenyi.StyleTransitionBackground, k.design.Motion.ShortMS, k.design.Motion.Standard)
	_ = el.SetHoverStyle(rowHover)
	_ = el.SetPressedStyle(rowPressed)
	_ = el.SetStateStyle(wenyi.StateSelected, rowSelected)
	_ = el.SetStateStyle(wenyi.StateFocus, rowSelected)
	if props.BorderWidth > 0 {
		focused := base.BorderColor(recipe.FocusBorder)
		_, _ = el.OnFocusChange(func(isFocused bool) {
			if isFocused && el.FocusVisible() {
				_ = el.SetStyle(focused)
			} else {
				_ = el.SetStyle(base)
			}
		})
	}

	if props.OnSelect != nil {
		callback := props.OnSelect
		_, _ = el.OnSelect(func(index int64) { callback(index) })
	}
	return el
}
