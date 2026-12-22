// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func (g *gallery) catalogRow(parent *wenyi.Element) *wenyi.Element {
	return g.row(parent, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
}

func (g *gallery) catalogCheck(el *wenyi.Element) *wenyi.Element {
	if el != nil && el.Err() != nil {
		g.record(el.Err())
	}
	return el
}

func (g *gallery) catalogMenuItems() []fluent.MenuItem {
	return []fluent.MenuItem{
		{Label: g.loc.buttonSave(), Icon: fluent.IconSave},
		{Label: g.loc.buttonEdit(), Icon: fluent.IconEdit},
	}
}

func (g *gallery) buildCatalogPage(parent *wenyi.Element) {
	actions := tileSpec{
		ID:      "catalog.actions",
		Title:   g.loc.T("catalog.actions.title", nil),
		Purpose: g.loc.T("catalog.actions.purpose", nil),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			row1 := g.catalogRow(demo)
			g.catalogCheck(kit.Button(row1, g.loc.buttonSave(), fluent.ButtonPrimary,
				fluent.Width(120), fluent.DebugName("gallery.catalog.button")))
			g.catalogCheck(kit.IconButton(row1, fluent.IconAdd, fluent.ButtonSubtle,
				fluent.DebugName("gallery.catalog.iconbutton")))
			g.catalogCheck(kit.ToggleButton(row1, g.loc.buttonEdit(), fluent.Icon(fluent.IconCheckmark),
				fluent.Width(120), fluent.DebugName("gallery.catalog.togglebutton")))
			g.catalogCheck(kit.MenuButton(row1, g.loc.buttonEdit(),
				fluent.ContextMenuItems(fluent.ContextMenuItem{Label: g.loc.buttonSave()}),
				fluent.Width(120), fluent.DebugName("gallery.catalog.menubutton")))

			row2 := g.catalogRow(demo)
			g.catalogCheck(kit.SplitButton(row2, g.loc.buttonSave(),
				fluent.ContextMenuItems(fluent.ContextMenuItem{Label: g.loc.buttonEdit()}),
				fluent.Width(140), fluent.DebugName("gallery.catalog.splitbutton")))
			g.catalogCheck(kit.CompoundButton(row2, g.loc.buttonSave(), g.loc.formNameValue(),
				fluent.Width(200), fluent.DebugName("gallery.catalog.compoundbutton")))
			g.catalogCheck(kit.HyperlinkButton(row2, g.loc.buttonEdit(), fluent.Icon(fluent.IconLink),
				fluent.DebugName("gallery.catalog.hyperlinkbutton")))

			row3 := g.catalogRow(demo)
			g.catalogCheck(kit.Text(row3, g.loc.formNameValue(), fluent.Body1))
			g.catalogCheck(kit.Badge(row3, "3", fluent.BadgeBrand, fluent.BadgeTint))
			g.catalogCheck(kit.Tag(row3, g.loc.buttonSave()))
			g.catalogCheck(kit.Icon(row3, fluent.IconAdd))
			g.catalogCheck(kit.Avatar(row3, g.loc.formNameValue()))
			g.catalogCheck(kit.PresenceBadge(row3, fluent.PresenceAvailable))
			g.catalogCheck(kit.Rating(row3, 3))
			g.catalogCheck(kit.Text(row3, fmt.Sprintf("%dms", kit.Motion().ShortMS), fluent.Caption1))
			g.catalogCheck(kit.NumberBox(row3, 12, fluent.Width(120),
				fluent.DebugName("gallery.catalog.numberbox")))

			row4 := g.catalogRow(demo)
			g.catalogCheck(kit.Persona(row4, g.loc.formNameValue(), g.loc.formEmailValue(),
				fluent.DebugName("gallery.catalog.persona")))
			g.catalogCheck(kit.SearchBox(row4, g.loc.placeholderSearch(),
				fluent.Width(160), fluent.DebugName("gallery.catalog.searchbox")))

			row5 := g.catalogRow(demo)
			g.catalogCheck(kit.TextBox(row5, g.loc.formNameValue(), fluent.Width(180),
				fluent.DebugName("gallery.catalog.textbox")))
			g.catalogCheck(kit.TextArea(row5, g.loc.formNameValue(), fluent.Width(180),
				fluent.Height(64), fluent.DebugName("gallery.catalog.textarea")))

			row6 := g.catalogRow(demo)
			g.catalogCheck(kit.Checkbox(row6, g.loc.formComfortable(), true))
			g.catalogCheck(kit.Radio(row6, g.loc.formCompact(), true))
			g.catalogCheck(kit.Switch(row6, g.loc.formComfortable(), true))
			g.catalogCheck(kit.Toggle(row6, g.loc.formCompact(), false))
			g.catalogCheck(kit.Slider(row6, 40, fluent.Width(120)))

			row7 := g.catalogRow(demo)
			g.catalogCheck(kit.ProgressBar(row7, 0.6, fluent.Width(140)))
			g.catalogCheck(kit.Spinner(row7, fluent.SizeSmall))
			dividerWrap := g.catalogCheck(kit.Column(row7, fluent.Width(140)))
			if dividerWrap != nil && dividerWrap.Valid() {
				g.catalogCheck(kit.Divider(dividerWrap))
			}
			field := g.catalogCheck(kit.Field(demo, g.loc.formNameValue(), func(slot *wenyi.Element) {
				kit.TextBox(slot, g.loc.formNameValue(), fluent.Width(180))
			}, fluent.Hint(g.loc.placeholderSearch()), fluent.Width(240)))
			_ = field

			row8 := g.catalogRow(demo)
			surface := g.catalogCheck(kit.Surface(row8, fluent.Width(200), fluent.Padding(8)))
			if surface != nil && surface.Valid() {
				kit.Text(surface, g.loc.buttonSave(), fluent.Body1)
			}
			card := g.catalogCheck(kit.Card(row8, fluent.CardFilled, fluent.Width(200), fluent.Padding(8)))
			if card != nil && card.Valid() {
				kit.Text(card, g.loc.buttonEdit(), fluent.Body1)
			}
			nestedRow := g.catalogCheck(kit.Row(row8, fluent.Gap(4), fluent.AlignItems(wenyi.AlignCenter)))
			if nestedRow != nil && nestedRow.Valid() {
				kit.Text(nestedRow, g.loc.formCompact(), fluent.Caption1)
			}
			nestedCol := g.catalogCheck(kit.Column(row8, fluent.Gap(2)))
			if nestedCol != nil && nestedCol.Valid() {
				kit.Text(nestedCol, g.loc.formComfortable(), fluent.Caption1)
			}

			g.catalogCheck(kit.InfoBar(demo, g.loc.buttonSave(), g.loc.formNameValue(),
				fluent.InfoBarInfo, fluent.Dismissible(), fluent.Width(360),
				fluent.DebugName("gallery.catalog.infobar")))
			tabs := g.catalogCheck(kit.Tabs(demo, []fluent.TabItem{
				{Label: g.loc.T("collections.tab.preview", nil), Icon: fluent.IconDocument, Content: func(panel *wenyi.Element) {
					kit.Text(panel, g.loc.placeholderSearch(), fluent.Body1)
				}},
				{Label: g.loc.T("collections.tab.details", nil), Content: func(panel *wenyi.Element) {
					kit.Text(panel, g.loc.formNameValue(), fluent.Body1)
				}},
			}, fluent.SelectTab(0), fluent.Width(300), fluent.DebugName("gallery.catalog.tabs")))
			_ = tabs
			list := g.catalogCheck(kit.ListView(demo, fluent.Items(g.loc.buttonSave(), g.loc.buttonEdit(), g.loc.buttonDelete()),
				fluent.Width(260), fluent.Height(96), fluent.DebugName("gallery.catalog.listview")))
			_ = list
		},
	}

	pickers := tileSpec{
		ID:      "catalog.pickers",
		Title:   g.loc.T("catalog.pickers.title", nil),
		Purpose: g.loc.T("catalog.pickers.purpose", nil),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			row1 := g.catalogRow(demo)
			g.catalogCheck(kit.Dropdown(row1,
				fluent.DropdownItems(
					fluent.DropdownItem{Label: g.loc.formComfortable()},
					fluent.DropdownItem{Label: g.loc.formCompact()},
				),
				fluent.Width(200), fluent.DebugName("gallery.catalog.dropdown")))
			g.catalogCheck(kit.Combobox(row1,
				fluent.ComboboxItems(
					fluent.ComboboxItem{Label: g.loc.formComfortable()},
					fluent.ComboboxItem{Label: g.loc.formCompact()},
				),
				fluent.Width(200), fluent.DebugName("gallery.catalog.combobox")))
			row2 := g.catalogRow(demo)
			g.catalogCheck(kit.Calendar(row2, fluent.CalendarDisplay(2026, 12),
				fluent.Width(280), fluent.DebugName("gallery.catalog.calendar")))
			g.catalogCheck(kit.DatePicker(row2, fluent.DatePickerValue(time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)),
				fluent.Width(200), fluent.DebugName("gallery.catalog.datepicker")))
			row3 := g.catalogRow(demo)
			g.catalogCheck(kit.TimePicker(row3, fluent.TimePickerValue(time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC)),
				fluent.Width(180), fluent.DebugName("gallery.catalog.timepicker")))
			g.catalogCheck(kit.ColorPicker(row3, fluent.ColorPickerValue(wenyi.RGB(15, 108, 189)),
				fluent.Width(200), fluent.DebugName("gallery.catalog.colorpicker")))
			row4 := g.catalogRow(demo)
			g.catalogCheck(kit.TagPicker(row4,
				fluent.PickerTokens(fluent.PickerToken{Label: g.loc.formComfortable()}),
				fluent.Width(240), fluent.DebugName("gallery.catalog.tagpicker")))
			g.catalogCheck(kit.PeoplePicker(row4,
				fluent.PickerTokens(fluent.PickerToken{Label: g.loc.formNameValue()}),
				fluent.Width(240), fluent.DebugName("gallery.catalog.peoplepicker")))
		},
	}

	data := tileSpec{
		ID:      "catalog.data",
		Title:   g.loc.T("catalog.data.title", nil),
		Purpose: g.loc.T("catalog.data.purpose", nil),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			row1 := g.catalogRow(demo)
			g.catalogCheck(kit.ListView(row1, fluent.Items(g.loc.buttonSave(), g.loc.buttonEdit(), g.loc.buttonDelete()),
				fluent.Width(260), fluent.Height(96), fluent.DebugName("gallery.catalog.data.listview")))
			g.catalogCheck(kit.TreeView(row1,
				fluent.TreeViewNodes(
					fluent.TreeNode{ID: "root", Label: g.loc.buttonSave(), Icon: fluent.IconFolder, Expanded: true,
						Children: []fluent.TreeNode{{ID: "child", Label: g.loc.buttonEdit(), Badge: "2"}}},
				),
				fluent.Width(260), fluent.Height(110), fluent.DebugName("gallery.catalog.treeview")))
			g.catalogCheck(kit.DataGrid(demo,
				fluent.DataGridColumns(
					fluent.DataGridColumn{ID: "name", Header: g.loc.formNameValue(), Width: 160, Sortable: true, Resizable: true},
					fluent.DataGridColumn{ID: "value", Header: g.loc.buttonSave(), Width: 100, Align: wenyi.AlignEnd},
				),
				fluent.DataGridRows(
					[]string{g.loc.formComfortable(), g.loc.buttonSave()},
					[]string{g.loc.formCompact(), g.loc.buttonEdit()},
				),
				fluent.Width(360), fluent.Height(120), fluent.DebugName("gallery.catalog.datagrid")))
			g.catalogCheck(kit.Breadcrumb(demo,
				fluent.BreadcrumbItems(
					fluent.BreadcrumbItem{Label: g.loc.sectionNavByID(sectionOverview), Icon: fluent.IconHome},
					fluent.BreadcrumbItem{Label: g.loc.sectionNavByID(sectionCollections)},
					fluent.BreadcrumbItem{Label: g.loc.sectionNavByID(sectionCatalogPage)},
				),
				fluent.Width(360), fluent.DebugName("gallery.catalog.breadcrumb")))
			g.catalogCheck(kit.CommandBar(demo,
				fluent.CommandBarItems(
					fluent.CommandBarItem{Label: g.loc.buttonSave(), Icon: fluent.IconSave},
					fluent.CommandBarItem{Label: g.loc.buttonEdit(), Icon: fluent.IconEdit},
					fluent.CommandBarItem{Label: g.loc.buttonDelete(), Icon: fluent.IconDelete, Secondary: true},
				),
				fluent.Width(360), fluent.DebugName("gallery.catalog.commandbar")))
			g.catalogCheck(kit.MenuBar(demo,
				fluent.MenuBarItems(
					fluent.MenuBarItem{Label: "&" + g.loc.buttonSave(), Items: g.catalogMenuItems()},
					fluent.MenuBarItem{Label: "&" + g.loc.buttonEdit(), Items: g.catalogMenuItems()},
				),
				fluent.DebugName("gallery.catalog.menubar")))
			row2 := g.catalogRow(demo)
			expander := g.catalogCheck(kit.Expander(row2, g.loc.buttonSave(), fluent.Width(260),
				fluent.ExpanderBody(func(body *wenyi.Element) {
					kit.Text(body, g.loc.formNameValue(), fluent.Body1)
				}),
				fluent.DebugName("gallery.catalog.expander")))
			_ = expander
			g.catalogCheck(kit.Accordion(row2, []fluent.AccordionItem{
				{Header: g.loc.buttonSave(), Body: func(body *wenyi.Element) {
					kit.Text(body, g.loc.formNameValue(), fluent.Body1)
				}},
				{Header: g.loc.buttonEdit(), Body: func(body *wenyi.Element) {
					kit.Text(body, g.loc.formComfortable(), fluent.Body1)
				}},
			}, fluent.Width(260), fluent.DebugName("gallery.catalog.accordion")))
			row3 := g.catalogRow(demo)
			g.catalogCheck(kit.Pagination(row3, fluent.PageCount(5), fluent.DebugName("gallery.catalog.pagination")))
			g.catalogCheck(kit.NavigationView(row3,
				fluent.NavigationViewItems(
					fluent.NavigationViewItem{Label: g.loc.sectionNavByID(sectionOverview), Icon: fluent.IconHome},
					fluent.NavigationViewItem{Label: g.loc.sectionNavByID(sectionCatalogPage), Icon: fluent.IconDocument},
				),
				fluent.NavigationViewTitle(g.loc.sectionNavByID(sectionCatalogPage)),
				fluent.NavigationViewAdaptive(false),
				fluent.NavigationViewContent(func(content *wenyi.Element) {
					kit.Text(content, g.loc.formNameValue(), fluent.Body1)
				}),
				fluent.DebugName("gallery.catalog.navigationview")))
			row4 := g.catalogRow(demo)
			g.catalogCheck(kit.Skeleton(row4, fluent.SkeletonText, fluent.Width(120), fluent.DebugName("gallery.catalog.skeleton")))
			g.catalogCheck(kit.SkeletonText(row4, 3, fluent.Width(180), fluent.DebugName("gallery.catalog.skeletontext")))
			row5 := g.catalogRow(demo)
			g.catalogCheck(kit.SkeletonListRow(row5, fluent.Width(260), fluent.DebugName("gallery.catalog.skeletonlistrow")))
			g.catalogCheck(kit.SkeletonCard(row5, fluent.Width(220), fluent.DebugName("gallery.catalog.skeletoncard")))
			g.catalogCheck(kit.ScrollArea(demo,
				fluent.ScrollAreaWidth(260), fluent.ScrollAreaHeight(90),
				fluent.ScrollAreaContent(func(content *wenyi.Element) {
					for i := 0; i < 10; i++ {
						kit.Text(content, fmt.Sprintf("Scroll row %d", i+1), fluent.Body1)
					}
				}),
				fluent.DebugName("gallery.catalog.scrollarea")))
			scrollBarHost := kit.Column(demo, fluent.Width(260))
			g.catalogCheck(kit.ScrollBar(scrollBarHost,
				fluent.ScrollBarHorizontal(true),
				fluent.ScrollBarValue(0.4), fluent.ScrollBarMin(0), fluent.ScrollBarMax(1),
				fluent.DebugName("gallery.catalog.scrollbar")))
		},
	}

	overlays := tileSpec{
		ID:      "catalog.overlays",
		Title:   g.loc.T("catalog.overlays.title", nil),
		Purpose: g.loc.T("catalog.overlays.purpose", nil),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			g.catalogCheck(kit.ContextMenu(demo,
				fluent.ContextMenuItems(
					fluent.ContextMenuItem{Label: g.loc.buttonSave()},
					fluent.ContextMenuItem{Label: g.loc.buttonEdit()},
				),
				fluent.DebugName("gallery.catalog.contextmenu")).Element())
			g.catalogCheck(kit.Menu(demo, fluent.MenuItems(g.catalogMenuItems()...),
				fluent.DebugName("gallery.catalog.menu")).Element())
			row1 := g.catalogRow(demo)
			anchor := g.catalogCheck(kit.Button(row1, g.loc.buttonEdit(), fluent.ButtonSecondary,
				fluent.Width(120), fluent.DebugName("gallery.catalog.popover.anchor")))
			var pop *fluent.Popover
			pop = kit.Popover(demo,
				fluent.PopoverAnchor(anchor),
				fluent.PopoverContent(func(content *wenyi.Element) {
					kit.Text(content, g.loc.formNameValue(), fluent.Body1)
				}),
				fluent.DebugName("gallery.catalog.popover"))
			g.catalogCheck(pop.Element())
			_ = pop
			var fly *fluent.Popover
			fly = kit.Flyout(demo,
				fluent.PopoverAnchor(anchor),
				fluent.PopoverContent(func(content *wenyi.Element) {
					kit.Text(content, g.loc.formComfortable(), fluent.Body1)
				}),
				fluent.DebugName("gallery.catalog.flyout"))
			g.catalogCheck(fly.Element())
			_ = fly
			tipAnchor := g.catalogCheck(kit.Button(row1, g.loc.buttonSave(), fluent.ButtonSecondary,
				fluent.Width(120), fluent.DebugName("gallery.catalog.tip.anchor")))
			g.catalogCheck(kit.TeachingTip(demo,
				fluent.TeachingTipAnchor(tipAnchor),
				fluent.TeachingTipTitle(g.loc.sectionNavByID(sectionCatalogPage)),
				fluent.TeachingTipBody(g.loc.formNameValue()),
				fluent.TeachingTipIcon(fluent.IconInfo),
				fluent.TeachingTipPrimaryAction(g.loc.buttonSave(), nil),
				fluent.DebugName("gallery.catalog.teachingtip")).Element())
			g.catalogCheck(kit.Coachmark(demo,
				fluent.TeachingTipAnchor(tipAnchor),
				fluent.TeachingTipTitle(g.loc.buttonEdit()),
				fluent.TeachingTipStep(0, 2),
				fluent.DebugName("gallery.catalog.coachmark")).Element())
			toastMgr := kit.NotificationManager(demo, fluent.DebugName("gallery.catalog.notificationmanager"))
			g.catalogCheck(toastMgr.Element())
			toastAlias := kit.Toast(demo, fluent.DebugName("gallery.catalog.toast"))
			g.catalogCheck(toastAlias.Element())
			row2 := g.catalogRow(demo)
			g.catalogCheck(kit.Button(row2, g.loc.buttonSave(), fluent.ButtonSecondary,
				fluent.Width(140),
				fluent.OnClick(func(*wenyi.Element) {
					toastMgr.Show(fluent.Toast{
						Title:   g.loc.buttonSave(),
						Message: g.loc.formNameValue(),
						Tone:    fluent.ToastSuccess,
					})
				})))
			drawer := kit.Drawer(demo, fluent.DrawerTitle(g.loc.sectionNavByID(sectionCatalogPage)),
				fluent.DrawerBody(func(body *wenyi.Element) {
					kit.Text(body, g.loc.formNameValue(), fluent.Body1)
				}),
				fluent.DebugName("gallery.catalog.drawer"))
			g.catalogCheck(drawer.Element())
			overlayDrawer := kit.OverlayDrawer(demo, fluent.DrawerTitle(g.loc.sectionNavByID(sectionCatalogPage)),
				fluent.DebugName("gallery.catalog.overlaydrawer"))
			g.catalogCheck(overlayDrawer.Element())
			g.catalogCheck(kit.ContentDialog(g.view.root, g.loc.sectionNavByID(sectionCatalogPage), g.loc.formNameValue(),
				fluent.ConfirmLabel(g.loc.dialogConfirm()), fluent.CancelLabel(g.loc.dialogCancel()),
				fluent.DebugName("gallery.catalog.dialog")))
			g.catalogCheck(kit.Tooltip(demo, g.loc.formNameValue(), fluent.Anchor(anchor),
				fluent.DebugName("gallery.catalog.tooltip")))

			row3 := g.catalogRow(demo)
			fileView := kit.FileListView(row3,
				fluent.FileListItems([]fluent.FileListItem{
					{Name: g.loc.buttonSave(), Size: "12 KB", Type: g.loc.sectionNavByID(sectionCatalogPage)},
					{Name: g.loc.buttonEdit(), Size: "48 KB", Type: g.loc.sectionNavByID(sectionCatalogPage)},
				}),
				fluent.FileListWidth(300), fluent.FileListHeight(110),
				fluent.DebugName("gallery.catalog.filelist"))
			g.catalogCheck(fileView.Element())
			g.catalogCheck(kit.Term(row3, fluent.Width(220), fluent.Height(90),
				fluent.DebugName("gallery.catalog.term")))
			row4 := g.catalogRow(demo)
			view3d := kit.View3D(row4, fluent.Width(180), fluent.Height(110),
				fluent.DebugName("gallery.catalog.view3d"))
			g.catalogCheck(view3d.Element())
			media := kit.MediaView(row4, fluent.Width(180), fluent.Height(110),
				fluent.DebugName("gallery.catalog.mediaview"))
			g.catalogCheck(media.Element())
		},
	}

	density := tileSpec{
		ID:      "catalog.density",
		Title:   g.loc.T("catalog.density.title", nil),
		Purpose: g.loc.T("catalog.density.purpose", nil),
		Build: func(demo *wenyi.Element, _ float32) {
			kit := g.kit
			g.captionStrong(demo, g.loc.formComfortable())
			comfortRow := g.catalogRow(demo)
			g.catalogCheck(kit.Button(comfortRow, g.loc.buttonSave(), fluent.ButtonPrimary,
				fluent.Width(140), fluent.DebugName("gallery.catalog.comfortable.button")))
			g.catalogCheck(kit.TextBox(comfortRow, g.loc.formNameValue(), fluent.Width(160),
				fluent.DebugName("gallery.catalog.comfortable.textbox")))
			g.catalogCheck(kit.Checkbox(comfortRow, g.loc.formComfortable(), true,
				fluent.DebugName("gallery.catalog.comfortable.checkbox")))
			g.catalogCheck(kit.DataGrid(demo,
				fluent.DataGridColumns(
					fluent.DataGridColumn{Header: g.loc.formNameValue(), Width: 140},
					fluent.DataGridColumn{Header: g.loc.buttonSave(), Width: 100, Align: wenyi.AlignEnd},
				),
				fluent.DataGridRows([]string{g.loc.formComfortable(), g.loc.buttonSave()}),
				fluent.Width(300), fluent.Height(120),
				fluent.DebugName("gallery.catalog.comfortable.grid")))

			compact := fluent.New(
				fluent.WithDensity(fluent.CompactDensity),
				fluent.WithPalette(g.kit.Palette()),
			)
			g.captionStrong(demo, g.loc.formCompact())
			compactRow := g.catalogRow(demo)
			g.catalogCheck(compact.Button(compactRow, g.loc.buttonSave(), fluent.ButtonPrimary,
				fluent.Width(140), fluent.DebugName("gallery.catalog.compact.button")))
			g.catalogCheck(compact.TextBox(compactRow, g.loc.formNameValue(), fluent.Width(160),
				fluent.DebugName("gallery.catalog.compact.textbox")))
			g.catalogCheck(compact.Checkbox(compactRow, g.loc.formCompact(), true,
				fluent.DebugName("gallery.catalog.compact.checkbox")))
			g.catalogCheck(compact.DataGrid(demo,
				fluent.DataGridColumns(
					fluent.DataGridColumn{Header: g.loc.formNameValue(), Width: 140},
					fluent.DataGridColumn{Header: g.loc.buttonSave(), Width: 100, Align: wenyi.AlignEnd},
				),
				fluent.DataGridRows([]string{g.loc.formCompact(), g.loc.buttonSave()}),
				fluent.Width(300), fluent.Height(120),
				fluent.DebugName("gallery.catalog.compact.grid")))
			compactRow2 := g.catalogRow(demo)
			g.catalogCheck(compact.TreeView(compactRow2,
				fluent.TreeViewNodes(
					fluent.TreeNode{ID: "root", Label: g.loc.formCompact(), Icon: fluent.IconFolder, Expanded: true,
						Children: []fluent.TreeNode{{ID: "child", Label: g.loc.buttonSave()}}},
				),
				fluent.Width(240), fluent.Height(100),
				fluent.DebugName("gallery.catalog.compact.tree")))
			g.catalogCheck(compact.ListView(compactRow2, fluent.Items(g.loc.buttonSave(), g.loc.buttonEdit()),
				fluent.Width(220), fluent.Height(96),
				fluent.DebugName("gallery.catalog.compact.listview")))
			g.catalogCheck(compact.CommandBar(demo,
				fluent.CommandBarItems(
					fluent.CommandBarItem{Label: g.loc.buttonSave(), Icon: fluent.IconSave},
					fluent.CommandBarItem{Label: g.loc.buttonEdit(), Icon: fluent.IconEdit},
				),
				fluent.Width(320), fluent.DebugName("gallery.catalog.compact.commandbar")))
			g.catalogCheck(compact.Breadcrumb(demo,
				fluent.BreadcrumbItems(
					fluent.BreadcrumbItem{Label: g.loc.sectionNavByID(sectionOverview), Icon: fluent.IconHome},
					fluent.BreadcrumbItem{Label: g.loc.sectionNavByID(sectionCatalogPage)},
				),
				fluent.Width(320), fluent.DebugName("gallery.catalog.compact.breadcrumb")))
			compactScrollHost := compact.Column(demo, fluent.Width(220))
			g.catalogCheck(compact.ScrollBar(compactScrollHost,
				fluent.ScrollBarHorizontal(true),
				fluent.ScrollBarValue(0.5), fluent.ScrollBarMin(0), fluent.ScrollBarMax(1),
				fluent.DebugName("gallery.catalog.compact.scrollbar")))
			g.caption(demo, g.loc.T("catalog.density.caption", nil))
		},
	}

	g.tileWide(parent, actions)
	g.tileWide(parent, pickers)
	g.tileWide(parent, data)
	g.tileWide(parent, overlays)
	g.tileWide(parent, density)
}
