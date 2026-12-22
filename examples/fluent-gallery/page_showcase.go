// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/i18n"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func (g *gallery) showcaseT(key string) string {
	return g.loc.T(key, nil)
}

func (g *gallery) showcaseTArgs(key string, args i18n.Args) string {
	return g.loc.T(key, args)
}

func (g *gallery) showcaseStatus(key string) {
	g.setStatus(statusValue{Key: key})
}

func (g *gallery) showcaseRows(n int) [][]string {
	rows := make([][]string, n)
	active := g.showcaseT("showcase.common.active")
	blocked := g.showcaseT("showcase.common.blocked")
	for i := range rows {
		status := active
		if i%4 == 2 {
			status = blocked
		}
		rows[i] = []string{
			fmt.Sprintf("%s %02d", g.showcaseT("showcase.common.item"), i+1),
			fmt.Sprintf("%s %d", g.showcaseT("showcase.common.team"), i%4+1),
			status,
			fmt.Sprintf("%d", 60+(i*7)%40),
		}
	}
	return rows
}

// ---- DataGrid & TreeView ---------------------------------------------------

func (g *gallery) buildDataPage(parent *wenyi.Element) {
	grid := tileSpec{
		ID:      "data.grid",
		Title:   g.showcaseT("showcase.data.grid.title"),
		Purpose: g.showcaseT("showcase.data.grid.purpose"),
		Build: func(demo *wenyi.Element, width float32) {
			kit := g.kit
			var dg *fluent.DataGridController
			columns := []fluent.DataGridColumn{
				{ID: "name", Header: g.showcaseT("showcase.common.name"), Width: 190, Sortable: true, Resizable: true, Reorderable: true, Editable: true, Filterable: true},
				{ID: "team", Header: g.showcaseT("showcase.common.teamHeader"), Width: 150, Sortable: true, Resizable: true, Reorderable: true, Filterable: true},
				{ID: "status", Header: g.showcaseT("showcase.common.status"), Width: 150, Sortable: true, Resizable: true, Reorderable: true, Filterable: true},
				{ID: "score", Header: g.showcaseT("showcase.common.score"), Width: 120, Align: wenyi.AlignEnd, Sortable: true, Resizable: true, Reorderable: true},
				{ID: "region", Header: g.showcaseT("showcase.common.region"), Width: 150, Resizable: true, Reorderable: true},
			}
			rows := g.showcaseRows(40)
			for i := range rows {
				rows[i] = append(rows[i], fmt.Sprintf("%s %d", g.showcaseT("showcase.common.regionName"), i%3+1))
			}
			g.catalogCheck(kit.DataGrid(demo,
				fluent.DataGridColumns(columns...),
				fluent.DataGridRows(rows...),
				fluent.DataGridLabel(g.showcaseT("showcase.data.grid.label")),
				fluent.DataGridSelectionMode(fluent.DataGridSelectionCell),
				fluent.DataGridSelectedRow(0),
				fluent.DataGridClientSort(true),
				fluent.DataGridClientFilter(true),
				fluent.DataGridClientEdit(true),
				fluent.DataGridColumnReorder(true),
				fluent.DataGridCellEditable(func(_ int, col int) bool { return col == 0 }),
				fluent.DataGridOnSortChange(func([]fluent.DataGridSortDescriptor) { g.showcaseStatus("status.showcase.grid") }),
				fluent.DataGridOnFilterChange(func(int, string) { g.showcaseStatus("status.showcase.grid") }),
				fluent.DataGridOnSelectionChange(func(int, int) { g.showcaseStatus("status.showcase.grid") }),
				fluent.DataGridOnCellEditCommit(func(int, int, string) { g.showcaseStatus("status.showcase.grid") }),
				fluent.DataGridOnColumnReorder(func([]int) { g.showcaseStatus("status.showcase.grid") }),
				fluent.DataGridControl(func(c *fluent.DataGridController) { dg = c }),
				fluent.Width(width),
				fluent.Height(220),
				fluent.DebugName("gallery.data.grid"),
			))
			actions := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(actions, g.showcaseT("showcase.data.grid.sort"), fluent.ButtonSecondary, fluent.Icon(fluent.IconSort),
				fluent.DebugName("gallery.data.grid.action.sort"),
				fluent.OnClick(func(*wenyi.Element) {
					if dg != nil {
						dg.ToggleSort(0)
					}
					g.showcaseStatus("status.showcase.grid")
				}))
			g.button(actions, g.showcaseT("showcase.data.grid.filter"), fluent.ButtonSecondary, fluent.Icon(fluent.IconFilter),
				fluent.DebugName("gallery.data.grid.action.filter"),
				fluent.OnClick(func(*wenyi.Element) {
					if dg != nil {
						dg.SetFilter(2, g.showcaseT("showcase.common.active"))
					}
					g.showcaseStatus("status.showcase.grid")
				}))
			g.button(actions, g.showcaseT("showcase.data.grid.edit"), fluent.ButtonSecondary, fluent.Icon(fluent.IconEdit),
				fluent.DebugName("gallery.data.grid.action.edit"),
				fluent.OnClick(func(*wenyi.Element) {
					if dg != nil {
						dg.FocusCell(0, 0)
						dg.BeginEdit(0, 0)
					}
					g.showcaseStatus("status.showcase.grid")
				}))
			g.button(actions, g.showcaseT("showcase.data.grid.scroll"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronRight),
				fluent.DebugName("gallery.data.grid.action.scroll"),
				fluent.OnClick(func(*wenyi.Element) {
					if dg != nil {
						dg.ScrollToCell(39, 4)
					}
					g.showcaseStatus("status.showcase.grid")
				}))
			g.button(actions, g.showcaseT("showcase.data.grid.clear"), fluent.ButtonSubtle, fluent.Icon(fluent.IconRefresh),
				fluent.DebugName("gallery.data.grid.action.clear"),
				fluent.OnClick(func(*wenyi.Element) {
					if dg != nil {
						dg.ClearSort()
						dg.ClearFilters()
					}
					g.showcaseStatus("status.showcase.grid")
				}))
			g.caption(demo, g.showcaseT("showcase.data.grid.caption"))
		},
	}

	tree := tileSpec{
		ID:      "data.tree",
		Title:   g.showcaseT("showcase.data.tree.title"),
		Purpose: g.showcaseT("showcase.data.tree.purpose"),
		Build: func(demo *wenyi.Element, width float32) {
			kit := g.kit
			var ctrl *fluent.TreeViewController
			children := []fluent.TreeNode{
				{ID: "leaf-1", Label: g.showcaseT("showcase.common.item") + " 1", Icon: fluent.IconDocument, Badge: "2"},
				{ID: "disabled", Label: g.showcaseT("showcase.common.disabled"), Disabled: true},
				{ID: "lazy", Label: g.showcaseT("showcase.data.tree.lazy"), Icon: fluent.IconFolder, Lazy: true},
			}
			for i := 2; i <= 24; i++ {
				children = append(children, fluent.TreeNode{
					ID: fmt.Sprintf("leaf-%d", i), Label: fmt.Sprintf("%s %02d", g.showcaseT("showcase.common.item"), i),
					Icon: fluent.IconDocument, Badge: fmt.Sprintf("%d", i%5+1),
				})
			}
			nodes := []fluent.TreeNode{{
				ID: "root", Label: g.showcaseT("showcase.common.root"), Icon: fluent.IconFolder, Expanded: true,
				Children: children,
			}}
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			g.catalogCheck(kit.TreeView(row,
				fluent.TreeViewNodes(nodes...),
				fluent.TreeViewLabel(g.showcaseT("showcase.data.tree.label")),
				fluent.TreeViewOnSelectionChange(func([]string) { g.showcaseStatus("status.showcase.tree") }),
				fluent.TreeViewOnExpandedChange(func(string, bool) { g.showcaseStatus("status.showcase.tree") }),
				fluent.TreeViewOnActivate(func(string) { g.showcaseStatus("status.showcase.tree") }),
				fluent.TreeViewOnLazyExpand(func(string) []fluent.TreeNode {
					g.showcaseStatus("status.showcase.tree")
					return []fluent.TreeNode{
						{ID: "lazy-child-1", Label: g.showcaseT("showcase.data.tree.lazyChild") + " 1", Icon: fluent.IconDocument},
						{ID: "lazy-child-2", Label: g.showcaseT("showcase.data.tree.lazyChild") + " 2", Icon: fluent.IconDocument},
					}
				}),
				fluent.TreeViewControl(func(c *fluent.TreeViewController) { ctrl = c }),
				fluent.Width(420), fluent.Height(220),
				fluent.DebugName("gallery.data.tree"),
			))
			side := g.column(row, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart), fluent.Grow())
			g.text(side, g.showcaseT("showcase.data.tree.hint"), fluent.Body1, fluent.TextColor(g.kit.Palette().Foreground2))
			g.button(side, g.showcaseT("showcase.data.tree.expandLazy"), fluent.ButtonSecondary, fluent.Icon(fluent.IconFolder),
				fluent.DebugName("gallery.data.tree.expandLazy"),
				fluent.OnClick(func(*wenyi.Element) {
					if ctrl != nil {
						ctrl.Expand("lazy")
					}
					g.showcaseStatus("status.showcase.tree")
				}))
			g.button(side, g.showcaseT("showcase.data.tree.selectLeaf"), fluent.ButtonSecondary, fluent.Icon(fluent.IconCheckmark),
				fluent.DebugName("gallery.data.tree.selectLeaf"),
				fluent.OnClick(func(*wenyi.Element) {
					if ctrl != nil {
						ctrl.Select("leaf-1")
					}
					g.showcaseStatus("status.showcase.tree")
				}))
			g.button(side, g.showcaseT("showcase.data.tree.focusLeaf"), fluent.ButtonSecondary, fluent.Icon(fluent.IconSearch),
				fluent.DebugName("gallery.data.tree.focusLeaf"),
				fluent.OnClick(func(*wenyi.Element) {
					if ctrl != nil {
						ctrl.Focus("leaf-2")
					}
					g.showcaseStatus("status.showcase.tree")
				}))
			g.button(side, g.showcaseT("showcase.data.tree.toggleRoot"), fluent.ButtonSubtle, fluent.Icon(fluent.IconRefresh),
				fluent.DebugName("gallery.data.tree.toggleRoot"),
				fluent.OnClick(func(*wenyi.Element) {
					if ctrl != nil {
						ctrl.ToggleExpanded("root")
					}
					g.showcaseStatus("status.showcase.tree")
				}))
			g.caption(demo, g.showcaseT("showcase.data.tree.caption"))
			_ = width
		},
	}
	g.tileWide(parent, grid)
	g.tileWide(parent, tree)
}

