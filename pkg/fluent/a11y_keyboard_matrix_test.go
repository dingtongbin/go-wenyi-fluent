// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// This file is the executable contract for docs/a11y-keyboard-matrix.md. Each
// assertion names the component, the interaction, the expected contract and
// the actual observed accessibility/keyboard state so matrix failures are
// directly actionable.

func matrixRoleName(role wenyi.A11yRole) string {
	switch role {
	case wenyi.A11yRoleNone:
		return "None"
	case wenyi.A11yRoleGeneric:
		return "Generic"
	case wenyi.A11yRoleButton:
		return "Button"
	case wenyi.A11yRoleCheckbox:
		return "Checkbox"
	case wenyi.A11yRoleRadio:
		return "Radio"
	case wenyi.A11yRoleSwitch:
		return "Switch"
	case wenyi.A11yRoleSlider:
		return "Slider"
	case wenyi.A11yRoleTextInput:
		return "TextInput"
	case wenyi.A11yRoleLabel:
		return "Label"
	case wenyi.A11yRoleImage:
		return "Image"
	case wenyi.A11yRoleList:
		return "List"
	case wenyi.A11yRoleListItem:
		return "ListItem"
	case wenyi.A11yRoleDialog:
		return "Dialog"
	case wenyi.A11yRoleProgress:
		return "Progress"
	case wenyi.A11yRoleGroup:
		return "Group"
	case wenyi.A11yRoleTooltip:
		return "Tooltip"
	case wenyi.A11yRoleStatus:
		return "Status"
	case wenyi.A11yRoleAlert:
		return "Alert"
	case wenyi.A11yRoleMenu:
		return "Menu"
	case wenyi.A11yRoleMenuItem:
		return "MenuItem"
	default:
		return fmt.Sprintf("Role(%d)", int32(role))
	}
}

func matrixFlagNames(flags uint32) string {
	names := make([]string, 0, 7)
	if flags&wenyi.A11yFlagDisabled != 0 {
		names = append(names, "Disabled")
	}
	if flags&wenyi.A11yFlagChecked != 0 {
		names = append(names, "Checked")
	}
	if flags&wenyi.A11yFlagSelected != 0 {
		names = append(names, "Selected")
	}
	if flags&wenyi.A11yFlagExpanded != 0 {
		names = append(names, "Expanded")
	}
	if flags&wenyi.A11yFlagFocusable != 0 {
		names = append(names, "Focusable")
	}
	if flags&wenyi.A11yFlagHidden != 0 {
		names = append(names, "Hidden")
	}
	if flags&wenyi.A11yFlagSecure != 0 {
		names = append(names, "Secure")
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, "|")
}

func matrixInfo(t *testing.T, component, interaction string, el *wenyi.Element) wenyi.A11yInfo {
	t.Helper()
	if el == nil || !el.Valid() {
		t.Fatalf("[%s] %s: expected valid element, actual invalid/nil", component, interaction)
	}
	info, err := el.A11y()
	if err != nil {
		t.Fatalf("[%s] %s: expected readable a11y info, actual error %v", component, interaction, err)
	}
	return info
}

func matrixRole(t *testing.T, component, interaction string, el *wenyi.Element, role wenyi.A11yRole) wenyi.A11yInfo {
	t.Helper()
	info := matrixInfo(t, component, interaction, el)
	if info.Role != role {
		t.Errorf("[%s] %s: expected role %s, actual %s (info=%+v)",
			component, interaction, matrixRoleName(role), matrixRoleName(info.Role), info)
	}
	return info
}

func matrixName(t *testing.T, component, interaction string, el *wenyi.Element, want string) wenyi.A11yInfo {
	t.Helper()
	info := matrixInfo(t, component, interaction, el)
	if info.Name != want {
		t.Errorf("[%s] %s: expected accessible name %q, actual %q (info=%+v)",
			component, interaction, want, info.Name, info)
	}
	return info
}

func matrixNameContains(t *testing.T, component, interaction string, el *wenyi.Element, want string) wenyi.A11yInfo {
	t.Helper()
	info := matrixInfo(t, component, interaction, el)
	if !strings.Contains(info.Name, want) {
		t.Errorf("[%s] %s: expected accessible name containing %q, actual %q (info=%+v)",
			component, interaction, want, info.Name, info)
	}
	return info
}

func matrixDescription(t *testing.T, component, interaction string, el *wenyi.Element, want string) {
	t.Helper()
	info := matrixInfo(t, component, interaction, el)
	if info.Description != want {
		t.Errorf("[%s] %s: expected description %q, actual %q (info=%+v)",
			component, interaction, want, info.Description, info)
	}
}

func matrixFlags(t *testing.T, component, interaction string, el *wenyi.Element, wantSet, wantClear uint32) wenyi.A11yInfo {
	t.Helper()
	info := matrixInfo(t, component, interaction, el)
	if info.Flags&wantSet != wantSet {
		t.Errorf("[%s] %s: expected flags include %s, actual flags %s (info=%+v)",
			component, interaction, matrixFlagNames(wantSet), matrixFlagNames(info.Flags), info)
	}
	if info.Flags&wantClear != 0 {
		t.Errorf("[%s] %s: expected flags exclude %s, actual flags %s (info=%+v)",
			component, interaction, matrixFlagNames(wantClear), matrixFlagNames(info.Flags), info)
	}
	return info
}

func matrixValue(t *testing.T, component, interaction string, el *wenyi.Element, want float32) {
	t.Helper()
	info := matrixInfo(t, component, interaction, el)
	if info.ValueNow != want {
		t.Errorf("[%s] %s: expected ValueNow %v, actual %v (info=%+v)",
			component, interaction, want, info.ValueNow, info)
	}
}

func matrixFocus(t *testing.T, component string, win *wenyi.Window, el *wenyi.Element) {
	t.Helper()
	if el == nil || !el.Valid() {
		t.Fatalf("[%s] focus: expected valid focus target, actual invalid/nil", component)
	}
	if err := el.Focus(); err != nil {
		t.Fatalf("[%s] focus: expected Focus success, actual error %v", component, err)
	}
	commit(t, win)
	if !el.Focused() {
		t.Fatalf("[%s] focus: expected element focused=true, actual false", component)
	}
}

func matrixKey(t *testing.T, component, interaction string, win *wenyi.Window, key int32, modifiers uint32) {
	t.Helper()
	if err := win.InjectKey(wenyi.KeyDown, key, modifiers); err != nil {
		t.Fatalf("[%s] %s: expected key injection success, actual error %v", component, interaction, err)
	}
	commit(t, win)
}

func matrixExpectFocused(t *testing.T, component, interaction string, got *wenyi.Element, gotDesc string) {
	t.Helper()
	if got == nil || !got.Valid() || !got.Focused() {
		t.Errorf("[%s] %s: expected %s focused, actual not focused", component, interaction, gotDesc)
	}
}

func newMatrixEnv(t *testing.T, width, height int) (*fluent.Kit, *wenyi.Window, *wenyi.Element, *wenyi.Element) {
	t.Helper()
	app := newTestApp(t, width, height)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("matrix app.Use: %v", err)
	}
	win := newTestWindow(t, app, width, height)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	return kit, win, root, col
}

