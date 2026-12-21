// SPDX-License-Identifier: Apache-2.0

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func kitReceiver(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StarExpr:
		id, ok := t.X.(*ast.Ident)
		return ok && id.Name == "Kit"
	case *ast.Ident:
		return t.Name == "Kit"
	default:
		return false
	}
}

func TestGalleryCatalogCoversAllKitComponentConstructors(t *testing.T) {
	nonComponent := map[string]bool{
		"Appearance": true, "Density": true, "Design": true, "HighContrast": true,
		"Install": true, "InstallRuntime": true, "IsDark": true,
		"LoadedFontVariants": true, "LoadedIconFont": true, "Name": true, "Namespace": true,
		"Palette": true, "ReducedMotion": true, "ResolvedIconText": true,
		"ResolvedIconVariant": true, "TextStyle": true, "TextStyleColor": true,
		"WithDensity": true, "WithDesign": true, "WithPalette": true,
	}
	fset := token.NewFileSet()
	entries, err := os.ReadDir("../../pkg/fluent")
	if err != nil {
		t.Fatalf("ReadDir pkg/fluent: %v", err)
	}
	constructors := make([]string, 0, 80)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join("../../pkg/fluent", name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 || !fn.Name.IsExported() {
				continue
			}
			if !kitReceiver(fn.Recv.List[0].Type) || nonComponent[fn.Name.Name] {
				continue
			}
			constructors = append(constructors, fn.Name.Name)
		}
	}
	if len(constructors) < 70 {
		t.Fatalf("found only %d exported Kit component constructors", len(constructors))
	}
	var source strings.Builder
	galleryFiles, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir gallery: %v", err)
	}
	for _, entry := range galleryFiles {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		source.Write(data)
		source.WriteByte('\n')
	}
	text := source.String()
	for _, name := range constructors {
		if !strings.Contains(text, "kit."+name+"(") && !strings.Contains(text, "g.kit."+name+"(") {
			t.Errorf("gallery source does not call exported Kit constructor %s", name)
		}
	}
}

