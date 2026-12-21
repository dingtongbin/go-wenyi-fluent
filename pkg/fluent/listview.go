// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// ListViewProps configures k.ListView and the registered
// "<namespace>.listview" factory. Direct callers may continue to use the
// returned element's public AppendItem, RemoveItem, ClearItems, SetItemText,
// Select, SelectedIndex, ScrollTo and OnSelect methods.
type ListViewProps struct {
	// Items seeds the list with fixed-height text rows in order.
	Items []string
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
	for _, item := range props.Items {
		if err := el.AppendItem(item); err != nil {
			break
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

	// The base List applies state-style slots as per-row recipes: hover,
	// pressed and selected fills with 4px radius apply to rows, while the host
	// keeps its base surface. A configured host border follows keyboard focus.
	_ = el.SetHoverStyle(base.Background(recipe.HoverBackground).Radius(4))
	_ = el.SetPressedStyle(base.Background(recipe.PressedBackground).Radius(4))
	_ = el.SetStateStyle(wenyi.StateSelected, base.Background(recipe.SelectedBackground).Radius(4))
	_ = el.SetStateStyle(wenyi.StateFocus, base.Background(recipe.SelectedBackground).Radius(4))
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
