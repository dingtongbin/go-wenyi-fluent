// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"sort"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// TermProps configures k.Term and the registered "<namespace>.term" factory.
// Every color and font setting is an explicit local value for this terminal
// component; there is no theme or ambient palette. Zero color values keep the
// native terminal defaults.
type TermProps struct {
	// Layout. Width and Height default to Cols*CellWidth and Rows*CellHeight
	// (or the native 80x24 grid at 8x16 cells) when zero.
	Width     float32
	Height    float32
	MinWidth  float32
	MinHeight float32
	Grow      bool
	Padding   float32

	// Grid, typography and terminal behavior.
	Cols                  int64
	Rows                  int64
	CellWidth             float32
	CellHeight            float32
	Font                  wenyi.Font
	FontSize              float32
	ScrollbackLimit       int64
	DisableAutoFit        bool
	DisableReflow         bool
	HideScrollbar         bool
	DisableOSC52Clipboard bool
	SelectionMode         int64

	// Explicit local terminal colors. Zero values keep the native defaults.
	Background          wenyi.Color
	Foreground          wenyi.Color
	CursorColor         wenyi.Color
	CursorTextColor     wenyi.Color
	SelectionColor      wenyi.Color
	SearchColor         wenyi.Color
	LinkColor           wenyi.Color
	LinkHoverColor      wenyi.Color
	LinkHoverBackground wenyi.Color
	ScrollbarThumbColor wenyi.Color
	// PaletteColors sets explicit palette entries by index (0..255) on this
	// terminal instance. The map is not retained or mutated by the builder.
	PaletteColors map[int]wenyi.Color

	// Coarse terminal event callbacks.
	OnOutput        func(string)
	OnTitleChanged  func(string)
	OnBell          func(int64)
	OnClipboard     func(text string, mask int64)
	OnResize        func(cols, rows int)
	OnLinkActivated func(uri string)
	OnSearchChanged func(active int64)

	// DebugName overrides the component root debug name.
	DebugName string

	paddingBox paddingOption
	paddingSet bool
}

// TermOption configures k.Term.
type TermOption interface{ applyTerm(*TermProps) }

type termOptionFunc func(*TermProps)

func (f termOptionFunc) applyTerm(p *TermProps) { f(p) }

// TermCols sets the initial terminal column count (default 80).
func TermCols(cols int64) TermOption {
	return termOptionFunc(func(p *TermProps) { p.Cols = cols })
}

// TermRows sets the initial terminal row count (default 24).
func TermRows(rows int64) TermOption {
	return termOptionFunc(func(p *TermProps) { p.Rows = rows })
}

// TermFont sets an explicit font handle for this terminal. Without it the
// component uses the Kit's loaded regular font when available.
func TermFont(font wenyi.Font) TermOption {
	return termOptionFunc(func(p *TermProps) { p.Font = font })
}

// TermFontSize sets the terminal font size in logical pixels (default 14).
func TermFontSize(px float32) TermOption {
	return termOptionFunc(func(p *TermProps) { p.FontSize = px })
}

// TermCellWidth sets the explicit terminal cell width in logical pixels
// (default 8).
func TermCellWidth(px float32) TermOption {
	return termOptionFunc(func(p *TermProps) { p.CellWidth = px })
}

// TermCellHeight sets the explicit terminal cell height in logical pixels
// (default 16).
func TermCellHeight(px float32) TermOption {
	return termOptionFunc(func(p *TermProps) { p.CellHeight = px })
}

// TermScrollbackLimit sets the maximum retained scrollback rows.
func TermScrollbackLimit(limit int64) TermOption {
	return termOptionFunc(func(p *TermProps) { p.ScrollbackLimit = limit })
}

// TermAutoFit enables or disables resizing the terminal grid to the host
// layout (default enabled).
func TermAutoFit(enabled bool) TermOption {
	return termOptionFunc(func(p *TermProps) { p.DisableAutoFit = !enabled })
}

// TermReflow enables or disables scrollback reflow on resize (default
// enabled).
func TermReflow(enabled bool) TermOption {
	return termOptionFunc(func(p *TermProps) { p.DisableReflow = !enabled })
}

// TermShowScrollbar shows or hides the terminal scrollbar (default shown).
func TermShowScrollbar(visible bool) TermOption {
	return termOptionFunc(func(p *TermProps) { p.HideScrollbar = !visible })
}

