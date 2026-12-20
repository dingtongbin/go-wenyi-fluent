// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const contextMenuTypeID uint32 = 28

func findTreeKind(node *wenyi.TreeNode, kind string) *wenyi.TreeNode {
	if node == nil {
		return nil
	}
	if node.Kind == kind {
		return node
	}
	for _, child := range node.Children {
		if found := findTreeKind(child, kind); found != nil {
			return found
		}
	}
	return nil
}

func injectPointerEvent(t *testing.T, win *wenyi.Window, eventType int32, x, y float32, button uint32) {
	t.Helper()
	if err := win.InjectPointer(eventType, x, y, button); err != nil {
		t.Fatalf("InjectPointer(%d, %v, %v, %d): %v", eventType, x, y, button, err)
	}
}

func injectRightClick(t *testing.T, win *wenyi.Window, x, y float32) {
	t.Helper()
	injectPointerEvent(t, win, wenyi.PointerMove, x, y, 0)
	injectPointerEvent(t, win, wenyi.PointerDown, x, y, wenyi.PointerButtonRight)
	injectPointerEvent(t, win, wenyi.PointerUp, x, y, wenyi.PointerButtonRight)
}

func injectLeftClick(t *testing.T, win *wenyi.Window, x, y float32) {
	t.Helper()
	injectPointerEvent(t, win, wenyi.PointerMove, x, y, 0)
	injectPointerEvent(t, win, wenyi.PointerDown, x, y, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerUp, x, y, wenyi.PointerButtonLeft)
}

func injectKey(t *testing.T, win *wenyi.Window, key int32, modifiers uint32) {
	t.Helper()
	if err := win.InjectKey(wenyi.KeyDown, key, modifiers); err != nil {
		t.Fatalf("InjectKey(%d, %d): %v", key, modifiers, err)
	}
}

