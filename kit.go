// SPDX-License-Identifier: Apache-2.0

// Package fluent is a modern Microsoft Fluent 2 component kit for the public
// go-wenyi API. It provides explicit light/dark palettes resolved from the
// official @fluentui/tokens web themes, Fluent 2 typography roles, and styled
// native wenyi controls with Canvas overlays where the public core cannot
// express Fluent accent indicators directly.
//
// There is no global registry, ambient palette, or theme switching: every Kit
// owns an explicit Palette value and registers namespaced component definitions
// into one specific App when Install (or App.Use) is called.
package fluent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unicode"

	"github.com/dingtongbin/go-wenyi"
)

// DefaultNamespace is the component namespace used when WithNamespace is not
// supplied. Registered components are named "<namespace>.<component>".
const DefaultNamespace = "fluent"

// Option configures a Kit created with New.
type Option func(*Kit)

// WithNamespace changes the kit name and component namespace. The namespace is
// validated by Install and must be non-empty, contain no whitespace or dots,
// and may use letters, digits, '_' or '-'.
func WithNamespace(namespace string) Option {
	return func(k *Kit) {
		if k != nil {
			k.namespace = strings.TrimSpace(namespace)
		}
	}
}

// WithPalette copies an explicit palette value (LightPalette or DarkPalette, or
// a locally modified copy) into the Kit.
func WithPalette(p Palette) Option {
	return func(k *Kit) {
		if k != nil {
			k.palette = p
		}
	}
}

// WithFontDir sets the directory searched for Segoe UI font files
// (segoeui.ttf, seguisb.ttf, segoeuib.ttf). When empty the Windows Fonts
// directory is used, and missing files fall back to wenyi's default font.
func WithFontDir(dir string) Option {
	return func(k *Kit) {
		if k != nil {
			k.fontDir = dir
		}
	}
}

// runtimeFonts holds font handles loaded into one App context. A zero handle
// means that variant is unavailable and roleStyle falls back to the next face.
type runtimeFonts struct {
	regular  wenyi.Font
	semibold wenyi.Font
	bold     wenyi.Font
	loaded   []string
}

func (rf *runtimeFonts) count() int {
	if rf == nil {
		return 0
	}
	n := 0
	if rf.regular != 0 {
		n++
	}
	if rf.semibold != 0 {
		n++
	}
	if rf.bold != 0 {
		n++
	}
	return n
}

// Kit is an installable Fluent 2 component kit bound to an explicit palette.
// It implements wenyi.Kit. A Kit may be installed on more than one App; each
// Install loads the Segoe UI variants into that App and registers factories
// bound to that App's own font handles and this Kit's palette snapshot.
type Kit struct {
	namespace string
	palette   Palette
	fontDir   string

	mu        sync.RWMutex
	appFonts  map[*wenyi.App]*runtimeFonts
	lastFonts *runtimeFonts
}

// New constructs a Fluent kit. Defaults: namespace "fluent", the official
// webLightTheme palette, and the system Windows Fonts directory for Segoe UI.
func New(options ...Option) *Kit {
	k := &Kit{
		namespace: DefaultNamespace,
		palette:   LightPalette(),
		appFonts:  make(map[*wenyi.App]*runtimeFonts),
	}
	for _, opt := range options {
		if opt != nil {
			opt(k)
		}
	}
	return k
}

// Name returns the kit name, which is also the component namespace ("fluent"
// by default, or the value supplied to WithNamespace).
func (k *Kit) Name() string {
	if k == nil {
		return ""
	}
	return k.namespace
}

// Namespace returns the component namespace used for registered definitions.
func (k *Kit) Namespace() string { return k.Name() }

// Image returns a derived Kit with the same namespace, font directory and
// loaded fonts, but a different explicit palette. The original Kit is
// unchanged; components created by the returned Kit use the new palette.
// The returned Kit has not been installed on any App, so registry factories
// remain those of the installed original until the copy is installed on
// another App (or under another namespace).
func (k *Kit) WithPalette(p Palette) *Kit {
	if k == nil {
		return New(WithPalette(p))
	}
	k.mu.RLock()
	appFonts := k.appFonts
	lastFonts := k.lastFonts
	k.mu.RUnlock()
	return &Kit{
		namespace: k.namespace,
		palette:   p,
		fontDir:   k.fontDir,
		appFonts:  appFonts,
		lastFonts: lastFonts,
	}
}

// Palette returns a copy of the explicit palette owned by this Kit.
func (k *Kit) Palette() Palette {
	if k == nil {
		return LightPalette()
	}
	return k.palette
}

// IsDark reports whether the Kit's palette is the dark Fluent web theme.
func (k *Kit) IsDark() bool { return k != nil && k.palette.Dark }