// TermOSC52Clipboard enables or disables honoring OSC 52 clipboard writes
// (default enabled).
func TermOSC52Clipboard(enabled bool) TermOption {
	return termOptionFunc(func(p *TermProps) { p.DisableOSC52Clipboard = !enabled })
}

// TermSelectionMode selects terminal selection mode (0 stream, 1 block).
func TermSelectionMode(mode int64) TermOption {
	return termOptionFunc(func(p *TermProps) { p.SelectionMode = mode })
}

// TermBackground sets the explicit local terminal background color.
func TermBackground(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.Background = c })
}

// TermForeground sets the explicit local terminal foreground color.
func TermForeground(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.Foreground = c })
}

// TermCursorColor sets the explicit local terminal cursor color.
func TermCursorColor(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.CursorColor = c })
}

// TermCursorTextColor sets the explicit local terminal cursor text color.
func TermCursorTextColor(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.CursorTextColor = c })
}

// TermSelectionColor sets the explicit local terminal selection color.
func TermSelectionColor(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.SelectionColor = c })
}

// TermSearchColor sets the explicit local terminal search match highlight
// color.
func TermSearchColor(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.SearchColor = c })
}

// TermLinkColor sets the explicit local terminal hyperlink color.
func TermLinkColor(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.LinkColor = c })
}

// TermLinkHoverColor sets the explicit local terminal hyperlink hover color.
func TermLinkHoverColor(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.LinkHoverColor = c })
}

// TermLinkHoverBackground sets the explicit local terminal hyperlink hover
// background color.
func TermLinkHoverBackground(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.LinkHoverBackground = c })
}

// TermScrollbarThumbColor sets the explicit local terminal scrollbar thumb
// color.
func TermScrollbarThumbColor(c wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) { p.ScrollbarThumbColor = c })
}

// TermPaletteColor sets one terminal palette entry (0..255) locally.
func TermPaletteColor(index int, color wenyi.Color) TermOption {
	return termOptionFunc(func(p *TermProps) {
		if p.PaletteColors == nil {
			p.PaletteColors = make(map[int]wenyi.Color)
		}
		p.PaletteColors[index] = color
	})
}

// OnTermOutput registers a callback for terminal output events (encoded input
// written back to the terminal stream).
func OnTermOutput(fn func(string)) TermOption {
	return termOptionFunc(func(p *TermProps) { p.OnOutput = fn })
}

// OnTermTitleChanged registers a callback for terminal title changes.
func OnTermTitleChanged(fn func(string)) TermOption {
	return termOptionFunc(func(p *TermProps) { p.OnTitleChanged = fn })
}

// OnTermBell registers a callback for terminal bell events with the cumulative
// bell count.
func OnTermBell(fn func(int64)) TermOption {
	return termOptionFunc(func(p *TermProps) { p.OnBell = fn })
}

// OnTermClipboard registers a callback for OSC 52 clipboard events with the
// copied text and terminal selection mask.
func OnTermClipboard(fn func(text string, mask int64)) TermOption {
	return termOptionFunc(func(p *TermProps) { p.OnClipboard = fn })
}

// OnTermResize registers a callback for terminal grid resize events.
func OnTermResize(fn func(cols, rows int)) TermOption {
	return termOptionFunc(func(p *TermProps) { p.OnResize = fn })
}

// OnTermLinkActivated registers a callback for activated terminal hyperlinks
// with the copied URI.
func OnTermLinkActivated(fn func(uri string)) TermOption {
	return termOptionFunc(func(p *TermProps) { p.OnLinkActivated = fn })
}

// OnTermSearchChanged registers a callback for terminal search changes with
// the active match index (-1 for none).
func OnTermSearchChanged(fn func(active int64)) TermOption {
	return termOptionFunc(func(p *TermProps) { p.OnSearchChanged = fn })
}

// Term builds a Fluent terminal over the public wenyi Term component (type
// 27). The native library owns the terminal parser, grid, scrollback,
// selection, search, input encoding and accessibility metadata; this method
// supplies explicit local geometry, font, palette/color and callback options
// and returns the native element so callers can use Write, RowText, CellAt,
// Search, events and the rest of the public Term API directly.
func (k *Kit) Term(parent *wenyi.Element, opts ...TermOption) *wenyi.Element {
	props := TermProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTerm(&props)
		}
	}
	return k.buildTerm(parent, props, k.fontsFor(parent))
}

func applyTermColor(set func(wenyi.Color) error, c wenyi.Color) {
	if c != (wenyi.Color{}) {
		_ = set(c)
	}
}