func TestA11yKeyboardMatrixPrimitives(t *testing.T) {
	t.Run("buttons and links", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 720, 480)
		var clicks int
		btn := kit.Button(col, "Save", fluent.OnClick(func(*wenyi.Element) { clicks++ }), fluent.DebugName("mx.button"))
		disabled := kit.Button(col, "Disabled", fluent.Disabled(), fluent.DebugName("mx.button.disabled"))
		iconBtn := kit.IconButton(col, fluent.IconAdd, fluent.ButtonSubtle, fluent.DebugName("mx.iconbutton"))
		toggleBtn := kit.ToggleButton(col, "Bold", fluent.DebugName("mx.togglebutton"))
		compound := kit.CompoundButton(col, "Save changes", "Keeps a backup", fluent.DebugName("mx.compound"))
		link := kit.HyperlinkButton(col, "Learn more", fluent.DebugName("mx.link"))
		commit(t, win)
		matrixRole(t, "Button", "rest", btn, wenyi.A11yRoleButton)
		matrixName(t, "Button", "rest", btn, "Save")
		matrixFlags(t, "Button", "rest", btn, wenyi.A11yFlagFocusable, 0)
		matrixFlags(t, "Button", "disabled", disabled, 0, 0)
		if disabled.Enabled() {
			t.Errorf("[Button] disabled: expected Enabled=false, actual true")
		}
		matrixRole(t, "IconButton", "rest", iconBtn, wenyi.A11yRoleButton)
		matrixFlags(t, "IconButton", "rest", iconBtn, wenyi.A11yFlagFocusable, 0)
		matrixFocus(t, "Button", win, btn)
		matrixKey(t, "Button", "Enter activation", win, wenyi.KeyEnter, 0)
		if clicks != 1 {
			t.Errorf("[Button] Enter activation: expected OnClick count 1, actual %d", clicks)
		}
		matrixFocus(t, "Button", win, disabled)
		// Disabled native button cannot receive focus; keyboard activation must
		// not fire OnClick even if a key is injected.
		matrixKey(t, "Button", "disabled Enter", win, wenyi.KeyEnter, 0)
		if clicks != 1 {
			t.Errorf("[Button] disabled Enter: expected OnClick count unchanged 1, actual %d", clicks)
		}
		matrixFocus(t, "ToggleButton", win, toggleBtn)
		matrixRole(t, "ToggleButton", "rest", toggleBtn, wenyi.A11yRoleButton)
		matrixName(t, "ToggleButton", "rest", toggleBtn, "Bold")
		matrixFlags(t, "ToggleButton", "unchecked", toggleBtn, wenyi.A11yFlagFocusable, wenyi.A11yFlagChecked)
		matrixValue(t, "ToggleButton", "unchecked", toggleBtn, 0)
		matrixKey(t, "ToggleButton", "Space toggle", win, 32, 0)
		matrixFlags(t, "ToggleButton", "checked", toggleBtn, wenyi.A11yFlagChecked, 0)
		matrixValue(t, "ToggleButton", "checked", toggleBtn, 1)
		matrixRole(t, "CompoundButton", "rest", compound, wenyi.A11yRoleButton)
		matrixName(t, "CompoundButton", "rest", compound, "Save changes")
		matrixDescription(t, "CompoundButton", "rest", compound, "Keeps a backup")
		matrixRole(t, "HyperlinkButton", "rest", link, wenyi.A11yRoleButton)
		matrixName(t, "HyperlinkButton", "rest", link, "Learn more")
	})

	t.Run("selection and range controls", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 720, 480)
		checkbox := kit.Checkbox(col, "Remember me", true, fluent.DebugName("mx.checkbox"))
		radio := kit.Radio(col, "Option A", true, fluent.DebugName("mx.radio"))
		sw := kit.Switch(col, "Enabled", true, fluent.DebugName("mx.switch"))
		var sliderValues []float64
		slider := kit.Slider(col, 40, fluent.Width(200),
			fluent.OnValueChange(func(v float64) { sliderValues = append(sliderValues, v) }), fluent.DebugName("mx.slider"))
		rating := kit.Rating(col, 3, fluent.RatingLabel("Quality"), fluent.DebugName("mx.rating"))
		commit(t, win)
		matrixRole(t, "Checkbox", "rest", checkbox, wenyi.A11yRoleCheckbox)
		matrixName(t, "Checkbox", "rest", checkbox, "Remember me")
		matrixFlags(t, "Checkbox", "checked", checkbox, wenyi.A11yFlagFocusable, 0)
		matrixValue(t, "Checkbox", "checked", checkbox, 1)
		matrixFocus(t, "Checkbox", win, checkbox)
		matrixKey(t, "Checkbox", "Space toggle", win, 32, 0)
		matrixValue(t, "Checkbox", "unchecked after Space", checkbox, 0)
		matrixRole(t, "Radio", "rest", radio, wenyi.A11yRoleRadio)
		matrixName(t, "Radio", "rest", radio, "Option A")
		matrixFlags(t, "Radio", "selected", radio, wenyi.A11yFlagFocusable, 0)
		matrixValue(t, "Radio", "selected", radio, 1)
		matrixRole(t, "Switch", "rest", sw, wenyi.A11yRoleSwitch)
		matrixName(t, "Switch", "rest", sw, "Enabled")
		matrixFlags(t, "Switch", "checked", sw, wenyi.A11yFlagFocusable, 0)
		matrixValue(t, "Switch", "checked", sw, 1)
		matrixFocus(t, "Switch", win, sw)
		matrixKey(t, "Switch", "Space toggle", win, 32, 0)
		matrixValue(t, "Switch", "unchecked after Space", sw, 0)
		matrixRole(t, "Slider", "rest", slider, wenyi.A11yRoleSlider)
		matrixFlags(t, "Slider", "rest", slider, wenyi.A11yFlagFocusable, 0)
		matrixFocus(t, "Slider", win, slider)
		matrixKey(t, "Slider", "Right arrow", win, 39, 0)
		if len(sliderValues) == 0 || sliderValues[len(sliderValues)-1] != 41 {
			t.Errorf("[Slider] Right arrow: expected OnValueChange last 41, actual %v", sliderValues)
		}
		matrixKey(t, "Slider", "Left arrow", win, 37, 0)
		if len(sliderValues) == 0 || sliderValues[len(sliderValues)-1] != 40 {
			t.Errorf("[Slider] Left arrow: expected OnValueChange last 40, actual %v", sliderValues)
		}
		matrixRole(t, "Rating", "rest", rating, wenyi.A11yRoleSlider)
		matrixName(t, "Rating", "rest", rating, "Quality")
		matrixValue(t, "Rating", "initial", rating, 3)
		matrixFocus(t, "Rating", win, rating)
		matrixKey(t, "Rating", "Right arrow", win, 39, 0)
		matrixValue(t, "Rating", "after Right", rating, 4)
		matrixKey(t, "Rating", "End", win, 35, 0)
		matrixValue(t, "Rating", "after End", rating, 5)
		matrixKey(t, "Rating", "Home", win, 36, 0)
		matrixValue(t, "Rating", "after Home", rating, 0)
	})

	t.Run("inputs and search", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 720, 520)
		textBox := kit.TextBox(col, "Hello", fluent.Placeholder("Name"), fluent.DebugName("mx.textbox"))
		textArea := kit.TextArea(col, "Notes", fluent.Width(260), fluent.Height(64), fluent.DebugName("mx.textarea"))
		var searchValue string
		search := kit.SearchBox(col, "Query", fluent.SearchLabel("Search files"),
			fluent.OnSearch(func(v string) { searchValue = v }), fluent.DebugName("mx.searchbox"))
		number := kit.NumberBox(col, 4, fluent.NumberLabel("Quantity"), fluent.Min(0), fluent.Max(10),
			fluent.DebugName("mx.numberbox"))
		commit(t, win)
		matrixRole(t, "TextBox", "rest", textBox, wenyi.A11yRoleTextInput)
		matrixFlags(t, "TextBox", "rest", textBox, wenyi.A11yFlagFocusable, 0)
		matrixRole(t, "TextArea", "rest", textArea, wenyi.A11yRoleTextInput)
		matrixRole(t, "SearchBox", "rest", search, wenyi.A11yRoleTextInput)
		matrixName(t, "SearchBox", "rest", search, "Search files")
		clear := elementByDebugName(t, win, "mx.searchbox.clear")
		matrixRole(t, "SearchBox", "clear button", clear, wenyi.A11yRoleButton)
		matrixName(t, "SearchBox", "clear button", clear, "Clear search")
		matrixFocus(t, "SearchBox", win, search)
		matrixKey(t, "SearchBox", "Enter search", win, wenyi.KeyEnter, 0)
		if searchValue != "Query" {
			t.Errorf("[SearchBox] Enter search: expected OnSearch %q, actual %q", "Query", searchValue)
		}
		numberInput := elementByDebugName(t, win, "mx.numberbox.input")
		matrixRole(t, "NumberBox", "input", numberInput, wenyi.A11yRoleTextInput)
		matrixName(t, "NumberBox", "input", numberInput, "Quantity")
		matrixRole(t, "NumberBox", "increment", elementByDebugName(t, win, "mx.numberbox.increment"), wenyi.A11yRoleButton)
		matrixName(t, "NumberBox", "increment", elementByDebugName(t, win, "mx.numberbox.increment"), "Increment")
		matrixRole(t, "NumberBox", "decrement", elementByDebugName(t, win, "mx.numberbox.decrement"), wenyi.A11yRoleButton)
		matrixName(t, "NumberBox", "decrement", elementByDebugName(t, win, "mx.numberbox.decrement"), "Decrement")
		matrixFocus(t, "NumberBox", win, numberInput)
		matrixKey(t, "NumberBox", "Up arrow", win, 38, 0)
		matrixValue(t, "NumberBox", "after Up", numberInput, 5)
		matrixKey(t, "NumberBox", "Down arrow", win, 40, 0)
		matrixValue(t, "NumberBox", "after Down", numberInput, 4)
		_ = number
	})

	t.Run("static content and wrappers", func(t *testing.T) {
		kit, win, root, col := newMatrixEnv(t, 900, 640)
		semanticIcon := kit.Icon(col, fluent.IconSettings, fluent.IconLabel("Settings"),
			fluent.IconDescription("Open settings"), fluent.DebugName("mx.icon.semantic"))
		decorativeIcon := kit.Icon(col, fluent.IconAdd, fluent.DebugName("mx.icon.decorative"))
		text := kit.Text(col, "Plain text", fluent.DebugName("mx.text"))
		badge := kit.Badge(col, "3", fluent.DebugName("mx.badge"))
		avatar := kit.Avatar(col, "Ada Lovelace", fluent.DebugName("mx.avatar"))
		presence := kit.PresenceBadge(col, fluent.PresenceAvailable, fluent.DebugName("mx.presence"))
		persona := kit.Persona(col, "Ada Lovelace", "Engineering", fluent.DebugName("mx.persona"))
		progress := kit.ProgressBar(col, 0.5, fluent.Width(160), fluent.DebugName("mx.progress"))
		spinner := kit.Spinner(col, fluent.SizeSmall, fluent.DebugName("mx.spinner"))
		skeletonDeco := kit.Skeleton(col, fluent.SkeletonText, fluent.Width(120), fluent.DebugName("mx.skeleton.deco"))
		skeletonLabeled := kit.Skeleton(col, fluent.SkeletonText, fluent.SkeletonLabel("Loading records"),
			fluent.Width(120), fluent.DebugName("mx.skeleton.labeled"))
		info := kit.InfoBar(col, "Update ready", "Restart when convenient.", fluent.InfoBarInfo,
			fluent.Width(360), fluent.DebugName("mx.infobar"))
		divider := kit.Divider(col, fluent.DebugName("mx.divider"))
		card := kit.Card(col, fluent.Interactive(), fluent.Width(220), fluent.DebugName("mx.card"))
		kit.Text(card, "Card content", fluent.Body1)
		surface := kit.Surface(col, fluent.Width(220), fluent.DebugName("mx.surface"))
		kit.Text(surface, "Surface content", fluent.Body1)
		row := kit.Row(col, fluent.Gap(4), fluent.DebugName("mx.row"))
		kit.Text(row, "Row text", fluent.Body1)
		column := kit.Column(col, fluent.Gap(4), fluent.DebugName("mx.column"))
		kit.Text(column, "Column text", fluent.Body1)
		field := kit.Field(col, "Display name", func(slot *wenyi.Element) {
			kit.TextBox(slot, "Ada", fluent.Width(200))
		}, fluent.Hint("Shown on your profile"), fluent.DebugName("mx.field"))
		tipAnchor := kit.Button(col, "Tip anchor", fluent.DebugName("mx.tooltip.anchor"))
		tip := kit.Tooltip(root, "Helpful tooltip", fluent.Anchor(tipAnchor), fluent.DebugName("mx.tooltip"))
		list := kit.ListView(col, fluent.Items("One", "Two"), fluent.Width(220), fluent.Height(80),
			fluent.SelectItem(0), fluent.DebugName("mx.listview"))
		var fileSelected, fileActivated int
		fileView := kit.FileListView(col, fluent.FileListItems([]fluent.FileListItem{
			{Name: "a.txt", Size: "1 KB", Type: "Text"},
			{Name: "b.txt", Size: "2 KB", Type: "Text"},
		}), fluent.FileListWidth(360), fluent.FileListHeight(100),
			fluent.FileListOnSelect(func(i int) { fileSelected = i }),
			fluent.FileListOnActivate(func(i int) { fileActivated = i }),
			fluent.DebugName("mx.filelist"))
		term := kit.Term(col, fluent.Width(220), fluent.Height(80), fluent.DebugName("mx.term"))
		view3d := kit.View3D(col, fluent.Width(180), fluent.Height(100), fluent.DebugName("mx.view3d"))
		media := kit.MediaView(col, fluent.Width(180), fluent.Height(100), fluent.DebugName("mx.mediaview"))
		ctxMenu := kit.ContextMenu(col, fluent.ContextMenuItems(
			fluent.ContextMenuItem{Label: "Open"},
			fluent.ContextMenuItem{Label: "Delete", Disabled: true},
		), fluent.DebugName("mx.contextmenu"))
		commit(t, win)
		matrixRole(t, "Icon", "semantic", semanticIcon, wenyi.A11yRoleImage)
		matrixName(t, "Icon", "semantic", semanticIcon, "Settings")
		matrixDescription(t, "Icon", "semantic", semanticIcon, "Open settings")
		matrixFlags(t, "Icon", "decorative", decorativeIcon, wenyi.A11yFlagHidden, 0)
		matrixInfo(t, "Text", "rest", text)
		matrixInfo(t, "Badge", "rest", badge)
		matrixRole(t, "Avatar", "rest", avatar, wenyi.A11yRoleImage)
		matrixName(t, "Avatar", "rest", avatar, "Ada Lovelace")
		matrixRole(t, "PresenceBadge", "rest", presence, wenyi.A11yRoleImage)
		matrixName(t, "PresenceBadge", "rest", presence, "Available")
		matrixRole(t, "Persona", "rest", persona, wenyi.A11yRoleGroup)
		matrixName(t, "Persona", "rest", persona, "Ada Lovelace")
		matrixDescription(t, "Persona", "rest", persona, "Engineering")
		matrixRole(t, "ProgressBar", "rest", progress, wenyi.A11yRoleProgress)
		matrixRole(t, "Spinner", "rest", spinner, wenyi.A11yRoleProgress)
		matrixFlags(t, "Skeleton", "decorative", skeletonDeco, wenyi.A11yFlagHidden, 0)
		matrixRole(t, "Skeleton", "labeled", skeletonLabeled, wenyi.A11yRoleStatus)
		matrixName(t, "Skeleton", "labeled", skeletonLabeled, "Loading records")
		matrixRole(t, "InfoBar", "rest", info, wenyi.A11yRoleStatus)
		matrixName(t, "InfoBar", "rest", info, "Update ready")
		matrixDescription(t, "InfoBar", "rest", info, "Restart when convenient.")
		matrixFlags(t, "Divider", "rest", divider, wenyi.A11yFlagHidden, 0)
		matrixInfo(t, "Card", "interactive", card)
		matrixInfo(t, "Surface", "rest", surface)
		matrixInfo(t, "Row", "rest", row)
		matrixInfo(t, "Column", "rest", column)
		matrixInfo(t, "Field", "rest", field)
		if err := tip.SetOpen(true); err != nil {
			t.Fatalf("[Tooltip] SetOpen(true): %v", err)
		}
		commit(t, win)
		matrixRole(t, "Tooltip", "open", tip, wenyi.A11yRoleTooltip)
		matrixNameContains(t, "Tooltip", "open", tip, "Helpful tooltip")
		matrixRole(t, "ListView", "rest", list, wenyi.A11yRoleList)
		matrixInfo(t, "FileListView", "rest", fileView.Element())
		matrixFocus(t, "FileListView", win, fileView.Element())
		matrixKey(t, "FileListView", "Down selects first row", win, 40, 0)
		matrixKey(t, "FileListView", "Down selects second row", win, 40, 0)
		matrixKey(t, "FileListView", "Enter activates", win, 13, 0)
		if fileSelected != 1 || fileActivated != 1 {
			t.Errorf("[FileListView] keyboard: expected selected=1 activated=1, actual selected=%d activated=%d",
				fileSelected, fileActivated)
		}
		matrixInfo(t, "Term", "rest", term)
		matrixInfo(t, "View3D", "rest", view3d.Element())
		matrixInfo(t, "MediaView", "rest", media.Element())
		matrixInfo(t, "ContextMenu", "closed", ctxMenu.Element())
	})
}

