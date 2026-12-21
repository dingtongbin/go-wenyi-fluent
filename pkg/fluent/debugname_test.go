// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func debugNameSet(tree *dumpTree) map[string]bool {
	out := make(map[string]bool, len(tree.Nodes))
	for _, node := range tree.Nodes {
		if name, _ := node["debug_name"].(string); name != "" {
			out[name] = true
		}
	}
	return out
}

func requireDebugNames(t *testing.T, tree *dumpTree, names ...string) {
	t.Helper()
	got := debugNameSet(tree)
	for _, name := range names {
		if !got[name] {
			t.Errorf("tree is missing debug_name %q", name)
		}
	}
}

func TestFluentComponentsHaveStableDebugNames(t *testing.T) {
	app := newTestApp(t, 1200, 1400)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 1200, 1400)
	root := resetRoot(t, win, kit.Palette().Background2)

	col := kit.Column(root, fluent.Padding(8), fluent.Gap(4))
	roots := map[string]*wenyi.Element{}
	add := func(name string, el *wenyi.Element) *wenyi.Element {
		roots[name] = el
		return el
	}
	add("text", kit.Text(col, "Hello", fluent.Body1))
	add("button", kit.Button(col, "Save", fluent.Icon(fluent.IconAdd)))
	add("iconbutton", kit.IconButton(col, fluent.IconMore))
	add("textbox", kit.TextBox(col, "name", fluent.Invalid()))
	add("textarea", kit.TextArea(col, "notes", fluent.Invalid()))
	add("checkbox", kit.Checkbox(col, "Accept", true, fluent.Indeterminate()))
	add("radio", kit.Radio(col, "One", true, fluent.RadioGroup(1)))
	add("switch", kit.Switch(col, "On", true))
	add("toggle", kit.Toggle(col, "Toggle", false))
	add("slider", kit.Slider(col, 40, fluent.Width(240)))
	add("progressbar", kit.ProgressBar(col, 0.4, fluent.Width(200)))
	add("spinner", kit.Spinner(col, fluent.SpinnerMedium))
	add("badge", kit.Badge(col, "New", fluent.Icon(fluent.IconAdd)))
	add("divider", kit.Divider(col))
	add("inset-divider", kit.Divider(col, fluent.Inset()))
	add("card", kit.Card(col, fluent.Interactive(), fluent.OnClick(func(*wenyi.Element) {})))
	add("surface", kit.Surface(col))
	add("row", kit.Row(col))
	add("column", kit.Column(col))
	add("field", kit.Field(col, "Field", func(slot *wenyi.Element) {
		kit.TextBox(slot, "slot")
	}, fluent.Hint("hint")))
	add("listview", kit.ListView(col, fluent.Items("one", "two"), fluent.Height(72)))
	add("infobar", kit.InfoBar(col, "Title", "Message", fluent.Dismissible(),
		fluent.InfoBarHorizontal(true),
		fluent.InfoBarAction(func(action *wenyi.Element) {
			kit.Button(action, "Action", fluent.DebugName("fluent.infobar.action.button"))
		})))
	add("tabs", kit.Tabs(col, []fluent.TabItem{{
		Label: "One",
		Icon:  fluent.IconAdd,
		Content: func(panel *wenyi.Element) {
			kit.Text(panel, "panel")
		},
	}}, fluent.SelectTab(0), fluent.Closable()))
	add("dialog", kit.ContentDialog(col, "Title", "Message",
		fluent.DialogBody(func(body *wenyi.Element) {
			kit.Text(body, "Body")
		})))
	add("tooltip", kit.Tooltip(col, "Tip"))
	add("filelist", kit.FileListView(col,
		fluent.FileListItems([]fluent.FileListItem{{Name: "readme.txt", Size: "12 B", Type: "Text"}}),
		fluent.FileListHeight(72)).Element())
	add("term", kit.Term(col, fluent.Width(160), fluent.Height(64)))
	add("contextmenu", kit.ContextMenu(col,
		fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "Open"})).Element())
	add("view3d", kit.View3D(col, fluent.Width(160), fluent.Height(120)).Element())
	add("mediaview", kit.MediaView(col, fluent.Width(160), fluent.Height(100)).Element())
	add("icon", kit.Icon(col, fluent.IconAdd))
	add("searchbox", kit.SearchBox(col, "query"))
	add("numberbox", kit.NumberBox(col, 12))
	add("rating", kit.Rating(col, 3))
	add("tag", kit.Tag(col, "Label"))
	add("avatar", kit.Avatar(col, "Ada Lovelace"))
	add("presence", kit.PresenceBadge(col, fluent.PresenceAvailable))
	add("persona", kit.Persona(col, "Ada Lovelace", "Engineering"))
	add("skeleton", kit.Skeleton(col, fluent.SkeletonText))
	add("expander", kit.Expander(col, "Section"))
	add("accordion", kit.Accordion(col, nil))
	add("pagination", kit.Pagination(col, fluent.PageCount(5)))
	add("togglebutton", kit.ToggleButton(col, "Toggle", fluent.Icon(fluent.IconCheckmark)))
	add("menubutton", kit.MenuButton(col, "Menu"))
	add("splitbutton", kit.SplitButton(col, "Split"))
	add("compoundbutton", kit.CompoundButton(col, "Primary", "Secondary"))
	add("hyperlinkbutton", kit.HyperlinkButton(col, "Link"))
	add("dropdown", kit.Dropdown(col, fluent.DropdownItems(
		fluent.DropdownItem{Label: "One"},
		fluent.DropdownItem{Label: "Two"},
	)))
	add("combobox", kit.Combobox(col, fluent.ComboboxItems(
		fluent.ComboboxItem{Label: "One"},
		fluent.ComboboxItem{Label: "Two"},
	)))
	add("calendar", kit.Calendar(col))
	add("datepicker", kit.DatePicker(col))
	add("timepicker", kit.TimePicker(col))
	add("colorpicker", kit.ColorPicker(col))
	add("tagpicker", kit.TagPicker(col, fluent.PickerTokens(fluent.PickerToken{Label: "One"})))
	add("peoplepicker", kit.PeoplePicker(col, fluent.PickerTokens(fluent.PickerToken{Label: "Ada Lovelace"})))
	add("menu", kit.Menu(col, fluent.MenuItems(fluent.MenuItem{Label: "Open"})).Element())
	add("menubar", kit.MenuBar(col, fluent.MenuBarItems(fluent.MenuBarItem{
		Label: "&File",
		Items: []fluent.MenuItem{{Label: "Open"}},
	})))
	add("commandbar", kit.CommandBar(col, fluent.CommandBarItems(
		fluent.CommandBarItem{Label: "Save", Icon: fluent.IconSave},
		fluent.CommandBarItem{Label: "More", Secondary: true},
	)))
	add("popover", kit.Popover(col, fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Text(content, "Popover")
	})).Element())
	add("flyout", kit.Flyout(col, fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Text(content, "Flyout")
	})).Element())
	add("notificationmanager", kit.NotificationManager(col).Element())
	add("toast", kit.Toast(col).Element())
	add("drawer", kit.Drawer(col, fluent.DrawerTitle("Drawer")).Element())
	add("overlaydrawer", kit.OverlayDrawer(col, fluent.DrawerTitle("Overlay")).Element())
	add("navigationview", kit.NavigationView(col,
		fluent.NavigationViewItems(
			fluent.NavigationViewItem{Label: "Home", Icon: fluent.IconHome},
			fluent.NavigationViewItem{Label: "Settings", Icon: fluent.IconSettings},
		),
		fluent.NavigationViewTitle("Navigation"),
	))
	add("breadcrumb", kit.Breadcrumb(col,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "Home", Icon: fluent.IconHome},
			fluent.BreadcrumbItem{Label: "Documents"},
			fluent.BreadcrumbItem{Label: "Report"},
		),
	))
	add("teachingtip", kit.TeachingTip(col,
		fluent.TeachingTipTitle("Teaching tip"),
		fluent.TeachingTipBody("Guidance"),
		fluent.TeachingTipIcon(fluent.IconInfo),
		fluent.TeachingTipPrimaryAction("Got it", nil),
	).Element())
	add("coachmark", kit.Coachmark(col,
		fluent.TeachingTipTitle("Coachmark"),
		fluent.TeachingTipStep(0, 2),
	).Element())
	add("treeview", kit.TreeView(col,
		fluent.TreeViewNodes(
			fluent.TreeNode{ID: "root", Label: "Root", Icon: fluent.IconFolder, Expanded: true, Children: []fluent.TreeNode{
				{ID: "child", Label: "Child", Badge: "3"},
			}},
		),
		fluent.Height(140),
	))
	add("datagrid", kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 160, Sortable: true, Filterable: true, Editable: true, Resizable: true, Reorderable: true, Pinned: fluent.DataGridPinLeft},
			fluent.DataGridColumn{ID: "size", Header: "Size", Width: 80, Align: wenyi.AlignEnd, Sortable: true},
		),
		fluent.DataGridRows([]string{"alpha.txt", "12 KB"}, []string{"beta.txt", "48 KB"}),
		fluent.Height(120),
	))
	add("scrollarea", kit.ScrollArea(col, fluent.ScrollAreaWidth(160), fluent.ScrollAreaHeight(72),
		fluent.ScrollAreaContent(func(content *wenyi.Element) {
			kit.Text(content, "scroll content")
		})))
	add("scrollbar", kit.ScrollBar(col, fluent.ScrollBarHorizontal(true)))

	wantRoots := map[string]string{
		"text":                "fluent.text",
		"button":              "fluent.button",
		"iconbutton":          "fluent.iconbutton",
		"textbox":             "fluent.textbox",
		"textarea":            "fluent.textarea",
		"checkbox":            "fluent.checkbox",
		"radio":               "fluent.radio",
		"switch":              "fluent.switch",
		"toggle":              "fluent.toggle",
		"slider":              "fluent.slider",
		"progressbar":         "fluent.progressbar",
		"spinner":             "fluent.spinner",
		"badge":               "fluent.badge",
		"divider":             "fluent.divider",
		"inset-divider":       "fluent.divider",
		"card":                "fluent.card",
		"surface":             "fluent.surface",
		"row":                 "fluent.row",
		"column":              "fluent.column",
		"field":               "fluent.field",
		"listview":            "fluent.listview",
		"infobar":             "fluent.infobar",
		"tabs":                "fluent.tabs",
		"dialog":              "fluent.dialog",
		"tooltip":             "fluent.tooltip",
		"filelist":            "fluent.filelist",
		"term":                "fluent.term",
		"contextmenu":         "fluent.contextmenu",
		"view3d":              "fluent.view3d",
		"mediaview":           "fluent.mediaview",
		"icon":                "fluent.icon",
		"searchbox":           "fluent.searchbox",
		"numberbox":           "fluent.numberbox",
		"rating":              "fluent.rating",
		"tag":                 "fluent.tag",
		"avatar":              "fluent.avatar",
		"presence":            "fluent.presence",
		"persona":             "fluent.persona",
		"skeleton":            "fluent.skeleton",
		"expander":            "fluent.expander",
		"accordion":           "fluent.accordion",
		"pagination":          "fluent.pagination",
		"togglebutton":        "fluent.togglebutton",
		"menubutton":          "fluent.menubutton",
		"splitbutton":         "fluent.splitbutton",
		"compoundbutton":      "fluent.compoundbutton",
		"hyperlinkbutton":     "fluent.hyperlinkbutton",
		"dropdown":            "fluent.dropdown",
		"combobox":            "fluent.combobox",
		"calendar":            "fluent.calendar",
		"datepicker":          "fluent.datepicker",
		"timepicker":          "fluent.timepicker",
		"colorpicker":         "fluent.colorpicker",
		"tagpicker":           "fluent.tagpicker",
		"peoplepicker":        "fluent.peoplepicker",
		"menu":                "fluent.menu",
		"menubar":             "fluent.menubar",
		"commandbar":          "fluent.commandbar",
		"popover":             "fluent.popover",
		"flyout":              "fluent.flyout",
		"notificationmanager": "fluent.notificationmanager",
		"toast":               "fluent.toast",
		"drawer":              "fluent.drawer",
		"overlaydrawer":       "fluent.overlaydrawer",
		"navigationview":      "fluent.navigationview",
		"breadcrumb":          "fluent.breadcrumb",
		"teachingtip":         "fluent.teachingtip",
		"coachmark":           "fluent.coachmark",
		"treeview":            "fluent.treeview",
		"datagrid":            "fluent.datagrid",
		"scrollarea":          "fluent.scrollarea",
		"scrollbar":           "fluent.scrollbar",
	}
	for key, el := range roots {
		if el == nil || !el.Valid() {
			t.Fatalf("%s root element is invalid", key)
		}
		if got := el.DebugName(); got != wantRoots[key] {
			t.Errorf("%s root DebugName() = %q, want %q", key, got, wantRoots[key])
		}
	}

	commit(t, win)
	tree := readTree(t, win)
	requireDebugNames(t, tree,
		"fluent.text",
		"fluent.button", "fluent.button.content", "fluent.button.icon", "fluent.button.label",
		"fluent.button.focusring.outer", "fluent.button.focusring.inner",
		"fluent.iconbutton", "fluent.iconbutton.focusring.outer",
		"fluent.textbox", "fluent.textbox.underline", "fluent.textbox.invalid-icon",
		"fluent.textarea", "fluent.textarea.underline", "fluent.textarea.invalid-icon",
		"fluent.checkbox", "fluent.checkbox.overlay", "fluent.checkbox.focusring.outer",
		"fluent.radio", "fluent.radio.overlay", "fluent.radio.focusring.inner",
		"fluent.switch", "fluent.switch.overlay", "fluent.switch.focusring.outer",
		"fluent.toggle", "fluent.toggle.overlay",
		"fluent.slider", "fluent.slider.overlay", "fluent.slider.focusring.outer",
		"fluent.progressbar", "fluent.progressbar.bleed", "fluent.progressbar.track",
		"fluent.progressbar.fill",
		"fluent.spinner", "fluent.spinner.overlay",
		"fluent.badge", "fluent.badge.content", "fluent.badge.icon", "fluent.badge.label",
		"fluent.divider", "fluent.divider.host",
		"fluent.card", "fluent.card.focusring.outer",
		"fluent.surface",
		"fluent.row", "fluent.column",
		"fluent.field", "fluent.field.label", "fluent.field.slot", "fluent.field.message",
		"fluent.listview",
		"fluent.infobar", "fluent.infobar.texts", "fluent.infobar.title", "fluent.infobar.message",
		"fluent.infobar.action", "fluent.infobar.action.button",
		"fluent.infobar.dismiss", "fluent.infobar.dismiss.button",
		"fluent.tabs", "fluent.tabs.strip", "fluent.tabs.tab[0]", "fluent.tabs.tab[0].header",
		"fluent.tabs.tab[0].button", "fluent.tabs.tab[0].close", "fluent.tabs.tab[0].close.content",
		"fluent.tabs.tab[0].close.icon", "fluent.tabs.tab[0].content", "fluent.tabs.tab[0].icon",
		"fluent.tabs.tab[0].label", "fluent.tabs.tab[0].underline", "fluent.tabs.panel[0]",
		"fluent.tabs.overflow", "fluent.tabs.overflow.content", "fluent.tabs.overflow.icon",
		"fluent.tabs.overflow-menu",
		"fluent.dialog", "fluent.dialog.scrim", "fluent.dialog.content", "fluent.dialog.title",
		"fluent.dialog.message", "fluent.dialog.body", "fluent.dialog.actions",
		"fluent.dialog.confirm", "fluent.dialog.cancel",
		"fluent.tooltip",
		"fluent.filelist", "fluent.filelist.canvas",
		"fluent.term",
		"fluent.contextmenu",
		"fluent.view3d",
		"fluent.mediaview",
		"fluent.togglebutton", "fluent.togglebutton.content", "fluent.togglebutton.icon",
		"fluent.togglebutton.label", "fluent.togglebutton.focusring.outer",
		"fluent.menubutton", "fluent.menubutton.content", "fluent.menubutton.label",
		"fluent.menubutton.chevron", "fluent.menubutton.menu",
		"fluent.splitbutton", "fluent.splitbutton.action", "fluent.splitbutton.action.label",
		"fluent.splitbutton.chevron", "fluent.splitbutton.chevron.icon", "fluent.splitbutton.menu",
		"fluent.compoundbutton", "fluent.compoundbutton.content", "fluent.compoundbutton.label",
		"fluent.compoundbutton.secondary", "fluent.compoundbutton.focusring.inner",
		"fluent.hyperlinkbutton", "fluent.hyperlinkbutton.label", "fluent.hyperlinkbutton.focusring.outer",
		"fluent.dropdown", "fluent.dropdown.content", "fluent.dropdown.label",
		"fluent.dropdown.chevron", "fluent.dropdown.focusring.outer",
		"fluent.combobox", "fluent.combobox.underline", "fluent.combobox.chevron",
		"fluent.calendar", "fluent.calendar.header", "fluent.calendar.header.label",
		"fluent.calendar.weekdays", "fluent.calendar.grid", "fluent.calendar.day[0]",
		"fluent.datepicker", "fluent.datepicker.underline", "fluent.datepicker.calendar-icon",
		"fluent.datepicker.clear",
		"fluent.timepicker", "fluent.timepicker.underline", "fluent.timepicker.clock-icon",
		"fluent.timepicker.clear",
		"fluent.colorpicker", "fluent.colorpicker.underline", "fluent.colorpicker.swatch",
		"fluent.colorpicker.chevron",
		"fluent.tagpicker", "fluent.tagpicker.chips", "fluent.tagpicker.token[0]",
		"fluent.tagpicker.token[0].label", "fluent.tagpicker.token[0].remove",
		"fluent.tagpicker.input", "fluent.tagpicker.underline",
		"fluent.peoplepicker", "fluent.peoplepicker.chips", "fluent.peoplepicker.token[0]",
		"fluent.peoplepicker.token[0].avatar", "fluent.peoplepicker.token[0].label",
		"fluent.peoplepicker.input",
		"fluent.menu",
		"fluent.menubar", "fluent.menubar.item[0]", "fluent.menubar.menu[0]",
		"fluent.commandbar", "fluent.commandbar.item[0]", "fluent.commandbar.item[0].content",
		"fluent.commandbar.item[0].icon", "fluent.commandbar.item[0].label",
		"fluent.commandbar.overflow", "fluent.commandbar.overflow.icon",
		"fluent.popover", "fluent.popover.surface", "fluent.popover.content", "fluent.popover.scrim",
		"fluent.flyout", "fluent.flyout.surface", "fluent.flyout.content",
		"fluent.notificationmanager", "fluent.toast",
		"fluent.drawer", "fluent.drawer.panel", "fluent.drawer.scrim", "fluent.drawer.header",
		"fluent.drawer.header.content", "fluent.drawer.header.title", "fluent.drawer.close",
		"fluent.drawer.body", "fluent.drawer.body.content",
		"fluent.overlaydrawer", "fluent.overlaydrawer.panel", "fluent.overlaydrawer.scrim",
		"fluent.overlaydrawer.header", "fluent.overlaydrawer.body",
		"fluent.navigationview", "fluent.navigationview.pane", "fluent.navigationview.pane.header",
		"fluent.navigationview.pane.toggle", "fluent.navigationview.pane.title",
		"fluent.navigationview.pane.scroll", "fluent.navigationview.pane.items",
		"fluent.navigationview.item[0]", "fluent.navigationview.item[0].icon",
		"fluent.navigationview.item[0].label", "fluent.navigationview.item[0].indicator",
		"fluent.navigationview.content",
		"fluent.breadcrumb", "fluent.breadcrumb.trail", "fluent.breadcrumb.item[0]",
		"fluent.breadcrumb.item[0].icon", "fluent.breadcrumb.item[0].label",
		"fluent.breadcrumb.separator[1]", "fluent.breadcrumb.item[2]",
		"fluent.breadcrumb.overflow",
		"fluent.teachingtip", "fluent.teachingtip.surface", "fluent.teachingtip.header",
		"fluent.teachingtip.icon", "fluent.teachingtip.title", "fluent.teachingtip.close",
		"fluent.teachingtip.body", "fluent.teachingtip.actions", "fluent.teachingtip.primary",
		"fluent.teachingtip.arrow",
		"fluent.coachmark", "fluent.coachmark.surface", "fluent.coachmark.title",
		"fluent.coachmark.step", "fluent.coachmark.body",
		"fluent.treeview", "fluent.treeview.scroll", "fluent.treeview.content",
		"fluent.treeview.spacer.top", "fluent.treeview.rows", "fluent.treeview.spacer.bottom",
		"fluent.treeview.row[0]", "fluent.treeview.row[0].content", "fluent.treeview.row[0].chevron",
		"fluent.treeview.row[0].icon", "fluent.treeview.row[0].label",
		"fluent.treeview.row[1]", "fluent.treeview.row[1].badge", "fluent.treeview.row[1].badge.text",
		"fluent.datagrid", "fluent.datagrid.header", "fluent.datagrid.header.cell[0]",
		"fluent.datagrid.header.cell[0].label", "fluent.datagrid.header.cell[0].sort",
		"fluent.datagrid.header.cell[0].filter", "fluent.datagrid.header.cell[0].filter.button",
		"fluent.datagrid.filter[0]", "fluent.datagrid.filter[0].surface",
		"fluent.datagrid.filter[0].content", "fluent.datagrid.filter[0].input",
		"fluent.datagrid.filter[0].clear", "fluent.datagrid.scroll", "fluent.datagrid.hscroll", "fluent.datagrid.content",
		"fluent.datagrid.spacer.top", "fluent.datagrid.rows", "fluent.datagrid.spacer.bottom",
		"fluent.datagrid.row[0]", "fluent.datagrid.row[0].cell[0]",
		"fluent.datagrid.row[0].cell[0].label", "fluent.datagrid.empty", "fluent.datagrid.loading",
		"fluent.scrollarea", "fluent.scrollbar",
	)

	// The same tree committed again keeps identical debug names.
	commit(t, win)
	requireDebugNames(t, readTree(t, win), "fluent.button", "fluent.tabs.tab[0]", "fluent.filelist.canvas")
}