func (k *Kit) buildTerm(parent *wenyi.Element, props TermProps, fonts *runtimeFonts) *wenyi.Element {
	cols := props.Cols
	if cols <= 0 {
		cols = 80
	}
	rows := props.Rows
	if rows <= 0 {
		rows = 24
	}
	cellWidth := props.CellWidth
	if cellWidth <= 0 {
		cellWidth = 8
	}
	cellHeight := props.CellHeight
	if cellHeight <= 0 {
		cellHeight = 16
	}
	fontSize := props.FontSize
	if fontSize <= 0 {
		fontSize = FontSizeBase300
	}
	font := props.Font
	if font == 0 && fonts != nil {
		font = fonts.fontForWeight(FontWeightRegular)
	}
	width := props.Width
	if width <= 0 {
		width = float32(cols) * cellWidth
	}
	height := props.Height
	if height <= 0 {
		height = float32(rows) * cellHeight
	}

	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(width).
		Height(height).
		FlexShrink(0)
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.MinHeight > 0 {
		base = base.MinHeight(props.MinHeight)
	}
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
	}
	if props.paddingSet {
		base = base.PaddingTRBL(props.paddingBox.top, props.paddingBox.right,
			props.paddingBox.bottom, props.paddingBox.left)
	} else if props.Padding > 0 {
		base = base.Padding(props.Padding)
	}
	if props.Background != (wenyi.Color{}) {
		base = base.Background(props.Background)
	}

	debugRoot := componentDebugName(k, "term", props.DebugName)
	el := wenyi.NewTerm(parent, base)
	setElementDebugName(el, debugRoot)
	if el == nil || !el.Valid() {
		return el
	}

	// Explicit deterministic cell metrics and typography.
	_ = el.SetCellWidth(cellWidth)
	_ = el.SetCellHeight(cellHeight)
	_ = el.SetFontSize(fontSize)
	if font != 0 {
		_ = el.SetFont(font)
	}

	// Grid, auto-fit and terminal modes.
	_ = el.Resize(cols, rows)
	_ = el.SetAutoFit(!props.DisableAutoFit)
	_ = el.SetReflow(!props.DisableReflow)
	_ = el.SetShowScrollbar(!props.HideScrollbar)
	_ = el.SetOSC52Clipboard(!props.DisableOSC52Clipboard)
	if props.ScrollbackLimit > 0 {
		_ = el.SetScrollbackLimit(props.ScrollbackLimit)
	}
	_ = el.SetSelectionMode(props.SelectionMode)

	// Explicit local terminal colors and palette entries.
	applyTermColor(el.SetBackground, props.Background)
	applyTermColor(el.SetForeground, props.Foreground)
	applyTermColor(el.SetCursorColor, props.CursorColor)
	applyTermColor(el.SetCursorTextColor, props.CursorTextColor)
	applyTermColor(el.SetSelectionColor, props.SelectionColor)
	applyTermColor(el.SetSearchColor, props.SearchColor)
	applyTermColor(el.SetLinkColor, props.LinkColor)
	applyTermColor(el.SetLinkHoverColor, props.LinkHoverColor)
	applyTermColor(el.SetLinkHoverBackground, props.LinkHoverBackground)
	applyTermColor(el.SetScrollbarThumbColor, props.ScrollbarThumbColor)
	if len(props.PaletteColors) > 0 {
		indexes := make([]int, 0, len(props.PaletteColors))
		for index := range props.PaletteColors {
			indexes = append(indexes, index)
		}
		sort.Ints(indexes)
		for _, index := range indexes {
			_ = el.SetPaletteColor(int64(index), props.PaletteColors[index])
		}
	}

	// Coarse terminal callbacks. Subscriptions are owned by the element's App
	// and released on Window.Close/App.Close.
	if props.OnOutput != nil {
		_, _ = el.OnTermOutput(props.OnOutput)
	}
	if props.OnTitleChanged != nil {
		_, _ = el.OnTermTitleChanged(props.OnTitleChanged)
	}
	if props.OnBell != nil {
		_, _ = el.OnTermBell(props.OnBell)
	}
	if props.OnClipboard != nil {
		_, _ = el.OnTermClipboard(props.OnClipboard)
	}
	if props.OnResize != nil {
		_, _ = el.OnTermResize(props.OnResize)
	}
	if props.OnLinkActivated != nil {
		_, _ = el.OnTermLinkActivated(props.OnLinkActivated)
	}
	if props.OnSearchChanged != nil {
		_, _ = el.OnTermSearchChanged(props.OnSearchChanged)
	}
	return el
}
