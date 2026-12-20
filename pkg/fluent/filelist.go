// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"time"
	"unicode"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// FileItemKind is the semantic row category supplied with FileListItem.
// FileListView selects icons only from directory status: folders use the
// Windows system folder icon and every non-folder uses one generic system file
// icon. The legacy kind values remain for source compatibility and all select
// the same generic file icon; FileItemFile is the neutral non-folder value.
type FileItemKind string

const (
	FileItemFile        FileItemKind = "file"
	FileItemUnknown     FileItemKind = "unknown"
	FileItemFolder      FileItemKind = "folder"
	FileItemText        FileItemKind = "text"
	FileItemArchive     FileItemKind = "archive"
	FileItemImage       FileItemKind = "image"
	FileItemAudio       FileItemKind = "audio"
	FileItemVideo       FileItemKind = "video"
	FileItemExecutable  FileItemKind = "executable"
	FileItemPDF         FileItemKind = "pdf"
	FileItemSpreadsheet FileItemKind = "spreadsheet"
)

// FileListItem is one row in a FileListView table or tree.
type FileListItem struct {
	Name       string
	Size       string
	Type       string
	Modified   string
	Kind       FileItemKind
	IsDir      bool
	Depth      int
	Expandable bool
	Expanded   bool
}

type fileListOptions struct {
	items         []FileListItem
	rowHeight     float32
	width         float32
	height        float32
	tree          bool
	onSelect      func(index int)
	onActivate    func(index int)
	onToggle      func(index int)
	onContextMenu func(index int, x, y float32)
	debugName     string
}

// FileListOption configures Kit.FileListView.
type FileListOption interface{ applyFileList(*fileListOptions) }

type fileListOptionFunc func(*fileListOptions)

func (f fileListOptionFunc) applyFileList(o *fileListOptions) { f(o) }

// FileListItems seeds the rows. The slice is copied.
func FileListItems(items []FileListItem) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.items = append([]FileListItem(nil), items...) })
}

// FileListRowHeight sets the fixed row height (default 32 logical pixels).
func FileListRowHeight(px float32) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.rowHeight = px })
}

// FileListWidth sets a fixed host width.
func FileListWidth(px float32) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.width = px })
}

// FileListHeight sets a fixed host height.
func FileListHeight(px float32) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.height = px })
}

// FileListTree enables tree mode: no header, indentation with expand arrows.
func FileListTree(enabled bool) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.tree = enabled })
}

// FileListOnSelect registers the row selection callback.
func FileListOnSelect(fn func(index int)) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.onSelect = fn })
}

// FileListOnActivate registers the double-click/Enter callback.
func FileListOnActivate(fn func(index int)) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.onActivate = fn })
}

// FileListOnToggle registers the tree expand/collapse callback.
func FileListOnToggle(fn func(index int)) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.onToggle = fn })
}

// FileListOnContextMenu registers the right-button pointer-down callback on a
// row. The row is selected before the callback runs; x and y are the pointer's
// scene-space logical coordinates, ready to pass to ContextMenu.OpenAt. Table
// and tree modes share the same row lookup and selection behavior.
func FileListOnContextMenu(fn func(index int, x, y float32)) FileListOption {
	return fileListOptionFunc(func(o *fileListOptions) { o.onContextMenu = fn })
}

// FileListView is a fast Canvas-backed Fluent file list/table/tree. It draws
// only the visible row window, so replacing tens of thousands of rows takes
// one SetItems call regardless of item count. It is a high-level component
// built exclusively on the public go-wenyi Canvas/Element API.
type FileListView struct {
	kit           *Kit
	fonts         *runtimeFonts
	p             Palette
	el            *wenyi.Element
	canvas        *wenyi.Canvas
	folderIcon    *wenyi.Texture
	fileIcon      *wenyi.Texture
	items         []FileListItem
	rowHeight     float32
	headerSize    float32
	tree          bool
	selected      int
	hover         int
	offset        float64
	dragging      bool
	dragGrab      float32
	lastClick     int
	lastClickAt   time.Time
	onSelect      func(int)
	onActivate    func(int)
	onToggle      func(int)
	onContextMenu func(int, float32, float32)
}