// ---- Navigation, commands & disclosure ------------------------------------

func (g *gallery) buildNavigationPage(parent *wenyi.Element) {
	nav := tileSpec{
		ID:      "navigation.view",
		Title:   g.showcaseT("showcase.navigation.view.title"),
		Purpose: g.showcaseT("showcase.navigation.view.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			var ctrl *fluent.NavigationViewController
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			navHost := g.newRawColumn(row, wenyi.NewStyle().
				Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
				Width(440).Height(260).FlexShrink(0))
			g.catalogCheck(kit.NavigationView(navHost,
				fluent.NavigationViewItems(
					fluent.NavigationViewItem{ID: "home", Label: g.showcaseT("showcase.common.home"), Icon: fluent.IconHome},
					fluent.NavigationViewItem{ID: "docs", Label: g.showcaseT("showcase.common.documents"), Icon: fluent.IconDocument},
					fluent.NavigationViewItem{ID: "settings", Label: g.showcaseT("showcase.common.settings"), Icon: fluent.IconSettings},
				),
				fluent.NavigationViewTitle(g.showcaseT("showcase.navigation.view.paneTitle")),
				fluent.NavigationViewAdaptive(true),
				fluent.NavigationViewBreakpoint(480),
				fluent.NavigationViewExpanded(true),
				fluent.NavigationViewContent(func(content *wenyi.Element) {
					g.text(content, g.showcaseT("showcase.navigation.view.contentTitle"), fluent.Subtitle2, fluent.TextColor(kit.Palette().Foreground1))
					g.text(content, g.showcaseT("showcase.navigation.view.contentBody"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
				}),
				fluent.NavigationViewOnSelect(func(int) { g.showcaseStatus("status.showcase.nav") }),
				fluent.NavigationViewOnExpandedChange(func(bool) { g.showcaseStatus("status.showcase.nav") }),
				fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { ctrl = c }),
				fluent.DebugName("gallery.navigation.view"),
			))
			side := g.column(row, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart), fluent.Grow())
			g.text(side, g.showcaseT("showcase.navigation.view.hint"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
			g.button(side, g.showcaseT("showcase.navigation.view.toggle"), fluent.ButtonSecondary, fluent.Icon(fluent.IconOpenPane),
				fluent.DebugName("gallery.navigation.view.toggle"),
				fluent.OnClick(func(*wenyi.Element) {
					if ctrl != nil {
						ctrl.Toggle()
					}
					g.showcaseStatus("status.showcase.nav")
				}))
			g.button(side, g.showcaseT("showcase.navigation.view.next"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronRight),
				fluent.DebugName("gallery.navigation.view.next"),
				fluent.OnClick(func(*wenyi.Element) {
					if ctrl != nil && ctrl.ItemCount() > 0 {
						ctrl.SetSelected((ctrl.SelectedIndex() + 1) % ctrl.ItemCount())
					}
					g.showcaseStatus("status.showcase.nav")
				}))
		},
	}

	commands := tileSpec{
		ID:      "navigation.commands",
		Title:   g.showcaseT("showcase.navigation.commands.title"),
		Purpose: g.showcaseT("showcase.navigation.commands.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			var menuBarCtrl *fluent.MenuBarController
			g.catalogCheck(kit.CommandBar(demo,
				fluent.CommandBarItems(
					fluent.CommandBarItem{ID: "save", Label: g.showcaseT("buttons.save"), Icon: fluent.IconSave, Primary: true, OnClick: func() { g.showcaseStatus("status.showcase.menu") }},
					fluent.CommandBarItem{ID: "edit", Label: g.showcaseT("buttons.edit"), Icon: fluent.IconEdit, OnClick: func() { g.showcaseStatus("status.showcase.menu") }},
					fluent.CommandBarItem{ID: "delete", Label: g.showcaseT("buttons.delete"), Icon: fluent.IconDelete, Secondary: true, OnClick: func() { g.showcaseStatus("status.showcase.menu") }},
				),
				fluent.CommandBarLabel(g.showcaseT("showcase.navigation.commands.barLabel")),
				fluent.Width(560),
				fluent.DebugName("gallery.navigation.commandbar"),
			))
			mbRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.catalogCheck(kit.MenuBar(mbRow,
				fluent.MenuBarItems(
					fluent.MenuBarItem{Label: g.showcaseT("showcase.navigation.commands.file"), Items: []fluent.MenuItem{
						{Label: g.showcaseT("buttons.save"), Icon: fluent.IconSave},
						{Label: g.showcaseT("buttons.edit"), Icon: fluent.IconEdit},
						{Label: g.showcaseT("showcase.navigation.commands.more"), Submenu: []fluent.MenuItem{{Label: g.showcaseT("showcase.navigation.commands.nested")}}},
					}},
					fluent.MenuBarItem{Label: g.showcaseT("showcase.navigation.commands.view"), Items: []fluent.MenuItem{
						{Label: g.showcaseT("showcase.navigation.commands.zoom"), Icon: fluent.IconZoomIn},
					}},
				),
				fluent.MenuBarLabel(g.showcaseT("showcase.navigation.commands.barLabel")),
				fluent.MenuBarOnItemActivated(func(int, []int) { g.showcaseStatus("status.showcase.menu") }),
				fluent.MenuBarControl(func(c *fluent.MenuBarController) { menuBarCtrl = c }),
				fluent.DebugName("gallery.navigation.menubar"),
			))
			g.button(mbRow, g.showcaseT("showcase.navigation.commands.openMenuBar"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronDown),
				fluent.DebugName("gallery.navigation.menubar.open"),
				fluent.OnClick(func(*wenyi.Element) {
					if menuBarCtrl != nil {
						menuBarCtrl.Open(0)
					}
					g.showcaseStatus("status.showcase.menu")
				}))
			menuRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			menuAnchor := g.button(menuRow, g.showcaseT("showcase.navigation.commands.openMenu"), fluent.ButtonSecondary, fluent.Icon(fluent.IconMore),
				fluent.DebugName("gallery.navigation.menu.anchor"))
			menu := kit.Menu(menuRow,
				fluent.MenuItems(
					fluent.MenuItem{Label: g.showcaseT("buttons.save"), Icon: fluent.IconSave, Accelerator: "Ctrl+S"},
					fluent.MenuItem{Label: g.showcaseT("buttons.edit"), Icon: fluent.IconEdit},
					fluent.MenuItem{Label: g.showcaseT("showcase.navigation.commands.more"), Submenu: []fluent.MenuItem{
						{Label: g.showcaseT("showcase.navigation.commands.nested")},
					}},
				),
				fluent.MenuLabel(g.showcaseT("showcase.navigation.commands.menuLabel")),
				fluent.MenuOnItemActivated(func([]int) { g.showcaseStatus("status.showcase.menu") }),
				fluent.MenuAnchor(menuAnchor),
				fluent.DebugName("gallery.navigation.menu"),
			)
			g.catalogCheck(menu.Element())
			g.catalogCheck(menuAnchor)
			g.button(menuRow, g.showcaseT("showcase.navigation.commands.openMenu"), fluent.ButtonPrimary, fluent.Icon(fluent.IconChevronDown),
				fluent.DebugName("gallery.navigation.menu.open"),
				fluent.OnClick(func(*wenyi.Element) {
					_ = menu.OpenBelow(menuAnchor)
					g.showcaseStatus("status.showcase.menu")
				}))
			g.caption(demo, g.showcaseT("showcase.navigation.commands.caption"))
		},
	}

	crumbs := tileSpec{
		ID:      "navigation.crumbs",
		Title:   g.showcaseT("showcase.navigation.crumbs.title"),
		Purpose: g.showcaseT("showcase.navigation.crumbs.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			var bcCtrl *fluent.BreadcrumbController
			bcRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.catalogCheck(kit.Breadcrumb(bcRow,
				fluent.BreadcrumbItems(
					fluent.BreadcrumbItem{Label: g.showcaseT("showcase.common.home"), Icon: fluent.IconHome},
					fluent.BreadcrumbItem{Label: g.showcaseT("showcase.common.documents"), Icon: fluent.IconFolder},
					fluent.BreadcrumbItem{Label: g.showcaseT("showcase.common.design")},
					fluent.BreadcrumbItem{Label: g.showcaseT("showcase.common.reports")},
					fluent.BreadcrumbItem{Label: g.showcaseT("showcase.navigation.crumbs.current")},
				),
				fluent.Width(360),
				fluent.BreadcrumbOnItemClick(func(int) { g.showcaseStatus("status.showcase.breadcrumb") }),
				fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { bcCtrl = c }),
				fluent.DebugName("gallery.navigation.breadcrumb"),
			))
			g.button(bcRow, g.showcaseT("showcase.navigation.crumbs.narrow"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronLeft),
				fluent.DebugName("gallery.navigation.breadcrumb.narrow"),
				fluent.OnClick(func(*wenyi.Element) {
					if bcCtrl != nil {
						bcCtrl.SetWidth(200)
					}
					g.showcaseStatus("status.showcase.breadcrumb")
				}))
			g.button(bcRow, g.showcaseT("showcase.navigation.crumbs.wide"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronRight),
				fluent.DebugName("gallery.navigation.breadcrumb.wide"),
				fluent.OnClick(func(*wenyi.Element) {
					if bcCtrl != nil {
						bcCtrl.SetWidth(420)
					}
					g.showcaseStatus("status.showcase.breadcrumb")
				}))
			var pageCtrl *fluent.PaginationController
			pageRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.catalogCheck(kit.Pagination(pageRow,
				fluent.PageCount(6), fluent.CurrentPage(2), fluent.PageSizes(10, 20, 50), fluent.PageSize(20),
				fluent.PaginationLabel(g.showcaseT("showcase.navigation.crumbs.paginationLabel")),
				fluent.OnPageChange(func(int) { g.showcaseStatus("status.showcase.page") }),
				fluent.OnPageSizeChange(func(int) { g.showcaseStatus("status.showcase.page") }),
				fluent.PaginationControl(func(c *fluent.PaginationController) { pageCtrl = c }),
				fluent.DebugName("gallery.navigation.pagination"),
			))
			g.button(pageRow, g.showcaseT("showcase.navigation.crumbs.nextPage"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronRight),
				fluent.DebugName("gallery.navigation.pagination.next"),
				fluent.OnClick(func(*wenyi.Element) {
					if pageCtrl != nil {
						pageCtrl.Next()
					}
					g.showcaseStatus("status.showcase.page")
				}))
			g.caption(demo, g.showcaseT("showcase.navigation.crumbs.caption"))
		},
	}

	expand := tileSpec{
		ID:      "navigation.expand",
		Title:   g.showcaseT("showcase.navigation.expand.title"),
		Purpose: g.showcaseT("showcase.navigation.expand.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			var expCtrl *fluent.ExpanderController
			var accCtrl *fluent.AccordionController
			expRow := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			g.catalogCheck(kit.Expander(expRow, g.showcaseT("showcase.navigation.expand.expanderTitle"),
				fluent.Width(300), fluent.Expanded(true), fluent.ExpanderControlled(true),
				fluent.ExpanderBody(func(body *wenyi.Element) {
					g.text(body, g.showcaseT("showcase.navigation.expand.expanderBody"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
				}),
				fluent.OnExpandedChange(func(bool) { g.showcaseStatus("status.showcase.expand") }),
				fluent.ExpanderControl(func(c *fluent.ExpanderController) { expCtrl = c }),
				fluent.DebugName("gallery.navigation.expander"),
			))
			g.button(expRow, g.showcaseT("showcase.navigation.expand.toggleExpander"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronDown),
				fluent.DebugName("gallery.navigation.expander.toggle"),
				fluent.OnClick(func(*wenyi.Element) {
					if expCtrl != nil {
						expCtrl.Toggle()
					}
					g.showcaseStatus("status.showcase.expand")
				}))
			accRow := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			g.catalogCheck(kit.Accordion(accRow,
				[]fluent.AccordionItem{
					{Header: g.showcaseT("showcase.navigation.expand.item1"), Expanded: true, Body: func(body *wenyi.Element) {
						g.text(body, g.showcaseT("showcase.navigation.expand.item1Body"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
					}},
					{Header: g.showcaseT("showcase.navigation.expand.item2"), Body: func(body *wenyi.Element) {
						g.text(body, g.showcaseT("showcase.navigation.expand.item2Body"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
					}},
				},
				fluent.Width(320), fluent.AccordionSingle(), fluent.AccordionControlled(true),
				fluent.OnAccordionChange(func(int, bool) { g.showcaseStatus("status.showcase.expand") }),
				fluent.AccordionControl(func(c *fluent.AccordionController) { accCtrl = c }),
				fluent.DebugName("gallery.navigation.accordion"),
			))
			g.button(accRow, g.showcaseT("showcase.navigation.expand.toggleAccordion"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronDown),
				fluent.DebugName("gallery.navigation.accordion.toggle"),
				fluent.OnClick(func(*wenyi.Element) {
					if accCtrl != nil {
						accCtrl.Toggle(1)
					}
					g.showcaseStatus("status.showcase.expand")
				}))
		},
	}
	g.tileWide(parent, nav)
	g.tileWide(parent, commands)
	g.tileFlow(parent, 2, crumbs, expand)
}

// ---- Pickers, calendars & rating ------------------------------------------

func (g *gallery) buildPickersPage(parent *wenyi.Element) {
	choose := tileSpec{
		ID:      "pickers.choose",
		Title:   g.showcaseT("showcase.pickers.choose.title"),
		Purpose: g.showcaseT("showcase.pickers.choose.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			p := kit.Palette()
			row1 := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignEnd))
			var dropCtrl *fluent.DropdownController
			drop := g.field(row1, g.showcaseT("showcase.pickers.dropdownLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.Dropdown(slot,
					fluent.DropdownItems(
						fluent.DropdownItem{Label: g.showcaseT("showcase.pickers.option1")},
						fluent.DropdownItem{Label: g.showcaseT("showcase.pickers.option2")},
						fluent.DropdownItem{Label: g.showcaseT("showcase.pickers.option3")},
					),
					fluent.DropdownSelected(0), fluent.Width(210),
					fluent.OnDropdownChange(func(int) { g.showcaseStatus("status.showcase.picker") }),
					fluent.DropdownControl(func(c *fluent.DropdownController) { dropCtrl = c }),
					fluent.DebugName("gallery.pickers.dropdown"),
				))
			})
			_ = drop
			var comboCtrl *fluent.ComboboxController
			g.field(row1, g.showcaseT("showcase.pickers.comboboxLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.Combobox(slot,
					fluent.ComboboxItems(
						fluent.ComboboxItem{Label: g.showcaseT("showcase.pickers.option1")},
						fluent.ComboboxItem{Label: g.showcaseT("showcase.pickers.option2")},
						fluent.ComboboxItem{Label: g.showcaseT("showcase.pickers.option3")},
					),
					fluent.ComboboxSelected(0), fluent.Width(210),
					fluent.OnComboboxSelect(func(int) { g.showcaseStatus("status.showcase.picker") }),
					fluent.ComboboxControl(func(c *fluent.ComboboxController) { comboCtrl = c }),
					fluent.DebugName("gallery.pickers.combobox"),
				))
			})
			var numCtrl *fluent.NumberBoxController
			g.field(row1, g.showcaseT("showcase.pickers.numberLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.NumberBox(slot, 42,
					fluent.Width(170), fluent.Min(0), fluent.Max(100), fluent.Step(1),
					fluent.NumberLabel(g.showcaseT("showcase.pickers.numberLabel")),
					fluent.OnValueChange(func(float64) { g.showcaseStatus("status.showcase.picker") }),
					fluent.NumberControl(func(c *fluent.NumberBoxController) { numCtrl = c }),
					fluent.DebugName("gallery.pickers.number"),
				))
			})
			row2 := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignEnd))
			g.field(row2, g.showcaseT("showcase.pickers.searchLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.SearchBox(slot, "",
					fluent.Width(240), fluent.Placeholder(g.showcaseT("showcase.pickers.searchPlaceholder")),
					fluent.SearchLabel(g.showcaseT("showcase.pickers.searchLabel")),
					fluent.OnTextChange(func(string) { g.showcaseStatus("status.showcase.picker") }),
					fluent.OnSearch(func(string) { g.showcaseStatus("status.showcase.picker") }),
					fluent.DebugName("gallery.pickers.search"),
				))
			})
			var ratingCtrl *fluent.RatingController
			g.field(row2, g.showcaseT("showcase.pickers.ratingLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.Rating(slot, 3,
					fluent.RatingMax(5), fluent.RatingLabel(g.showcaseT("showcase.pickers.ratingLabel")),
					fluent.RatingControl(func(c *fluent.RatingController) { ratingCtrl = c }),
					fluent.DebugName("gallery.pickers.rating"),
				))
			})
			btnRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(btnRow, g.showcaseT("showcase.pickers.selectSecond"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronRight),
				fluent.DebugName("gallery.pickers.selectSecond"),
				fluent.OnClick(func(*wenyi.Element) {
					if dropCtrl != nil {
						dropCtrl.SetSelected(1)
					}
					if comboCtrl != nil {
						comboCtrl.SetSelected(1)
					}
					g.showcaseStatus("status.showcase.picker")
				}))
			g.button(btnRow, g.showcaseT("showcase.pickers.increment"), fluent.ButtonSecondary, fluent.Icon(fluent.IconAdd),
				fluent.DebugName("gallery.pickers.increment"),
				fluent.OnClick(func(*wenyi.Element) {
					if numCtrl != nil {
						numCtrl.Increment()
					}
					g.showcaseStatus("status.showcase.picker")
				}))
			g.button(btnRow, g.showcaseT("showcase.pickers.decrement"), fluent.ButtonSecondary, fluent.Icon(fluent.IconRemove),
				fluent.DebugName("gallery.pickers.decrement"),
				fluent.OnClick(func(*wenyi.Element) {
					if numCtrl != nil {
						numCtrl.Decrement()
					}
					g.showcaseStatus("status.showcase.picker")
				}))
			g.button(btnRow, g.showcaseT("showcase.pickers.rateUp"), fluent.ButtonSecondary, fluent.Icon(fluent.IconFavoriteStar),
				fluent.DebugName("gallery.pickers.rateUp"),
				fluent.OnClick(func(*wenyi.Element) {
					if ratingCtrl != nil {
						ratingCtrl.Increment()
					}
					g.showcaseStatus("status.showcase.picker")
				}))
			g.button(btnRow, g.showcaseT("showcase.pickers.rateDown"), fluent.ButtonSubtle, fluent.Icon(fluent.IconRemove),
				fluent.DebugName("gallery.pickers.rateDown"),
				fluent.OnClick(func(*wenyi.Element) {
					if ratingCtrl != nil {
						ratingCtrl.Decrement()
					}
					g.showcaseStatus("status.showcase.picker")
				}))
			_ = p
		},
	}

	datetime := tileSpec{
		ID:      "pickers.datetime",
		Title:   g.showcaseT("showcase.pickers.datetime.title"),
		Purpose: g.showcaseT("showcase.pickers.datetime.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			date := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			var calCtrl *fluent.CalendarController
			calCol := g.column(row, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart))
			g.catalogCheck(kit.Calendar(calCol,
				fluent.CalendarDisplay(2026, 12), fluent.CalendarValue(date), fluent.CalendarToday(date),
				fluent.Width(300),
				fluent.OnCalendarSelect(func(time.Time) { g.showcaseStatus("status.showcase.datetime") }),
				fluent.OnCalendarDisplayChange(func(int, int) { g.showcaseStatus("status.showcase.datetime") }),
				fluent.CalendarControl(func(c *fluent.CalendarController) { calCtrl = c }),
				fluent.DebugName("gallery.pickers.calendar"),
			))
			calBtns := g.row(calCol, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(calBtns, g.showcaseT("showcase.pickers.prevMonth"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronLeft),
				fluent.DebugName("gallery.pickers.calendar.prev"),
				fluent.OnClick(func(*wenyi.Element) {
					if calCtrl != nil {
						calCtrl.PrevMonth()
					}
					g.showcaseStatus("status.showcase.datetime")
				}))
			g.button(calBtns, g.showcaseT("showcase.pickers.nextMonth"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronRight),
				fluent.DebugName("gallery.pickers.calendar.next"),
				fluent.OnClick(func(*wenyi.Element) {
					if calCtrl != nil {
						calCtrl.NextMonth()
					}
					g.showcaseStatus("status.showcase.datetime")
				}))
			side := g.column(row, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart), fluent.Grow())
			g.field(side, g.showcaseT("showcase.pickers.dateLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.DatePicker(slot,
					fluent.DatePickerValue(date), fluent.DatePickerToday(date), fluent.Width(230),
					fluent.OnDatePickerChange(func(time.Time) { g.showcaseStatus("status.showcase.datetime") }),
					fluent.DebugName("gallery.pickers.date"),
				))
			})
			g.field(side, g.showcaseT("showcase.pickers.timeLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.TimePicker(slot,
					fluent.TimePickerValue(time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC)),
					fluent.Width(230),
					fluent.OnTimePickerChange(func(time.Time) { g.showcaseStatus("status.showcase.datetime") }),
					fluent.DebugName("gallery.pickers.time"),
				))
			})
			g.caption(side, g.showcaseT("showcase.pickers.datetime.caption"))
		},
	}

	color := tileSpec{
		ID:      "pickers.color",
		Title:   g.showcaseT("showcase.pickers.color.title"),
		Purpose: g.showcaseT("showcase.pickers.color.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			g.field(demo, g.showcaseT("showcase.pickers.color.label"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.ColorPicker(slot,
					fluent.ColorPickerValue(wenyi.RGB(15, 108, 189)),
					fluent.ColorPickerLabel(g.showcaseT("showcase.pickers.color.label")),
					fluent.ColorPickerPresets(wenyi.RGB(15, 108, 189), wenyi.RGB(16, 124, 16), wenyi.RGB(196, 43, 28), wenyi.RGB(0, 0, 0)),
					fluent.ColorPickerRecent(wenyi.RGB(15, 108, 189)),
					fluent.ColorPickerAlpha(true),
					fluent.OnColorPickerChange(func(wenyi.Color) { g.showcaseStatus("status.showcase.color") }),
					fluent.OnColorPickerRecent(func([]wenyi.Color) { g.showcaseStatus("status.showcase.color") }),
					fluent.Width(260),
					fluent.DebugName("gallery.pickers.color"),
				))
			})
			g.caption(demo, g.showcaseT("showcase.pickers.color.caption"))
		},
	}

	tags := tileSpec{
		ID:      "pickers.tags",
		Title:   g.showcaseT("showcase.pickers.tags.title"),
		Purpose: g.showcaseT("showcase.pickers.tags.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			var tagCtrl, peopleCtrl *fluent.PickerController
			items := []fluent.PickerItem{
				{ID: "i1", Label: g.showcaseT("showcase.common.item") + " 1", Description: g.showcaseT("showcase.pickers.suggestionDesc"), Icon: fluent.IconInfo},
				{ID: "i2", Label: g.showcaseT("showcase.common.item") + " 2", Description: g.showcaseT("showcase.pickers.suggestionDesc"), Icon: fluent.IconInfo},
				{ID: "i3", Label: g.showcaseT("showcase.common.item") + " 3", Description: g.showcaseT("showcase.pickers.suggestionDesc"), Icon: fluent.IconInfo},
				{ID: "i4", Label: g.showcaseT("showcase.common.item") + " 4", Description: g.showcaseT("showcase.pickers.suggestionDesc"), Icon: fluent.IconInfo},
			}
			peopleItems := []fluent.PickerItem{
				{ID: "p1", Label: g.showcaseT("showcase.common.person") + " 1", Description: g.showcaseT("showcase.pickers.personDesc"), Color: wenyi.RGB(15, 108, 189)},
				{ID: "p2", Label: g.showcaseT("showcase.common.person") + " 2", Description: g.showcaseT("showcase.pickers.personDesc"), Color: wenyi.RGB(16, 124, 16)},
				{ID: "p3", Label: g.showcaseT("showcase.common.person") + " 3", Description: g.showcaseT("showcase.pickers.personDesc"), Color: wenyi.RGB(196, 43, 28)},
			}
			tagTokens := make([]fluent.PickerToken, 8)
			for i := range tagTokens {
				tagTokens[i] = fluent.PickerToken{ID: fmt.Sprintf("t%d", i+1), Label: fmt.Sprintf("%s %d", g.showcaseT("showcase.common.token"), i+1), Icon: fluent.IconFlag}
			}
			peopleTokens := make([]fluent.PickerToken, 4)
			for i := range peopleTokens {
				peopleTokens[i] = fluent.PickerToken{ID: fmt.Sprintf("p%d", i+1), Label: fmt.Sprintf("%s %d", g.showcaseT("showcase.common.person"), i+1)}
			}
			row1 := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			tagCol := g.column(row1, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart), fluent.Grow())
			g.field(tagCol, g.showcaseT("showcase.pickers.tags.tagLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.TagPicker(slot,
					fluent.PickerTokens(tagTokens...), fluent.PickerItems(items...),
					fluent.PickerPlaceholder(g.showcaseT("showcase.pickers.tags.placeholder")),
					fluent.Width(300), fluent.MaxWidth(300),
					fluent.OnPickerChange(func([]fluent.PickerToken) { g.showcaseStatus("status.showcase.tokens") }),
					fluent.OnPickerQueryChange(func(string) { g.showcaseStatus("status.showcase.tokens") }),
					fluent.PickerControl(func(c *fluent.PickerController) { tagCtrl = c }),
					fluent.DebugName("gallery.pickers.tags.tag"),
				))
			})
			tagBtns := g.row(tagCol, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(tagBtns, g.showcaseT("showcase.pickers.tags.add"), fluent.ButtonSecondary, fluent.Icon(fluent.IconAdd),
				fluent.DebugName("gallery.pickers.tags.add"),
				fluent.OnClick(func(*wenyi.Element) {
					if tagCtrl != nil {
						tagCtrl.AddToken(fluent.PickerToken{ID: "extra", Label: g.showcaseT("showcase.common.extraToken"), Icon: fluent.IconFlag})
					}
					g.showcaseStatus("status.showcase.tokens")
				}))
			g.button(tagBtns, g.showcaseT("showcase.pickers.tags.clear"), fluent.ButtonSubtle, fluent.Icon(fluent.IconDelete),
				fluent.DebugName("gallery.pickers.tags.clear"),
				fluent.OnClick(func(*wenyi.Element) {
					if tagCtrl != nil {
						tagCtrl.Clear()
					}
					g.showcaseStatus("status.showcase.tokens")
				}))
			peopleCol := g.column(row1, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart), fluent.Grow())
			g.field(peopleCol, g.showcaseT("showcase.pickers.tags.peopleLabel"), func(slot *wenyi.Element) {
				g.catalogCheck(kit.PeoplePicker(slot,
					fluent.PickerTokens(peopleTokens...), fluent.PickerItems(peopleItems...),
					fluent.PickerPlaceholder(g.showcaseT("showcase.pickers.tags.peoplePlaceholder")),
					fluent.RTL(), fluent.Width(300), fluent.MaxWidth(300),
					fluent.OnPickerChange(func([]fluent.PickerToken) { g.showcaseStatus("status.showcase.tokens") }),
					fluent.PickerControl(func(c *fluent.PickerController) { peopleCtrl = c }),
					fluent.DebugName("gallery.pickers.tags.people"),
				))
			})
			peopleBtns := g.row(peopleCol, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(peopleBtns, g.showcaseT("showcase.pickers.tags.addPerson"), fluent.ButtonSecondary, fluent.Icon(fluent.IconPerson),
				fluent.DebugName("gallery.pickers.tags.addPerson"),
				fluent.OnClick(func(*wenyi.Element) {
					if peopleCtrl != nil {
						peopleCtrl.AddToken(fluent.PickerToken{ID: "extra-person", Label: g.showcaseT("showcase.common.extraPerson")})
					}
					g.showcaseStatus("status.showcase.tokens")
				}))
			g.button(peopleBtns, g.showcaseT("showcase.pickers.tags.clear"), fluent.ButtonSubtle, fluent.Icon(fluent.IconDelete),
				fluent.DebugName("gallery.pickers.tags.peopleClear"),
				fluent.OnClick(func(*wenyi.Element) {
					if peopleCtrl != nil {
						peopleCtrl.Clear()
					}
					g.showcaseStatus("status.showcase.tokens")
				}))
			g.caption(demo, g.showcaseT("showcase.pickers.tags.caption"))
		},
	}
	g.tileWide(parent, choose)
	g.tileFlow(parent, 2, datetime, color)
	g.tileWide(parent, tags)
}