func TestFluentTextSelectableAndDefaultMenu(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	plain := kit.Text(col, "plain text line\nsecond line", fluent.Body1, fluent.Width(220))
	selectable := kit.Text(col, "log line one\nlog line two", fluent.Body1,
		fluent.Width(230), fluent.TextSelectable(true), fluent.DebugName("preview.text"))
	if plain.Err() != nil || selectable.Err() != nil {
		t.Fatalf("Kit.Text errors: plain=%v selectable=%v", plain.Err(), selectable.Err())
	}
	if plain.Selectable() {
		t.Fatal("plain Fluent Text must default to non-selectable")
	}
	if !selectable.Selectable() || !selectable.Focusable() {
		t.Fatalf("selectable Text = selectable:%v focusable:%v, want true/true", selectable.Selectable(), selectable.Focusable())
	}
	requireStatus(t, plain.Copy(), wenyi.StatusUnsupported)
	requireStatus(t, plain.SetSelectionRange(0, 4), wenyi.StatusUnsupported)

	// Registry TextProps.Selectable forwards the same option.
	regText, err := app.CreateComponent("fluent.text", col, fluent.TextProps{Text: "registry selectable", Selectable: true})
	if err != nil {
		t.Fatalf("CreateComponent fluent.text: %v", err)
	}
	if !regText.Selectable() {
		t.Fatal("registry TextProps.Selectable did not enable selection")
	}

	commit(t, win)
	rect := layoutOf(t, selectable)
	if rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("selectable Text layout = %+v", rect)
	}
	const content = "log line one\nlog line two"

	// Drag selection on the opt-in Text.
	injectPointerEvent(t, win, wenyi.PointerMove, rect.X+20, rect.Y+10, 0)
	injectPointerEvent(t, win, wenyi.PointerDown, rect.X+20, rect.Y+10, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerMove, rect.X+120, rect.Y+10, wenyi.PointerButtonLeft)
	if start, end := selectable.SelectionStart(), selectable.SelectionEnd(); start >= end || end > int64(len(content)) {
		t.Fatalf("drag selection = %d..%d, want non-empty within %d", start, end, len(content))
	}
	injectPointerEvent(t, win, wenyi.PointerUp, rect.X+120, rect.Y+10, wenyi.PointerButtonLeft)

	// Ctrl+A selects the whole preview content.
	injectKey(t, win, 'a', 1<<1)
	if selectable.SelectionStart() != 0 || selectable.SelectionEnd() != int64(len(content)) {
		t.Fatalf("Ctrl+A selection = %d..%d, want 0..%d", selectable.SelectionStart(), selectable.SelectionEnd(), len(content))
	}

	// Right-click opens the framework default read-only menu; End+Enter activates
	// Select All and closes the menu.
	injectRightClick(t, win, rect.X+40, rect.Y+10)
	commit(t, win)
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	menuNode := findTreeKind(snap.Root, "context_menu")
	if menuNode == nil {
		t.Fatal("right-click on selectable Fluent Text did not create the default context menu")
	}
	menuEl, err := win.Wrap(menuNode.ID)
	if err != nil {
		t.Fatalf("Wrap default menu: %v", err)
	}
	if !menuEl.Open() || menuEl.ItemCount() != 4 {
		t.Fatalf("default menu open=%v count=%d, want true/4", menuEl.Open(), menuEl.ItemCount())
	}
	for index, want := range []string{"Cut", "Copy", "Paste", "Select All"} {
		if got, err := menuEl.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("default menu item %d = %q err=%v, want %q", index, got, err, want)
		}
	}
	requireStatus(t, plain.Copy(), wenyi.StatusUnsupported)
	// Change selection, then reopen and activate Select All through keyboard.
	if err := selectable.SetSelectionRange(0, 5); err != nil {
		t.Fatalf("SetSelectionRange: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 35, 0) // End
	if got := menuEl.SelectedIndex(); got != 3 {
		t.Fatalf("End selected index = %d, want 3", got)
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	if menuEl.Open() {
		t.Fatal("activating Select All should close the default menu")
	}
	if selectable.SelectionStart() != 0 || selectable.SelectionEnd() != int64(len(content)) {
		t.Fatalf("Select All selection = %d..%d, want 0..%d", selectable.SelectionStart(), selectable.SelectionEnd(), len(content))
	}
	// Plain Text right-click must not open the framework menu.
	plainRect := layoutOf(t, plain)
	injectRightClick(t, win, plainRect.X+20, plainRect.Y+10)
	commit(t, win)
	snap, err = win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot plain: %v", err)
	}
	if node := findTreeKind(snap.Root, "context_menu"); node != nil {
		// The default framework menu remains in the tree after first use but
		// must be closed for plain Text.
		if el, err := win.Wrap(node.ID); err == nil && el.Open() {
			t.Fatal("right-click on plain Fluent Text opened the default context menu")
		}
	}
}

func TestFluentContextMenuOptionsOpenAttachActivateAndDismiss(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	target := wenyi.NewContainer(col, wenyi.NewStyle().
		Width(200).Height(40).Background(kit.Palette().Background1))
	if target.Err() != nil {
		t.Fatalf("target container: %v", target.Err())
	}

	customBackground := wenyi.RGB(250, 251, 252)
	customBorder := wenyi.RGB(10, 20, 30)
	customText := wenyi.RGB(40, 50, 60)
	var activated []int64
	dismissed := 0
	items := []fluent.ContextMenuItem{
		{Label: "打开"},
		{Label: "忙碌", Disabled: true},
		{Separator: true},
		{Label: "解压"},
	}
	menu := kit.ContextMenu(root,
		fluent.ContextMenuItems(items...),
		fluent.ItemHeight(30),
		fluent.Background(customBackground),
		fluent.Border(2, customBorder),
		fluent.Radius(6),
		fluent.TextColor(customText),
		fluent.ContextMenuOnItemActivated(func(index int64) { activated = append(activated, index) }),
		fluent.ContextMenuOnDismissed(func() { dismissed++ }),
		fluent.DebugName("browser.menu"),
	)
	el := menu.Element()
	if el == nil || el.Err() != nil || !el.Valid() {
		t.Fatalf("Kit.ContextMenu: el=%v err=%v", el, el.Err())
	}
	if el.TypeID() != contextMenuTypeID || el.TypeID() != 28 {
		t.Fatalf("ContextMenu type = %d, want 28", el.TypeID())
	}
	if got := el.DebugName(); got != "browser.menu" {
		t.Fatalf("ContextMenu DebugName = %q", got)
	}
	if menu.ItemCount() != 4 || menu.Open() || menu.SelectedIndex() != -1 {
		t.Fatalf("initial menu count=%d open=%v selected=%d", menu.ItemCount(), menu.Open(), menu.SelectedIndex())
	}
	for index, want := range []string{"打开", "忙碌", "", "解压"} {
		if got, err := el.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("ItemText(%d) = %q err=%v, want %q", index, got, err, want)
		}
	}
	style, err := el.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle: %v", err)
	}
	if style.Background != customBackground || style.BorderColor != customBorder ||
		style.BorderWidth[0] != 2 || style.BorderRadius[0] != 6 {
		t.Fatalf("menu style = bg:%v border:%v width:%v radius:%v",
			style.Background, style.BorderColor, style.BorderWidth, style.BorderRadius)
	}

	// OpenAt positions the menu at the explicit scene point and row geometry
	// follows the local item height (separators stay thin).
	if err := menu.OpenAt(20, 80); err != nil {
		t.Fatalf("OpenAt: %v", err)
	}
	commit(t, win)
	if !menu.Open() {
		t.Fatal("menu should be open after OpenAt")
	}
	tree := readTree(t, win)
	menuNodes := tree.findNodes(func(n map[string]any) bool { return n["debug_name"] == "browser.menu" })
	if len(menuNodes) != 1 || nodeTextColor(menuNodes[0]) != customText {
		t.Fatalf("menu tree node text color = %v (nodes=%d), want %v", func() wenyi.Color {
			if len(menuNodes) == 1 {
				return nodeTextColor(menuNodes[0])
			}
			return wenyi.Color{}
		}(), len(menuNodes), customText)
	}
	menuRect := layoutOf(t, el)
	if menuRect.X < 19.5 || menuRect.X > 20.5 || menuRect.Y < 79.5 || menuRect.Y > 80.5 {
		t.Fatalf("menu layout = %+v, want (20, 80)", menuRect)
	}
	row0, err := el.ItemRect(0)
	if err != nil || row0.H != 30 {
		t.Fatalf("row0 rect = %+v err=%v, want height 30", row0, err)
	}
	sepRect, err := el.ItemRect(2)
	if err != nil || sepRect.H != 9 {
		t.Fatalf("separator rect = %+v err=%v, want height 9", sepRect, err)
	}
	// Keyboard navigation skips the disabled row and separator.
	injectKey(t, win, 40, 0) // Down
	if got := menu.SelectedIndex(); got != 0 {
		t.Fatalf("Down selected = %d, want 0", got)
	}
	injectKey(t, win, 40, 0) // Down
	if got := menu.SelectedIndex(); got != 3 {
		t.Fatalf("second Down selected = %d, want 3", got)
	}
	injectKey(t, win, 38, 0) // Up
	if got := menu.SelectedIndex(); got != 0 {
		t.Fatalf("Up selected = %d, want 0", got)
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	if menu.Open() || len(activated) != 1 || activated[0] != 0 || dismissed != 0 {
		t.Fatalf("Enter activation: open=%v activated=%v dismissed=%d", menu.Open(), activated, dismissed)
	}

	// Disabled row click is ignored; enabled row click activates and closes.
	if err := menu.OpenAt(20, 80); err != nil {
		t.Fatalf("OpenAt 2: %v", err)
	}
	commit(t, win)
	row1, err := el.ItemRect(1)
	if err != nil {
		t.Fatalf("row1 rect: %v", err)
	}
	injectLeftClick(t, win, row1.X+row1.W/2, row1.Y+row1.H/2)
	if !menu.Open() || len(activated) != 1 {
		t.Fatalf("disabled click: open=%v activated=%v", menu.Open(), activated)
	}
	row3, err := el.ItemRect(3)
	if err != nil {
		t.Fatalf("row3 rect: %v", err)
	}
	injectLeftClick(t, win, row3.X+row3.W/2, row3.Y+row3.H/2)
	if menu.Open() || len(activated) != 2 || activated[1] != 3 {
		t.Fatalf("enabled click: open=%v activated=%v", menu.Open(), activated)
	}

	// Escape and outside click dismiss; Close does not report dismissal.
	if err := menu.OpenAt(20, 80); err != nil {
		t.Fatalf("OpenAt 3: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0) // Escape
	if menu.Open() || dismissed != 1 {
		t.Fatalf("Escape: open=%v dismissed=%d", menu.Open(), dismissed)
	}
	if err := menu.OpenAt(20, 80); err != nil {
		t.Fatalf("OpenAt 4: %v", err)
	}
	commit(t, win)
	injectLeftClick(t, win, 600, 440)
	if menu.Open() || dismissed != 2 {
		t.Fatalf("outside click: open=%v dismissed=%d", menu.Open(), dismissed)
	}
	if err := menu.OpenAt(20, 80); err != nil {
		t.Fatalf("OpenAt 5: %v", err)
	}
	commit(t, win)
	if err := menu.Close(); err != nil || menu.Open() || dismissed != 2 {
		t.Fatalf("Close: err=%v open=%v dismissed=%d", err, menu.Open(), dismissed)
	}
	if err := menu.OpenAt(20, 80); err != nil {
		t.Fatalf("OpenAt 6: %v", err)
	}
	commit(t, win)
	if err := menu.Dismiss(); err != nil || menu.Open() || dismissed != 3 {
		t.Fatalf("Dismiss: err=%v open=%v dismissed=%d", err, menu.Open(), dismissed)
	}

	// AttachTo opens on right-click with the pointer's scene coordinates.
	commit(t, win)
	targetRect := layoutOf(t, target)
	if err := menu.AttachTo(target); err != nil {
		t.Fatalf("AttachTo: %v", err)
	}
	if target.ContextMenuHandle() != el.Handle() {
		t.Fatalf("attached handle = %d, want %d", target.ContextMenuHandle(), el.Handle())
	}
	injectRightClick(t, win, targetRect.X+30, targetRect.Y+20)
	commit(t, win)
	if !menu.Open() {
		t.Fatal("right-click on target did not open attached ContextMenu")
	}
	attachedRect := layoutOf(t, el)
	if diff := attachedRect.X - (targetRect.X + 30); diff < -1 || diff > 1 {
		t.Fatalf("attached menu x = %v, want %v", attachedRect.X, targetRect.X+30)
	}
	if diff := attachedRect.Y - (targetRect.Y + 20); diff < -1 || diff > 1 {
		t.Fatalf("attached menu y = %v, want %v", attachedRect.Y, targetRect.Y+20)
	}
	injectKey(t, win, 27, 0)
	if dismissed != 4 {
		t.Fatalf("attached menu dismissed = %d, want 4", dismissed)
	}
	if err := target.SetContextMenu(nil); err != nil {
		t.Fatalf("detach: %v", err)
	}
	if target.ContextMenuHandle() != 0 {
		t.Fatalf("detached context menu handle = %d", target.ContextMenuHandle())
	}

	// Dynamic item updates reuse the provider and preserve menu behavior.
	if err := menu.SetItems([]fluent.ContextMenuItem{
		{Label: "重命名"},
		{Separator: true},
		{Label: "删除", Disabled: true},
	}); err != nil {
		t.Fatalf("SetItems: %v", err)
	}
	if menu.ItemCount() != 3 {
		t.Fatalf("updated ItemCount = %d, want 3", menu.ItemCount())
	}
	if got, err := el.ItemText(0); err != nil || got != "重命名" {
		t.Fatalf("updated ItemText(0) = %q err=%v", got, err)
	}
	if err := menu.OpenAt(20, 80); err != nil {
		t.Fatalf("OpenAt updated: %v", err)
	}
	commit(t, win)
	updatedRow, err := el.ItemRect(0)
	if err != nil {
		t.Fatalf("updated row0 rect: %v", err)
	}
	injectLeftClick(t, win, updatedRow.X+updatedRow.W/2, updatedRow.Y+updatedRow.H/2)
	if menu.Open() || len(activated) != 3 || activated[2] != 0 {
		t.Fatalf("updated activation: open=%v activated=%v", menu.Open(), activated)
	}

	// Registry factory, nil options and independent menus keep separate state.
	regEl, err := app.CreateComponent("fluent.contextmenu", col, &fluent.ContextMenuProps{
		Items:     []fluent.ContextMenuItem{{Label: "One"}, {Label: "Two"}},
		DebugName: "registry.contextmenu",
	})
	if err != nil {
		t.Fatalf("CreateComponent fluent.contextmenu: %v", err)
	}
	if regEl.TypeID() != contextMenuTypeID || regEl.ItemCount() != 2 || regEl.DebugName() != "registry.contextmenu" {
		t.Fatalf("registry menu type=%d count=%d debug=%q", regEl.TypeID(), regEl.ItemCount(), regEl.DebugName())
	}
	nilEl, err := app.CreateComponent("fluent.contextmenu", col, nil)
	if err != nil {
		t.Fatalf("CreateComponent fluent.contextmenu nil: %v", err)
	}
	if nilEl.TypeID() != contextMenuTypeID || nilEl.ItemCount() != 0 {
		t.Fatalf("nil options menu type=%d count=%d", nilEl.TypeID(), nilEl.ItemCount())
	}
	if _, err := app.CreateComponent("fluent.contextmenu", col, "bad options"); err == nil {
		t.Fatal("ContextMenu accepted unsupported options")
	}

	// Nil wrapper and stale handles report structured errors.
	var nilMenu *fluent.ContextMenu
	if nilMenu.Element() != nil || nilMenu.Open() || nilMenu.ItemCount() != 0 || nilMenu.SelectedIndex() != -1 {
		t.Fatal("nil ContextMenu accessors returned live state")
	}
	requireStatus(t, nilMenu.OpenAt(1, 2), wenyi.StatusInvalidHandle)
	requireStatus(t, nilMenu.Close(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilMenu.Dismiss(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilMenu.AttachTo(target), wenyi.StatusInvalidHandle)
	requireStatus(t, nilMenu.SetItems(nil), wenyi.StatusInvalidHandle)
	requireStatus(t, nilMenu.SetItemHeight(20), wenyi.StatusInvalidHandle)

	if err := el.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	requireStatus(t, menu.OpenAt(1, 2), wenyi.StatusInvalidHandle)
	requireStatus(t, menu.SetItems(nil), wenyi.StatusInvalidHandle)
	requireStatus(t, menu.AttachTo(target), wenyi.StatusInvalidHandle)
}