// FileListView builds a Fluent file table (or folder tree when FileListTree is
// true) over public Canvas/Element APIs.
func (k *Kit) FileListView(parent *wenyi.Element, opts ...FileListOption) *FileListView {
	config := fileListOptions{rowHeight: 32}
	for _, opt := range opts {
		if opt != nil {
			opt.applyFileList(&config)
		}
	}
	if config.rowHeight <= 0 {
		config.rowHeight = 32
	}
	p := k.design.Palette
	hostStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		FlexGrow(1).
		FlexShrink(1).
		MinHeight(120).
		WidthPercent(100).
		Background(p.Background1).
		Border(1, p.Stroke2).
		Radius(4).
		Clip()
	if config.width > 0 {
		hostStyle = hostStyle.Width(config.width)
	}
	if config.height > 0 {
		hostStyle = hostStyle.Height(config.height)
	}
	host := wenyi.NewContainer(parent, hostStyle)
	debugRoot := componentDebugName(k, "filelist", config.debugName)
	setElementDebugName(host, debugRoot)
	_ = host.SetFocusable(true)
	_ = host.SetStateStyle(wenyi.StateFocus, hostStyle.BorderColor(p.BrandStroke1))
	view := &FileListView{
		kit:           k,
		fonts:         k.fontsFor(parent),
		p:             p,
		el:            host,
		items:         append([]FileListItem(nil), config.items...),
		rowHeight:     config.rowHeight,
		headerSize:    32,
		tree:          config.tree,
		selected:      -1,
		hover:         -1,
		lastClick:     -1,
		onSelect:      config.onSelect,
		onActivate:    config.onActivate,
		onToggle:      config.onToggle,
		onContextMenu: config.onContextMenu,
	}
	if view.tree {
		view.headerSize = 0
	}
	canvas := newNamedCanvas(host, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		HeightPercent(100), debugChildName(debugRoot, "canvas"))
	if canvas != nil {
		view.canvas = canvas
	}
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, view.onPointerDown)
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerUp, view.onPointerUp)
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerMove, view.onPointerMove)
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerLeave, view.onPointerLeave)
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventWheel, view.onWheel)
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, view.onKeyDown)
	view.Refresh()
	return view
}

// Element returns the host element for layout/style composition.
func (v *FileListView) Element() *wenyi.Element {
	if v == nil {
		return nil
	}
	return v.el
}

// SetItems replaces all rows in one call and repaints once.
func (v *FileListView) SetItems(items []FileListItem) {
	if v == nil {
		return
	}
	v.items = append(v.items[:0], items...)
	if v.selected >= len(v.items) {
		v.selected = -1
	}
	if v.hover >= len(v.items) {
		v.hover = -1
	}
	v.clampOffset()
	v.Refresh()
}

// Items returns a copy of the current rows.
func (v *FileListView) Items() []FileListItem {
	if v == nil {
		return nil
	}
	return append([]FileListItem(nil), v.items...)
}

// SelectedIndex returns the selected row index or -1.
func (v *FileListView) SelectedIndex() int {
	if v == nil {
		return -1
	}
	return v.selected
}

// Select sets the selected row (-1 clears) and ensures it is visible.
func (v *FileListView) Select(index int) {
	if v == nil {
		return
	}
	if index < -1 || index >= len(v.items) {
		index = -1
	}
	v.selected = index
	if index >= 0 {
		v.ensureVisible(index)
	}
	v.Refresh()
}

// EnsureVisible scrolls the minimum amount needed to show index.
func (v *FileListView) EnsureVisible(index int) {
	if v == nil {
		return
	}
	v.ensureVisible(index)
	v.Refresh()
}