// ---- Overlays, feedback, motion & identity --------------------------------

func (g *gallery) buildFeedbackPage(parent *wenyi.Element) {
	overlays := tileSpec{
		ID:      "feedback.overlays",
		Title:   g.showcaseT("showcase.feedback.overlays.title"),
		Purpose: g.showcaseT("showcase.feedback.overlays.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			var popCtrl *fluent.PopoverController
			var flyCtrl *fluent.PopoverController
			var tipCtrl *fluent.TeachingTipController
			var coachCtrl *fluent.TeachingTipController
			var drawerCtrl *fluent.DrawerController
			var overlayCtrl *fluent.DrawerController
			row := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			var popBtn, flyBtn, tipBtn, coachBtn *wenyi.Element
			popBtn = g.button(row, g.showcaseT("showcase.feedback.openPopover"), fluent.ButtonSecondary, fluent.Icon(fluent.IconPreview),
				fluent.DebugName("gallery.feedback.openPopover"),
				fluent.OnClick(func(*wenyi.Element) {
					if popCtrl != nil {
						_ = popCtrl.ShowFor(popBtn)
					}
					g.showcaseStatus("status.showcase.overlay")
				}))
			flyBtn = g.button(row, g.showcaseT("showcase.feedback.openFlyout"), fluent.ButtonSecondary, fluent.Icon(fluent.IconMore),
				fluent.DebugName("gallery.feedback.openFlyout"),
				fluent.OnClick(func(*wenyi.Element) {
					if flyCtrl != nil {
						_ = flyCtrl.ShowFor(flyBtn)
					}
					g.showcaseStatus("status.showcase.overlay")
				}))
			tipBtn = g.button(row, g.showcaseT("showcase.feedback.openTip"), fluent.ButtonSecondary, fluent.Icon(fluent.IconInfo),
				fluent.DebugName("gallery.feedback.openTip"),
				fluent.OnClick(func(*wenyi.Element) {
					if tipCtrl != nil {
						_ = tipCtrl.ShowFor(tipBtn)
					}
					g.showcaseStatus("status.showcase.overlay")
				}))
			coachBtn = g.button(row, g.showcaseT("showcase.feedback.openCoachmark"), fluent.ButtonSecondary, fluent.Icon(fluent.IconHelp),
				fluent.DebugName("gallery.feedback.openCoachmark"),
				fluent.OnClick(func(*wenyi.Element) {
					if coachCtrl != nil {
						_ = coachCtrl.ShowFor(coachBtn)
					}
					g.showcaseStatus("status.showcase.overlay")
				}))
			drawerBtn := g.button(row, g.showcaseT("showcase.feedback.openDrawer"), fluent.ButtonSecondary, fluent.Icon(fluent.IconOpenPane),
				fluent.DebugName("gallery.feedback.openDrawer"),
				fluent.OnClick(func(*wenyi.Element) {
					if drawerCtrl != nil {
						_ = drawerCtrl.Show()
					}
					g.showcaseStatus("status.showcase.overlay")
				}))
			overlayBtn := g.button(row, g.showcaseT("showcase.feedback.openOverlayDrawer"), fluent.ButtonSecondary, fluent.Icon(fluent.IconPreview),
				fluent.DebugName("gallery.feedback.openOverlayDrawer"),
				fluent.OnClick(func(*wenyi.Element) {
					if overlayCtrl != nil {
						_ = overlayCtrl.Show()
					}
					g.showcaseStatus("status.showcase.overlay")
				}))
			var toastMgr *fluent.NotificationManager
			toastBtn := g.button(row, g.showcaseT("showcase.feedback.showToast"), fluent.ButtonPrimary, fluent.Icon(fluent.IconInfo),
				fluent.DebugName("gallery.feedback.showToast"),
				fluent.OnClick(func(*wenyi.Element) {
					if toastMgr != nil {
						toastMgr.Show(fluent.Toast{
							ID: "gallery-showcase-toast", Title: g.showcaseT("showcase.feedback.toastTitle"),
							Message: g.showcaseT("showcase.feedback.toastMessage"), ActionLabel: g.showcaseT("showcase.feedback.toastActionLabel"),
							Tone:     fluent.ToastSuccess,
							OnAction: func() { g.showcaseStatus("status.showcase.toast") },
						})
					}
					g.showcaseStatus("status.showcase.toast")
				}))

			_ = drawerBtn
			_ = overlayBtn
			_ = toastBtn
			pop := kit.Popover(demo,
				fluent.PopoverAnchor(popBtn),
				fluent.PopoverContent(func(content *wenyi.Element) {
					g.text(content, g.showcaseT("showcase.feedback.overlayBody"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
					g.button(content, g.showcaseT("buttons.save"), fluent.ButtonPrimary,
						fluent.OnClick(func(*wenyi.Element) { g.showcaseStatus("status.showcase.overlay") }))
				}),
				fluent.PopoverLabel(g.showcaseT("showcase.feedback.popoverLabel")),
				fluent.PopoverOnDismissed(func() { g.showcaseStatus("status.showcase.overlay") }),
				fluent.PopoverControl(func(c *fluent.PopoverController) { popCtrl = c }),
				fluent.DebugName("gallery.feedback.popover"))
			g.catalogCheck(pop.Element())
			fly := kit.Flyout(demo,
				fluent.PopoverAnchor(flyBtn),
				fluent.PopoverContent(func(content *wenyi.Element) {
					g.text(content, g.showcaseT("showcase.feedback.flyoutBody"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
				}),
				fluent.PopoverLabel(g.showcaseT("showcase.feedback.flyoutLabel")),
				fluent.PopoverOnDismissed(func() { g.showcaseStatus("status.showcase.overlay") }),
				fluent.PopoverControl(func(c *fluent.PopoverController) { flyCtrl = c }),
				fluent.DebugName("gallery.feedback.flyout"))
			g.catalogCheck(fly.Element())
			tip := kit.TeachingTip(demo,
				fluent.TeachingTipAnchor(tipBtn),
				fluent.TeachingTipTitle(g.showcaseT("showcase.feedback.tipTitle")),
				fluent.TeachingTipBody(g.showcaseT("showcase.feedback.tipBody")),
				fluent.TeachingTipIcon(fluent.IconInfo),
				fluent.TeachingTipPrimaryAction(g.showcaseT("buttons.save"), func() { g.showcaseStatus("status.showcase.overlay") }),
				fluent.TeachingTipOnDismissed(func(fluent.TeachingTipDismissReason) { g.showcaseStatus("status.showcase.overlay") }),
				fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { tipCtrl = c }),
				fluent.DebugName("gallery.feedback.tip"))
			g.catalogCheck(tip.Element())
			coach := kit.Coachmark(demo,
				fluent.TeachingTipAnchor(coachBtn),
				fluent.TeachingTipTitle(g.showcaseT("showcase.feedback.coachTitle")),
				fluent.TeachingTipBody(g.showcaseT("showcase.feedback.coachBody")),
				fluent.TeachingTipStep(0, 2),
				fluent.TeachingTipOnNext(func(int) { g.showcaseStatus("status.showcase.overlay") }),
				fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { coachCtrl = c }),
				fluent.DebugName("gallery.feedback.coachmark"))
			g.catalogCheck(coach.Element())
			drawer := kit.Drawer(demo,
				fluent.DrawerTitle(g.showcaseT("showcase.feedback.drawerTitle")),
				fluent.DrawerBody(func(body *wenyi.Element) {
					g.text(body, g.showcaseT("showcase.feedback.drawerBody"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
				}),
				fluent.DrawerOnDismissed(func() { g.showcaseStatus("status.showcase.overlay") }),
				fluent.DrawerControl(func(c *fluent.DrawerController) { drawerCtrl = c }),
				fluent.DebugName("gallery.feedback.drawer"))
			g.catalogCheck(drawer.Element())
			overlayDrawer := kit.OverlayDrawer(demo,
				fluent.DrawerTitle(g.showcaseT("showcase.feedback.overlayDrawerTitle")),
				fluent.DrawerBody(func(body *wenyi.Element) {
					g.text(body, g.showcaseT("showcase.feedback.drawerBody"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
				}),
				fluent.DrawerOnDismissed(func() { g.showcaseStatus("status.showcase.overlay") }),
				fluent.DrawerControl(func(c *fluent.DrawerController) { overlayCtrl = c }),
				fluent.DebugName("gallery.feedback.overlayDrawer"))
			g.catalogCheck(overlayDrawer.Element())
			toastMgr = kit.NotificationManager(demo,
				fluent.NotificationWidth(320), fluent.NotificationTimeout(4000), fluent.NotificationMaxVisible(3),
				fluent.NotificationLabel(g.showcaseT("showcase.feedback.toastLabel")),
				fluent.NotificationOnAction(func(string) { g.showcaseStatus("status.showcase.toast") }),
				fluent.NotificationOnDismiss(func(string, fluent.ToastDismissReason) { g.showcaseStatus("status.showcase.overlay") }),
				fluent.DebugName("gallery.feedback.toast"))
			g.catalogCheck(toastMgr.Element())
			g.caption(demo, g.showcaseT("showcase.feedback.overlays.caption"))
		},
	}

	loading := tileSpec{
		ID:      "feedback.loading",
		Title:   g.showcaseT("showcase.feedback.loading.title"),
		Purpose: g.showcaseT("showcase.feedback.loading.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			p := kit.Palette()
			var skelCtrl *fluent.SkeletonController
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.catalogCheck(kit.Skeleton(row, fluent.SkeletonRectangle, fluent.Width(120), fluent.Height(20),
				fluent.SkeletonShimmer(), fluent.SkeletonLabel(g.showcaseT("showcase.feedback.skeletonLabel")),
				fluent.SkeletonControl(func(c *fluent.SkeletonController) { skelCtrl = c }),
				fluent.DebugName("gallery.feedback.skeleton")))
			g.catalogCheck(kit.Skeleton(row, fluent.SkeletonCircle, fluent.SkeletonShimmer(), fluent.DebugName("gallery.feedback.skeletonCircle")))
			g.catalogCheck(kit.SkeletonText(row, 3, fluent.Width(180), fluent.SkeletonShimmer(), fluent.DebugName("gallery.feedback.skeletonText")))
			g.catalogCheck(kit.SkeletonListRow(demo, fluent.Width(320), fluent.SkeletonShimmer(), fluent.DebugName("gallery.feedback.skeletonRow")))
			g.catalogCheck(kit.SkeletonCard(demo, fluent.Width(260), fluent.SkeletonShimmer(), fluent.DebugName("gallery.feedback.skeletonCard")))
			g.button(demo, g.showcaseT("showcase.feedback.toggleShimmer"), fluent.ButtonSecondary, fluent.Icon(fluent.IconSync),
				fluent.DebugName("gallery.feedback.toggleShimmer"),
				fluent.OnClick(func(*wenyi.Element) {
					if skelCtrl != nil {
						skelCtrl.SetActive(!skelCtrl.Active())
					}
					g.showcaseStatus("status.showcase.shimmer")
				}))
			g.caption(demo, g.showcaseT("showcase.feedback.loading.caption"))
			elev := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			for _, sample := range []struct {
				level int
				key   string
			}{{4, "showcase.feedback.elevation4"}, {16, "showcase.feedback.elevation16"}} {
				surface := g.surface(elev,
					fluent.Width(170), fluent.Padding(fluent.SpacingM), fluent.Gap(0),
					fluent.Radius(fluent.RadiusLarge), fluent.Background(p.Background2), fluent.Elevation(sample.level))
				g.text(surface, g.showcaseT(sample.key), fluent.Caption2, fluent.TextColor(p.Foreground2))
			}
			g.caption(demo, g.showcaseT("showcase.feedback.loading.elevationCaption"))
			g.caption(demo, g.showcaseT("showcase.feedback.loading.reducedMotion"))
		},
	}

	motion := tileSpec{
		ID:      "feedback.motion",
		Title:   g.showcaseT("showcase.feedback.motion.title"),
		Purpose: g.showcaseT("showcase.feedback.motion.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			row := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(row, g.showcaseT("showcase.feedback.motion.hover"), fluent.ButtonPrimary,
				fluent.DebugName("gallery.feedback.motion.button"),
				fluent.OnClick(func(*wenyi.Element) { g.showcaseStatus("status.showcase.motion") }))
			g.catalogCheck(kit.ToggleButton(row, g.showcaseT("showcase.feedback.motion.toggle"), fluent.Icon(fluent.IconCheckmark),
				fluent.DebugName("gallery.feedback.motion.toggle")))
			g.catalogCheck(kit.Tabs(demo, []fluent.TabItem{
				{Label: g.showcaseT("showcase.feedback.motion.tab1"), Content: func(panel *wenyi.Element) {
					g.text(panel, g.showcaseT("showcase.feedback.motion.tab1Body"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
				}},
				{Label: g.showcaseT("showcase.feedback.motion.tab2"), Content: func(panel *wenyi.Element) {
					g.text(panel, g.showcaseT("showcase.feedback.motion.tab2Body"), fluent.Body1, fluent.TextColor(kit.Palette().Foreground2))
				}},
			}, fluent.SelectTab(0), fluent.Width(360), fluent.DebugName("gallery.feedback.motion.tabs")))
			g.caption(demo, g.showcaseTArgs("showcase.feedback.motion.caption", i18n.Args{
				"short":  fmt.Sprintf("%d", kit.Motion().ShortMS),
				"medium": fmt.Sprintf("%d", kit.Motion().MediumMS),
				"long":   fmt.Sprintf("%d", kit.Motion().LongMS),
			}))
		},
	}

	list := tileSpec{
		ID:      "feedback.list",
		Title:   g.showcaseT("showcase.feedback.list.title"),
		Purpose: g.showcaseT("showcase.feedback.list.purpose"),
		Build: func(demo *wenyi.Element, width float32) {
			kit := g.kit
			rows := make([]fluent.ListViewRow, 60)
			for i := range rows {
				idx := i
				rows[i] = fluent.ListViewRow{
					ID:        fmt.Sprintf("row-%d", i),
					Text:      fmt.Sprintf("%s %02d", g.showcaseT("showcase.common.item"), i+1),
					Secondary: fmt.Sprintf("%s %02d", g.showcaseT("showcase.feedback.list.secondary"), i+1),
					Icon:      fluent.IconDocument,
					Disabled:  i == 3,
					Trailing: func(host *wenyi.Element) {
						kit.Badge(host, fmt.Sprintf("%d", idx%7+1), fluent.BadgeBrand, fluent.BadgeTint)
					},
				}
			}
			lv := kit.ListView(demo,
				fluent.ListViewRows(rows...),
				fluent.Width(width), fluent.Height(180),
				fluent.OnSelect(func(int64) { g.showcaseStatus("status.showcase.list") }),
				fluent.DebugName("gallery.feedback.list"))
			g.catalogCheck(lv)
			actions := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(actions, g.showcaseT("showcase.feedback.list.select"), fluent.ButtonSecondary, fluent.Icon(fluent.IconCheckmark),
				fluent.DebugName("gallery.feedback.list.select"),
				fluent.OnClick(func(*wenyi.Element) {
					_ = lv.Select(10)
					g.showcaseStatus("status.showcase.list")
				}))
			g.button(actions, g.showcaseT("showcase.feedback.list.scroll"), fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronDown),
				fluent.DebugName("gallery.feedback.list.scroll"),
				fluent.OnClick(func(*wenyi.Element) {
					_ = lv.ScrollTo(40 * 48)
					g.showcaseStatus("status.showcase.list")
				}))
		},
	}

	identity := tileSpec{
		ID:      "feedback.identity",
		Title:   g.showcaseT("showcase.feedback.identity.title"),
		Purpose: g.showcaseT("showcase.feedback.identity.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			g.badge(row, g.showcaseT("showcase.feedback.identity.badgeCount"), fluent.BadgeBrand, fluent.BadgeTint)
			g.badge(row, g.showcaseT("showcase.feedback.identity.badgeNew"), fluent.BadgeSuccess, fluent.BadgeFilled)
			g.catalogCheck(kit.Tag(row, g.showcaseT("showcase.common.tag")))
			g.catalogCheck(kit.Avatar(row, g.showcaseT("showcase.common.person")+" 1"))
			g.catalogCheck(kit.PresenceBadge(row, fluent.PresenceAvailable))
			g.catalogCheck(kit.PresenceBadge(row, fluent.PresenceAway))
			g.catalogCheck(kit.PresenceBadge(row, fluent.PresenceBusy))
			g.catalogCheck(kit.PresenceBadge(row, fluent.PresenceOffline))
			g.catalogCheck(kit.Persona(row, g.showcaseT("showcase.common.person")+" 1", g.showcaseT("showcase.feedback.identity.role"),
				fluent.PersonaPresence(fluent.PresenceAvailable), fluent.DebugName("gallery.feedback.persona")))
			presRow := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			for _, item := range []struct {
				key    string
				status string
			}{
				{"showcase.feedback.identity.available", "status.showcase.presence"},
				{"showcase.feedback.identity.away", "status.showcase.presence"},
				{"showcase.feedback.identity.busy", "status.showcase.presence"},
				{"showcase.feedback.identity.offline", "status.showcase.presence"},
			} {
				statusKey := item.status
				g.button(presRow, g.showcaseT(item.key), fluent.ButtonSubtle,
					fluent.DebugName("gallery.feedback.presence."+statusKey),
					fluent.OnClick(func(*wenyi.Element) { g.showcaseStatus(statusKey) }))
			}
		},
	}
	g.tileWide(parent, overlays)
	g.tileFlow(parent, 2, loading, motion)
	g.tileWide(parent, list)
	g.tileWide(parent, identity)
}

// ---- Engine wrappers -------------------------------------------------------

func (g *gallery) buildEnginePage(parent *wenyi.Element) {
	menus := tileSpec{
		ID:      "engine.menus",
		Title:   g.showcaseT("showcase.engine.menus.title"),
		Purpose: g.showcaseT("showcase.engine.menus.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			var ctxMenu *fluent.ContextMenu
			var anchor *wenyi.Element
			anchor = g.button(row, g.showcaseT("showcase.engine.menus.open"), fluent.ButtonPrimary, fluent.Icon(fluent.IconMore),
				fluent.DebugName("gallery.engine.contextmenu.open"),
				fluent.OnClick(func(*wenyi.Element) {
					if ctxMenu == nil {
						return
					}
					if rect, err := anchor.Layout(); err == nil {
						_ = ctxMenu.OpenAt(rect.X+rect.W/2, rect.Y+rect.H)
					} else {
						_ = ctxMenu.OpenAt(120, 120)
					}
					g.showcaseStatus("status.showcase.engine")
				}))
			ctxMenu = kit.ContextMenu(demo,
				fluent.ContextMenuItems(
					fluent.ContextMenuItem{Label: g.showcaseT("buttons.save")},
					fluent.ContextMenuItem{Label: g.showcaseT("buttons.edit")},
					fluent.ContextMenuItem{Separator: true},
					fluent.ContextMenuItem{Label: g.showcaseT("buttons.delete"), Disabled: false},
				),
				fluent.ContextMenuOnItemActivated(func(int64) { g.showcaseStatus("status.showcase.engine") }),
				fluent.ContextMenuOnDismissed(func() { g.showcaseStatus("status.showcase.overlay") }),
				fluent.DebugName("gallery.engine.contextmenu"))
			g.catalogCheck(ctxMenu.Element())
			g.caption(demo, g.showcaseT("showcase.engine.menus.caption"))
		},
	}

	terminal := tileSpec{
		ID:      "engine.terminal",
		Title:   g.showcaseT("showcase.engine.terminal.title"),
		Purpose: g.showcaseT("showcase.engine.terminal.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			term := kit.Term(demo,
				fluent.TermCols(48), fluent.TermRows(6), fluent.Width(420), fluent.Height(132),
				fluent.TermScrollbackLimit(200), fluent.TermShowScrollbar(true),
				fluent.DebugName("gallery.engine.term"))
			g.catalogCheck(term)
			if term != nil && term.Valid() {
				if err := term.Write(g.showcaseT("showcase.engine.terminal.banner") + "\r\n"); err != nil {
					g.record(err)
				}
			}
			g.button(demo, g.showcaseT("showcase.engine.terminal.write"), fluent.ButtonSecondary, fluent.Icon(fluent.IconSend),
				fluent.DebugName("gallery.engine.term.write"),
				fluent.OnClick(func(*wenyi.Element) {
					if term != nil && term.Valid() {
						if err := term.Write(g.showcaseT("showcase.engine.terminal.line") + "\r\n"); err != nil {
							g.record(err)
						}
					}
					g.showcaseStatus("status.showcase.term")
				}))
			g.caption(demo, g.showcaseT("showcase.engine.terminal.caption"))
		},
	}

	media := tileSpec{
		ID:      "engine.media",
		Title:   g.showcaseT("showcase.engine.media.title"),
		Purpose: g.showcaseT("showcase.engine.media.purpose"),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			p := kit.Palette()
			row := g.row(demo, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
			v3d := kit.View3D(row,
				fluent.Width(240), fluent.Height(150),
				fluent.View3DClearColor(p.Background3), fluent.View3DMSAA(4),
				fluent.DebugName("gallery.engine.view3d"))
			g.catalogCheck(v3d.Element())
			mediaView := kit.MediaView(row,
				fluent.Width(240), fluent.Height(150),
				fluent.MediaSource("test:video"), fluent.MediaControlsVisible(true),
				fluent.MediaBackgroundColor(p.Background3),
				fluent.OnMediaBackendUnavailable(func(wenyi.Status, string) { g.showcaseStatus("status.showcase.mediaUnavailable") }),
				fluent.DebugName("gallery.engine.media"))
			g.catalogCheck(mediaView.Element())
			side := g.column(row, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart), fluent.Grow())
			g.caption(side, g.showcaseT("showcase.engine.media.caption"))
			btns := g.row(side, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(btns, g.showcaseT("showcase.engine.media.probe3d"), fluent.ButtonSecondary, fluent.Icon(fluent.IconView),
				fluent.DebugName("gallery.engine.view3d.probe"),
				fluent.OnClick(func(*wenyi.Element) {
					if v3d.Element().Valid() {
						g.showcaseStatus("status.showcase.engine")
					}
				}))
			g.button(btns, g.showcaseT("showcase.engine.media.check"), fluent.ButtonSecondary, fluent.Icon(fluent.IconPlay),
				fluent.DebugName("gallery.engine.media.check"),
				fluent.OnClick(func(*wenyi.Element) {
					state, err := mediaView.State()
					if err != nil || state == wenyi.MediaStateError {
						g.showcaseStatus("status.showcase.mediaUnavailable")
					} else {
						g.showcaseStatus("status.showcase.mediaUnavailable")
					}
				}))
		},
	}

	files := tileSpec{
		ID:      "engine.files",
		Title:   g.showcaseT("showcase.engine.files.title"),
		Purpose: g.showcaseT("showcase.engine.files.purpose"),
		Build: func(demo *wenyi.Element, width float32) {
			kit := g.kit
			items := []fluent.FileListItem{
				{Name: g.showcaseT("showcase.common.design"), Type: g.showcaseT("showcase.engine.files.folder"), Kind: fluent.FileItemFolder, IsDir: true, Expandable: true, Expanded: true},
				{Name: g.showcaseT("showcase.engine.files.report"), Size: "24 KB", Type: g.showcaseT("showcase.engine.files.document"), Kind: fluent.FileItemPDF, Modified: "2026-12-22", Depth: 1},
				{Name: g.showcaseT("showcase.engine.files.notes"), Size: "2 KB", Type: g.showcaseT("showcase.engine.files.text"), Kind: fluent.FileItemText, Modified: "2026-12-21", Depth: 1},
				{Name: g.showcaseT("showcase.engine.files.budget"), Size: "48 KB", Type: g.showcaseT("showcase.engine.files.spreadsheet"), Kind: fluent.FileItemSpreadsheet, Modified: "2026-12-20", Depth: 1},
			}
			var fileMenu *fluent.ContextMenu
			fileMenu = kit.ContextMenu(demo,
				fluent.ContextMenuItems(
					fluent.ContextMenuItem{Label: g.showcaseT("showcase.engine.files.openItem")},
					fluent.ContextMenuItem{Label: g.showcaseT("buttons.delete")},
				),
				fluent.ContextMenuOnItemActivated(func(int64) { g.showcaseStatus("status.showcase.engine") }),
				fluent.DebugName("gallery.engine.filemenu"))
			g.catalogCheck(fileMenu.Element())
			view := kit.FileListView(demo,
				fluent.FileListItems(items), fluent.FileListTree(true),
				fluent.FileListWidth(width), fluent.FileListHeight(180),
				fluent.FileListOnSelect(func(int) { g.showcaseStatus("status.showcase.engine") }),
				fluent.FileListOnActivate(func(int) { g.showcaseStatus("status.showcase.engine") }),
				fluent.FileListOnToggle(func(int) { g.showcaseStatus("status.showcase.engine") }),
				fluent.FileListOnContextMenu(func(_ int, x, y float32) {
					_ = fileMenu.OpenAt(x, y)
					g.showcaseStatus("status.showcase.engine")
				}),
				fluent.DebugName("gallery.engine.files"))
			g.catalogCheck(view.Element())
			btns := g.row(demo, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
			g.button(btns, g.showcaseT("showcase.engine.files.select"), fluent.ButtonSecondary, fluent.Icon(fluent.IconCheckmark),
				fluent.DebugName("gallery.engine.files.select"),
				fluent.OnClick(func(*wenyi.Element) {
					view.Select(1)
					g.showcaseStatus("status.showcase.engine")
				}))
			g.button(btns, g.showcaseT("showcase.engine.files.activate"), fluent.ButtonSecondary, fluent.Icon(fluent.IconOpenFile),
				fluent.DebugName("gallery.engine.files.activate"),
				fluent.OnClick(func(*wenyi.Element) {
					g.showcaseStatus("status.showcase.engine")
				}))
			g.caption(demo, g.showcaseT("showcase.engine.files.caption"))
		},
	}
	g.tileFlow(parent, 2, menus, terminal)
	g.tileWide(parent, media)
	g.tileWide(parent, files)
}