func validNamespace(ns string) bool {
	if ns == "" || strings.TrimSpace(ns) != ns {
		return false
	}
	for _, r := range ns {
		if unicode.IsSpace(r) || r == '.' {
			return false
		}
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// defaultFontDir returns the Windows Fonts directory when available.
func defaultFontDir() string {
	if runtime.GOOS == "windows" {
		if windir := os.Getenv("WINDIR"); windir != "" {
			dir := filepath.Join(windir, "Fonts")
			if st, err := os.Stat(dir); err == nil && st.IsDir() {
				return dir
			}
		}
		if st, err := os.Stat(`C:\Windows\Fonts`); err == nil && st.IsDir() {
			return `C:\Windows\Fonts`
		}
	}
	return ""
}

// loadSegoeFonts loads the available Segoe UI variants into app. Missing or
// rejected files are skipped so the kit degrades to wenyi's default font.
func loadSegoeFonts(app *wenyi.App, dir string) *runtimeFonts {
	rf := &runtimeFonts{}
	if app == nil {
		return rf
	}
	if dir == "" {
		dir = defaultFontDir()
	}
	load := func(variant, name string) wenyi.Font {
		if dir == "" {
			return 0
		}
		path := filepath.Join(dir, name)
		st, err := os.Stat(path)
		if err != nil || st.IsDir() || st.Size() == 0 {
			return 0
		}
		font, loadErr := app.LoadFontFile(path)
		if loadErr != nil || font == 0 {
			return 0
		}
		rf.loaded = append(rf.loaded, variant+"="+name)
		return font
	}
	rf.regular = load("regular", "segoeui.ttf")
	rf.semibold = load("semibold", "seguisb.ttf")
	rf.bold = load("bold", "segoeuib.ttf")
	return rf
}

// Install implements wenyi.Kit: it loads the optional Segoe UI variants into
// app and registers this kit's namespaced component definitions through the
// public per-App registry. If any definition name already exists, Install
// fails before registering anything.
func (k *Kit) Install(app *wenyi.App) error {
	if k == nil {
		return errors.New("fluent: nil kit")
	}
	if app == nil {
		return errors.New("fluent: Install requires an App")
	}
	if !validNamespace(k.namespace) {
		return fmt.Errorf("fluent: invalid namespace %q", k.namespace)
	}
	defs := k.definitions(nil)
	for _, def := range defs {
		if _, exists := app.ComponentDef(def.Name); exists {
			return fmt.Errorf("fluent: component %q is already registered", def.Name)
		}
	}
	fonts := loadSegoeFonts(app, k.fontDir)
	for _, def := range k.definitions(fonts) {
		if err := app.RegisterComponent(def); err != nil {
			return err
		}
	}
	k.mu.Lock()
	if k.appFonts == nil {
		k.appFonts = make(map[*wenyi.App]*runtimeFonts)
	}
	k.appFonts[app] = fonts
	k.lastFonts = fonts
	k.mu.Unlock()
	return nil
}

// LoadedFontVariants describes the Segoe UI variants loaded during the most
// recent successful Install (for example "regular=segoeui.ttf"). It is empty
// when fonts were unavailable and the kit is using wenyi's default font.
func (k *Kit) LoadedFontVariants() []string {
	if k == nil {
		return nil
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.lastFonts == nil {
		return nil
	}
	return append([]string(nil), k.lastFonts.loaded...)
}

// elementAppMethod resolves whether *wenyi.Element exposes an App() accessor.
// It is evaluated once so the kit works both with bindings that provide the
// helper and with bindings limited to the shared contract.
var elementAppMethod = func() reflect.Value {
	t := reflect.TypeOf((*wenyi.Element)(nil))
	m, ok := t.MethodByName("App")
	if !ok || m.Type.NumIn() != 1 || m.Type.NumOut() != 1 {
		return reflect.Value{}
	}
	if m.Type.Out(0) != reflect.TypeOf((*wenyi.App)(nil)) {
		return reflect.Value{}
	}
	return reflect.ValueOf(m.Func)
}()

func appOfElement(e *wenyi.Element) *wenyi.App {
	if e == nil || !elementAppMethod.IsValid() {
		return nil
	}
	out := elementAppMethod.Call([]reflect.Value{reflect.ValueOf(e)})
	if len(out) != 1 || out[0].IsNil() {
		return nil
	}
	app, _ := out[0].Interface().(*wenyi.App)
	return app
}

// fontsFor returns the font handles loaded for the App owning parent, or the
// most recently installed fonts when ownership cannot be determined (for
// example direct calls before Install, where the default font is used).
func (k *Kit) fontsFor(parent *wenyi.Element) *runtimeFonts {
	if k == nil {
		return nil
	}
	app := appOfElement(parent)
	k.mu.RLock()
	defer k.mu.RUnlock()
	if app != nil {
		if rf, ok := k.appFonts[app]; ok {
			return rf
		}
	}
	return k.lastFonts
}