func TestA11yKeyboardMatrixCollectionsAndNavigation(t *testing.T) {
	t.Run("tabs and expanders", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 760, 520)
		var selected []int
		var tabsCtrl *fluent.TabsController
		kit.Tabs(col, []fluent.TabItem{
			{Label: "One", Content: func(panel *wenyi.Element) { kit.Text(panel, "One body") }},
			{Label: "Two", Content: func(panel *wenyi.Element) { kit.Text(panel, "Two body") }},
			{Label: "Three", Content: func(panel *wenyi.Element) { kit.Text(panel, "Three body") }},
		}, fluent.SelectTab(0), fluent.OnTabSelect(func(i int) { selected = append(selected, i) }),
			fluent.TabsControl(func(c *fluent.TabsController) { tabsCtrl = c }), fluent.DebugName("mx.tabs"))
		expander := kit.Expander(col, "Advanced settings", fluent.Width(360),
			fluent.ExpanderBody(func(body *wenyi.Element) { kit.Text(body, "Expander body") }),
			fluent.DebugName("mx.expander"))
		kit.Accordion(col, []fluent.AccordionItem{
			{Header: "Section A", Body: func(body *wenyi.Element) { kit.Text(body, "A body") }},
			{Header: "Section B", Body: func(body *wenyi.Element) { kit.Text(body, "B body") }},
		}, fluent.Width(360), fluent.DebugName("mx.accordion"))
		commit(t, win)
		if tabsCtrl == nil {
			t.Fatal("[Tabs] controller missing")
		}
		tab0 := elementByDebugName(t, win, "mx.tabs.tab[0].button")
		tab1 := elementByDebugName(t, win, "mx.tabs.tab[1].button")
		tab2 := elementByDebugName(t, win, "mx.tabs.tab[2].button")
		matrixRole(t, "Tabs", "tab0", tab0, wenyi.A11yRoleButton)
		matrixName(t, "Tabs", "tab0", tab0, "One")
		matrixRole(t, "Tabs", "tab1", tab1, wenyi.A11yRoleButton)
		matrixName(t, "Tabs", "tab1", tab1, "Two")
		if !tab0.Focusable() || tab1.Focusable() || tab2.Focusable() {
			t.Errorf("[Tabs] roving tab stop: expected only selected tab0 focusable, actual %v/%v/%v",
				tab0.Focusable(), tab1.Focusable(), tab2.Focusable())
		}
		matrixFocus(t, "Tabs", win, tab0)
		matrixKey(t, "Tabs", "Right arrow selects next", win, 39, 0)
		if tabsCtrl.Selected() != 1 || len(selected) == 0 || selected[len(selected)-1] != 1 || !tab1.Focused() {
			t.Errorf("[Tabs] Right arrow: expected selected=1 focused=Two, actual selected=%d focused=%v callbacks=%v",
				tabsCtrl.Selected(), tab1.Focused(), selected)
		}
		matrixKey(t, "Tabs", "Home selects first", win, 36, 0)
		if tabsCtrl.Selected() != 0 || !tab0.Focused() {
			t.Errorf("[Tabs] Home: expected selected=0 focused=One, actual selected=%d focused=%v",
				tabsCtrl.Selected(), tab0.Focused())
		}
		matrixKey(t, "Tabs", "End selects last", win, 35, 0)
		if tabsCtrl.Selected() != 2 || !tab2.Focused() {
			t.Errorf("[Tabs] End: expected selected=2 focused=Three, actual selected=%d focused=%v",
				tabsCtrl.Selected(), tab2.Focused())
		}

		header := elementByDebugName(t, win, "mx.expander.header")
		matrixRole(t, "Expander", "header", header, wenyi.A11yRoleButton)
		matrixName(t, "Expander", "header", header, "Advanced settings")
		matrixFlags(t, "Expander", "collapsed", header, 0, wenyi.A11yFlagExpanded)
		matrixFocus(t, "Expander", win, header)
		matrixKey(t, "Expander", "Enter expands", win, wenyi.KeyEnter, 0)
		matrixFlags(t, "Expander", "expanded", header, wenyi.A11yFlagExpanded, 0)
		matrixKey(t, "Expander", "Space collapses", win, 32, 0)
		matrixFlags(t, "Expander", "collapsed after Space", header, 0, wenyi.A11yFlagExpanded)
		_ = expander
		accHeader := elementByDebugName(t, win, "mx.accordion.item[0].header")
		matrixRole(t, "Accordion", "item header", accHeader, wenyi.A11yRoleButton)
		matrixName(t, "Accordion", "item header", accHeader, "Section A")
		matrixFlags(t, "Accordion", "collapsed", accHeader, 0, wenyi.A11yFlagExpanded)
	})

	t.Run("list and pagination", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 760, 560)
		var listSelected []int64
		list := kit.ListView(col, fluent.Items("One", "Two", "Three"), fluent.Width(260), fluent.Height(120),
			fluent.SelectItem(0), fluent.OnSelect(func(i int64) { listSelected = append(listSelected, i) }),
			fluent.DebugName("mx.list"))
		var pages []int
		var pageCtrl *fluent.PaginationController
		pg := kit.Pagination(col, fluent.PageCount(10), fluent.CurrentPage(5), fluent.PaginationLabel("Results pages"),
			fluent.OnPageChange(func(p int) { pages = append(pages, p) }),
			fluent.PaginationControl(func(c *fluent.PaginationController) { pageCtrl = c }), fluent.DebugName("mx.pg"))
		commit(t, win)
		if pageCtrl == nil {
			t.Fatal("[Pagination] controller missing")
		}
		matrixRole(t, "ListView", "rest", list, wenyi.A11yRoleList)
		matrixFocus(t, "ListView", win, list)
		matrixKey(t, "ListView", "Down selects next", win, 40, 0)
		if len(listSelected) == 0 && list.SelectedIndex() < 0 {
			t.Errorf("[ListView] Down: expected selection change, actual selected=%d callbacks=%v",
				list.SelectedIndex(), listSelected)
		}
		matrixRole(t, "Pagination", "root", pg, wenyi.A11yRoleGroup)
		matrixName(t, "Pagination", "root", pg, "Results pages")
		matrixRole(t, "Pagination", "next button", elementByDebugName(t, win, "mx.pg.next"), wenyi.A11yRoleButton)
		matrixName(t, "Pagination", "next button", elementByDebugName(t, win, "mx.pg.next"), "Next page")
		matrixFlags(t, "Pagination", "ellipsis hidden", elementByDebugName(t, win, "mx.pg.ellipsis[1]"),
			wenyi.A11yFlagHidden, 0)
		matrixFlags(t, "Pagination", "selected page", elementByDebugName(t, win, "mx.pg.page[3]"),
			wenyi.A11yFlagSelected, 0)
		next := elementByDebugName(t, win, "mx.pg.next")
		matrixFocus(t, "Pagination", win, next)
		matrixKey(t, "Pagination", "Enter activates next", win, wenyi.KeyEnter, 0)
		if len(pages) == 0 || pages[len(pages)-1] != 6 {
			t.Errorf("[Pagination] Enter next: expected OnPageChange last 6, actual %v", pages)
		}
	})

	t.Run("navigation view", func(t *testing.T) {
		kit, win, root, _ := newMatrixEnv(t, 900, 600)
		var ctrl *fluent.NavigationViewController
		nv := kit.NavigationView(root,
			fluent.NavigationViewGroups(navigationViewTestGroups()...),
			fluent.NavigationViewTitle("Contoso"),
			fluent.NavigationViewLabel("Main navigation"),
			fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { ctrl = c }),
			fluent.DebugName("mx.nv"))
		commit(t, win)
		if ctrl == nil {
			t.Fatal("[NavigationView] controller missing")
		}
		matrixRole(t, "NavigationView", "root", nv, wenyi.A11yRoleGroup)
		matrixName(t, "NavigationView", "root", nv, "Main navigation")
		items := elementByDebugName(t, win, "mx.nv.pane.items")
		matrixRole(t, "NavigationView", "items", items, wenyi.A11yRoleList)
		item0 := elementByDebugName(t, win, "mx.nv.item[0]")
		item1 := elementByDebugName(t, win, "mx.nv.item[1]")
		item2 := elementByDebugName(t, win, "mx.nv.item[2]")
		matrixRole(t, "NavigationView", "item0", item0, wenyi.A11yRoleListItem)
		matrixName(t, "NavigationView", "item0", item0, "Home")
		matrixFlags(t, "NavigationView", "selected item0", item0, wenyi.A11yFlagSelected, 0)
		matrixValue(t, "NavigationView", "selected item0", item0, 1)
		matrixFlags(t, "NavigationView", "disabled item2", item2, wenyi.A11yFlagDisabled, 0)
		if !item0.Focusable() || item1.Focusable() || item2.Focusable() {
			t.Errorf("[NavigationView] roving focusable: expected only item0, actual %v/%v/%v",
				item0.Focusable(), item1.Focusable(), item2.Focusable())
		}
		matrixFocus(t, "NavigationView", win, item0)
		matrixKey(t, "NavigationView", "Down selects item1", win, 40, 0)
		if ctrl.SelectedIndex() != 1 || !item1.Focused() {
			t.Errorf("[NavigationView] Down: expected selected=1 focused=item1, actual selected=%d focused=%v",
				ctrl.SelectedIndex(), item1.Focused())
		}
		matrixKey(t, "NavigationView", "End selects last enabled", win, 35, 0)
		last := elementByDebugName(t, win, "mx.nv.item[5]")
		if ctrl.SelectedIndex() != 5 || !last.Focused() {
			t.Errorf("[NavigationView] End: expected selected=5 focused=last, actual selected=%d focused=%v",
				ctrl.SelectedIndex(), last.Focused())
		}
		matrixKey(t, "NavigationView", "Home selects item0", win, 36, 0)
		if ctrl.SelectedIndex() != 0 || !item0.Focused() {
			t.Errorf("[NavigationView] Home: expected selected=0 focused=item0, actual selected=%d focused=%v",
				ctrl.SelectedIndex(), item0.Focused())
		}
	})

	t.Run("breadcrumb and menu bar", func(t *testing.T) {
		kit, win, root, _ := newMatrixEnv(t, 900, 500)
		var clicked []int
		bc := kit.Breadcrumb(root,
			fluent.BreadcrumbItems(
				fluent.BreadcrumbItem{ID: "home", Label: "Home", Icon: fluent.IconHome},
				fluent.BreadcrumbItem{ID: "docs", Label: "Documents"},
				fluent.BreadcrumbItem{ID: "archive", Label: "Archive", Disabled: true},
				fluent.BreadcrumbItem{ID: "report", Label: "Annual Report", Current: true},
			),
			fluent.BreadcrumbLabel("File location"),
			fluent.BreadcrumbOnItemClick(func(i int) { clicked = append(clicked, i) }),
			fluent.DebugName("mx.bc"))
		var openChanges []int
		bar := kit.MenuBar(root,
			fluent.MenuBarItems(
				fluent.MenuBarItem{Label: "&File", Items: []fluent.MenuItem{{Label: "New"}}},
				fluent.MenuBarItem{Label: "&Edit", Items: []fluent.MenuItem{{Label: "Copy"}}},
				fluent.MenuBarItem{Label: "&View", Disabled: true, Items: []fluent.MenuItem{{Label: "Zoom"}}},
				fluent.MenuBarItem{Label: "&Help", A11yName: "Help topics", Items: []fluent.MenuItem{{Label: "About"}}},
			),
			fluent.MenuBarLabel("Main menu"),
			fluent.MenuBarOnOpenChange(func(i int) { openChanges = append(openChanges, i) }),
			fluent.DebugName("mx.mb"))
		commit(t, win)
		matrixRole(t, "Breadcrumb", "root", bc, wenyi.A11yRoleGroup)
		matrixName(t, "Breadcrumb", "root", bc, "File location")
		matrixRole(t, "Breadcrumb", "trail", elementByDebugName(t, win, "mx.bc.trail"), wenyi.A11yRoleList)
		bc0 := elementByDebugName(t, win, "mx.bc.item[0]")
		bc1 := elementByDebugName(t, win, "mx.bc.item[1]")
		bc2 := elementByDebugName(t, win, "mx.bc.item[2]")
		bc3 := elementByDebugName(t, win, "mx.bc.item[3]")
		matrixRole(t, "Breadcrumb", "item0", bc0, wenyi.A11yRoleListItem)
		matrixName(t, "Breadcrumb", "item0", bc0, "Home")
		matrixFlags(t, "Breadcrumb", "disabled item2", bc2, wenyi.A11yFlagDisabled, 0)
		matrixFlags(t, "Breadcrumb", "current item3", bc3, wenyi.A11yFlagSelected, 0)
		matrixValue(t, "Breadcrumb", "current item3", bc3, 1)
		matrixDescription(t, "Breadcrumb", "current item3", bc3, "Current page")
		if !bc0.Focusable() || bc1.Focusable() || bc2.Focusable() || bc3.Focusable() {
			t.Errorf("[Breadcrumb] roving focusable: expected only item0, actual %v/%v/%v/%v",
				bc0.Focusable(), bc1.Focusable(), bc2.Focusable(), bc3.Focusable())
		}
		matrixFocus(t, "Breadcrumb", win, bc0)
		matrixKey(t, "Breadcrumb", "Right skips disabled/current", win, 39, 0)
		if !bc1.Focused() {
			t.Errorf("[Breadcrumb] Right: expected Documents focused, actual focused=%v", bc1.Focused())
		}
		matrixKey(t, "Breadcrumb", "Enter activates Documents", win, wenyi.KeyEnter, 0)
		if len(clicked) != 1 || clicked[0] != 1 {
			t.Errorf("[Breadcrumb] Enter: expected click index [1], actual %v", clicked)
		}
		matrixKey(t, "Breadcrumb", "Home returns item0", win, 36, 0)
		if !bc0.Focused() {
			t.Errorf("[Breadcrumb] Home: expected Home focused, actual focused=%v", bc0.Focused())
		}

		matrixRole(t, "MenuBar", "root", bar, wenyi.A11yRoleMenu)
		matrixName(t, "MenuBar", "root", bar, "Main menu")
		mb0 := elementByDebugName(t, win, "mx.mb.item[0]")
		mb1 := elementByDebugName(t, win, "mx.mb.item[1]")
		mb2 := elementByDebugName(t, win, "mx.mb.item[2]")
		mb3 := elementByDebugName(t, win, "mx.mb.item[3]")
		matrixRole(t, "MenuBar", "File trigger", mb0, wenyi.A11yRoleMenuItem)
		matrixName(t, "MenuBar", "File trigger", mb0, "File")
		matrixDescription(t, "MenuBar", "File trigger", mb0, "Alt+F")
		matrixFlags(t, "MenuBar", "disabled View", mb2, wenyi.A11yFlagDisabled, 0)
		matrixName(t, "MenuBar", "Help trigger", mb3, "Help topics")
		if !mb0.Focusable() || mb1.Focusable() || mb2.Focusable() || mb3.Focusable() {
			t.Errorf("[MenuBar] roving focusable: expected only File, actual %v/%v/%v/%v",
				mb0.Focusable(), mb1.Focusable(), mb2.Focusable(), mb3.Focusable())
		}
		matrixFocus(t, "MenuBar", win, mb0)
		matrixKey(t, "MenuBar", "Right moves to Edit", win, 39, 0)
		if !mb1.Focused() {
			t.Errorf("[MenuBar] Right: expected Edit focused, actual focused=%v", mb1.Focused())
		}
		matrixKey(t, "MenuBar", "Enter opens menu", win, wenyi.KeyEnter, 0)
		matrixFlags(t, "MenuBar", "Edit expanded", mb1, wenyi.A11yFlagExpanded, 0)
		if len(openChanges) == 0 || openChanges[len(openChanges)-1] != 1 {
			t.Errorf("[MenuBar] open callback: expected last 1, actual %v", openChanges)
		}
		matrixKey(t, "MenuBar", "Escape closes and restores focus", win, 27, 0)
		matrixFlags(t, "MenuBar", "Edit collapsed", mb1, 0, wenyi.A11yFlagExpanded)
		matrixExpectFocused(t, "MenuBar", "Escape restore", mb1, "Edit trigger")
	})

	t.Run("command bar", func(t *testing.T) {
		kit, win, root, _ := newMatrixEnv(t, 900, 400)
		var toggles []bool
		bar := kit.CommandBar(root,
			fluent.CommandBarItems(
				fluent.CommandBarItem{ID: "save", Label: "Save", Icon: fluent.IconSave},
				fluent.CommandBarItem{Label: "Undo", Icon: fluent.IconUndo, Disabled: true},
				fluent.CommandBarItem{Label: "Word Wrap", Toggle: true, OnClick: func() {}},
				fluent.CommandBarItem{Label: "Export", Icon: fluent.IconUpload, Items: []fluent.MenuItem{{Label: "PDF"}}},
			),
			fluent.CommandBarLabel("Main commands"),
			fluent.Width(600),
			fluent.CommandBarOnToggle(func(i int, checked bool) { toggles = append(toggles, checked) }),
			fluent.DebugName("mx.cb"))
		commit(t, win)
		matrixRole(t, "CommandBar", "root", bar, wenyi.A11yRoleGroup)
		matrixName(t, "CommandBar", "root", bar, "Main commands")
		save := elementByDebugName(t, win, "mx.cb.item[0]")
		undo := elementByDebugName(t, win, "mx.cb.item[1]")
		wrap := elementByDebugName(t, win, "mx.cb.item[2]")
		matrixRole(t, "CommandBar", "save", save, wenyi.A11yRoleButton)
		matrixName(t, "CommandBar", "save", save, "Save")
		matrixFlags(t, "CommandBar", "disabled undo", undo, wenyi.A11yFlagDisabled, 0)
		matrixFlags(t, "CommandBar", "toggle unchecked", wrap, 0, wenyi.A11yFlagChecked)
		matrixValue(t, "CommandBar", "toggle unchecked", wrap, 0)
		matrixFocus(t, "CommandBar", win, save)
		matrixKey(t, "CommandBar", "Right skips disabled Undo", win, 39, 0)
		if !wrap.Focused() {
			t.Errorf("[CommandBar] Right: expected Word Wrap focused, actual focused=%v", wrap.Focused())
		}
		matrixKey(t, "CommandBar", "Enter toggles", win, wenyi.KeyEnter, 0)
		matrixFlags(t, "CommandBar", "toggle checked", wrap, wenyi.A11yFlagChecked, 0)
		matrixValue(t, "CommandBar", "toggle checked", wrap, 1)
		if len(toggles) == 0 || !toggles[len(toggles)-1] {
			t.Errorf("[CommandBar] Enter toggle: expected OnToggle last true, actual %v", toggles)
		}
	})

	t.Run("tree view and data grid", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 900, 620)
		var treeCtrl *fluent.TreeViewController
		tv := kit.TreeView(col,
			fluent.TreeViewNodes(treeViewTestNodes()...),
			fluent.Height(200), fluent.TreeViewLabel("Project tree"),
			fluent.TreeViewControl(func(c *fluent.TreeViewController) { treeCtrl = c }),
			fluent.DebugName("mx.tv"))
		var gridSelections [][2]int
		var gridCtrl *fluent.DataGridController
		grid := kit.DataGrid(col,
			fluent.DataGridColumns(
				fluent.DataGridColumn{ID: "name", Header: "Name", Width: 160, Sortable: true},
				fluent.DataGridColumn{ID: "size", Header: "Size", Width: 100, Align: wenyi.AlignEnd},
			),
			fluent.DataGridRows([]string{"alpha.txt", "12 KB"}, []string{"beta.txt", "48 KB"}),
			fluent.DataGridLabel("Files grid"), fluent.Width(500), fluent.Height(180),
			fluent.DataGridOnSelectionChange(func(row, col int) { gridSelections = append(gridSelections, [2]int{row, col}) }),
			fluent.DataGridControl(func(c *fluent.DataGridController) { gridCtrl = c }),
			fluent.DebugName("mx.grid"))
		commit(t, win)
		if treeCtrl == nil || gridCtrl == nil {
			t.Fatal("[TreeView/DataGrid] controller missing")
		}
		matrixRole(t, "TreeView", "root", tv, wenyi.A11yRoleList)
		matrixName(t, "TreeView", "root", tv, "Project tree")
		row0 := elementByDebugName(t, win, "mx.tv.row[0]")
		row1 := elementByDebugName(t, win, "mx.tv.row[1]")
		row2 := elementByDebugName(t, win, "mx.tv.row[2]")
		matrixRole(t, "TreeView", "row0", row0, wenyi.A11yRoleListItem)
		matrixName(t, "TreeView", "row0", row0, "Documents")
		matrixDescription(t, "TreeView", "row0", row0, "Level 1")
		matrixFlags(t, "TreeView", "row0 expanded", row0, wenyi.A11yFlagExpanded, 0)
		matrixDescription(t, "TreeView", "row1", row1, "Level 2")
		matrixFlags(t, "TreeView", "disabled row2", row2, wenyi.A11yFlagDisabled, 0)
		if !row0.Focusable() || row1.Focusable() || row2.Focusable() {
			t.Errorf("[TreeView] roving focusable: expected only row0, actual %v/%v/%v",
				row0.Focusable(), row1.Focusable(), row2.Focusable())
		}
		matrixFocus(t, "TreeView", win, row0)
		matrixKey(t, "TreeView", "Right selects child Work", win, 39, 0)
		if treeCtrl.FocusedID() != "work" || !row1.Focused() {
			t.Errorf("[TreeView] Right: expected focused work, actual id=%q focused=%v",
				treeCtrl.FocusedID(), row1.Focused())
		}
		matrixKey(t, "TreeView", "Down skips disabled Personal", win, 40, 0)
		if treeCtrl.FocusedID() != "pics" {
			t.Errorf("[TreeView] Down: expected focused pics after skipping disabled Personal, actual %q",
				treeCtrl.FocusedID())
		}
		matrixKey(t, "TreeView", "Home returns Documents", win, 36, 0)
		if treeCtrl.FocusedID() != "docs" {
			t.Errorf("[TreeView] Home: expected focused docs, actual %q", treeCtrl.FocusedID())
		}

		matrixRole(t, "DataGrid", "root", grid, wenyi.A11yRoleList)
		matrixName(t, "DataGrid", "root", grid, "Files grid")
		header0 := elementByDebugName(t, win, "mx.grid.header.cell[0]")
		matrixRole(t, "DataGrid", "header0", header0, wenyi.A11yRoleButton)
		matrixName(t, "DataGrid", "header0", header0, "Name")
		matrixDescription(t, "DataGrid", "header0", header0, "Column header")
		cell00 := elementByDebugName(t, win, "mx.grid.row[0].cell[0]")
		cell10 := elementByDebugName(t, win, "mx.grid.row[1].cell[0]")
		matrixRole(t, "DataGrid", "cell00", cell00, wenyi.A11yRoleListItem)
		matrixName(t, "DataGrid", "cell00", cell00, "alpha.txt")
		matrixDescription(t, "DataGrid", "cell00", cell00, "Row 1, Column 1")
		if !cell00.Focusable() || elementByDebugName(t, win, "mx.grid.row[0].cell[1]").Focusable() {
			t.Errorf("[DataGrid] roving focusable: expected only cell 0,0 focusable")
		}
		if !gridCtrl.FocusCell(0, 0) {
			t.Fatal("[DataGrid] FocusCell(0,0) failed")
		}
		commit(t, win)
		matrixKey(t, "DataGrid", "Down selects row1", win, 40, 0)
		if fr, fc := gridCtrl.FocusedCell(); fr != 1 || fc != 0 || gridCtrl.SelectedRow() != 1 {
			t.Errorf("[DataGrid] Down: expected focus 1,0 selected row 1, actual focus %d,%d selected %d",
				fr, fc, gridCtrl.SelectedRow())
		}
		matrixFlags(t, "DataGrid", "row1 selected cell", cell10, wenyi.A11yFlagSelected, 0)
		matrixValue(t, "DataGrid", "row1 selected cell", cell10, 1)
		matrixKey(t, "DataGrid", "Right moves column", win, 39, 0)
		if fr, fc := gridCtrl.FocusedCell(); fr != 1 || fc != 1 {
			t.Errorf("[DataGrid] Right: expected focus 1,1, actual %d,%d", fr, fc)
		}
		matrixKey(t, "DataGrid", "Home returns column 0", win, 36, 0)
		if fr, fc := gridCtrl.FocusedCell(); fr != 1 || fc != 0 {
			t.Errorf("[DataGrid] Home: expected focus 1,0, actual %d,%d", fr, fc)
		}
		if len(gridSelections) == 0 || gridSelections[len(gridSelections)-1] != [2]int{1, -1} {
			t.Errorf("[DataGrid] selection callbacks: expected last [1 -1], actual %v", gridSelections)
		}
	})
}

