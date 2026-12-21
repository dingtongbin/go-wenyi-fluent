// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestRegistryAcceptsPropsValuesPointersAndNil(t *testing.T) {
	app := newTestApp(t, 760, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 760, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(4))

	create := func(name string, options any) *wenyi.Element {
		t.Helper()
		el, err := app.CreateComponent(name, col, options)
		if err != nil {
			t.Fatalf("CreateComponent(%s): %v", name, err)
		}
		if el == nil || !el.Valid() {
			t.Fatalf("CreateComponent(%s) returned invalid element", name)
		}
		return el
	}

	// Pointer options and value options both work.
	b1 := create("fluent.button", fluent.ButtonProps{Label: "Value"})
	b2 := create("fluent.button", &fluent.ButtonProps{Label: "Pointer"})
	if b1.Err() != nil || b2.Err() != nil {
		t.Fatalf("button errors: %v %v", b1.Err(), b2.Err())
	}
	create("fluent.text", fluent.TextProps{Text: "Heading", Role: fluent.Subtitle2, NoWrap: true})
	create("fluent.textbox", fluent.TextBoxProps{Value: "hello", Placeholder: "Name"})
	create("fluent.textarea", fluent.TextAreaProps{Value: "line one", Placeholder: "Notes", Height: 64})
	create("fluent.checkbox", fluent.CheckboxProps{Label: "Accepted", Checked: true})
	create("fluent.radio", fluent.RadioProps{Label: "Option A", Checked: true, Group: 5})
	create("fluent.switch", fluent.SwitchProps{Label: "Enabled", Checked: true})
	create("fluent.toggle", fluent.SwitchProps{Label: "Toggle alias", Checked: false})
	create("fluent.slider", fluent.SliderProps{Value: 40, Min: 0, Max: 100, Step: 5, Width: 220})
	create("fluent.progressbar", fluent.ProgressBarProps{Progress: 0.4, Width: 200})
	create("fluent.spinner", fluent.SpinnerProps{Size: 32})
	create("fluent.badge", fluent.BadgeProps{Text: "New"})
	create("fluent.divider", fluent.DividerProps{})
	create("fluent.card", fluent.CardProps{Size: fluent.SizeMedium, Appearance: fluent.CardFilled})
	create("fluent.surface", fluent.SurfaceProps{})
	create("fluent.row", fluent.StackProps{Gap: 8})
	create("fluent.column", fluent.StackProps{Gap: 6})
	create("fluent.field", fluent.FieldProps{Label: "Field", Hint: "Hint", Control: func(slot *wenyi.Element) {
		_, _ = app.CreateComponent("fluent.textbox", slot, fluent.TextBoxProps{Value: "slot value"})
	}})
	create("fluent.infobar", fluent.InfoBarProps{
		Title: "Info", Message: "Body", Tone: fluent.InfoBarInfo,
		Horizontal: true,
		Action: func(action *wenyi.Element) {
			_, _ = app.CreateComponent("fluent.button", action, fluent.ButtonProps{Label: "Details"})
		},
	})
	create("fluent.tabs", fluent.TabsProps{Tabs: []fluent.TabItem{
		{Label: "One", Closable: true, Content: func(panel *wenyi.Element) {
			_ = wenyi.NewText(panel, "first panel", wenyi.NewStyle(), wenyi.NewTextStyle())
		}},
		{Label: "Two", Content: func(panel *wenyi.Element) {
			_ = wenyi.NewText(panel, "second panel", wenyi.NewStyle(), wenyi.NewTextStyle())
		}},
	}, Closable: true, Overflow: true, OverflowLabel: "More tabs"})
	create("fluent.dialog", fluent.DialogProps{Title: "Dialog", Message: "Dialog body", ConfirmLabel: "Go"})
	create("fluent.tooltip", fluent.TooltipProps{Text: "Tooltip text"})
	create("fluent.term", fluent.TermProps{
		Cols: 20, Rows: 4, CellWidth: 8, CellHeight: 16, Width: 160, Height: 64,
		Background: wenyi.RGB(12, 18, 24), DebugName: "registry.term",
	})
	create("fluent.contextmenu", fluent.ContextMenuProps{
		Items: []fluent.ContextMenuItem{
			{Label: "Open"},
			{Label: "Busy", Disabled: true},
			{Separator: true},
			{Label: "Extract"},
		},
		ItemHeight: 30,
		DebugName:  "registry.contextmenu",
	})
	create("fluent.text", fluent.TextProps{Text: "Selectable", Selectable: true})
	create("fluent.icon", fluent.IconProps{Icon: fluent.IconAdd, Size: fluent.SizeMedium})
	create("fluent.searchbox", fluent.SearchBoxProps{Value: "query", Placeholder: "Search"})
	create("fluent.numberbox", fluent.NumberBoxProps{Value: "12", Min: 0, Max: 100, Step: 1})
	create("fluent.rating", fluent.RatingProps{Value: 3, Max: 5, Step: 1})
	create("fluent.tag", fluent.TagProps{Label: "Chip", Color: fluent.TagBrand})
	create("fluent.avatar", fluent.AvatarProps{Name: "Ada Lovelace"})
	create("fluent.presence", fluent.PresenceProps{State: fluent.PresenceAvailable})
	create("fluent.persona", fluent.PersonaProps{Name: "Ada Lovelace", Secondary: "Engineering"})
	create("fluent.skeleton", fluent.SkeletonProps{Shape: fluent.SkeletonText})
	create("fluent.expander", fluent.ExpanderProps{Header: "Section"})
	create("fluent.accordion", fluent.AccordionProps{Items: []fluent.AccordionItem{{Header: "One"}}})
	create("fluent.pagination", fluent.PaginationProps{PageCount: 5, Current: 1})
	create("fluent.togglebutton", fluent.ToggleButtonProps{Label: "Toggle", Checked: true})
	create("fluent.menubutton", fluent.MenuButtonProps{
		Label: "Menu",
		Items: []fluent.ContextMenuItem{{Label: "Open"}},
	})
	create("fluent.splitbutton", fluent.SplitButtonProps{
		Label: "Split",
		Items: []fluent.ContextMenuItem{{Label: "Save"}},
	})
	create("fluent.compoundbutton", fluent.CompoundButtonProps{Label: "Primary", Secondary: "Secondary"})
	create("fluent.hyperlinkbutton", fluent.HyperlinkButtonProps{Label: "Link"})
	create("fluent.dropdown", fluent.DropdownProps{
		Items: []fluent.DropdownItem{{Label: "One"}, {Label: "Two"}},
	})
	create("fluent.combobox", fluent.ComboboxProps{
		Items: []fluent.ComboboxItem{{Label: "One"}, {Label: "Two"}},
	})
	create("fluent.calendar", fluent.CalendarProps{Value: time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)})
	create("fluent.datepicker", fluent.DatePickerProps{Value: time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)})
	create("fluent.timepicker", fluent.TimePickerProps{Value: time.Date(2000, 1, 1, 14, 30, 0, 0, time.UTC)})
	create("fluent.colorpicker", fluent.ColorPickerProps{Value: wenyi.RGBA(255, 0, 0, 255)})
	create("fluent.tagpicker", fluent.TagPickerProps{
		Tokens: []fluent.PickerToken{{Label: "One"}},
		Items:  []fluent.PickerItem{{Label: "Two"}},
	})
	create("fluent.peoplepicker", fluent.PeoplePickerProps{
		Tokens: []fluent.PickerToken{{Label: "Ada Lovelace"}},
		Items:  []fluent.PickerItem{{Label: "Grace Hopper", Description: "grace@example.com"}},
	})
	create("fluent.menu", fluent.MenuProps{
		Items: []fluent.MenuItem{
			{Label: "New", Icon: fluent.IconAdd, Accelerator: "Ctrl+N"},
			{Separator: true},
			{Label: "More", Submenu: []fluent.MenuItem{{Label: "Nested"}}},
		},
		Label:     "Registry menu",
		DebugName: "registry.menu",
	})
	create("fluent.menubar", fluent.MenuBarProps{
		Items: []fluent.MenuBarItem{
			{Label: "&File", Items: []fluent.MenuItem{{Label: "New"}, {Label: "Exit"}}},
			{Label: "Edit", AccessKey: "e", Items: []fluent.MenuItem{{Label: "Copy"}}},
		},
		Label:     "Registry menu bar",
		DebugName: "registry.menubar",
	})
	create("fluent.commandbar", fluent.CommandBarProps{
		Items: []fluent.CommandBarItem{
			{Label: "Save", Icon: fluent.IconSave, OnClick: func() {}},
			{Separator: true},
			{Label: "Delete", Icon: fluent.IconDelete, Secondary: true},
		},
		Label:     "Registry command bar",
		Width:     320,
		DebugName: "registry.commandbar",
	})
	create("fluent.popover", fluent.PopoverProps{
		Label: "Registry popover",
		Content: func(content *wenyi.Element) {
			_, _ = app.CreateComponent("fluent.text", content, fluent.TextProps{Text: "Popover content"})
		},
		DebugName: "registry.popover",
	})
	create("fluent.flyout", fluent.FlyoutProps{
		Label: "Registry flyout",
		Content: func(content *wenyi.Element) {
			_, _ = app.CreateComponent("fluent.button", content, fluent.ButtonProps{Label: "Flyout action"})
		},
		DebugName: "registry.flyout",
	})
	create("fluent.notificationmanager", fluent.NotificationManagerProps{
		Label:     "Registry notifications",
		Corner:    fluent.ToastBottomRight,
		DebugName: "registry.notificationmanager",
	})
	create("fluent.toast", fluent.ToastProps{
		Label:     "Registry toast",
		DebugName: "registry.toast",
	})
	create("fluent.drawer", fluent.DrawerProps{
		Title: "Registry drawer",
		Body: func(body *wenyi.Element) {
			_, _ = app.CreateComponent("fluent.text", body, fluent.TextProps{Text: "Drawer body"})
		},
		DebugName: "registry.drawer",
	})
	create("fluent.overlaydrawer", fluent.OverlayDrawerProps{
		Side:      fluent.DrawerRight,
		Title:     "Registry overlay drawer",
		DebugName: "registry.overlaydrawer",
	})
	create("fluent.navigationview", fluent.NavigationViewProps{
		Groups: []fluent.NavigationViewGroup{
			{Title: "Main", Items: []fluent.NavigationViewItem{{Label: "Home", Icon: fluent.IconHome}}},
		},
		Title:     "Registry navigation",
		DebugName: "registry.navigationview",
	})
	create("fluent.breadcrumb", fluent.BreadcrumbProps{
		Items: []fluent.BreadcrumbItem{
			{Label: "Home", Icon: fluent.IconHome},
			{Label: "Documents"},
			{Label: "Report"},
		},
		Label:     "Registry breadcrumb",
		DebugName: "registry.breadcrumb",
	})
	create("fluent.teachingtip", fluent.TeachingTipProps{
		Title:       "Registry teaching tip",
		Body:        "Helpful guidance",
		Icon:        fluent.IconInfo,
		PrimaryText: "Got it",
		DebugName:   "registry.teachingtip",
	})
	create("fluent.coachmark", fluent.TeachingTipProps{
		Title:         "Registry coachmark",
		Body:          "Step one",
		SecondaryText: "Back",
		PrimaryText:   "Next",
		StepIndex:     0,
		StepCount:     3,
		DebugName:     "registry.coachmark",
	})
	create("fluent.treeview", fluent.TreeViewProps{
		Nodes: []fluent.TreeNode{
			{ID: "root", Label: "Root", Icon: fluent.IconFolder, Expanded: true, Children: []fluent.TreeNode{
				{ID: "child", Label: "Child", Badge: "2"},
			}},
		},
		Height:    180,
		DebugName: "registry.treeview",
	})
	create("fluent.datagrid", fluent.DataGridProps{
		Columns: []fluent.DataGridColumn{
			{ID: "name", Header: "Name", Width: 160, Sortable: true, Filterable: true, Editable: true, Resizable: true, Reorderable: true, Pinned: fluent.DataGridPinLeft},
			{ID: "size", Header: "Size", Width: 80, Align: wenyi.AlignEnd, Sortable: true},
		},
		Rows:      [][]string{{"alpha.txt", "12 KB"}, {"beta.txt", "48 KB"}},
		Height:    140,
		DebugName: "registry.datagrid",
	})
	create("fluent.scrollarea", fluent.ScrollAreaProps{
		Width: 180, Height: 72, ThumbColor: wenyi.RGB(10, 20, 30), Radius: 4,
		Content: func(content *wenyi.Element) {
			_ = wenyi.NewText(content, "registry scroll", wenyi.NewStyle(), wenyi.NewTextStyle())
		},
		DebugName: "registry.scrollarea",
	})
	create("fluent.scrollbar", fluent.ScrollBarProps{
		Horizontal: true, Value: 0.5, Min: 0, Max: 1,
		TrackColor: wenyi.RGB(1, 2, 3), DebugName: "registry.scrollbar",
	})

	// Nil options are accepted for every registered component.
	for _, name := range app.ComponentNames() {
		el, err := app.CreateComponent(name, col, nil)
		if err != nil {
			t.Errorf("CreateComponent(%s, nil): %v", name, err)
			continue
		}
		if el == nil || !el.Valid() {
			t.Errorf("CreateComponent(%s, nil) returned invalid element", name)
		}
	}
	// Pointer to a zero props value is also accepted.
	if _, err := app.CreateComponent("fluent.button", col, &fluent.ButtonProps{}); err != nil {
		t.Errorf("pointer props rejected: %v", err)
	}

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors recorded: %v", err)
	}
	tree := readTree(t, win)
	for _, marker := range []string{"Value", "Pointer", "Heading", "Accepted", "Option A", "Enabled", "first panel"} {
		if !tree.hasText(marker) {
			t.Errorf("tree is missing text %q", marker)
		}
	}
}