func (v *FileListView) ensureVisible(index int) {
	if index < 0 || index >= len(v.items) {
		return
	}
	width, height := v.hostExtent()
	_ = width
	header := float64(v.headerSize)
	viewport := float64(height) - header
	if viewport <= 0 {
		return
	}
	top := float64(index) * float64(v.rowHeight)
	bottom := top + float64(v.rowHeight)
	if top < v.offset {
		v.offset = top
	} else if bottom > v.offset+viewport {
		v.offset = bottom - viewport
	}
	v.clampOffset()
}

func (v *FileListView) hostExtent() (float32, float32) {
	if v == nil || v.el == nil {
		return 0, 0
	}
	rect, err := v.el.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		return 640, 320
	}
	return rect.W, rect.H
}

func (v *FileListView) maxOffsetFor(height float32) float64 {
	viewport := float64(height) - float64(v.headerSize)
	content := float64(len(v.items)) * float64(v.rowHeight)
	if viewport < 0 {
		viewport = 0
	}
	if content > viewport {
		return content - viewport
	}
	return 0
}

func (v *FileListView) clampOffset() {
	_, height := v.hostExtent()
	maxOffset := v.maxOffsetFor(height)
	if v.offset < 0 {
		v.offset = 0
	}
	if v.offset > maxOffset {
		v.offset = maxOffset
	}
}