func TestA11yKeyboardMatrixPickers(t *testing.T) {
	t.Run("dropdown and combobox", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 760, 560)
		var ddCtrl *fluent.DropdownController
		dd := kit.Dropdown(col,
			fluent.DropdownItems(dropdownTestItems()...),
			fluent.DropdownPlaceholder("Pick a fruit"), fluent.DropdownLabel("Fruit"),
			fluent.DropdownSelected(-1), fluent.DropdownControl(func(c *fluent.DropdownController) { ddCtrl = c }),
			fluent.DebugName("mx.dd"))
		var cbCtrl *fluent.ComboboxController
		cb := kit.Combobox(col,
			fluent.ComboboxItems(comboboxTestItems()...),
			fluent.ComboboxPlaceholder("Search fruit"), fluent.ComboboxLabel("Fruit"),
			fluent.ComboboxSelected(-1), fluent.ComboboxControl(func(c *fluent.ComboboxController) { cbCtrl = c }),
			fluent.DebugName("mx.cb.fruit"))
		commit(t, win)
		if ddCtrl == nil || cbCtrl == nil {
			t.Fatal("[Dropdown/Combobox] controller missing")
		}
		matrixRole(t, "Dropdown", "trigger", dd, wenyi.A11yRoleButton)
		matrixName(t, "Dropdown", "trigger", dd, "Fruit")
		matrixDescription(t, "Dropdown", "trigger", dd, "Pick a fruit")
		matrixFlags(t, "Dropdown", "collapsed", dd, 0, wenyi.A11yFlagExpanded)
		matrixFocus(t, "Dropdown", win, dd)
		matrixKey(t, "Dropdown", "Enter opens", win, wenyi.KeyEnter, 0)
		if !ddCtrl.Open() {
			t.Fatalf("[Dropdown] Enter: expected open=true, actual false")
		}
		matrixFlags(t, "Dropdown", "expanded", dd, wenyi.A11yFlagExpanded, 0)
		popup := elementByDebugName(t, win, "mx.dd.popup")
		matrixRole(t, "Dropdown", "popup", popup, wenyi.A11yRoleList)
		matrixName(t, "Dropdown", "popup", popup, "Fruit")
		opt0 := elementByDebugName(t, win, "mx.dd.option[0]")
		opt1 := elementByDebugName(t, win, "mx.dd.option[1]")
		opt2 := elementByDebugName(t, win, "mx.dd.option[2]")
		matrixRole(t, "Dropdown", "option0", opt0, wenyi.A11yRoleListItem)
		matrixName(t, "Dropdown", "option0", opt0, "Apple")
		matrixFlags(t, "Dropdown", "disabled option2", opt2, wenyi.A11yFlagDisabled, 0)
		matrixKey(t, "Dropdown", "Down skips disabled", win, 40, 0)
		if !opt1.Focused() {
			t.Errorf("[Dropdown] Down: expected Banana focused, actual focused=%v", opt1.Focused())
		}
		matrixKey(t, "Dropdown", "Escape closes and restores focus", win, 27, 0)
		if ddCtrl.Open() || !dd.Focused() {
			t.Errorf("[Dropdown] Escape: expected closed and trigger focused, actual open=%v focused=%v",
				ddCtrl.Open(), dd.Focused())
		}

		matrixRole(t, "Combobox", "input", cb, wenyi.A11yRoleTextInput)
		matrixName(t, "Combobox", "input", cb, "Fruit")
		matrixDescription(t, "Combobox", "input", cb, "Search fruit")
		matrixFlags(t, "Combobox", "collapsed", cb, 0, wenyi.A11yFlagExpanded)
		matrixFocus(t, "Combobox", win, cb)
		matrixKey(t, "Combobox", "Down opens", win, 40, 0)
		if !cbCtrl.Open() {
			t.Fatalf("[Combobox] Down: expected open=true, actual false")
		}
		matrixFlags(t, "Combobox", "expanded", cb, wenyi.A11yFlagExpanded, 0)
		cbPopup := elementByDebugName(t, win, "mx.cb.fruit.popup")
		matrixRole(t, "Combobox", "popup", cbPopup, wenyi.A11yRoleList)
		matrixName(t, "Combobox", "popup", cbPopup, "Fruit")
		matrixRole(t, "Combobox", "option0", elementByDebugName(t, win, "mx.cb.fruit.option[0]"), wenyi.A11yRoleListItem)
		matrixName(t, "Combobox", "option0", elementByDebugName(t, win, "mx.cb.fruit.option[0]"), "Apple")
		matrixKey(t, "Combobox", "Escape closes and restores focus", win, 27, 0)
		if cbCtrl.Open() || !cb.Focused() {
			t.Errorf("[Combobox] Escape: expected closed and input focused, actual open=%v focused=%v",
				cbCtrl.Open(), cb.Focused())
		}
	})

	t.Run("calendar and date time color pickers", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 760, 680)
		var calCtrl *fluent.CalendarController
		cal := kit.Calendar(col,
			fluent.CalendarValue(dateUTC(2024, 2, 29)),
			fluent.CalendarToday(dateUTC(2024, 2, 15)),
			fluent.CalendarLabel("Event date"),
			fluent.CalendarControl(func(c *fluent.CalendarController) { calCtrl = c }),
			fluent.DebugName("mx.cal"))
		dp := kit.DatePicker(col,
			fluent.DatePickerValue(dateUTC(2024, 2, 29)),
			fluent.DatePickerToday(dateUTC(2024, 2, 15)),
			fluent.DatePickerLabel("Start date"), fluent.DatePickerPlaceholder("Pick a date"),
			fluent.DebugName("mx.dp"))
		var timeCtrl *fluent.TimePickerController
		tp := kit.TimePicker(col,
			fluent.TimePickerValue(clockAt(14, 30, 0)), fluent.TimePickerMinuteStep(15),
			fluent.TimePickerLabel("Start time"), fluent.TimePickerPlaceholder("Pick time"),
			fluent.TimePickerControl(func(c *fluent.TimePickerController) { timeCtrl = c }),
			fluent.DebugName("mx.tp"))
		cp := kit.ColorPicker(col,
			fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 255)),
			fluent.ColorPickerLabel("Accent color"), fluent.ColorPickerPlaceholder("Enter a color"),
			fluent.DebugName("mx.cp"))
		commit(t, win)
		if calCtrl == nil || timeCtrl == nil {
			t.Fatal("[Calendar/TimePicker] controller missing")
		}
		matrixRole(t, "Calendar", "root", cal, wenyi.A11yRoleGroup)
		matrixName(t, "Calendar", "root", cal, "Event date")
		selectedDay := calendarCellByA11yName(t, win, "mx.cal", "February 29, 2024")
		matrixRole(t, "Calendar", "selected day", selectedDay, wenyi.A11yRoleListItem)
		matrixFlags(t, "Calendar", "selected day", selectedDay, wenyi.A11yFlagSelected, 0)
		matrixFocus(t, "Calendar", win, selectedDay)
		matrixKey(t, "Calendar", "Right moves to March 1", win, 39, 0)
		if !calendarCellByA11yName(t, win, "mx.cal", "March 1, 2024").Focused() {
			t.Errorf("[Calendar] Right: expected March 1, 2024 focused, actual not focused")
		}
		matrixKey(t, "Calendar", "Home moves to week start", win, 36, 0)
		if !calendarCellByA11yName(t, win, "mx.cal", "February 25, 2024").Focused() {
			t.Errorf("[Calendar] Home: expected February 25, 2024 focused, actual not focused")
		}
		matrixKey(t, "Calendar", "End moves to week end", win, 35, 0)
		if !calendarCellByA11yName(t, win, "mx.cal", "March 2, 2024").Focused() {
			t.Errorf("[Calendar] End: expected March 2, 2024 focused, actual not focused")
		}

		matrixRole(t, "DatePicker", "input", dp, wenyi.A11yRoleTextInput)
		matrixName(t, "DatePicker", "input", dp, "Start date")
		matrixFlags(t, "DatePicker", "collapsed", dp, 0, wenyi.A11yFlagExpanded)
		matrixFocus(t, "DatePicker", win, dp)
		matrixKey(t, "DatePicker", "Down opens calendar", win, 40, 0)
		matrixFlags(t, "DatePicker", "expanded", dp, wenyi.A11yFlagExpanded, 0)
		matrixKey(t, "DatePicker", "Escape closes and restores focus", win, 27, 0)
		matrixFlags(t, "DatePicker", "collapsed after Escape", dp, 0, wenyi.A11yFlagExpanded)
		matrixExpectFocused(t, "DatePicker", "Escape restore", dp, "input")

		matrixRole(t, "TimePicker", "input", tp, wenyi.A11yRoleTextInput)
		matrixName(t, "TimePicker", "input", tp, "Start time")
		matrixFocus(t, "TimePicker", win, tp)
		matrixKey(t, "TimePicker", "Up steps minutes", win, 38, 0)
		if tp.Text() != "14:45" {
			t.Errorf("[TimePicker] Up: expected text 14:45, actual %q", tp.Text())
		}
		matrixKey(t, "TimePicker", "Down steps back", win, 40, 0)
		if tp.Text() != "14:30" {
			t.Errorf("[TimePicker] Down: expected text 14:30, actual %q", tp.Text())
		}
		clickElement(t, win, elementByDebugName(t, win, "mx.tp.clock-icon"))
		matrixFlags(t, "TimePicker", "popup expanded", tp, wenyi.A11yFlagExpanded, 0)
		popup := elementByDebugName(t, win, "mx.tp.popup")
		matrixRole(t, "TimePicker", "popup", popup, wenyi.A11yRoleList)
		matrixName(t, "TimePicker", "popup", popup, "Start time")
		matrixKey(t, "TimePicker", "Escape closes and restores focus", win, 27, 0)
		matrixFlags(t, "TimePicker", "popup collapsed", tp, 0, wenyi.A11yFlagExpanded)
		matrixExpectFocused(t, "TimePicker", "Escape restore", tp, "input")

		matrixRole(t, "ColorPicker", "input", cp, wenyi.A11yRoleTextInput)
		matrixName(t, "ColorPicker", "input", cp, "Accent color")
		swatch := elementByDebugName(t, win, "mx.cp.swatch")
		matrixRole(t, "ColorPicker", "swatch", swatch, wenyi.A11yRoleButton)
		matrixName(t, "ColorPicker", "swatch", swatch, "Choose color")
		matrixFocus(t, "ColorPicker", win, cp)
		clickElement(t, win, swatch)
		matrixFlags(t, "ColorPicker", "popup expanded", cp, wenyi.A11yFlagExpanded, 0)
		matrixRole(t, "ColorPicker", "popup", elementByDebugName(t, win, "mx.cp.popup"), wenyi.A11yRoleGroup)
		matrixKey(t, "ColorPicker", "Escape closes and restores focus", win, 27, 0)
		matrixFlags(t, "ColorPicker", "popup collapsed", cp, 0, wenyi.A11yFlagExpanded)
		matrixExpectFocused(t, "ColorPicker", "Escape restore", cp, "input")
	})

	t.Run("token pickers", func(t *testing.T) {
		kit, win, _, col := newMatrixEnv(t, 760, 620)
		items := []fluent.PickerItem{
			{ID: "react", Label: "React", Description: "UI library", Icon: fluent.IconCode},
			{ID: "rust", Label: "Rust", Description: "Systems language", Icon: fluent.IconLightning},
			{ID: "go", Label: "Go", Description: "Cloud language", Icon: fluent.IconCode},
			{ID: "java", Label: "Java", Description: "Legacy runtime", Disabled: true},
		}
		var tagCtrl, peopleCtrl *fluent.PickerController
		tagPicker := kit.TagPicker(col,
			fluent.PickerTokens(fluent.PickerToken{ID: "react", Label: "React", Icon: fluent.IconCode}),
			fluent.PickerItems(items...), fluent.PickerLabel("Tags"), fluent.PickerPlaceholder("Add tag"),
			fluent.PickerControl(func(c *fluent.PickerController) { tagCtrl = c }),
			fluent.DebugName("mx.tags"))
		peoplePicker := kit.PeoplePicker(col,
			fluent.PickerTokens(fluent.PickerToken{ID: "ada", Label: "Ada Lovelace"}),
			fluent.PickerItems(items...), fluent.PickerLabel("People"), fluent.PickerPlaceholder("Add person"),
			fluent.PickerControl(func(c *fluent.PickerController) { peopleCtrl = c }),
			fluent.DebugName("mx.people"))
		commit(t, win)
		if tagCtrl == nil || peopleCtrl == nil {
			t.Fatal("[TagPicker/PeoplePicker] controller missing")
		}
		matrixRole(t, "TagPicker", "root", tagPicker, wenyi.A11yRoleGroup)
		matrixName(t, "TagPicker", "root", tagPicker, "Tags")
		tagInput := elementByDebugName(t, win, "mx.tags.input")
		matrixRole(t, "TagPicker", "input", tagInput, wenyi.A11yRoleTextInput)
		matrixName(t, "TagPicker", "input", tagInput, "Tags")
		matrixDescription(t, "TagPicker", "input", tagInput, "Add tag")
		matrixRole(t, "TagPicker", "token", elementByDebugName(t, win, "mx.tags.token[0]"), wenyi.A11yRoleGroup)
		matrixName(t, "TagPicker", "token", elementByDebugName(t, win, "mx.tags.token[0]"), "React")
		matrixRole(t, "TagPicker", "remove", elementByDebugName(t, win, "mx.tags.token[0].remove"), wenyi.A11yRoleButton)
		matrixName(t, "TagPicker", "remove", elementByDebugName(t, win, "mx.tags.token[0].remove"), "Remove React")
		matrixFocus(t, "TagPicker", win, tagInput)
		matrixKey(t, "TagPicker", "Down opens suggestions", win, 40, 0)
		matrixFlags(t, "TagPicker", "input expanded", tagInput, wenyi.A11yFlagExpanded, 0)
		popup := elementByDebugName(t, win, "mx.tags.popup")
		matrixRole(t, "TagPicker", "popup", popup, wenyi.A11yRoleList)
		matrixName(t, "TagPicker", "popup", popup, "Tags")
		matrixKey(t, "TagPicker", "Escape closes and restores input focus", win, 27, 0)
		matrixExpectFocused(t, "TagPicker", "Escape restore", tagInput, "input")

		matrixRole(t, "PeoplePicker", "root", peoplePicker, wenyi.A11yRoleGroup)
		matrixName(t, "PeoplePicker", "root", peoplePicker, "People")
		peopleInput := elementByDebugName(t, win, "mx.people.input")
		matrixRole(t, "PeoplePicker", "input", peopleInput, wenyi.A11yRoleTextInput)
		matrixName(t, "PeoplePicker", "input", peopleInput, "People")
		matrixName(t, "PeoplePicker", "token", elementByDebugName(t, win, "mx.people.token[0]"), "Ada Lovelace")
		matrixFocus(t, "PeoplePicker", win, peopleInput)
		matrixKey(t, "PeoplePicker", "Down opens suggestions", win, 40, 0)
		matrixRole(t, "PeoplePicker", "popup", elementByDebugName(t, win, "mx.people.popup"), wenyi.A11yRoleList)
		matrixKey(t, "PeoplePicker", "Escape closes and restores input focus", win, 27, 0)
		matrixExpectFocused(t, "PeoplePicker", "Escape restore", peopleInput, "input")
	})
}