func TestFluentDebugNameOptionOverridesRootAndScopesChildren(t *testing.T) {
	app := newTestApp(t, 1000, 900)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 1000, 900)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.DebugName("settings.root"), fluent.Padding(8), fluent.Gap(4))

	save := kit.Button(col, "Save", fluent.Icon(fluent.IconAdd), fluent.DebugName("settings.save"))
	name := kit.TextBox(col, "Ada", fluent.Invalid(), fluent.DebugName("form.name"))
	accept := kit.Checkbox(col, "Accept", true, fluent.DebugName("form.accept"))
	card := kit.Card(col, fluent.Interactive(), fluent.DebugName("settings.card"))
	tabs := kit.Tabs(col, []fluent.TabItem{{
		Label: "One",
		Icon:  fluent.IconAdd,
		Content: func(panel *wenyi.Element) {
			kit.Text(panel, "panel", fluent.DebugName("main.tabs.body"))
		},
	}}, fluent.DebugName("main.tabs"))
	dialog := kit.ContentDialog(col, "Title", "Message", fluent.DebugName("confirm.dialog"))
	file := kit.FileListView(col,
		fluent.FileListItems([]fluent.FileListItem{{Name: "a.txt", Size: "1 B", Type: "Text"}}),
		fluent.FileListHeight(64),
		fluent.DebugName("archive.list"))
	console := kit.Term(col, fluent.Width(160), fluent.Height(64), fluent.DebugName("console.output"))
	menu := kit.ContextMenu(col, fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "Open"}), fluent.DebugName("archive.menu"))
	scene := kit.View3D(col, fluent.Width(120), fluent.Height(90), fluent.DebugName("scene.view")).Element()
	player := kit.MediaView(col, fluent.Width(120), fluent.Height(90), fluent.DebugName("media.player")).Element()

	checks := map[string]*wenyi.Element{
		"settings.root":  col,
		"settings.save":  save,
		"form.name":      name,
		"form.accept":    accept,
		"settings.card":  card,
		"main.tabs":      tabs,
		"confirm.dialog": dialog,
		"archive.list":   file.Element(),
		"console.output": console,
		"archive.menu":   menu.Element(),
		"scene.view":     scene,
		"media.player":   player,
	}
	for name, el := range checks {
		if got := el.DebugName(); got != name {
			t.Errorf("root DebugName() = %q, want %q", got, name)
		}
	}

	commit(t, win)
	tree := readTree(t, win)
	requireDebugNames(t, tree,
		"settings.root",
		"settings.save", "settings.save.label", "settings.save.icon", "settings.save.focusring.outer",
		"form.name", "form.name.underline", "form.name.invalid-icon",
		"form.accept", "form.accept.overlay", "form.accept.focusring.inner",
		"settings.card", "settings.card.focusring.outer",
		"main.tabs", "main.tabs.tab[0]", "main.tabs.tab[0].label", "main.tabs.tab[0].underline",
		"main.tabs.body",
		"confirm.dialog", "confirm.dialog.scrim", "confirm.dialog.confirm", "confirm.dialog.cancel",
		"archive.list", "archive.list.canvas",
		"console.output",
		"archive.menu",
		"scene.view", "media.player",
	)
	// The explicit name replaces the default root name for the named button.
	saveNode := tree.findNodes(func(n map[string]any) bool {
		return n["debug_name"] == "settings.save"
	})
	if len(saveNode) != 1 {
		t.Fatalf("tree has %d settings.save nodes, want 1", len(saveNode))
	}
	// Toggle gets its own default component name while Switch keeps its own.
	if got := kit.Toggle(col, "Legacy", false).DebugName(); got != "fluent.toggle" {
		t.Errorf("Toggle default DebugName() = %q, want fluent.toggle", got)
	}
	// Derived kits keep the default namespace-prefixed debug names.
	acme := fluent.New(fluent.WithNamespace("acme"))
	acmeText := acme.Text(col, "namespace")
	if got := acmeText.DebugName(); got != "acme.text" {
		t.Errorf("custom namespace default DebugName() = %q, want acme.text", got)
	}
	acmeTerm := acme.Term(col, fluent.Width(160), fluent.Height(64))
	if got := acmeTerm.DebugName(); got != "acme.term" {
		t.Errorf("custom namespace Term DebugName() = %q, want acme.term", got)
	}
	acmeMenu := acme.ContextMenu(col)
	if got := acmeMenu.Element().DebugName(); got != "acme.contextmenu" {
		t.Errorf("custom namespace ContextMenu DebugName() = %q, want acme.contextmenu", got)
	}
}