// Refresh repaints all visible rows, the header and scrollbar.
func (v *FileListView) Refresh() {
	if v == nil || v.canvas == nil {
		return
	}
	width, height := v.hostExtent()
	v.clampOffset()
	if width <= 0 || height <= 0 {
		return
	}
	if len(v.items) > 0 {
		v.refreshSystemIcons()
	}
	p := v.p
	fonts := v.fonts
	headerHeight := v.headerSize
	rowHeight := v.rowHeight
	selected := v.selected
	hover := v.hover
	offset := v.offset
	items := v.items
	kind := v
	_ = v.canvas.Update(func(d *wenyi.CanvasDraw) {
		// Surface.
		d.BeginPath()
		d.Rect(0, 0, width, height, 0, 0)
		d.Fill(p.Background1)

		rowFont := wenyi.NewTextStyle().Size(13).Color(p.Foreground1)
		if fonts != nil {
			rowFont = rowFont.Font(fonts.fontForWeight(FontWeightRegular))
		}
		headerFont := wenyi.NewTextStyle().Size(12).Color(p.Foreground2)
		if fonts != nil {
			headerFont = headerFont.Font(fonts.fontForWeight(FontWeightSemibold))
		}
		bodyTop := float32(0)
		if !kind.tree {
			bodyTop = headerHeight
			d.BeginPath()
			d.Rect(0, 0, width, headerHeight, 0, 0)
			d.Fill(p.Background2)
			d.BeginPath()
			d.Rect(0, headerHeight-1, width, 1, 0, 0)
			d.Fill(p.Stroke2)
			cols := kind.columns(width)
			d.DrawText(cols[0].title, cols[0].x+8, 21, headerFont)
			drawTextRightAligned(d, cols[1].title, cols[1].x+cols[1].w-8, 21, 12, headerFont)
			d.DrawText(cols[2].title, cols[2].x+8, 21, headerFont)
			d.DrawText(cols[3].title, cols[3].x+8, 21, headerFont)
		} else {
			bodyTop = 0
		}
		// Clip row area.
		d.Save()
		d.BeginPath()
		d.Rect(0, bodyTop, width, height-bodyTop, 0, 0)
		d.Clip()

		first := int(offset / float64(rowHeight))
		if first < 0 {
			first = 0
		}
		// Draw a generous fixed window; anything past the viewport is clipped.
		const maxVisibleRows = 120
		last := first + maxVisibleRows
		if last > len(items) {
			last = len(items)
		}
		cols := kind.columns(width)
		for index := first; index < last; index++ {
			item := items[index]
			y := bodyTop + float32(float64(index)*float64(rowHeight)-offset)
			if y+rowHeight < bodyTop || y > height {
				continue
			}
			if index == selected {
				d.BeginPath()
				d.Rect(4, y+2, width-8, rowHeight-4, 4, 4)
				d.Fill(p.BrandBackground2)
			} else if index == hover {
				d.BeginPath()
				d.Rect(4, y+2, width-8, rowHeight-4, 4, 4)
				d.Fill(p.SubtleBackgroundHover)
			}
			if kind.tree {
				indent := float32(item.Depth) * 16
				x := indent + 8
				if item.Expandable {
					kind.drawChevron(d, x+4, y+rowHeight/2, item.Expanded, p.Foreground2)
				}
				iconX := x + 14
				if item.Expandable {
					iconX = x + 16
				}
				kind.drawIcon(d, item, iconX, y+(rowHeight-16)/2)
				textX := iconX + 22
				available := width - textX - 8
				label := kind.fitText(item.Name, available, 13)
				d.DrawText(label, textX, y+rowHeight/2+5, rowFont)
			} else {
				kind.drawIcon(d, item, 10, y+(rowHeight-16)/2)
				nameX := float32(34)
				nameWidth := cols[1].x - nameX - 8
				if nameWidth < 20 {
					nameWidth = 20
				}
				name := kind.fitText(item.Name, nameWidth, 13)
				d.DrawText(name, nameX, y+rowHeight/2+5, rowFont)
				size := kind.fitText(item.Size, cols[1].w-16, 13)
				drawTextRightAligned(d, size, cols[1].x+cols[1].w-8, y+rowHeight/2+5, 13, rowFont)
				typ := kind.fitText(item.Type, cols[2].w-16, 13)
				d.DrawText(typ, cols[2].x+8, y+rowHeight/2+5, rowFont)
				modified := kind.fitText(item.Modified, cols[3].w-16, 13)
				d.DrawText(modified, cols[3].x+8, y+rowHeight/2+5, rowFont)
			}
		}
		d.Restore()

		// Scrollbar.
		maxOffset := kind.maxOffsetFor(height)
		if maxOffset > 0.5 {
			viewport := float64(height) - float64(headerHeight)
			content := float64(len(items)) * float64(rowHeight)
			trackX := width - 10
			trackY := headerHeight + 2
			trackH := height - headerHeight - 4
			thumbH := float32(float64(trackH) * viewport / content)
			if thumbH < 24 {
				thumbH = 24
			}
			if thumbH > trackH {
				thumbH = trackH
			}
			travel := trackH - thumbH
			thumbY := trackY + float32(offset/maxOffset)*travel
			d.BeginPath()
			d.Rect(trackX, thumbY, 4, thumbH, 2, 2)
			d.Fill(p.Stroke2)
		}
	})
}

type fileListColumn struct {
	title string
	x     float32
	w     float32
}

func (v *FileListView) columns(width float32) [4]fileListColumn {
	right := width - 12 // scrollbar gutter
	modW := float32(132)
	if width < 560 {
		modW = 112
	}
	typeW := float32(104)
	if width < 520 {
		typeW = 78
	}
	sizeW := float32(88)
	if width < 520 {
		sizeW = 72
	}
	modX := right - modW
	typeX := modX - typeW
	sizeX := typeX - sizeW
	nameW := sizeX
	if nameW < 80 {
		nameW = 80
	}
	return [4]fileListColumn{
		{title: "名称", x: 0, w: nameW},
		{title: "大小", x: sizeX, w: sizeW},
		{title: "类型", x: typeX, w: typeW},
		{title: "修改时间", x: modX, w: modW},
	}
}