func TestA11yKeyboardMatrixOverlays(t *testing.T) {
	t.Run("content dialog focus trap and restore", func(t *testing.T) {
		kit, win, root, col := newMatrixEnv(t, 720, 520)
		trigger := kit.Button(col, "Open dialog", fluent.DebugName("mx.dialog.trigger"))
		var cancels int
		dialog := kit.ContentDialog(root, "Delete file?", "This action cannot be undone.",
			fluent.ConfirmLabel("Delete"), fluent.CancelLabel("Keep"),
			fluent.OnCancel(func(*wenyi.Element) { cancels++ }), fluent.DebugName("mx.dialog"))
		commit(t, win)
		matrixFocus(t, "ContentDialog", win, trigger)
		if err := dialog.SetOpen(true); err != nil {
			t.Fatalf("[ContentDialog] SetOpen(true): %v", err)
		}
		commit(t, win)
		matrixRole(t, "ContentDialog", "open", dialog, wenyi.A11yRoleDialog)
		matrixName(t, "ContentDialog", "open", dialog, "Delete file?")
		matrixDescription(t, "ContentDialog", "open", dialog, "This action cannot be undone.")
		confirm := elementByDebugName(t, win, "mx.dialog.confirm")
		cancel := elementByDebugName(t, win, "mx.dialog.cancel")
		matrixRole(t, "ContentDialog", "confirm button", confirm, wenyi.A11yRoleButton)
		matrixName(t, "ContentDialog", "confirm button", confirm, "Delete")
		matrixRole(t, "ContentDialog", "cancel button", cancel, wenyi.A11yRoleButton)
		matrixName(t, "ContentDialog", "cancel button", cancel, "Keep")
		// Modal focus trap: Tab traversal stays within the open dialog controls.
		matrixFocus(t, "ContentDialog", win, confirm)
		matrixKey(t, "ContentDialog", "Tab stays in dialog", win, wenyi.KeyTab, 0)
		if !confirm.Focused() && !cancel.Focused() {
			t.Errorf("[ContentDialog] Tab focus trap: expected confirm or cancel focused, actual neither")
		}
		matrixKey(t, "ContentDialog", "Escape cancels", win, 27, 0)
		if dialog.Open() || cancels != 1 {
			t.Errorf("[ContentDialog] Escape: expected closed with one cancel callback, actual open=%v cancels=%d",
				dialog.Open(), cancels)
		}
		matrixExpectFocused(t, "ContentDialog", "Escape restore", trigger, "trigger button")
	})

	t.Run("popover modal focus trap and restore", func(t *testing.T) {
		kit, win, root, col := newMatrixEnv(t, 760, 560)
		before := kit.Button(col, "Before", fluent.DebugName("mx.pop.before"))
		trigger := kit.Button(col, "Open popover", fluent.DebugName("mx.pop.trigger"))
		after := kit.Button(col, "After", fluent.DebugName("mx.pop.after"))
		var dismissed int
		pop := kit.Popover(root,
			fluent.PopoverAnchor(trigger),
			fluent.PopoverContent(func(content *wenyi.Element) {
				kit.Button(content, "Apply", fluent.Width(120), fluent.DebugName("mx.pop.apply"))
			}),
			fluent.PopoverModal(true), fluent.PopoverLabel("Modal details"),
			fluent.PopoverOnDismissed(func() { dismissed++ }),
			fluent.DebugName("mx.pop"))
		commit(t, win)
		matrixFocus(t, "Popover", win, trigger)
		if err := pop.Show(); err != nil {
			t.Fatalf("[Popover] Show: %v", err)
		}
		commit(t, win)
		surface := elementByDebugName(t, win, "mx.pop.surface")
		matrixRole(t, "Popover", "surface", surface, wenyi.A11yRoleDialog)
		matrixName(t, "Popover", "surface", surface, "Modal details")
		apply := elementByDebugName(t, win, "mx.pop.apply")
		if !apply.Focused() {
			t.Errorf("[Popover] modal auto-focus: expected Apply focused, actual focused=false")
		}
		if before.Focusable() || trigger.Focusable() || after.Focusable() {
			t.Errorf("[Popover] focus trap: expected outside controls non-focusable, actual before=%v trigger=%v after=%v",
				before.Focusable(), trigger.Focusable(), after.Focusable())
		}
		matrixKey(t, "Popover", "Tab stays in popover", win, wenyi.KeyTab, 0)
		if !apply.Focused() {
			t.Errorf("[Popover] Tab focus trap: expected Apply focused, actual focused=false")
		}
		matrixKey(t, "Popover", "Escape closes and restores focus", win, 27, 0)
		if pop.Open() || dismissed != 1 {
			t.Errorf("[Popover] Escape: expected closed with one dismiss, actual open=%v dismissed=%d",
				pop.Open(), dismissed)
		}
		matrixExpectFocused(t, "Popover", "Escape restore", trigger, "trigger button")
		if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
			t.Errorf("[Popover] Escape: expected outside controls focusable again, actual before=%v trigger=%v after=%v",
				before.Focusable(), trigger.Focusable(), after.Focusable())
		}
	})

	t.Run("drawer overlay focus trap and restore", func(t *testing.T) {
		kit, win, root, col := newMatrixEnv(t, 800, 600)
		before := kit.Button(col, "Before", fluent.DebugName("mx.drawer.before"))
		trigger := kit.Button(col, "Open drawer", fluent.DebugName("mx.drawer.trigger"))
		after := kit.Button(col, "After", fluent.DebugName("mx.drawer.after"))
		var ctrl *fluent.DrawerController
		drawer := kit.Drawer(root,
			fluent.DrawerRight, fluent.DrawerOverlay,
			fluent.DrawerTitle("Filters"), fluent.DrawerLabel("Filter panel"),
			fluent.DrawerBody(func(body *wenyi.Element) {
				kit.Button(body, "Apply", fluent.ButtonPrimary, fluent.Width(220), fluent.DebugName("mx.drawer.apply"))
			}),
			fluent.Width(320), fluent.DrawerControl(func(c *fluent.DrawerController) { ctrl = c }),
			fluent.DebugName("mx.drawer"))
		commit(t, win)
		if ctrl == nil {
			t.Fatal("[Drawer] controller missing")
		}
		matrixFocus(t, "Drawer", win, before)
		if err := ctrl.Show(); err != nil {
			t.Fatalf("[Drawer] Show: %v", err)
		}
		commit(t, win)
		panel := elementByDebugName(t, win, "mx.drawer.panel")
		matrixRole(t, "Drawer", "panel", panel, wenyi.A11yRoleDialog)
		matrixName(t, "Drawer", "panel", panel, "Filter panel")
		closeBtn := elementByDebugName(t, win, "mx.drawer.close")
		matrixRole(t, "Drawer", "close", closeBtn, wenyi.A11yRoleButton)
		matrixName(t, "Drawer", "close", closeBtn, "Close drawer")
		apply := elementByDebugName(t, win, "mx.drawer.apply")
		if !apply.Focused() {
			t.Errorf("[Drawer] auto-focus: expected Apply focused, actual focused=false")
		}
		if before.Focusable() || trigger.Focusable() || after.Focusable() {
			t.Errorf("[Drawer] focus trap: expected outside controls non-focusable, actual before=%v trigger=%v after=%v",
				before.Focusable(), trigger.Focusable(), after.Focusable())
		}
		matrixKey(t, "Drawer", "Shift+Tab moves to close", win, wenyi.KeyTab, 1)
		if !closeBtn.Focused() {
			t.Errorf("[Drawer] Shift+Tab: expected close button focused, actual focused=false")
		}
		matrixKey(t, "Drawer", "Tab returns to body", win, wenyi.KeyTab, 0)
		if !apply.Focused() {
			t.Errorf("[Drawer] Tab: expected Apply focused, actual focused=false")
		}
		matrixKey(t, "Drawer", "Escape closes and restores focus", win, 27, 0)
		if drawer.Open() {
			t.Errorf("[Drawer] Escape: expected open=false, actual true")
		}
		matrixExpectFocused(t, "Drawer", "Escape restore", before, "previously focused button")
		if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
			t.Errorf("[Drawer] Escape: expected outside controls focusable again, actual before=%v trigger=%v after=%v",
				before.Focusable(), trigger.Focusable(), after.Focusable())
		}
	})

	t.Run("teaching tip and menus", func(t *testing.T) {
		kit, win, root, col := newMatrixEnv(t, 760, 600)
		anchor := kit.Button(col, "Anchor", fluent.DebugName("mx.tip.anchor"))
		var tipCtrl *fluent.TeachingTipController
		tip := kit.TeachingTip(root,
			fluent.TeachingTipAnchor(anchor),
			fluent.TeachingTipTitle("Try this"), fluent.TeachingTipBody("This feature helps you get started."),
			fluent.TeachingTipPrimaryAction("Got it", nil),
			fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { tipCtrl = c }),
			fluent.DebugName("mx.tip"))
		menuTrigger := kit.Button(col, "Open menu", fluent.DebugName("mx.menu.trigger"))
		menu := kit.Menu(col,
			fluent.MenuItems(
				fluent.MenuItem{Label: "New", Accelerator: "Ctrl+N"},
				fluent.MenuItem{Label: "Open", Disabled: true},
				fluent.MenuItem{Label: "Word Wrap", Checkable: true, Checked: true},
				fluent.MenuItem{Label: "Recent", Submenu: []fluent.MenuItem{{Label: "a.txt"}}},
			),
			fluent.MenuLabel("Edit menu"), fluent.DebugName("mx.menu"))
		menuButton := kit.MenuButton(col, "File",
			fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "Open"}, fluent.ContextMenuItem{Label: "Save"}),
			fluent.DebugName("mx.menubutton"))
		split := kit.SplitButton(col, "Send",
			fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "Send later"}),
			fluent.DebugName("mx.split"))
		commit(t, win)
		if tipCtrl == nil {
			t.Fatal("[TeachingTip] controller missing")
		}
		matrixFocus(t, "TeachingTip", win, anchor)
		if err := tip.Show(); err != nil {
			t.Fatalf("[TeachingTip] Show: %v", err)
		}
		commit(t, win)
		surface := elementByDebugName(t, win, "mx.tip.surface")
		matrixRole(t, "TeachingTip", "surface", surface, wenyi.A11yRoleDialog)
		matrixName(t, "TeachingTip", "surface", surface, "Try this")
		matrixDescription(t, "TeachingTip", "surface", surface, "This feature helps you get started.")
		matrixRole(t, "TeachingTip", "primary", elementByDebugName(t, win, "mx.tip.primary"), wenyi.A11yRoleButton)
		matrixName(t, "TeachingTip", "primary", elementByDebugName(t, win, "mx.tip.primary"), "Got it")
		matrixRole(t, "TeachingTip", "close", elementByDebugName(t, win, "mx.tip.close"), wenyi.A11yRoleButton)
		matrixName(t, "TeachingTip", "close", elementByDebugName(t, win, "mx.tip.close"), "Close")
		if !elementByDebugName(t, win, "mx.tip.primary").Focused() {
			t.Errorf("[TeachingTip] auto-focus: expected primary focused, actual focused=false")
		}
		matrixKey(t, "TeachingTip", "Escape dismisses and restores focus", win, 27, 0)
		if tip.Open() {
			t.Errorf("[TeachingTip] Escape: expected open=false, actual true")
		}
		matrixExpectFocused(t, "TeachingTip", "Escape restore", anchor, "anchor button")

		matrixFocus(t, "Menu", win, menuTrigger)
		if err := menu.OpenBelow(menuTrigger); err != nil {
			t.Fatalf("[Menu] OpenBelow: %v", err)
		}
		commit(t, win)
		popup := elementByDebugName(t, win, "mx.menu.popup")
		matrixRole(t, "Menu", "popup", popup, wenyi.A11yRoleMenu)
		matrixName(t, "Menu", "popup", popup, "Edit menu")
		item0 := elementByDebugName(t, win, "mx.menu.item[0]")
		item1 := elementByDebugName(t, win, "mx.menu.item[1]")
		item2 := elementByDebugName(t, win, "mx.menu.item[2]")
		item3 := elementByDebugName(t, win, "mx.menu.item[3]")
		matrixRole(t, "Menu", "item0", item0, wenyi.A11yRoleMenuItem)
		matrixName(t, "Menu", "item0", item0, "New")
		matrixDescription(t, "Menu", "item0", item0, "Ctrl+N")
		matrixFlags(t, "Menu", "disabled item1", item1, wenyi.A11yFlagDisabled, 0)
		matrixFlags(t, "Menu", "checked item2", item2, wenyi.A11yFlagChecked, 0)
		matrixFlags(t, "Menu", "submenu item3 closed", item3, 0, wenyi.A11yFlagExpanded)
		matrixKey(t, "Menu", "Down moves to Word Wrap skipping disabled", win, 40, 0)
		if !item2.Focused() {
			t.Errorf("[Menu] Down: expected Word Wrap focused, actual focused=false")
		}
		matrixKey(t, "Menu", "End moves to Recent", win, 35, 0)
		if !item3.Focused() {
			t.Errorf("[Menu] End: expected Recent focused, actual focused=false")
		}
		matrixKey(t, "Menu", "Right opens submenu", win, 39, 0)
		matrixFlags(t, "Menu", "submenu item3 expanded", item3, wenyi.A11yFlagExpanded, 0)
		matrixKey(t, "Menu", "Left closes submenu", win, 37, 0)
		matrixFlags(t, "Menu", "submenu item3 collapsed", item3, 0, wenyi.A11yFlagExpanded)
		matrixKey(t, "Menu", "Escape closes and restores trigger focus", win, 27, 0)
		if menu.Open() {
			t.Errorf("[Menu] Escape: expected open=false, actual true")
		}
		matrixExpectFocused(t, "Menu", "Escape restore", menuTrigger, "trigger button")

		matrixRole(t, "MenuButton", "trigger", menuButton, wenyi.A11yRoleButton)
		matrixName(t, "MenuButton", "trigger", menuButton, "File")
		matrixFlags(t, "MenuButton", "collapsed", menuButton, 0, wenyi.A11yFlagExpanded)
		matrixFocus(t, "MenuButton", win, menuButton)
		matrixKey(t, "MenuButton", "Enter opens", win, wenyi.KeyEnter, 0)
		matrixFlags(t, "MenuButton", "expanded", menuButton, wenyi.A11yFlagExpanded, 0)
		matrixKey(t, "MenuButton", "Escape closes", win, 27, 0)
		matrixFlags(t, "MenuButton", "collapsed after Escape", menuButton, 0, wenyi.A11yFlagExpanded)

		matrixRole(t, "SplitButton", "root", split, wenyi.A11yRoleGroup)
		matrixName(t, "SplitButton", "root", split, "Send")
		action := elementByDebugName(t, win, "mx.split.action")
		chevron := elementByDebugName(t, win, "mx.split.chevron")
		matrixRole(t, "SplitButton", "action", action, wenyi.A11yRoleButton)
		matrixName(t, "SplitButton", "action", action, "Send")
		matrixRole(t, "SplitButton", "chevron", chevron, wenyi.A11yRoleButton)
		matrixName(t, "SplitButton", "chevron", chevron, "More options")
		matrixFocus(t, "SplitButton", win, chevron)
		matrixKey(t, "SplitButton", "Enter opens", win, wenyi.KeyEnter, 0)
		matrixFlags(t, "SplitButton", "expanded", chevron, wenyi.A11yFlagExpanded, 0)
		matrixKey(t, "SplitButton", "Escape closes and restores focus", win, 27, 0)
		matrixFlags(t, "SplitButton", "collapsed", chevron, 0, wenyi.A11yFlagExpanded)
		matrixExpectFocused(t, "SplitButton", "Escape restore", chevron, "chevron button")
	})

	t.Run("notifications", func(t *testing.T) {
		kit, win, root, _ := newMatrixEnv(t, 760, 600)
		var ctrl *fluent.NotificationManagerController
		mgr := kit.NotificationManager(root,
			fluent.NotificationLabel("App notifications"), fluent.NotificationDismissLabel("Close toast"),
			fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl = c }),
			fluent.DebugName("mx.nm"))
		commit(t, win)
		if ctrl == nil {
			t.Fatal("[NotificationManager] controller missing")
		}
		matrixRole(t, "NotificationManager", "root", mgr.Element(), wenyi.A11yRoleGroup)
		matrixName(t, "NotificationManager", "root", mgr.Element(), "App notifications")
		mgr.Show(fluent.Toast{
			ID: "ok", Title: "Saved", Message: "All changes stored", Tone: fluent.ToastSuccess,
			ActionLabel: "Undo", TimeoutMS: -1,
		})
		mgr.Show(fluent.Toast{
			ID: "err", Title: "Upload failed", Message: "Network unavailable", Tone: fluent.ToastError, TimeoutMS: -1,
		})
		commit(t, win)
		okToast := elementByDebugName(t, win, "mx.nm.toast[ok]")
		errToast := elementByDebugName(t, win, "mx.nm.toast[err]")
		matrixRole(t, "Toast", "success", okToast, wenyi.A11yRoleStatus)
		matrixName(t, "Toast", "success", okToast, "Saved")
		matrixDescription(t, "Toast", "success", okToast, "All changes stored")
		matrixRole(t, "Toast", "error", errToast, wenyi.A11yRoleAlert)
		matrixName(t, "Toast", "error", errToast, "Upload failed")
		matrixDescription(t, "Toast", "error", errToast, "Network unavailable")
		matrixRole(t, "Toast", "dismiss", elementByDebugName(t, win, "mx.nm.toast[ok].dismiss"), wenyi.A11yRoleButton)
		matrixName(t, "Toast", "dismiss", elementByDebugName(t, win, "mx.nm.toast[ok].dismiss"), "Close toast")
		matrixRole(t, "Toast", "action", elementByDebugName(t, win, "mx.nm.toast[ok].action"), wenyi.A11yRoleButton)
		matrixName(t, "Toast", "action", elementByDebugName(t, win, "mx.nm.toast[ok].action"), "Undo")
	})

	t.Run("coachmark", func(t *testing.T) {
		kit, win, root, col := newMatrixEnv(t, 760, 560)
		anchor := kit.Button(col, "Coach anchor", fluent.DebugName("mx.coach.anchor"))
		var ctrl *fluent.TeachingTipController
		coach := kit.Coachmark(root,
			fluent.TeachingTipAnchor(anchor),
			fluent.TeachingTipTitle("Step one"), fluent.TeachingTipBody("Walk through the workflow."),
			fluent.TeachingTipStep(0, 2), fluent.TeachingTipPrimaryAction("Next", nil),
			fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { ctrl = c }),
			fluent.DebugName("mx.coach"))
		commit(t, win)
		if ctrl == nil {
			t.Fatal("[Coachmark] controller missing")
		}
		matrixFocus(t, "Coachmark", win, anchor)
		if err := coach.Show(); err != nil {
			t.Fatalf("[Coachmark] Show: %v", err)
		}
		commit(t, win)
		surface := elementByDebugName(t, win, "mx.coach.surface")
		matrixRole(t, "Coachmark", "surface", surface, wenyi.A11yRoleDialog)
		matrixName(t, "Coachmark", "surface", surface, "Step one")
		matrixDescription(t, "Coachmark", "surface", surface, "Walk through the workflow.")
		if got := debugNodeByName(t, win, "mx.coach.step")["text"]; got != "1 of 2" {
			t.Errorf("[Coachmark] step: expected %q, actual %v", "1 of 2", got)
		}
		matrixKey(t, "Coachmark", "Escape dismisses and restores focus", win, 27, 0)
		if coach.Open() {
			t.Errorf("[Coachmark] Escape: expected open=false, actual true")
		}
		matrixExpectFocused(t, "Coachmark", "Escape restore", anchor, "anchor button")
	})
}