func TestRegistryRejectsUnsupportedOptionsAndUnknownNames(t *testing.T) {
	app := newTestApp(t, 320, 200)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 320, 200)
	root := resetRoot(t, win, kit.Palette().Background2)

	for _, name := range app.ComponentNames() {
		el, err := app.CreateComponent(name, root, "not-a-props-value")
		if err == nil {
			t.Errorf("%s accepted string options", name)
		}
		if el != nil {
			t.Errorf("%s returned element with rejected options", name)
		}
		if err != nil && !strings.Contains(err.Error(), "unsupported options type") {
			t.Errorf("%s error = %v, want unsupported options type", name, err)
		}
	}
	if _, err := app.CreateComponent("fluent.doesnotexist", root, nil); err == nil {
		t.Errorf("unknown component did not fail")
	} else if !strings.Contains(err.Error(), "unknown component") {
		t.Errorf("unknown component error = %v", err)
	}
	// Typed nil pointer is accepted.
	var nilButton *fluent.ButtonProps
	if _, err := app.CreateComponent("fluent.button", root, nilButton); err != nil {
		t.Errorf("typed nil props rejected: %v", err)
	}
}

func TestRegistryCallbacks(t *testing.T) {
	app := newTestApp(t, 480, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 480, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	var clicks int
	btn, err := app.CreateComponent("fluent.button", col, fluent.ButtonProps{
		Label: "Run", OnClick: func(*wenyi.Element) { clicks++ },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := btn.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("button click count = %d, want 1", clicks)
	}

	var toggles []bool
	check, err := app.CreateComponent("fluent.checkbox", col, fluent.CheckboxProps{
		Label: "Check", Checked: true, OnChange: func(v bool) { toggles = append(toggles, v) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := check.Toggle(); err != nil {
		t.Fatalf("checkbox Toggle: %v", err)
	}
	if err := check.SetChecked(true); err != nil {
		t.Fatalf("checkbox SetChecked: %v", err)
	}
	if len(toggles) != 2 || toggles[0] != false || toggles[1] != true {
		t.Fatalf("checkbox callbacks = %v, want [false true]", toggles)
	}

	var switchCalls []bool
	sw, err := app.CreateComponent("fluent.switch", col, fluent.SwitchProps{
		Label: "Switch", Checked: false, OnChange: func(v bool) { switchCalls = append(switchCalls, v) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := sw.Toggle(); err != nil {
		t.Fatal(err)
	}
	if len(switchCalls) != 1 || !switchCalls[0] {
		t.Fatalf("switch callbacks = %v, want [true]", switchCalls)
	}

	var sliderValues []float64
	slider, err := app.CreateComponent("fluent.slider", col, fluent.SliderProps{
		Value: 20, Min: 0, Max: 100, Step: 5, Width: 200,
		OnValueChange: func(v float64) { sliderValues = append(sliderValues, v) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := slider.SetValue(70.0); err != nil {
		t.Fatalf("slider SetValue: %v", err)
	}
	if len(sliderValues) == 0 || sliderValues[len(sliderValues)-1] != 70 {
		t.Fatalf("slider callbacks = %v, want last 70", sliderValues)
	}

	var progressValues []float64
	bar, err := app.CreateComponent("fluent.progressbar", col, fluent.ProgressBarProps{
		Progress: 0.25, Width: 200,
		OnValueChange: func(v float64) { progressValues = append(progressValues, v) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bar.SetProgress(0.75); err != nil {
		t.Fatalf("progressbar SetProgress: %v", err)
	}
	if len(progressValues) == 0 || progressValues[len(progressValues)-1] != 0.75 {
		t.Fatalf("progress callbacks = %v, want last 0.75", progressValues)
	}
}

type tinyKit struct{}

func (tinyKit) Name() string { return "tiny" }

func (tinyKit) Install(app *wenyi.App) error {
	banner := wenyi.ComponentDef{
		Name:    "tiny.banner",
		Summary: "Tiny test kit banner",
		Factory: func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			text := "tiny default"
			if s, ok := options.(string); ok && s != "" {
				text = s
			} else if options != nil {
				if _, ok := options.(string); !ok {
					return nil, fmt.Errorf("tiny.banner: expected string options, got %T", options)
				}
			}
			style := wenyi.NewStyle().Padding(6).Background(wenyi.RGB(0x33, 0x33, 0x33))
			ts := wenyi.NewTextStyle().Color(wenyi.RGB(0xff, 0xff, 0x99)).Size(14).LineHeight(20)
			return wenyi.NewText(parent, "TINY:"+text, style, ts), nil
		},
	}
	pill := wenyi.ComponentDef{
		Name:    "tiny.pill",
		Summary: "Tiny test kit pill",
		Factory: func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			if options != nil {
				if _, ok := options.(int); !ok {
					return nil, fmt.Errorf("tiny.pill: expected int options, got %T", options)
				}
			}
			style := wenyi.NewStyle().PaddingTRBL(2, 8, 2, 8).Background(wenyi.RGB(0x7a, 0x1f, 0x7a)).Radius(999)
			ts := wenyi.NewTextStyle().Color(wenyi.RGB(0xff, 0xff, 0xff)).Size(12).LineHeight(16)
			return wenyi.NewText(parent, "TINY PILL", style, ts), nil
		},
	}
	if err := app.RegisterComponent(banner); err != nil {
		return err
	}
	return app.RegisterComponent(pill)
}

func TestSecondTinyKitComposesWithFluentKit(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install fluent: %v", err)
	}
	if err := app.Use(tinyKit{}); err != nil {
		t.Fatalf("install tiny: %v", err)
	}
	if err := app.Use(tinyKit{}); err == nil {
		t.Fatalf("duplicate tiny kit accepted")
	}
	if got := app.InstalledKits(); len(got) != 2 || got[0] != "fluent" || got[1] != "tiny" {
		t.Fatalf("InstalledKits = %v", got)
	}
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10))

	card := kit.Card(col, fluent.CardFilled, fluent.SizeMedium, fluent.Gap(8))
	title := kit.Text(card, "Mixed kit composition", fluent.Subtitle2)
	_ = title
	// Fluent component created through the App registry.
	regBtn, err := app.CreateComponent("fluent.button", card, fluent.ButtonProps{
		Label: "Registered Fluent button", Appearance: fluent.ButtonPrimary,
	})
	if err != nil {
		t.Fatalf("fluent registry creation: %v", err)
	}
	// Tiny kit component created through the App registry.
	regBanner, err := app.CreateComponent("tiny.banner", col, "from registry")
	if err != nil {
		t.Fatalf("tiny registry creation: %v", err)
	}
	if regBtn.Err() != nil || regBanner.Err() != nil {
		t.Fatalf("element errors: %v / %v", regBtn.Err(), regBanner.Err())
	}
	if _, err := app.CreateComponent("tiny.banner", col, 99); err == nil {
		t.Fatalf("tiny.banner accepted int options")
	}
	// Direct tiny component plus a raw core element.
	if _, err := app.CreateComponent("tiny.pill", card, 1); err != nil {
		t.Fatalf("tiny.pill: %v", err)
	}
	coreText := wenyi.NewText(col, "raw wenyi text", wenyi.NewStyle().Padding(4), wenyi.NewTextStyle().Size(14).LineHeight(20).Color(kit.Palette().Foreground1))
	_ = coreText

	commit(t, win)
	tree := readTree(t, win)
	for _, marker := range []string{
		"Mixed kit composition", "Registered Fluent button", "TINY:from registry", "TINY PILL", "raw wenyi text",
	} {
		if !tree.hasText(marker) {
			t.Errorf("mixed tree is missing %q", marker)
		}
	}
	img := capture(t, win)
	if _, _, ok := img.findColor(layoutOf(t, regBanner), wenyi.RGB(0x33, 0x33, 0x33), 2); !ok {
		t.Errorf("tiny banner background not painted")
	}
	if _, _, ok := img.findColor(layoutOf(t, regBtn), kit.Palette().BrandBackground, 2); !ok {
		t.Errorf("registered Fluent button brand fill not painted")
	}
}