func (v *FileListView) drawChevron(d *wenyi.CanvasDraw, cx, cy float32, expanded bool, color wenyi.Color) {
	d.BeginPath()
	if expanded {
		d.MoveTo(cx-4, cy-2)
		d.LineTo(cx+4, cy-2)
		d.LineTo(cx, cy+3)
	} else {
		d.MoveTo(cx-2, cy-4)
		d.LineTo(cx+3, cy)
		d.LineTo(cx-2, cy+4)
	}
	d.ClosePath()
	d.Fill(color)
}

func (v *FileListView) drawIcon(d *wenyi.CanvasDraw, item FileListItem, x, y float32) {
	isFolder := item.IsDir || item.Kind == FileItemFolder
	icon := v.fileIcon
	if isFolder {
		icon = v.folderIcon
	}
	if icon != nil && icon.Valid() {
		d.DrawImage(icon,
			wenyi.Rect{X: x, Y: y, W: 16, H: 16},
			wenyi.Rect{},
			wenyi.RGB(255, 255, 255),
			wenyi.ImageFilterLinear)
		return
	}
	if isFolder {
		// Neutral fallback when shell icons are unavailable (non-Windows).
		d.BeginPath()
		d.Rect(x+1, y+1, 8, 5, 1.5, 1.5)
		d.Fill(wenyi.RGBA(232, 160, 24, 255))
		d.BeginPath()
		d.Rect(x, y+4, 16, 11, 2, 2)
		d.Fill(wenyi.RGBA(255, 196, 46, 255))
		d.BeginPath()
		d.Rect(x+2, y+6, 12, 1, 0.5, 0.5)
		d.Fill(wenyi.RGBA(255, 225, 130, 180))
		return
	}
	// One neutral page fallback for every non-folder row.
	d.BeginPath()
	d.Rect(x+2, y+1, 12, 14, 1.5, 1.5)
	d.Fill(wenyi.RGBA(250, 250, 250, 255))
	d.BeginPath()
	d.Rect(x+2, y+1, 12, 14, 1.5, 1.5)
	d.Stroke(1, wenyi.RGBA(148, 163, 184, 255))
	d.BeginPath()
	d.MoveTo(x+10, y+1)
	d.LineTo(x+14, y+5)
	d.LineTo(x+10, y+5)
	d.ClosePath()
	d.Fill(wenyi.RGBA(203, 213, 225, 255))
	d.BeginPath()
	d.Rect(x+5, y+8, 6, 1, 0.4, 0.4)
	d.Rect(x+5, y+11, 4, 1, 0.4, 0.4)
	d.Fill(wenyi.RGBA(148, 163, 184, 255))
}

func drawTextRightAligned(d *wenyi.CanvasDraw, text string, right, y, fontSize float32, ts wenyi.TextStyle) {
	if text == "" {
		return
	}
	width := estimateTextWidth(text, fontSize)
	d.DrawText(text, right-width, y, ts)
}

func (v *FileListView) fitText(text string, maxWidth, fontSize float32) string {
	if text == "" || maxWidth <= 0 {
		return ""
	}
	if estimateTextWidth(text, fontSize) <= maxWidth {
		return text
	}
	const ellipsis = "…"
	limit := maxWidth - estimateTextWidth(ellipsis, fontSize)
	if limit <= 0 {
		return ellipsis
	}
	var out []rune
	width := float32(0)
	for _, r := range text {
		w := estimateRuneWidth(r, fontSize)
		if width+w > limit {
			break
		}
		out = append(out, r)
		width += w
	}
	return string(out) + ellipsis
}

func estimateTextWidth(text string, fontSize float32) float32 {
	var total float32
	for _, r := range text {
		total += estimateRuneWidth(r, fontSize)
	}
	return total
}