func TestFluentDebugNameRegistryAndRuntime(t *testing.T) {
	app := newTestApp(t, 900, 700)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 900, 700)
	root := resetRoot(t, win, kit.Palette().Background2)

	regButton, err := app.CreateComponent("fluent.button", root, fluent.ButtonProps{
		Label: "Registry", Icon: fluent.IconAdd,
	})
	if err != nil {
		t.Fatalf("registry button: %v", err)
	}
	if got := regButton.DebugName(); got != "fluent.button" {
		t.Errorf("registry button DebugName() = %q, want fluent.button", got)
	}
	namedButton, err := app.CreateComponent("fluent.button", root, fluent.ButtonProps{
		Label: "Named", Icon: fluent.IconAdd, DebugName: "registry.named",
	})
	if err != nil {
		t.Fatalf("named registry button: %v", err)
	}
	if got := namedButton.DebugName(); got != "registry.named" {
		t.Errorf("named registry button DebugName() = %q, want registry.named", got)
	}
	regToggle, err := app.CreateComponent("fluent.toggle", root, fluent.SwitchProps{Label: "Toggle"})
	if err != nil {
		t.Fatalf("registry toggle: %v", err)
	}
	if got := regToggle.DebugName(); got != "fluent.toggle" {
		t.Errorf("registry toggle DebugName() = %q, want fluent.toggle", got)
	}
	regRow, err := app.CreateComponent("fluent.row", root, fluent.StackProps{Gap: 4})
	if err != nil {
		t.Fatalf("registry row: %v", err)
	}
	if got := regRow.DebugName(); got != "fluent.row" {
		t.Errorf("registry row DebugName() = %q, want fluent.row", got)
	}
	regColumn, err := app.CreateComponent("fluent.column", root, fluent.StackProps{Gap: 4})
	if err != nil {
		t.Fatalf("registry column: %v", err)
	}
	if got := regColumn.DebugName(); got != "fluent.column" {
		t.Errorf("registry column DebugName() = %q, want fluent.column", got)
	}
	commit(t, win)
	requireDebugNames(t, readTree(t, win),
		"fluent.button", "fluent.button.label", "fluent.button.icon",
		"registry.named", "registry.named.icon",
		"fluent.toggle", "fluent.row", "fluent.column",
	)

	// Runtime typed constructors accept the same DebugName option and encode it
	// through RuntimePropDebugName for all 23 definitions.
	_, _, rtWin, _, rc := newRuntimeKitApp(t)
	rtRoot := rtWin.Root()
	record := func(component fluent.RuntimeComponent, inst wenyi.ComponentInstance, err error, want string) {
		t.Helper()
		if err != nil {
			t.Fatalf("runtime %s: %v", component, err)
		}
		el, ok := rc.Root(inst)
		if !ok || el == nil {
			t.Fatalf("runtime %s root missing", component)
		}
		if got := el.DebugName(); got != want {
			t.Errorf("runtime %s root DebugName() = %q, want %q", component, got, want)
		}
	}
	inst, err := rc.Text(rtRoot, 1, "Runtime text", fluent.DebugName("rt.text"))
	record(fluent.RuntimeText, inst, err, "rt.text")
	inst, err = rc.Button(rtRoot, 2, "Runtime button", fluent.Icon(fluent.IconAdd), fluent.DebugName("rt.button"))
	record(fluent.RuntimeButton, inst, err, "rt.button")
	inst, err = rc.IconButton(rtRoot, 3, fluent.IconMore, fluent.DebugName("rt.iconbutton"))
	record(fluent.RuntimeIconButton, inst, err, "rt.iconbutton")
	inst, err = rc.TextBox(rtRoot, 4, "value", fluent.DebugName("rt.textbox"))
	record(fluent.RuntimeTextBox, inst, err, "rt.textbox")
	inst, err = rc.TextArea(rtRoot, 5, "value", fluent.DebugName("rt.textarea"))
	record(fluent.RuntimeTextArea, inst, err, "rt.textarea")
	inst, err = rc.Checkbox(rtRoot, 6, "check", true, fluent.DebugName("rt.checkbox"))
	record(fluent.RuntimeCheckbox, inst, err, "rt.checkbox")
	inst, err = rc.Radio(rtRoot, 7, "radio", false, fluent.DebugName("rt.radio"))
	record(fluent.RuntimeRadio, inst, err, "rt.radio")
	inst, err = rc.Switch(rtRoot, 8, "switch", false, fluent.DebugName("rt.switch"))
	record(fluent.RuntimeSwitch, inst, err, "rt.switch")
	inst, err = rc.Toggle(rtRoot, 9, "toggle", false, fluent.DebugName("rt.toggle"))
	record(fluent.RuntimeToggle, inst, err, "rt.toggle")
	inst, err = rc.Slider(rtRoot, 10, 40, fluent.DebugName("rt.slider"))
	record(fluent.RuntimeSlider, inst, err, "rt.slider")
	inst, err = rc.ProgressBar(rtRoot, 11, 0.4, fluent.DebugName("rt.progressbar"))
	record(fluent.RuntimeProgressBar, inst, err, "rt.progressbar")
	inst, err = rc.Spinner(rtRoot, 12, fluent.DebugName("rt.spinner"))
	record(fluent.RuntimeSpinner, inst, err, "rt.spinner")
	inst, err = rc.Badge(rtRoot, 13, "New", fluent.Icon(fluent.IconAdd), fluent.DebugName("rt.badge"))
	record(fluent.RuntimeBadge, inst, err, "rt.badge")
	inst, err = rc.Divider(rtRoot, 14, fluent.DebugName("rt.divider"))
	record(fluent.RuntimeDivider, inst, err, "rt.divider")
	inst, err = rc.Card(rtRoot, 15, fluent.DebugName("rt.card"))
	record(fluent.RuntimeCard, inst, err, "rt.card")
	inst, err = rc.Surface(rtRoot, 16, fluent.DebugName("rt.surface"))
	record(fluent.RuntimeSurface, inst, err, "rt.surface")
	inst, err = rc.Row(rtRoot, 17, fluent.DebugName("rt.row"))
	record(fluent.RuntimeRow, inst, err, "rt.row")
	inst, err = rc.Column(rtRoot, 18, fluent.DebugName("rt.column"))
	record(fluent.RuntimeColumn, inst, err, "rt.column")
	inst, err = rc.Field(rtRoot, 19, "Field", func(slot *wenyi.Element) {
		_, _ = rc.Text(slot, 190, "field child", fluent.DebugName("rt.field.child"))
	}, fluent.DebugName("rt.field"))
	record(fluent.RuntimeField, inst, err, "rt.field")
	inst, err = rc.InfoBar(rtRoot, 20, "Title", "Message", fluent.DebugName("rt.infobar"))
	record(fluent.RuntimeInfoBar, inst, err, "rt.infobar")
	inst, err = rc.Tabs(rtRoot, 21, nil, fluent.DebugName("rt.tabs"))
	record(fluent.RuntimeTabs, inst, err, "rt.tabs")
	inst, err = rc.Dialog(rtRoot, 22, "Title", "Message", fluent.DebugName("rt.dialog"))
	record(fluent.RuntimeDialog, inst, err, "rt.dialog")
	inst, err = rc.Tooltip(rtRoot, 23, "Tip", fluent.DebugName("rt.tooltip"))
	record(fluent.RuntimeTooltip, inst, err, "rt.tooltip")

	commit(t, rtWin)
	rtTree := readTree(t, rtWin)
	requireDebugNames(t, rtTree,
		"rt.text", "rt.button", "rt.button.label", "rt.button.icon",
		"rt.iconbutton", "rt.textbox", "rt.textarea", "rt.checkbox", "rt.radio",
		"rt.switch", "rt.toggle", "rt.slider", "rt.progressbar", "rt.spinner",
		"rt.badge", "rt.divider", "rt.card", "rt.surface", "rt.row", "rt.column",
		"rt.field", "rt.field.child", "rt.infobar", "rt.tabs", "rt.dialog", "rt.tooltip",
	)
}