func TestGalleryCatalogRendersDensityLayoutAndPalette(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: sectionCatalogPage})
	tree := commitTree(t, win)
	for _, want := range []string{
		"gallery.catalog.button", "gallery.catalog.iconbutton", "gallery.catalog.togglebutton",
		"gallery.catalog.menubutton", "gallery.catalog.splitbutton", "gallery.catalog.compoundbutton",
		"gallery.catalog.hyperlinkbutton", "gallery.catalog.persona", "gallery.catalog.searchbox",
		"gallery.catalog.numberbox", "gallery.catalog.textbox", "gallery.catalog.textarea",
		"gallery.catalog.infobar", "gallery.catalog.tabs", "gallery.catalog.listview",
		"gallery.catalog.dropdown", "gallery.catalog.combobox", "gallery.catalog.calendar",
		"gallery.catalog.datepicker", "gallery.catalog.timepicker", "gallery.catalog.colorpicker",
		"gallery.catalog.tagpicker", "gallery.catalog.peoplepicker", "gallery.catalog.data.listview",
		"gallery.catalog.treeview", "gallery.catalog.datagrid", "gallery.catalog.breadcrumb",
		"gallery.catalog.commandbar", "gallery.catalog.menubar", "gallery.catalog.expander",
		"gallery.catalog.accordion", "gallery.catalog.pagination", "gallery.catalog.navigationview",
		"gallery.catalog.skeleton", "gallery.catalog.skeletontext", "gallery.catalog.skeletonlistrow",
		"gallery.catalog.skeletoncard", "gallery.catalog.contextmenu", "gallery.catalog.menu",
		"gallery.catalog.popover", "gallery.catalog.flyout", "gallery.catalog.teachingtip",
		"gallery.catalog.coachmark", "gallery.catalog.notificationmanager", "gallery.catalog.toast",
		"gallery.catalog.drawer", "gallery.catalog.overlaydrawer", "gallery.catalog.dialog",
		"gallery.catalog.tooltip", "gallery.catalog.filelist", "gallery.catalog.term",
		"gallery.catalog.view3d", "gallery.catalog.mediaview",
		"gallery.catalog.comfortable.button", "gallery.catalog.comfortable.textbox",
		"gallery.catalog.comfortable.checkbox", "gallery.catalog.comfortable.grid",
		"gallery.catalog.compact.button", "gallery.catalog.compact.textbox",
		"gallery.catalog.compact.checkbox", "gallery.catalog.compact.grid",
		"gallery.catalog.compact.tree", "gallery.catalog.compact.listview",
		"gallery.catalog.compact.commandbar", "gallery.catalog.compact.breadcrumb",
		"gallery.catalog.scrollarea", "gallery.catalog.scrollbar",
		"gallery.catalog.compact.scrollbar",
	} {
		mustRect(t, tree, want)
	}
	// Explicit comfortable vs compact density geometry.
	comfortButton := mustRect(t, tree, "gallery.catalog.comfortable.button")
	compactButton := mustRect(t, tree, "gallery.catalog.compact.button")
	near(t, "comfortable button height", comfortButton.H, 32)
	near(t, "compact button height", compactButton.H, 28)
	comfortHeader := mustRect(t, tree, "gallery.catalog.comfortable.grid.header")
	compactHeader := mustRect(t, tree, "gallery.catalog.compact.grid.header")
	near(t, "comfortable DataGrid header height", comfortHeader.H, 36)
	near(t, "compact DataGrid header height", compactHeader.H, 32)
	comfortRow := mustRect(t, tree, "gallery.catalog.comfortable.grid.row[0]")
	compactRow := mustRect(t, tree, "gallery.catalog.compact.grid.row[0]")
	near(t, "comfortable DataGrid row height", comfortRow.H, 32)
	near(t, "compact DataGrid row height", compactRow.H, 28)

	// No visible catalog node escapes the content viewport horizontally.
	// Overlay roots are hidden scene-root/scrim surfaces until explicitly opened
	// and are not part of the in-flow tile layout.
	content := mustRect(t, tree, "gallery.content")
	hiddenOverlays := []string{
		"gallery.catalog.contextmenu", "gallery.catalog.menu",
		"gallery.catalog.popover", "gallery.catalog.flyout",
		"gallery.catalog.teachingtip", "gallery.catalog.coachmark",
		"gallery.catalog.notificationmanager", "gallery.catalog.toast",
		"gallery.catalog.drawer", "gallery.catalog.overlaydrawer",
		"gallery.catalog.dialog", "gallery.catalog.tooltip",
	}
	for name, r := range treeRects(tree) {
		if !strings.HasPrefix(name, "gallery.catalog.") || r.W <= 0 || r.H <= 0 {
			continue
		}
		hidden := false
		for _, prefix := range hiddenOverlays {
			if name == prefix || strings.HasPrefix(name, prefix+".") {
				hidden = true
				break
			}
		}
		if hidden {
			continue
		}
		if r.X < content.X-1 || r.X+r.W > content.X+content.W+1 {
			t.Errorf("catalog node %s overflows content horizontally: x=%.1f w=%.1f content=[%.1f,%.1f]",
				name, r.X, r.W, content.X, content.X+content.W)
		}
	}
	for name, r := range treeRects(tree) {
		if strings.HasPrefix(name, "tile.catalog.") && !strings.HasSuffix(name, ".demo") {
			if r.X < content.X-1 || r.X+r.W > content.X+content.W+1 {
				t.Errorf("catalog tile %s out of content bounds: x=%.1f w=%.1f", name, r.X, r.W)
			}
		}
	}
	if missing := g.loc.missingKeys(); len(missing) != 0 {
		t.Fatalf("catalog recorded missing catalog keys: %v", missing)
	}

	// Palette toggle rebuilds the catalog page in dark mode and keeps compact
	// density geometry and debug names intact.
	if err := mustRoot(t, g, g.view.paletteButton).Activate(); err != nil {
		t.Fatalf("palette Activate: %v", err)
	}
	g.advance(1.0 / 60.0)
	if !g.sliceBool(keyDark) || g.view.section != mustSectionIndex(sectionCatalogPage) {
		t.Fatalf("palette toggle did not rebuild catalog in dark mode: dark=%v section=%d", g.sliceBool(keyDark), g.view.section)
	}
	tree = commitTree(t, win)
	mustRect(t, tree, "gallery.catalog.compact.button")
	compactButton = mustRect(t, tree, "gallery.catalog.compact.button")
	near(t, "dark compact button height", compactButton.H, 28)
	if !treeHasText(tree, g.loc.T("catalog.actions.title", nil)) {
		t.Fatal("dark catalog missing actions tile title")
	}
}