func estimateRuneWidth(r rune, fontSize float32) float32 {
	if r == ' ' {
		return fontSize * 0.28
	}
	if unicode.Is(unicode.Han, r) || r >= 0x2E80 {
		return fontSize
	}
	switch r {
	case 'i', 'l', 'I', '!', '.', ',', ':', ';', '\'', '|':
		return fontSize * 0.28
	case 'm', 'w', 'M', 'W':
		return fontSize * 0.84
	case 'f', 't', 'r', '(', ')', '[', ']', '-', '_':
		return fontSize * 0.38
	}
	if r >= '0' && r <= '9' {
		return fontSize * 0.56
	}
	if r >= 'A' && r <= 'Z' {
		return fontSize * 0.66
	}
	return fontSize * 0.54
}

func (v *FileListView) rowAt(localX, localY float32) int {
	width, _ := v.hostExtent()
	if localY < v.headerSize {
		return -1
	}
	if width-localX < 12 && v.maxOffsetFor(v.hostHeight()) > 0 {
		return -1
	}
	relative := float64(localY-v.headerSize) + v.offset
	index := int(relative / float64(v.rowHeight))
	if index < 0 || index >= len(v.items) {
		return -1
	}
	return index
}

func (v *FileListView) hostHeight() float32 {
	_, height := v.hostExtent()
	return height
}

func (v *FileListView) localPoint(ev wenyi.Event) (float32, float32, float32, float32) {
	rect, err := v.el.Layout()
	if err != nil {
		return ev.PointerX, ev.PointerY, 640, 320
	}
	return ev.PointerX - rect.X, ev.PointerY - rect.Y, rect.W, rect.H
}

func (v *FileListView) onPointerDown(ev wenyi.Event) {
	if isCapturePhase(ev) {
		// Host subscriptions receive capture and bubble phases; act once on the
		// target/bubble pass so right-click callbacks and activation are single.
		return
	}
	x, y, width, height := v.localPoint(ev)
	_ = v.el.Focus()
	if ev.Button == wenyi.PointerButtonRight {
		index := v.rowAt(x, y)
		if index < 0 {
			return
		}
		v.selected = index
		v.Refresh()
		if v.onSelect != nil {
			v.onSelect(index)
		}
		if v.onContextMenu != nil {
			v.onContextMenu(index, ev.PointerX, ev.PointerY)
		}
		return
	}
	// Scrollbar interaction.
	maxOffset := v.maxOffsetFor(height)
	if maxOffset > 0.5 && x >= width-14 {
		viewport := float64(height) - float64(v.headerSize)
		content := float64(len(v.items)) * float64(v.rowHeight)
		trackH := height - v.headerSize - 4
		thumbH := float32(float64(trackH) * viewport / content)
		if thumbH < 24 {
			thumbH = 24
		}
		if thumbH > trackH {
			thumbH = trackH
		}
		thumbY := v.headerSize + 2 + float32(v.offset/maxOffset)*(trackH-thumbH)
		if y >= thumbY && y <= thumbY+thumbH {
			v.dragging = true
			v.dragGrab = y - thumbY
		} else {
			ratio := float64((y - v.headerSize - thumbH/2) / (trackH - thumbH))
			if ratio < 0 {
				ratio = 0
			}
			if ratio > 1 {
				ratio = 1
			}
			v.offset = ratio * maxOffset
			v.Refresh()
		}
		return
	}
	index := v.rowAt(x, y)
	if index < 0 {
		v.selected = -1
		v.Refresh()
		if v.onSelect != nil {
			v.onSelect(-1)
		}
		return
	}
	now := time.Now()
	doubleClick := v.lastClick == index && !v.lastClickAt.IsZero() && now.Sub(v.lastClickAt) <= 450*time.Millisecond
	if v.tree && v.items[index].Expandable {
		indent := float32(v.items[index].Depth)*16 + 8
		if x >= indent && x <= indent+20 {
			if v.onToggle != nil {
				v.onToggle(index)
			}
			v.lastClick = -1
			v.lastClickAt = time.Time{}
			return
		}
	}
	v.selected = index
	v.lastClick = index
	v.lastClickAt = now
	v.Refresh()
	if v.onSelect != nil {
		v.onSelect(index)
	}
	if doubleClick {
		v.lastClick = -1
		v.lastClickAt = time.Time{}
		if v.onActivate != nil {
			v.onActivate(index)
		}
	}
}