func TestA11yActionAndSnapshot(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("[A11yAction] app.Use: %v", err)
	}
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	var clicks int
	btn := kit.Button(col, "Save", fluent.OnClick(func(*wenyi.Element) { clicks++ }), fluent.DebugName("mx.action.button"))
	commit(t, win)
	matrixRole(t, "A11yAction", "button", btn, wenyi.A11yRoleButton)
	matrixName(t, "A11yAction", "button", btn, "Save")
	if err := app.A11yAction(btn, wenyi.A11yActionFocus, nil); err != nil {
		t.Fatalf("[A11yAction] Focus action: %v", err)
	}
	commit(t, win)
	if !btn.Focused() {
		t.Errorf("[A11yAction] Focus action: expected button focused, actual false")
	}
	if err := app.A11yAction(btn, wenyi.A11yActionActivate, nil); err != nil {
		t.Fatalf("[A11yAction] Activate action: %v", err)
	}
	commit(t, win)
	if clicks != 1 {
		t.Errorf("[A11yAction] Activate action: expected OnClick count 1, actual %d", clicks)
	}
	raw, err := win.DumpA11yJSON()
	if err != nil {
		t.Fatalf("[A11yAction] DumpA11yJSON: %v", err)
	}
	if !strings.Contains(raw, `"name":"Save"`) || !strings.Contains(raw, `"role":2`) {
		t.Errorf("[A11yAction] DumpA11yJSON snapshot missing Button role=2/name=Save: %s", raw)
	}
}

