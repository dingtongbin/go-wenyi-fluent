// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// TreeSelectionMode selects single or multiple TreeView selection.
type TreeSelectionMode string

const (
	TreeViewSingleSelection   TreeSelectionMode = "single"
	TreeViewMultipleSelection TreeSelectionMode = "multiple"

	TreeSingleSelection = TreeViewSingleSelection
	TreeMultiSelection  = TreeViewMultipleSelection
)

func normalizeTreeSelectionMode(mode TreeSelectionMode) TreeSelectionMode {
	if mode == TreeViewMultipleSelection || mode == TreeMultiSelection {
		return TreeViewMultipleSelection
	}
	return TreeViewSingleSelection
}

// TreeNode describes one hierarchical TreeView node. ID is optional (a stable
// path ID is generated when empty). Expanded controls the initial state.
// Lazy marks a node whose children are requested through
// TreeViewOnLazyExpand on first expansion. Icon is an optional leading Fluent
// icon name and Badge/BadgeColor add a trailing pill badge. Disabled nodes are
// rendered with disabled ink and skipped by pointer/keyboard interaction.
type TreeNode struct {
	ID         string
	Label      string
	A11yName   string
	Icon       string
	Badge      string
	BadgeColor BadgeColor
	Children   []TreeNode
	Lazy       bool
	Expanded   bool
	Disabled   bool
}

// TreeViewProps configures k.TreeView and the registered
// "<namespace>.treeview" factory.
type TreeViewProps struct {
	Nodes             []TreeNode
	Label             string
	SelectionMode     TreeSelectionMode
	ExpandedIDs       []string
	Width             float32
	Height            float32
	MinWidth          float32
	MaxWidth          float32
	MinHeight         float32
	MaxHeight         float32
	Grow              bool
	Background        wenyi.Color
	BorderWidth       float32
	BorderColor       wenyi.Color
	borderSet         bool
	Radius            float32
	radiusSet         bool
	OnSelectionChange func(ids []string)
	OnExpandedChange  func(id string, expanded bool)
	OnLazyExpand      func(id string) []TreeNode
	OnActivate        func(id string)
	OnReady           func(*TreeViewController)
	DebugName         string
}

// TreeViewOption configures k.TreeView.
type TreeViewOption interface{ applyTreeView(*TreeViewProps) }

// TreeViewController exposes programmatic selection, expansion, focus,
// scrolling and virtualization refresh control over a TreeView.
type TreeViewController struct {
	selectedIDsFn     func() []string
	selectedIDFn      func() string
	selectFn          func(string) bool
	toggleSelectFn    func(string) bool
	clearSelectionFn  func() bool
	isSelectedFn      func(string) bool
	expandFn          func(string) bool
	collapseFn        func(string) bool
	toggleExpandedFn  func(string) bool
	isExpandedFn      func(string) bool
	focusFn           func(string) bool
	scrollToFn        func(string) bool
	focusedIDFn       func() string
	visibleRowCountFn func() int
	nodeCountFn       func() int
	refreshFn         func()
}

// SelectedIDs returns the selected node IDs in selection order.
func (c *TreeViewController) SelectedIDs() []string {
	if c == nil || c.selectedIDsFn == nil {
		return nil
	}
	return c.selectedIDsFn()
}

// SelectedID returns the first selected node ID, or an empty string.
func (c *TreeViewController) SelectedID() string {
	if c == nil || c.selectedIDFn == nil {
		return ""
	}
	return c.selectedIDFn()
}

// Select selects only the node with the given ID and returns whether it was
// found and enabled.
func (c *TreeViewController) Select(id string) bool {
	if c == nil || c.selectFn == nil {
		return false
	}
	return c.selectFn(id)
}

// ToggleSelect toggles selection of the node with the given ID.
func (c *TreeViewController) ToggleSelect(id string) bool {
	if c == nil || c.toggleSelectFn == nil {
		return false
	}
	return c.toggleSelectFn(id)
}

// ClearSelection clears all selected nodes and reports whether selection
// changed.
func (c *TreeViewController) ClearSelection() bool {
	if c == nil || c.clearSelectionFn == nil {
		return false
	}
	return c.clearSelectionFn()
}

// IsSelected reports whether the node with the given ID is selected.
func (c *TreeViewController) IsSelected(id string) bool {
	if c == nil || c.isSelectedFn == nil {
		return false
	}
	return c.isSelectedFn(id)
}

// Expand expands the node with the given ID (lazy nodes load children) and
// reports whether expansion changed.
func (c *TreeViewController) Expand(id string) bool {
	if c == nil || c.expandFn == nil {
		return false
	}
	return c.expandFn(id)
}

// Collapse collapses the node with the given ID and reports whether state
// changed.
func (c *TreeViewController) Collapse(id string) bool {
	if c == nil || c.collapseFn == nil {
		return false
	}
	return c.collapseFn(id)
}

// ToggleExpanded toggles expansion of the node with the given ID.
func (c *TreeViewController) ToggleExpanded(id string) bool {
	if c == nil || c.toggleExpandedFn == nil {
		return false
	}
	return c.toggleExpandedFn(id)
}

// IsExpanded reports whether the node with the given ID is expanded.
func (c *TreeViewController) IsExpanded(id string) bool {
	if c == nil || c.isExpandedFn == nil {
		return false
	}
	return c.isExpandedFn(id)
}

// Focus expands collapsed ancestors, makes the node visible and focuses its
// row.
func (c *TreeViewController) Focus(id string) bool {
	if c == nil || c.focusFn == nil {
		return false
	}
	return c.focusFn(id)
}

// ScrollTo expands collapsed ancestors and scrolls the node row into view.
func (c *TreeViewController) ScrollTo(id string) bool {
	if c == nil || c.scrollToFn == nil {
		return false
	}
	return c.scrollToFn(id)
}

// FocusedID returns the roving focused node ID.
func (c *TreeViewController) FocusedID() string {
	if c == nil || c.focusedIDFn == nil {
		return ""
	}
	return c.focusedIDFn()
}

// VisibleRowCount returns the number of flattened visible rows (expanded
// nodes), independent of how many virtual row slots are rendered.
func (c *TreeViewController) VisibleRowCount() int {
	if c == nil || c.visibleRowCountFn == nil {
		return 0
	}
	return c.visibleRowCountFn()
}

// NodeCount returns the total number of loaded nodes in the tree.
func (c *TreeViewController) NodeCount() int {
	if c == nil || c.nodeCountFn == nil {
		return 0
	}
	return c.nodeCountFn()
}