func (v *FileListView) onPointerUp(ev wenyi.Event) {
	if isCapturePhase(ev) {
		return
	}
	v.dragging = false
}

func (v *FileListView) onPointerMove(ev wenyi.Event) {
	if isCapturePhase(ev) {
		return
	}
	x, y, width, height := v.localPoint(ev)
	if v.dragging {
		maxOffset := v.maxOffsetFor(height)
		viewport := float64(height) - float64(v.headerSize)
		content := float64(len(v.items)) * float64(v.rowHeight)
		trackH := height - v.headerSize - 4
		thumbH := float32(float64(trackH) * viewport / content)
		if thumbH < 24 {
			thumbH = 24
		}
		if thumbH > trackH {
			thumbH = trackH
		}
		travel := trackH - thumbH
		if travel > 0 {
			ratio := float64((y - v.headerSize - 2 - v.dragGrab) / travel)
			if ratio < 0 {
				ratio = 0
			}
			if ratio > 1 {
				ratio = 1
			}
			v.offset = ratio * maxOffset
			v.Refresh()
		}
		return
	}
	hover := v.rowAt(x, y)
	if hover != v.hover {
		v.hover = hover
		if x < width {
			v.Refresh()
		}
	}
}

func (v *FileListView) onPointerLeave(ev wenyi.Event) {
	if isCapturePhase(ev) {
		return
	}
	if v.hover != -1 {
		v.hover = -1
		v.Refresh()
	}
}

func (v *FileListView) onWheel(ev wenyi.Event) {
	if isCapturePhase(ev) {
		return
	}
	delta := ev.DeltaY
	if delta == 0 {
		delta = ev.Rect.H
	}
	if delta == 0 {
		delta = ev.DeltaX
	}
	_, height := v.hostExtent()
	maxOffset := v.maxOffsetFor(height)
	if maxOffset <= 0 {
		return
	}
	v.offset += float64(delta)
	if v.offset < 0 {
		v.offset = 0
	}
	if v.offset > maxOffset {
		v.offset = maxOffset
	}
	v.Refresh()
}

func (v *FileListView) onKeyDown(ev wenyi.Event) {
	if isCapturePhase(ev) {
		return
	}
	if len(v.items) == 0 {
		return
	}
	move := func(index int) {
		if index < 0 {
			index = 0
		}
		if index >= len(v.items) {
			index = len(v.items) - 1
		}
		v.selected = index
		v.ensureVisible(index)
		v.Refresh()
		if v.onSelect != nil {
			v.onSelect(index)
		}
	}
	switch ev.Key {
	case 38: // up
		if v.selected < 0 {
			move(0)
		} else {
			move(v.selected - 1)
		}
	case 40: // down
		if v.selected < 0 {
			move(0)
		} else {
			move(v.selected + 1)
		}
	case 36: // home
		move(0)
	case 35: // end
		move(len(v.items) - 1)
	case 33: // page up
		if v.selected < 0 {
			move(0)
		} else {
			move(v.selected - 8)
		}
	case 34: // page down
		if v.selected < 0 {
			move(0)
		} else {
			move(v.selected + 8)
		}
	case 13: // enter
		if v.selected >= 0 && v.onActivate != nil && !ev.Repeat {
			v.onActivate(v.selected)
		}
	case 39: // right
		if v.tree && v.selected >= 0 && v.items[v.selected].Expandable &&
			!v.items[v.selected].Expanded && v.onToggle != nil {
			v.onToggle(v.selected)
		}
	case 37: // left
		if v.tree && v.selected >= 0 && v.items[v.selected].Expandable &&
			v.items[v.selected].Expanded && v.onToggle != nil {
			v.onToggle(v.selected)
		}
	}
}
