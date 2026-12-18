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

// fontRegistry maps each installed App to the Segoe UI handles loaded into that
// App. A Kit created with WithPalette shares the registry pointer with its
// source so explicit palette copies keep working with the same App's fonts
// without any package-global fallback.
type fontRegistry struct {
	mu    sync.RWMutex
	byApp map[*wenyi.App]*runtimeFonts
}

func newFontRegistry() *fontRegistry {
	return &fontRegistry{byApp: make(map[*wenyi.App]*runtimeFonts)}
}

func (r *fontRegistry) get(app *wenyi.App) *runtimeFonts {
	if r == nil || app == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.byApp[app]
}

func (r *fontRegistry) set(app *wenyi.App, fonts *runtimeFonts) {
	if r == nil || app == nil {
		return
	}
	r.mu.Lock()
	if r.byApp == nil {
		r.byApp = make(map[*wenyi.App]*runtimeFonts)
	}
	r.byApp[app] = fonts
	r.mu.Unlock()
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

	fonts *fontRegistry // per-App font handles shared by WithPalette copies

	mu        sync.RWMutex
	lastFonts *runtimeFonts
}

// New constructs a Fluent kit. Defaults: namespace "fluent", the official
// webLightTheme palette, and the system Windows Fonts directory for Segoe UI.
func New(options ...Option) *Kit {
	k := &Kit{
		namespace: DefaultNamespace,
		palette:   LightPalette(),
		fonts:     newFontRegistry(),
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

// WithPalette returns a derived Kit with the same namespace, font directory and
// installed-App font registry, but a different explicit palette. The original
// Kit is unchanged; components created by the returned Kit use the new palette
// and resolve fonts deterministically from each parent element's owning App.
func (k *Kit) WithPalette(p Palette) *Kit {
	if k == nil {
		return New(WithPalette(p))
	}
	k.mu.RLock()
	lastFonts := k.lastFonts
	k.mu.RUnlock()
	fonts := k.fonts
	if fonts == nil {
		fonts = newFontRegistry()
	}
	return &Kit{
		namespace: k.namespace,
		palette:   p,
		fontDir:   k.fontDir,
		fonts:     fonts,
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
	if k.fonts == nil {
		k.mu.Lock()
		if k.fonts == nil {
			k.fonts = newFontRegistry()
		}
		k.mu.Unlock()
	}
	k.fonts.set(app, fonts)
	for _, def := range k.definitions(fonts) {
		if err := app.RegisterComponent(def); err != nil {
			return err
		}
	}
	k.mu.Lock()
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

// fontsFor returns the Segoe UI handles loaded for the App owning parent. When
// parent is nil or belongs to an App this Kit (or a WithPalette-derived copy
// sharing its registry) has not installed on, the result is nil and callers
// fall back to wenyi's default font. There is no cross-App or latest-install
// fallback.
func (k *Kit) fontsFor(parent *wenyi.Element) *runtimeFonts {
	if k == nil || parent == nil {
		return nil
	}
	app := parent.App()
	if app == nil {
		return nil
	}
	return k.fonts.get(app)
}