// Refresh recomputes the viewport height and virtual row pool from the current
// laid-out ScrollArea height and re-renders visible rows. Call after a
// programmatic window resize when Grow is used without an explicit Height.
func (c *TreeViewController) Refresh() {
	if c != nil && c.refreshFn != nil {
		c.refreshFn()
	}
}

// ---- TreeView options ----

type treeViewNodesOption []TreeNode

func cloneTreeNodes(nodes []TreeNode) []TreeNode {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]TreeNode, len(nodes))
	for i := range nodes {
		out[i] = nodes[i]
		out[i].Children = cloneTreeNodes(nodes[i].Children)
	}
	return out
}

func (o treeViewNodesOption) applyTreeView(p *TreeViewProps) {
	p.Nodes = cloneTreeNodes([]TreeNode(o))
}

// TreeViewNodes seeds the root tree nodes.
func TreeViewNodes(nodes ...TreeNode) treeViewNodesOption {
	return treeViewNodesOption(cloneTreeNodes(nodes))
}

type treeViewLabelOption string

func (o treeViewLabelOption) applyTreeView(p *TreeViewProps) { p.Label = string(o) }

// TreeViewLabel sets the accessible List name ("Tree").
func TreeViewLabel(label string) treeViewLabelOption { return treeViewLabelOption(label) }

type treeViewSelectionModeOption TreeSelectionMode

func (o treeViewSelectionModeOption) applyTreeView(p *TreeViewProps) {
	p.SelectionMode = TreeSelectionMode(o)
}

// TreeViewSelectionMode selects single (default) or multiple selection.
func TreeViewSelectionMode(mode TreeSelectionMode) treeViewSelectionModeOption {
	return treeViewSelectionModeOption(mode)
}

type treeViewMultiSelectOption bool

func (o treeViewMultiSelectOption) applyTreeView(p *TreeViewProps) {
	if bool(o) {
		p.SelectionMode = TreeViewMultipleSelection
	} else {
		p.SelectionMode = TreeViewSingleSelection
	}
}

// TreeViewMultiSelect enables or disables multiple selection.
func TreeViewMultiSelect(v bool) treeViewMultiSelectOption {
	return treeViewMultiSelectOption(v)
}

type treeViewExpandedIDsOption []string

func (o treeViewExpandedIDsOption) applyTreeView(p *TreeViewProps) {
	p.ExpandedIDs = append([]string(nil), o...)
}

// TreeViewExpandedIDs expands the nodes with the given IDs initially.
func TreeViewExpandedIDs(ids ...string) treeViewExpandedIDsOption {
	return treeViewExpandedIDsOption(append([]string(nil), ids...))
}

type treeViewSelectionChangeOption struct{ fn func([]string) }

func (o treeViewSelectionChangeOption) applyTreeView(p *TreeViewProps) {
	p.OnSelectionChange = o.fn
}

// TreeViewOnSelectionChange registers the selection callback with the selected
// IDs in selection order.
func TreeViewOnSelectionChange(fn func(ids []string)) treeViewSelectionChangeOption {
	return treeViewSelectionChangeOption{fn: fn}
}

type treeViewExpandedChangeOption struct{ fn func(string, bool) }

func (o treeViewExpandedChangeOption) applyTreeView(p *TreeViewProps) {
	p.OnExpandedChange = o.fn
}

// TreeViewOnExpandedChange registers the expansion callback with node ID and
// expanded state.
func TreeViewOnExpandedChange(fn func(id string, expanded bool)) treeViewExpandedChangeOption {
	return treeViewExpandedChangeOption{fn: fn}
}

type treeViewLazyExpandOption struct{ fn func(string) []TreeNode }

func (o treeViewLazyExpandOption) applyTreeView(p *TreeViewProps) {
	p.OnLazyExpand = o.fn
}

// TreeViewOnLazyExpand registers the lazy child loading callback invoked once
// when a Lazy node expands; returned nodes become its loaded children.
func TreeViewOnLazyExpand(fn func(id string) []TreeNode) treeViewLazyExpandOption {
	return treeViewLazyExpandOption{fn: fn}
}

type treeViewActivateOption struct{ fn func(string) }

func (o treeViewActivateOption) applyTreeView(p *TreeViewProps) {
	p.OnActivate = o.fn
}

// TreeViewOnActivate registers the activation callback invoked by Enter on the
// focused node (after toggling expansion or selecting a leaf).
func TreeViewOnActivate(fn func(id string)) treeViewActivateOption {
	return treeViewActivateOption{fn: fn}
}

type treeViewControlOption struct{ fn func(*TreeViewController) }

func (o treeViewControlOption) applyTreeView(p *TreeViewProps) {
	p.OnReady = o.fn
}

// TreeViewControl receives a controller for programmatic selection, expansion,
// focus, scrolling and virtualization refresh.
func TreeViewControl(fn func(*TreeViewController)) treeViewControlOption {
	return treeViewControlOption{fn: fn}
}