func TestA11yKeyboardMatrixFocusOrderAndRovingTabStops(t *testing.T) {
	kit, win, _, col := newMatrixEnv(t, 760, 520)
	before := kit.Button(col, "Before", fluent.DebugName("mx.order.before"))
	textBox := kit.TextBox(col, "value", fluent.Width(200), fluent.DebugName("mx.order.textbox"))
	checkbox := kit.Checkbox(col, "Remember", false, fluent.DebugName("mx.order.checkbox"))
	kit.Tabs(col, []fluent.TabItem{
		{Label: "One", Content: func(panel *wenyi.Element) { kit.Text(panel, "One body") }},
		{Label: "Two", Content: func(panel *wenyi.Element) { kit.Text(panel, "Two body") }},
		{Label: "Three", Content: func(panel *wenyi.Element) { kit.Text(panel, "Three body") }},
	}, fluent.SelectTab(0), fluent.DebugName("mx.order.tabs"))
	after := kit.Button(col, "After", fluent.DebugName("mx.order.after"))
	commit(t, win)
	matrixFocus(t, "FocusOrder", win, before)
	matrixKey(t, "FocusOrder", "Tab -> TextBox", win, wenyi.KeyTab, 0)
	if !textBox.Focused() {
		t.Errorf("[FocusOrder] Tab #1: expected TextBox focused, actual before=%v textbox=%v checkbox=%v",
			before.Focused(), textBox.Focused(), checkbox.Focused())
	}
	matrixKey(t, "FocusOrder", "Tab -> Checkbox", win, wenyi.KeyTab, 0)
	if !checkbox.Focused() {
		t.Errorf("[FocusOrder] Tab #2: expected Checkbox focused, actual textbox=%v checkbox=%v",
			textBox.Focused(), checkbox.Focused())
	}
	tab0 := elementByDebugName(t, win, "mx.order.tabs.tab[0].button")
	tab1 := elementByDebugName(t, win, "mx.order.tabs.tab[1].button")
	tab2 := elementByDebugName(t, win, "mx.order.tabs.tab[2].button")
	matrixKey(t, "FocusOrder", "Tab -> selected Tabs tab", win, wenyi.KeyTab, 0)
	if !tab0.Focused() {
		t.Errorf("[FocusOrder] Tab #3: expected selected tab0 focused, actual tab0=%v tab1=%v tab2=%v",
			tab0.Focused(), tab1.Focused(), tab2.Focused())
	}
	// Roving tab stop: a single Tab leaves the tablist for the next control.
	matrixKey(t, "FocusOrder", "Tab leaves Tabs to After", win, wenyi.KeyTab, 0)
	if !after.Focused() {
		t.Errorf("[FocusOrder] Tab #4: expected After focused (single roving tab stop), actual tab0=%v tab1=%v tab2=%v after=%v",
			tab0.Focused(), tab1.Focused(), tab2.Focused(), after.Focused())
	}
	matrixKey(t, "FocusOrder", "Shift+Tab returns to selected tab", win, wenyi.KeyTab, 1)
	if !tab0.Focused() {
		t.Errorf("[FocusOrder] Shift+Tab: expected selected tab0 focused, actual tab0=%v after=%v",
			tab0.Focused(), after.Focused())
	}
}