func (o widthOption) applyTreeView(p *TreeViewProps)     { p.Width = float32(o) }
func (o heightOption) applyTreeView(p *TreeViewProps)    { p.Height = float32(o) }
func (o minWidthOption) applyTreeView(p *TreeViewProps)  { p.MinWidth = float32(o) }
func (o maxWidthOption) applyTreeView(p *TreeViewProps)  { p.MaxWidth = float32(o) }
func (o minHeightOption) applyTreeView(p *TreeViewProps) { p.MinHeight = float32(o) }
func (o maxHeightOption) applyTreeView(p *TreeViewProps) { p.MaxHeight = float32(o) }
func (o growOption) applyTreeView(p *TreeViewProps)      { p.Grow = bool(o) }
func (o backgroundOption) applyTreeView(p *TreeViewProps) {
	p.Background = wenyi.Color(o)
}
func (o borderOption) applyTreeView(p *TreeViewProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyTreeView(p *TreeViewProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

var (
	_ TreeViewOption = TreeViewNodes()
	_ TreeViewOption = TreeViewLabel("")
	_ TreeViewOption = TreeViewSelectionMode(TreeViewSingleSelection)
	_ TreeViewOption = TreeViewMultiSelect(true)
	_ TreeViewOption = TreeViewExpandedIDs()
	_ TreeViewOption = TreeViewOnSelectionChange(nil)
	_ TreeViewOption = TreeViewOnExpandedChange(nil)
	_ TreeViewOption = TreeViewOnLazyExpand(nil)
	_ TreeViewOption = TreeViewOnActivate(nil)
	_ TreeViewOption = TreeViewControl(nil)
	_ TreeViewOption = Width(0)
	_ TreeViewOption = Height(0)
	_ TreeViewOption = MinWidth(0)
	_ TreeViewOption = MaxWidth(0)
	_ TreeViewOption = MinHeight(0)
	_ TreeViewOption = MaxHeight(0)
	_ TreeViewOption = Grow()
	_ TreeViewOption = Background(wenyi.Color{})
	_ TreeViewOption = Border(0, wenyi.Color{})
	_ TreeViewOption = Radius(0)
	_ TreeViewOption = debugNameOption("")
)

type treeNodeState struct {
	id         string
	keyPath    string
	label      string
	a11yName   string
	icon       string
	badge      string
	badgeColor BadgeColor
	disabled   bool
	lazy       bool
	loaded     bool
	expanded   bool
	children   []*treeNodeState
	parent     *treeNodeState
	depth      int
}

func (n *treeNodeState) hasChildren() bool {
	if n == nil {
		return false
	}
	return len(n.children) > 0 || (n.lazy && !n.loaded)
}

type treeRowSlot struct {
	index     int
	btn       *wenyi.Element
	content   *wenyi.Element
	indent    *wenyi.Element
	chevron   *wenyi.Element
	icon      *wenyi.Element
	label     *wenyi.Element
	spacer    *wenyi.Element
	badge     *wenyi.Element
	badgeText *wenyi.Element
	node      *treeNodeState
	rowIndex  int
	hover     bool
	pressed   bool
}

func treeViewViewportHeight(root *wenyi.Element, props TreeViewProps, metrics TreeViewMetrics) float32 {
	h := props.Height
	if h <= 0 {
		if props.Grow {
			if rect, err := root.Layout(); err == nil && rect.H > 0 {
				h = rect.H
			} else if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
				if rect, err := parent.Layout(); err == nil && rect.H > 0 {
					h = rect.H
				}
			}
			if h <= 0 {
				if scene := findSceneRoot(root); scene != nil && scene.Valid() {
					if rect, err := scene.Layout(); err == nil && rect.H > 0 {
						h = rect.H
					} else if app := root.App(); app != nil {
						for _, win := range app.Windows() {
							if win == nil {
								continue
							}
							wr := win.Root()
							if wr == nil || !wr.Valid() || wr.Handle() != scene.Handle() {
								continue
							}
							if info, err := win.ScaleInfo(); err == nil && info.LayoutHeight > 0 {
								h = float32(info.LayoutHeight)
							}
						}
					}
				}
			}
		}
	}
	if h <= 0 {
		h = metrics.DefaultHeight
	}
	if h <= 0 {
		h = 240
	}
	if metrics.BorderWidth > 0 && h > 2*metrics.BorderWidth {
		h -= 2 * metrics.BorderWidth
	}
	if h < metrics.RowHeight {
		h = metrics.RowHeight
	}
	return h
}

// TreeView builds a virtualized Fluent TreeView: hierarchical nodes with
// expand/collapse chevrons, leading icons, trailing badges, single or multiple
// selection, lazy child loading, disabled nodes, roving keyboard focus
// (Up/Down/Home/End/Left/Right/Enter/Space), a fixed-height scrolling
// ScrollArea with a bounded reusable row-slot pool (virtualization for large
// trees), compact density metrics and controller selection/expansion/focus/
// scroll/refresh control.
//
// The current wenyi core A11yRole enum has no Tree/TreeItem roles; the root and
// row slots therefore use List/ListItem roles with Expanded/Selected/Disabled
// flags, ValueNow and a "Level N" description until upstream adds tree roles.
func (k *Kit) TreeView(parent *wenyi.Element, opts ...TreeViewOption) *wenyi.Element {
	props := TreeViewProps{
		Label:         "Tree",
		SelectionMode: TreeViewSingleSelection,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTreeView(&props)
		}
	}
	return k.buildTreeView(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildTreeView(parent *wenyi.Element, props TreeViewProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "treeview", props.DebugName)
	metrics := k.design.Metrics.TreeView
	if metrics.RowHeight <= 0 {
		metrics.RowHeight = 32
	}
	if metrics.Indent <= 0 {
		metrics.Indent = 16
	}
	if metrics.ChevronSize <= 0 {
		metrics.ChevronSize = 12
	}
	if metrics.IconSize <= 0 {
		metrics.IconSize = 16
	}
	if metrics.Gap < 0 {
		metrics.Gap = 0
	}
	if metrics.PaddingH < 0 {
		metrics.PaddingH = 0
	}
	if metrics.BadgeHeight <= 0 {
		metrics.BadgeHeight = 20
	}
	if metrics.Radius <= 0 {
		metrics.Radius = 4
	}
	if metrics.BorderWidth < 0 {
		metrics.BorderWidth = 0
	}
	if metrics.DefaultHeight <= 0 {
		metrics.DefaultHeight = 240
	}
	rowH := metrics.RowHeight
	borderW := metrics.BorderWidth
	if props.borderSet {
		borderW = props.BorderWidth
	} else if props.BorderWidth > 0 {
		borderW = props.BorderWidth
	}
	if borderW < 0 {
		borderW = 0
	}
	borderColor := p.Stroke2
	if props.BorderColor != (wenyi.Color{}) {
		borderColor = props.BorderColor
	}
	background := p.Background1
	if props.Background != (wenyi.Color{}) {
		background = props.Background
	}
	radius := metrics.Radius
	if props.radiusSet {
		radius = props.Radius
	} else if props.Radius > 0 {
		radius = props.Radius
	}
	label := props.Label
	if label == "" {
		label = "Tree"
	}
	selectionMode := normalizeTreeSelectionMode(props.SelectionMode)

	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Background(background).
		BorderWidth(borderW).
		BorderColor(borderColor).
		Radius(radius).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0)
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	} else {
		rootStyle = rootStyle.WidthPercent(100)
	}
	if props.MinWidth > 0 {
		rootStyle = rootStyle.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		rootStyle = rootStyle.MaxWidth(props.MaxWidth)
	}
	if props.Height > 0 {
		rootStyle = rootStyle.Height(props.Height)
	} else if !props.Grow {
		rootStyle = rootStyle.Height(metrics.DefaultHeight)
	}
	if props.MinHeight > 0 {
		rootStyle = rootStyle.MinHeight(props.MinHeight)
	}
	if props.MaxHeight > 0 {
		rootStyle = rootStyle.MaxHeight(props.MaxHeight)
	}
	if props.Grow {
		rootStyle = rootStyle.FlexGrow(1).FlexShrink(1)
	}
	root := wenyi.NewColumn(parent, rootStyle)
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleList, label, "")

	scroll := wenyi.NewScrollArea(root, 0, true, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		FlexGrow(1).
		FlexShrink(1))
	setElementDebugName(scroll, debugChildName(debugRoot, "scroll"))
	_ = applyScrollbarStyle(scroll, k.scrollbarSpec(), true)
	content := wenyi.NewColumn(scroll, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(content, debugChildName(debugRoot, "content"))
	topSpacer := wenyi.NewContainer(content, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		Height(0).
		FlexShrink(0))
	setElementDebugName(topSpacer, debugChildName(debugRoot, "spacer.top"))
	rowsHost := wenyi.NewColumn(content, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(rowsHost, debugChildName(debugRoot, "rows"))
	bottomSpacer := wenyi.NewContainer(content, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		Height(0).
		FlexShrink(0))
	setElementDebugName(bottomSpacer, debugChildName(debugRoot, "spacer.bottom"))

	nodeByID := map[string]*treeNodeState{}
	var roots []*treeNodeState
	var cloneNode func(src TreeNode, parentNode *treeNodeState, depth int, path string) *treeNodeState
	cloneNode = func(src TreeNode, parentNode *treeNodeState, depth int, path string) *treeNodeState {
		id := src.ID
		if id == "" {
			id = path
		}
		n := &treeNodeState{
			id: id, keyPath: path, label: src.Label, a11yName: src.A11yName,
			icon: src.Icon, badge: src.Badge, badgeColor: src.BadgeColor,
			disabled: src.Disabled, lazy: src.Lazy, expanded: src.Expanded,
			parent: parentNode, depth: depth,
		}
		nodeByID[id] = n
		if len(src.Children) > 0 {
			n.children = make([]*treeNodeState, len(src.Children))
			for i := range src.Children {
				n.children[i] = cloneNode(src.Children[i], n, depth+1, path+"."+itoa(i))
			}
		}
		return n
	}
	for i := range props.Nodes {
		roots = append(roots, cloneNode(props.Nodes[i], nil, 0, itoa(i)))
	}
	if len(props.ExpandedIDs) > 0 {
		wanted := make(map[string]bool, len(props.ExpandedIDs))
		for _, id := range props.ExpandedIDs {
			wanted[id] = true
		}
		var mark func(n *treeNodeState)
		mark = func(n *treeNodeState) {
			if n == nil {
				return
			}
			if wanted[n.id] {
				n.expanded = true
			}
			for _, c := range n.children {
				mark(c)
			}
		}
		for _, r := range roots {
			mark(r)
		}
	}

	selectedSet := map[string]bool{}
	var selectedOrder []string
	focusID := ""
	pendingFocusRestore := false
	focusWatchSub := (*wenyi.Subscription)(nil)
	closeFocusWatch := func() {
		if focusWatchSub != nil {
			_ = focusWatchSub.Close()
			focusWatchSub = nil
		}
	}
	watchPendingFocus := func() {
		if focusWatchSub != nil {
			return
		}
		scene := findSceneRoot(root)
		if scene == nil || !scene.Valid() {
			return
		}
		focusWatchSub, _ = scene.Subscribe(wenyi.EventClassMask(wenyi.EventClassFocus), wenyi.EventFocusChanged, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			if !root.Valid() {
				pendingFocusRestore = false
				closeFocusWatch()
				return
			}
			if findFocusedElement(scene) == nil {
				return
			}
			pendingFocusRestore = false
			closeFocusWatch()
		})
	}
	scrollOffset := float32(0)
	visibleRows := make([]*treeNodeState, 0, len(roots))
	slots := make([]*treeRowSlot, 0, 16)
	estimatedViewportH := treeViewViewportHeight(root, props, metrics)

	var (
		loadLazy         func(*treeNodeState, bool) bool
		notifySelection  func()
		rebuildVisible   func()
		ensureFocusValid func()
		setSelectedOnly  func(*treeNodeState) bool
		toggleSelected   func(*treeNodeState) bool
		expandNode       func(*treeNodeState) bool
		collapseNode     func(*treeNodeState) bool
		toggleExpanded   func(*treeNodeState) bool
		applySlotVisual  func(*treeRowSlot)
		updateFocusable  func()
		ensureSlots      func(int)
		createRowSlot    func(int) *treeRowSlot
		updateWindow     func(bool)
		currentViewportH func() float32
		scrollToOffset   func(float32)
		ensureRowVisible func(int)
		nodeIndex        func(*treeNodeState) int
		focusNode        func(*treeNodeState, bool, bool) bool
		moveFocus        func(int)
		focusBoundary    func(int)
		handleRowPointer func(*treeRowSlot, wenyi.Event)
		handleRowKey     func(*treeRowSlot, wenyi.Event)
		handleRowFocus   func(*treeRowSlot, bool)
	)

	loadLazy = func(n *treeNodeState, notify bool) bool {
		if n == nil || !n.lazy || n.loaded {
			return false
		}
		n.loaded = true
		var kids []TreeNode
		if props.OnLazyExpand != nil {
			kids = props.OnLazyExpand(n.id)
		}
		if len(kids) == 0 {
			n.expanded = false
			return false
		}
		n.children = make([]*treeNodeState, len(kids))
		for i := range kids {
			n.children[i] = cloneNode(kids[i], n, n.depth+1, n.keyPath+"."+itoa(i))
		}
		n.expanded = true
		if notify && props.OnExpandedChange != nil {
			props.OnExpandedChange(n.id, true)
		}
		return true
	}

	// Load children for initially expanded lazy nodes in deterministic tree
	// order.
	var loadInitial func(n *treeNodeState)
	loadInitial = func(n *treeNodeState) {
		if n == nil {
			return
		}
		if n.lazy && n.expanded && !n.loaded {
			loadLazy(n, false)
		}
		for _, c := range n.children {
			loadInitial(c)
		}
	}
	for _, r := range roots {
		loadInitial(r)
	}

	notifySelection = func() {
		if props.OnSelectionChange != nil {
			ids := append([]string(nil), selectedOrder...)
			props.OnSelectionChange(ids)
		}
	}

	rebuildVisible = func() {
		visibleRows = visibleRows[:0]
		var walk func(*treeNodeState)
		walk = func(n *treeNodeState) {
			if n == nil {
				return
			}
			visibleRows = append(visibleRows, n)
			if n.expanded {
				for _, c := range n.children {
					walk(c)
				}
			}
		}
		for _, r := range roots {
			walk(r)
		}
	}

	ensureFocusValid = func() {
		if focusID != "" {
			for _, n := range visibleRows {
				if n.id == focusID && !n.disabled {
					return
				}
			}
		}
		for _, id := range selectedOrder {
			for _, n := range visibleRows {
				if n.id == id && !n.disabled {
					focusID = id
					return
				}
			}
		}
		for _, n := range visibleRows {
			if !n.disabled {
				focusID = n.id
				return
			}
		}
		focusID = ""
	}

	setSelectedOnly = func(n *treeNodeState) bool {
		if n == nil || n.disabled {
			return false
		}
		if len(selectedOrder) == 1 && selectedOrder[0] == n.id {
			return false
		}
		selectedOrder = []string{n.id}
		selectedSet = map[string]bool{n.id: true}
		return true
	}

	toggleSelected = func(n *treeNodeState) bool {
		if n == nil || n.disabled {
			return false
		}
		if selectedSet[n.id] {
			delete(selectedSet, n.id)
			for i, id := range selectedOrder {
				if id == n.id {
					selectedOrder = append(selectedOrder[:i], selectedOrder[i+1:]...)
					break
				}
			}
			return true
		}
		selectedSet[n.id] = true
		selectedOrder = append(selectedOrder, n.id)
		return true
	}

	expandNode = func(n *treeNodeState) bool {
		if n == nil || n.disabled {
			return false
		}
		if n.lazy && !n.loaded {
			return loadLazy(n, true)
		}
		if !n.hasChildren() || n.expanded {
			return false
		}
		n.expanded = true
		if props.OnExpandedChange != nil {
			props.OnExpandedChange(n.id, true)
		}
		return true
	}

	collapseNode = func(n *treeNodeState) bool {
		if n == nil || n.disabled || !n.expanded {
			return false
		}
		n.expanded = false
		if props.OnExpandedChange != nil {
			props.OnExpandedChange(n.id, false)
		}
		return true
	}

	toggleExpanded = func(n *treeNodeState) bool {
		if n == nil || n.disabled {
			return false
		}
		if n.expanded {
			return collapseNode(n)
		}
		return expandNode(n)
	}

	applySlotVisual = func(slot *treeRowSlot) {
		if slot == nil || slot.btn == nil || !slot.btn.Valid() || slot.node == nil {
			return
		}
		node := slot.node
		selected := selectedSet[node.id]
		disabled := node.disabled
		restBg := clearFill
		if selected {
			restBg = p.SubtleBackgroundSelected
		}
		hoverBg := p.SubtleBackgroundHover
		if selected {
			hoverBg = p.SubtleBackgroundSelected
		}
		pressedBg := p.SubtleBackgroundPressed
		if selected {
			pressedBg = p.SubtleBackgroundSelected
		}
		cursor := wenyi.CursorHand
		if disabled {
			cursor = wenyi.CursorArrow
		}
		rowStyle := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyStart).
			WidthPercent(100).
			Height(rowH).
			PaddingTRBL(0, metrics.PaddingH, 0, metrics.PaddingH).
			Background(restBg).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(radius).
			FlexShrink(0).
			Cursor(cursor)
		_ = slot.btn.SetStyle(rowStyle)
		_ = slot.btn.SetHoverStyle(rowStyle.Background(hoverBg))
		_ = slot.btn.SetPressedStyle(rowStyle.Background(pressedBg))
		_ = slot.btn.SetStateStyle(wenyi.StateFocus, rowStyle.Background(restBg).BorderColor(p.StrokeFocus2))
		_ = slot.btn.SetDisabledStyle(rowStyle.Background(clearFill))
		_ = slot.btn.SetEnabled(!disabled)
		_ = slot.btn.SetVisible(true)
		fg := p.Foreground1
		if disabled {
			fg = p.ForegroundDisabled
		} else {
			switch {
			case slot.pressed:
				fg = p.Foreground1Pressed
			case slot.hover:
				fg = p.Foreground1Hover
			}
		}
		_ = slot.content.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyStart).
			WidthPercent(100).
			Height(rowH).
			Gap(metrics.Gap).
			FlexGrow(1).
			FlexShrink(1))
		_ = slot.indent.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(float32(node.depth) * metrics.Indent).
			Height(rowH).
			FlexShrink(0))
		chevColor := p.Foreground2
		if disabled {
			chevColor = p.ForegroundDisabled
		}
		if node.hasChildren() {
			iconName := IconChevronRight
			if node.expanded {
				iconName = IconChevronDown
			}
			resolved := k.resolveIcon(iconName, fonts)
			_ = slot.chevron.SetText(resolved.Text)
			_ = slot.chevron.SetTextStyle(wenyi.NewTextStyle().
				Font(resolved.Font).Size(metrics.ChevronSize).LineHeight(rowH).
				Color(chevColor).Align(wenyi.TextAlignCenter))
			_ = slot.chevron.SetVisible(true)
		} else {
			_ = slot.chevron.SetVisible(false)
		}
		if node.icon != "" {
			resolved := k.resolveIcon(node.icon, fonts)
			_ = slot.icon.SetText(resolved.Text)
			_ = slot.icon.SetTextStyle(wenyi.NewTextStyle().
				Font(resolved.Font).Size(metrics.IconSize).LineHeight(rowH).
				Color(fg).Align(wenyi.TextAlignCenter))
			_ = slot.icon.SetVisible(true)
		} else {
			_ = slot.icon.SetVisible(false)
		}
		_ = slot.label.SetText(node.label)
		_ = slot.label.SetTextStyle(roleStyle(Body1, fg, fonts))
		if node.badge != "" {
			bg, bfg, bborder := badgeColors(p, BadgeTint, node.badgeColor)
			_ = slot.badge.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Height(metrics.BadgeHeight).
				PaddingTRBL(0, SpacingXS, 0, SpacingXS).
				Background(bg).
				BorderWidth(1).
				BorderColor(bborder).
				Radius(metrics.BadgeHeight * 0.5).
				FlexShrink(0))
			_ = slot.badgeText.SetText(node.badge)
			_ = slot.badgeText.SetTextStyle(roleStyle(Caption2Strong, bfg, fonts))
			_ = slot.badge.SetVisible(true)
		} else {
			_ = slot.badge.SetVisible(false)
		}
		name := node.a11yName
		if name == "" {
			name = node.label
		}
		if name == "" {
			name = "Tree item"
		}
		desc := fmt.Sprintf("Level %d", node.depth+1)
		_ = slot.btn.SetA11y(wenyi.A11yRoleListItem, name, desc)
		flags := uint32(0)
		if selected {
			flags |= wenyi.A11yFlagSelected
		}
		if node.hasChildren() && node.expanded {
			flags |= wenyi.A11yFlagExpanded
		}
		if disabled {
			flags |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(slot.btn, flags, wenyi.A11yFlagSelected|wenyi.A11yFlagExpanded|wenyi.A11yFlagDisabled)
		value := 0.0
		if selected {
			value = 1
		}
		_ = slot.btn.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
		_ = slot.btn.SetFocusable(!disabled && node.id == focusID)
	}

	updateFocusable = func() {
		for _, slot := range slots {
			if slot == nil || slot.btn == nil || !slot.btn.Valid() {
				continue
			}
			if slot.node == nil {
				_ = slot.btn.SetFocusable(false)
				continue
			}
			_ = slot.btn.SetFocusable(!slot.node.disabled && slot.node.id == focusID)
		}
	}

	createRowSlot = func(slotIndex int) *treeRowSlot {
		rowDebug := debugChildName(debugRoot, "row["+itoa(slotIndex)+"]")
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyStart).
			Gap(0).
			WidthPercent(100).
			Height(rowH).
			PaddingTRBL(0, metrics.PaddingH, 0, metrics.PaddingH).
			Background(clearFill).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(radius).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		ts := roleStyle(Body1, p.Foreground1, fonts)
		btn := wenyi.NewButton(rowsHost, "", geom, ts)
		setElementDebugName(btn, rowDebug)
		_ = btn.SetTextStyle(ts)
		_ = btn.SetHoverStyle(geom.Background(p.SubtleBackgroundHover))
		_ = btn.SetPressedStyle(geom.Background(p.SubtleBackgroundPressed))
		_ = btn.SetStateStyle(wenyi.StateFocus, geom.BorderColor(p.StrokeFocus2))
		_ = btn.SetDisabledStyle(geom.Background(clearFill))
		attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, radius,
			-(metrics.PaddingH + 1), -1, rowDebug)
		_ = btn.SetVisible(false)
		_ = btn.SetFocusable(false)
		contentEl := wenyi.NewRow(btn, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyStart).
			WidthPercent(100).
			Height(rowH).
			Gap(metrics.Gap).
			FlexGrow(1).
			FlexShrink(1))
		setElementDebugName(contentEl, rowDebug+".content")
		indent := wenyi.NewContainer(contentEl, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(0).
			Height(rowH).
			FlexShrink(0))
		setElementDebugName(indent, rowDebug+".indent")
		chevron := wenyi.NewText(contentEl, "",
			wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(metrics.ChevronSize).Height(rowH).FlexShrink(0),
			wenyi.NewTextStyle().Size(metrics.ChevronSize).LineHeight(rowH).Align(wenyi.TextAlignCenter))
		setElementDebugName(chevron, rowDebug+".chevron")
		icon := wenyi.NewText(contentEl, "",
			wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(metrics.IconSize).Height(rowH).FlexShrink(0),
			wenyi.NewTextStyle().Size(metrics.IconSize).LineHeight(rowH).Align(wenyi.TextAlignCenter))
		setElementDebugName(icon, rowDebug+".icon")
		_ = icon.SetVisible(false)
		labelEl := wenyi.NewText(contentEl, "",
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(1),
			roleStyle(Body1, p.Foreground1, fonts))
		setElementDebugName(labelEl, rowDebug+".label")
		spacer := wenyi.NewContainer(contentEl, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			FlexGrow(1).
			FlexShrink(1).
			Height(1))
		setElementDebugName(spacer, rowDebug+".spacer")
		badge := wenyi.NewContainer(contentEl, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Height(metrics.BadgeHeight).
			PaddingTRBL(0, SpacingXS, 0, SpacingXS).
			Radius(metrics.BadgeHeight*0.5).
			BorderWidth(1).
			FlexShrink(0))
		setElementDebugName(badge, rowDebug+".badge")
		_ = badge.SetVisible(false)
		badgeText := wenyi.NewText(badge, "",
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			roleStyle(Caption2Strong, p.Foreground1, fonts))
		setElementDebugName(badgeText, rowDebug+".badge.text")
		slot := &treeRowSlot{
			index: slotIndex, btn: btn, content: contentEl, indent: indent,
			chevron: chevron, icon: icon, label: labelEl, spacer: spacer,
			badge: badge, badgeText: badgeText, rowIndex: -1,
		}
		_, _ = btn.OnHoverChange(func(v bool) {
			slot.hover = v
			applySlotVisual(slot)
		})
		_, _ = btn.OnPressedChange(func(v bool) {
			slot.pressed = v
			applySlotVisual(slot)
		})
		_, _ = btn.OnFocusChange(func(v bool) { handleRowFocus(slot, v) })
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			handleRowPointer(slot, ev)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			handleRowKey(slot, ev)
		})
		return slot
	}

	ensureSlots = func(n int) {
		for len(slots) < n {
			slots = append(slots, createRowSlot(len(slots)))
		}
	}

	currentViewportH = func() float32 {
		if scroll != nil && scroll.Valid() {
			if rect, err := scroll.Layout(); err == nil && rect.H > 0 {
				return rect.H
			}
		}
		return estimatedViewportH
	}

	updateWindow = func(force bool) {
		_ = force
		vpH := currentViewportH()
		if vpH <= 0 {
			vpH = estimatedViewportH
		}
		rowCount := len(visibleRows)
		totalH := float32(rowCount) * rowH
		maxOff := totalH - vpH
		if maxOff < 0 {
			maxOff = 0
		}
		if scrollOffset < 0 {
			scrollOffset = 0
		}
		if scrollOffset > maxOff {
			scrollOffset = maxOff
		}
		start := int(math.Floor(float64(scrollOffset / rowH)))
		if start > 0 {
			start--
		}
		if start > rowCount {
			start = rowCount
		}
		end := int(math.Ceil(float64((scrollOffset+vpH)/rowH))) + 1
		if end > rowCount {
			end = rowCount
		}
		rendered := end - start
		if rendered < 0 {
			rendered = 0
		}
		ensureSlots(rendered)
		topH := float32(start) * rowH
		bottomH := totalH - float32(start+rendered)*rowH
		if bottomH < 0 {
			bottomH = 0
		}
		_ = topSpacer.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			WidthPercent(100).
			Height(topH).
			FlexShrink(0))
		_ = bottomSpacer.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			WidthPercent(100).
			Height(bottomH).
			FlexShrink(0))
		// Preserve native focus across slot recycling: remember whether a slot
		// currently owns native focus, rebind the window, then move focus to the
		// logical focused row's new slot (or blur and restore when it returns).
		hadNativeFocus := false
		var focusedSlot *treeRowSlot
		for _, slot := range slots {
			if slot != nil && slot.btn != nil && slot.btn.Valid() && slot.btn.Focused() {
				hadNativeFocus = true
				focusedSlot = slot
				break
			}
		}
		for i, slot := range slots {
			if i < rendered {
				slot.node = visibleRows[start+i]
				slot.rowIndex = start + i
				slot.hover = false
				slot.pressed = false
				applySlotVisual(slot)
			} else {
				slot.node = nil
				slot.rowIndex = -1
				slot.hover = false
				slot.pressed = false
				if slot.btn != nil && slot.btn.Valid() {
					_ = slot.btn.SetVisible(false)
					_ = slot.btn.SetFocusable(false)
					_ = slot.btn.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone))
				}
			}
		}
		updateFocusable()
		if pendingFocusRestore && !hadNativeFocus {
			if focused := findFocusedElement(findSceneRoot(root)); focusedIsExternal(focused, root) {
				pendingFocusRestore = false
				closeFocusWatch()
			}
		}
		restore := hadNativeFocus || pendingFocusRestore
		if restore {
			var target *treeRowSlot
			for _, slot := range slots {
				if slot != nil && slot.node != nil && slot.node.id == focusID && !slot.node.disabled {
					target = slot
					break
				}
			}
			if target != nil && target.btn != nil && target.btn.Valid() {
				pendingFocusRestore = false
				closeFocusWatch()
				_ = target.btn.Focus()
			} else {
				if focusedSlot != nil && focusedSlot.btn != nil && focusedSlot.btn.Valid() && focusedSlot.btn.Focused() {
					_ = focusedSlot.btn.Blur()
				}
				pendingFocusRestore = true
				watchPendingFocus()
			}
		}
	}

	nodeIndex = func(n *treeNodeState) int {
		if n == nil {
			return -1
		}
		for i, row := range visibleRows {
			if row == n {
				return i
			}
		}
		return -1
	}

	scrollToOffset = func(offset float32) {
		if math.IsNaN(float64(offset)) || math.IsInf(float64(offset), 0) {
			return
		}
		vpH := currentViewportH()
		totalH := float32(len(visibleRows)) * rowH
		maxOff := totalH - vpH
		if maxOff < 0 {
			maxOff = 0
		}
		if offset < 0 {
			offset = 0
		}
		if offset > maxOff {
			offset = maxOff
		}
		scrollOffset = offset
		if scroll != nil && scroll.Valid() {
			_ = scroll.ScrollTo(float64(offset))
		}
		updateWindow(false)
	}

	ensureRowVisible = func(rowIndex int) {
		if rowIndex < 0 || rowIndex >= len(visibleRows) {
			return
		}
		vpH := currentViewportH()
		top := float32(rowIndex) * rowH
		bottom := top + rowH
		target := scrollOffset
		if top < scrollOffset {
			target = top
		} else if bottom > scrollOffset+vpH {
			target = bottom - vpH
		}
		if target < 0 {
			target = 0
		}
		if target != scrollOffset {
			scrollToOffset(target)
		}
	}

	focusNode = func(node *treeNodeState, selectFocus bool, focusElement bool) bool {
		if node == nil || node.disabled {
			return false
		}
		idx := nodeIndex(node)
		if idx < 0 {
			return false
		}
		focusID = node.id
		changed := false
		if selectFocus && selectionMode == TreeViewSingleSelection {
			changed = setSelectedOnly(node)
		}
		if changed {
			notifySelection()
		}
		ensureRowVisible(idx)
		updateWindow(false)
		if focusElement {
			for _, slot := range slots {
				if slot.node == node && slot.btn != nil && slot.btn.Valid() {
					_ = slot.btn.Focus()
					break
				}
			}
		}
		return true
	}

	moveFocus = func(delta int) {
		cur := -1
		for i, n := range visibleRows {
			if n.id == focusID {
				cur = i
				break
			}
		}
		if cur < 0 {
			cur = 0
			if delta > 0 {
				cur = -1
			}
		}
		for i := cur + delta; i >= 0 && i < len(visibleRows); i += delta {
			if !visibleRows[i].disabled {
				_ = focusNode(visibleRows[i], true, true)
				return
			}
		}
	}

	focusBoundary = func(which int) {
		if len(visibleRows) == 0 {
			return
		}
		if which <= 0 {
			for _, n := range visibleRows {
				if !n.disabled {
					_ = focusNode(n, true, true)
					return
				}
			}
			return
		}
		for i := len(visibleRows) - 1; i >= 0; i-- {
			if !visibleRows[i].disabled {
				_ = focusNode(visibleRows[i], true, true)
				return
			}
		}
	}

	handleRowFocus = func(slot *treeRowSlot, focused bool) {
		if !focused || slot == nil || slot.node == nil {
			return
		}
		focusID = slot.node.id
		pendingFocusRestore = false
		closeFocusWatch()
		updateFocusable()
	}

	handleRowPointer = func(slot *treeRowSlot, ev wenyi.Event) {
		if isCapturePhase(ev) || slot == nil || slot.node == nil || slot.node.disabled {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		node := slot.node
		if node.hasChildren() && slot.chevron != nil && slot.chevron.Valid() {
			if rect, err := slot.chevron.Layout(); err == nil &&
				ev.PointerX >= rect.X-3 && ev.PointerX <= rect.X+rect.W+3 &&
				ev.PointerY >= rect.Y-3 && ev.PointerY <= rect.Y+rect.H+3 {
				if toggleExpanded(node) {
					rebuildVisible()
					ensureFocusValid()
					updateWindow(false)
				}
				return
			}
		}
		focusID = node.id
		changed := false
		if selectionMode == TreeViewMultipleSelection {
			changed = toggleSelected(node)
		} else {
			changed = setSelectedOnly(node)
		}
		if changed {
			notifySelection()
		}
		ensureRowVisible(slot.rowIndex)
		updateWindow(false)
		if slot.btn != nil && slot.btn.Valid() {
			_ = slot.btn.Focus()
		}
	}

	handleRowKey = func(slot *treeRowSlot, ev wenyi.Event) {
		if isCapturePhase(ev) || slot == nil || slot.node == nil {
			return
		}
		node := slot.node
		if logical := nodeByID[focusID]; logical != nil {
			node = logical
		}
		if node.disabled {
			return
		}
		switch ev.Key {
		case 38: // Up
			moveFocus(-1)
		case 40: // Down
			moveFocus(1)
		case 36: // Home
			focusBoundary(0)
		case 35: // End
			focusBoundary(1)
		case 37: // Left: collapse or focus parent
			if node.expanded {
				if collapseNode(node) {
					rebuildVisible()
					ensureFocusValid()
					updateWindow(false)
					if slot.btn != nil && slot.btn.Valid() {
						_ = slot.btn.Focus()
					}
				}
			} else if node.parent != nil && !node.parent.disabled {
				_ = focusNode(node.parent, true, true)
			}
		case 39: // Right: expand or focus first enabled child
			if !node.expanded && node.hasChildren() {
				if expandNode(node) {
					rebuildVisible()
					ensureFocusValid()
					updateWindow(false)
				}
			} else if node.expanded {
				idx := nodeIndex(node)
				for i := idx + 1; i >= 0 && i < len(visibleRows); i++ {
					child := visibleRows[i]
					if child.depth <= node.depth {
						break
					}
					if !child.disabled {
						_ = focusNode(child, true, true)
						break
					}
				}
			}
		case 13: // Enter: toggle expandable, otherwise select/activate leaf
			if node.hasChildren() {
				if toggleExpanded(node) {
					rebuildVisible()
					ensureFocusValid()
					updateWindow(false)
				}
			} else {
				focusID = node.id
				changed := false
				if selectionMode == TreeViewMultipleSelection {
					changed = toggleSelected(node)
				} else {
					changed = setSelectedOnly(node)
				}
				if changed {
					notifySelection()
				}
				updateWindow(false)
			}
			if props.OnActivate != nil {
				props.OnActivate(node.id)
			}
		case 32: // Space selects/toggles the focused node
			if node.disabled {
				return
			}
			focusID = node.id
			changed := false
			if selectionMode == TreeViewMultipleSelection {
				changed = toggleSelected(node)
			} else {
				changed = setSelectedOnly(node)
			}
			if changed {
				notifySelection()
			}
			updateWindow(false)
		}
	}

	// Scroll synchronization reuses row slots without creating/destroying
	// elements in the scroll callback.
	_, _ = scroll.Subscribe(wenyi.EventClassMask(wenyi.EventClassScroll), wenyi.EventScrolled, func(wenyi.Event) {
		if scroll == nil || !scroll.Valid() {
			return
		}
		scrollOffset = float32(scroll.Offset())
		updateWindow(false)
	})

	rebuildVisible()
	ensureFocusValid()
	initialSlots := int(math.Ceil(float64(estimatedViewportH/rowH))) + 4
	if initialSlots < 6 {
		initialSlots = 6
	}
	ensureSlots(initialSlots)
	updateWindow(true)

	countAllNodes := func() int {
		count := 0
		var walk func(*treeNodeState)
		walk = func(n *treeNodeState) {
			if n == nil {
				return
			}
			count++
			for _, c := range n.children {
				walk(c)
			}
		}
		for _, r := range roots {
			walk(r)
		}
		return count
	}

	expandAncestors := func(node *treeNodeState) bool {
		if node == nil {
			return false
		}
		changed := false
		for p := node.parent; p != nil; p = p.parent {
			if !p.expanded {
				if expandNode(p) {
					changed = true
				}
			}
		}
		return changed
	}

	if props.OnReady != nil {
		props.OnReady(&TreeViewController{
			selectedIDsFn: func() []string { return append([]string(nil), selectedOrder...) },
			selectedIDFn: func() string {
				if len(selectedOrder) == 0 {
					return ""
				}
				return selectedOrder[0]
			},
			selectFn: func(id string) bool {
				node := nodeByID[id]
				if node == nil || node.disabled {
					return false
				}
				if setSelectedOnly(node) {
					notifySelection()
				}
				updateWindow(false)
				return true
			},
			toggleSelectFn: func(id string) bool {
				node := nodeByID[id]
				if node == nil || node.disabled {
					return false
				}
				if selectionMode == TreeViewMultipleSelection {
					if !toggleSelected(node) {
						return false
					}
				} else if selectedSet[id] {
					selectedOrder = nil
					selectedSet = map[string]bool{}
				} else if !setSelectedOnly(node) {
					return false
				}
				notifySelection()
				updateWindow(false)
				return true
			},
			clearSelectionFn: func() bool {
				if len(selectedOrder) == 0 {
					return false
				}
				selectedOrder = nil
				selectedSet = map[string]bool{}
				notifySelection()
				updateWindow(false)
				return true
			},
			isSelectedFn: func(id string) bool { return selectedSet[id] },
			expandFn: func(id string) bool {
				node := nodeByID[id]
				if node == nil || node.disabled {
					return false
				}
				if !expandNode(node) {
					return false
				}
				rebuildVisible()
				ensureFocusValid()
				updateWindow(false)
				return true
			},
			collapseFn: func(id string) bool {
				node := nodeByID[id]
				if node == nil || node.disabled || !collapseNode(node) {
					return false
				}
				rebuildVisible()
				ensureFocusValid()
				updateWindow(false)
				return true
			},
			toggleExpandedFn: func(id string) bool {
				node := nodeByID[id]
				if node == nil || node.disabled {
					return false
				}
				if !toggleExpanded(node) {
					return false
				}
				rebuildVisible()
				ensureFocusValid()
				updateWindow(false)
				return true
			},
			isExpandedFn: func(id string) bool {
				node := nodeByID[id]
				return node != nil && node.expanded
			},
			focusFn: func(id string) bool {
				node := nodeByID[id]
				if node == nil || node.disabled {
					return false
				}
				if expandAncestors(node) {
					rebuildVisible()
					ensureFocusValid()
				}
				return focusNode(node, false, true)
			},
			scrollToFn: func(id string) bool {
				node := nodeByID[id]
				if node == nil {
					return false
				}
				if expandAncestors(node) {
					rebuildVisible()
					ensureFocusValid()
				}
				idx := nodeIndex(node)
				if idx < 0 {
					return false
				}
				ensureRowVisible(idx)
				updateWindow(false)
				return true
			},
			focusedIDFn:       func() string { return focusID },
			visibleRowCountFn: func() int { return len(visibleRows) },
			nodeCountFn:       countAllNodes,
			refreshFn: func() {
				estimatedViewportH = treeViewViewportHeight(root, props, metrics)
				needed := int(math.Ceil(float64(estimatedViewportH/rowH))) + 4
				if needed < 6 {
					needed = 6
				}
				ensureSlots(needed)
				rebuildVisible()
				ensureFocusValid()
				updateWindow(true)
			},
		})
	}
	return root
}
