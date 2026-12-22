// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"strings"
	"unicode/utf8"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// IconName is the canonical name of a Fluent System Icon glyph. It is an alias
// for string so a constant can be passed directly to Icon, ButtonProps.Icon,
// BadgeProps.Icon or TabItem.Icon.
type IconName = string

// Canonical Fluent System Icon names. The glyphs map to the Windows system
// Segoe Fluent Icons font (Windows 11) or Segoe MDL2 Assets (Windows 10); when
// neither is installed the kit falls back to Segoe UI Symbol or a deterministic
// Unicode symbol. No font file is bundled.
const (
	IconAdd       IconName = "add"
	IconEdit      IconName = "edit"
	IconDelete    IconName = "delete"
	IconSave      IconName = "save"
	IconMore      IconName = "more"
	IconSettings  IconName = "settings"
	IconSearch    IconName = "search"
	IconDismiss   IconName = "dismiss"
	IconCheckmark IconName = "checkmark"
	IconAccept    IconName = "accept"
	IconCompleted IconName = "completed"
	IconInfo      IconName = "info"
	IconWarning   IconName = "warning"
	IconError     IconName = "error"
	// Solid WinUI 3 InfoBar severity glyphs (Segoe Fluent Icons F136 circle
	// plus F13F info / F13C warning / F13D error / F13E completed glyphs).
	IconCircleSolid      IconName = "circle-solid"
	IconInfoSolid        IconName = "info-solid"
	IconWarningSolid     IconName = "warning-solid"
	IconErrorSolid       IconName = "error-solid"
	IconCompletedSolid   IconName = "completed-solid"
	IconRefresh          IconName = "refresh"
	IconShare            IconName = "share"
	IconMail             IconName = "mail"
	IconPeople           IconName = "people"
	IconPerson           IconName = "person"
	IconPhone            IconName = "phone"
	IconHome             IconName = "home"
	IconDocument         IconName = "document"
	IconFolder           IconName = "folder"
	IconOpenFile         IconName = "open-file"
	IconUpload           IconName = "upload"
	IconDownload         IconName = "download"
	IconSync             IconName = "sync"
	IconCopy             IconName = "copy"
	IconCut              IconName = "cut"
	IconPaste            IconName = "paste"
	IconUndo             IconName = "undo"
	IconRedo             IconName = "redo"
	IconBackspace        IconName = "backspace"
	IconChevronDown      IconName = "chevron-down"
	IconChevronUp        IconName = "chevron-up"
	IconChevronLeft      IconName = "chevron-left"
	IconChevronRight     IconName = "chevron-right"
	IconPlay             IconName = "play"
	IconPause            IconName = "pause"
	IconStop             IconName = "stop"
	IconFavoriteStar     IconName = "favorite-star"
	IconFavoriteStarFill IconName = "favorite-star-fill"
	IconPin              IconName = "pin"
	IconUnpin            IconName = "unpin"
	IconFilter           IconName = "filter"
	IconLink             IconName = "link"
	IconAttach           IconName = "attach"
	IconCamera           IconName = "camera"
	IconMicrophone       IconName = "microphone"
	IconContrast         IconName = "contrast"
	IconBrightness       IconName = "brightness"
	IconClear            IconName = "clear"
	IconRemove           IconName = "remove"
	IconGlobe            IconName = "globe"
	IconCalendar         IconName = "calendar"
	IconClock            IconName = "clock"
	IconHelp             IconName = "help"
	IconLock             IconName = "lock"
	IconUnlock           IconName = "unlock"
	IconPrint            IconName = "print"
	IconFlag             IconName = "flag"
	IconPage             IconName = "page"
	IconOpenPane         IconName = "open-pane"
	IconClosePane        IconName = "close-pane"
	IconSend             IconName = "send"
	IconCode             IconName = "code"
	IconLightning        IconName = "lightning"
	IconSwitch           IconName = "switch"
	IconRename           IconName = "rename"
	IconView             IconName = "view"
	IconZoomIn           IconName = "zoom-in"
	IconZoomOut          IconName = "zoom-out"
	IconFavoriteList     IconName = "favorite-list"
	IconBlocked          IconName = "blocked"
	IconNewFolder        IconName = "new-folder"
	IconPreview          IconName = "preview"
	IconPostUpdate       IconName = "post-update"
	IconSyncFolder       IconName = "sync-folder"
	IconImportant        IconName = "important"
	IconSort             IconName = "sort"
	IconFont             IconName = "font"
	IconFontColor        IconName = "font-color"
)

// IconSet is the explicit icon configuration owned by a Design. It maps
// canonical icon names to Segoe Fluent Icons / Segoe MDL2 Assets code points
// and deterministic Unicode fallbacks, lists the system font files tried
// during Install in preference order, and optionally maps filled variants.
// Filled glyphs/symbols fall back to the regular entry when a name has no
// distinct filled form in the selected font.
type IconSet struct {
	Files         []string
	Glyphs        map[string]rune
	FilledGlyphs  map[string]rune
	Symbols       map[string]string
	FilledSymbols map[string]string
	Aliases       map[string]string
	Legacy        map[string]string
	// Vectors maps canonical icon names to original bundled/caller-supplied
	// vector geometry. When no PUA system icon font is loaded (or UseVectors
	// is true), matching icons render from this vector set instead of relying
	// on host fonts or Unicode symbols. A non-nil empty map disables bundled
	// vectors and keeps the deterministic symbol text fallback.
	Vectors map[string]IconVector
	// UseVectors forces vector rendering even when a PUA system icon font is
	// available, for fully host-independent icon appearance.
	UseVectors bool
}

// DefaultIconSet returns a fresh copy of the official WinUI 3 icon mapping.
// Code points follow the Microsoft Segoe Fluent Icons glyph table (PUA
// E700-E9F9); Segoe MDL2 Assets shares these code points for the listed icons.
func DefaultIconSet() IconSet {
	glyphs := map[string]rune{
		"add":              0xE710,
		"edit":             0xE70F,
		"delete":           0xE74D,
		"save":             0xE74E,
		"more":             0xE712,
		"settings":         0xE713,
		"search":           0xE721,
		"dismiss":          0xE711,
		"checkmark":        0xE73E,
		"accept":           0xE8FB,
		"completed":        0xE930,
		"info":             0xE946,
		"warning":          0xE7BA,
		"error":            0xE783,
		"circlesolid":      0xF136,
		"infosolid":        0xF13F,
		"warningsolid":     0xF13C,
		"errorsolid":       0xF13D,
		"completedsolid":   0xF13E,
		"refresh":          0xE72C,
		"share":            0xE72D,
		"mail":             0xE715,
		"people":           0xE716,
		"person":           0xE77B,
		"phone":            0xE717,
		"home":             0xE80F,
		"document":         0xE8A5,
		"folder":           0xE8B7,
		"openfile":         0xE8E5,
		"upload":           0xE898,
		"download":         0xE896,
		"sync":             0xE895,
		"copy":             0xE8C8,
		"cut":              0xE8C6,
		"paste":            0xE77F,
		"undo":             0xE7A7,
		"redo":             0xE7A6,
		"backspace":        0xE750,
		"chevrondown":      0xE70D,
		"chevronup":        0xE70E,
		"chevronleft":      0xE76B,
		"chevronright":     0xE76C,
		"play":             0xE768,
		"pause":            0xE769,
		"stop":             0xE71A,
		"favoritestar":     0xE734,
		"favoritestarfill": 0xE735,
		"pin":              0xE718,
		"unpin":            0xE77A,
		"filter":           0xE71C,
		"link":             0xE71B,
		"attach":           0xE723,
		"camera":           0xE722,
		"microphone":       0xE720,
		"contrast":         0xE7A1,
		"brightness":       0xE706,
		"clear":            0xE894,
		"remove":           0xE738,
		"globe":            0xE774,
		"calendar":         0xE787,
		"clock":            0xE917,
		"help":             0xE897,
		"lock":             0xE72E,
		"unlock":           0xE785,
		"print":            0xE749,
		"flag":             0xE7C1,
		"page":             0xE7C3,
		"openpane":         0xE8A0,
		"closepane":        0xE89F,
		"send":             0xE724,
		"code":             0xE943,
		"lightning":        0xE945,
		"switch":           0xE8AB,
		"rename":           0xE8AC,
		"view":             0xE890,
		"zoomin":           0xE8A3,
		"zoomout":          0xE71F,
		"favoritelist":     0xE728,
		"blocked":          0xE733,
		"newfolder":        0xE8F4,
		"preview":          0xE8FF,
		"postupdate":       0xE8F3,
		"syncfolder":       0xE8F7,
		"important":        0xE8C9,
		"sort":             0xE8CB,
		"font":             0xE8D2,
		"fontcolor":        0xE8D3,
	}
	// Distinct filled glyphs available in Segoe Fluent Icons / MDL2 Assets.
	// Names without an entry fall back to their regular glyph and symbol.
	filledGlyphs := map[string]rune{
		"favoritestar": 0xE735,
	}
	symbols := map[string]string{
		"add":              "+",
		"edit":             "✎",
		"delete":           "✕",
		"save":             "▣",
		"more":             "…",
		"settings":         "⚙",
		"search":           "⌕",
		"dismiss":          "✕",
		"checkmark":        "✓",
		"accept":           "✓",
		"completed":        "✓",
		"info":             "i",
		"warning":          "!",
		"error":            "×",
		"circlesolid":      "●",
		"infosolid":        "i",
		"warningsolid":     "!",
		"errorsolid":       "×",
		"completedsolid":   "✓",
		"refresh":          "↻",
		"share":            "↗",
		"mail":             "✉",
		"people":           "☺",
		"person":           "☺",
		"phone":            "✆",
		"home":             "⌂",
		"document":         "▤",
		"folder":           "▰",
		"openfile":         "▤",
		"upload":           "↑",
		"download":         "↓",
		"sync":             "↻",
		"copy":             "⧉",
		"cut":              "✂",
		"paste":            "▣",
		"undo":             "↶",
		"redo":             "↷",
		"backspace":        "⌫",
		"chevrondown":      "⌄",
		"chevronup":        "⌃",
		"chevronleft":      "‹",
		"chevronright":     "›",
		"play":             "▸",
		"pause":            "Ⅱ",
		"stop":             "■",
		"favoritestar":     "☆",
		"favoritestarfill": "★",
		"pin":              "📍",
		"unpin":            "○",
		"filter":           "▽",
		"link":             "🔗",
		"attach":           "📎",
		"camera":           "◉",
		"microphone":       "🎤",
		"contrast":         "◐",
		"brightness":       "☀",
		"clear":            "⊗",
		"remove":           "−",
		"globe":            "◎",
		"calendar":         "▦",
		"clock":            "◷",
		"help":             "?",
		"lock":             "▣",
		"unlock":           "▢",
		"print":            "⎙",
		"flag":             "⚑",
		"page":             "▤",
		"openpane":         "◧",
		"closepane":        "◨",
		"send":             "➤",
		"code":             "‹›",
		"lightning":        "ϟ",
		"switch":           "⇄",
		"rename":           "✎",
		"view":             "◉",
		"zoomin":           "⊕",
		"zoomout":          "⊖",
		"favoritelist":     "☰",
		"blocked":          "⊘",
		"newfolder":        "▰+",
		"preview":          "◉",
		"postupdate":       "↻",
		"syncfolder":       "↻",
		"important":        "!",
		"sort":             "↕",
		"font":             "A",
		"fontcolor":        "A",
	}
	filledSymbols := map[string]string{
		"favoritestar": "★",
	}
	aliases := map[string]string{
		"close":          "dismiss",
		"cancel":         "dismiss",
		"delete2":        "delete",
		"ellipsis":       "more",
		"overflow":       "more",
		"check":          "checkmark",
		"tick":           "checkmark",
		"success":        "completed",
		"warningcircle":  "warning",
		"errorcircle":    "error",
		"syncicon":       "sync",
		"user":           "person",
		"profile":        "person",
		"account":        "person",
		"star":           "favoritestar",
		"starfill":       "favoritestarfill",
		"light":          "brightness",
		"dark":           "contrast",
		"moon":           "contrast",
		"sun":            "brightness",
		"plus":           "add",
		"pencil":         "edit",
		"trash":          "delete",
		"trashcan":       "delete",
		"floppy":         "save",
		"arrowclockwise": "refresh",
		"clockwisearrow": "refresh",
		"menu":           "more",
	}
	legacy := map[string]string{
		"+": "add",
		"＋": "add",
		"-": "remove",
		"−": "remove",
		"✎": "edit",
		"✏": "edit",
		"⋯": "more",
		"…": "more",
		"↻": "refresh",
		"⟳": "refresh",
		"◐": "contrast",
		"✓": "checkmark",
		"✔": "checkmark",
		"✕": "dismiss",
		"×": "dismiss",
		"✖": "dismiss",
		"⌫": "backspace",
		"▸": "chevronright",
		"▹": "chevronright",
		"▾": "chevrondown",
		"▴": "chevronup",
		"⚙": "settings",
		"⌂": "home",
		"★": "favoritestarfill",
		"☆": "favoritestar",
	}
	return IconSet{
		Files:         []string{"SegoeIcons.ttf", "segmdl2.ttf", "seguisym.ttf"},
		Glyphs:        glyphs,
		FilledGlyphs:  filledGlyphs,
		Symbols:       symbols,
		FilledSymbols: filledSymbols,
		Aliases:       aliases,
		Legacy:        legacy,
		Vectors:       defaultBundledIconVectors(),
	}
}

func (s IconSet) clone() IconSet {
	out := IconSet{
		Files:         append([]string(nil), s.Files...),
		Glyphs:        make(map[string]rune, len(s.Glyphs)),
		FilledGlyphs:  make(map[string]rune, len(s.FilledGlyphs)),
		Symbols:       make(map[string]string, len(s.Symbols)),
		FilledSymbols: make(map[string]string, len(s.FilledSymbols)),
		Aliases:       make(map[string]string, len(s.Aliases)),
		Legacy:        make(map[string]string, len(s.Legacy)),
		UseVectors:    s.UseVectors,
	}
	for k, v := range s.Glyphs {
		out.Glyphs[k] = v
	}
	for k, v := range s.FilledGlyphs {
		out.FilledGlyphs[k] = v
	}
	for k, v := range s.Symbols {
		out.Symbols[k] = v
	}
	for k, v := range s.FilledSymbols {
		out.FilledSymbols[k] = v
	}
	for k, v := range s.Aliases {
		out.Aliases[k] = v
	}
	for k, v := range s.Legacy {
		out.Legacy[k] = v
	}
	if s.Vectors != nil {
		out.Vectors = make(map[string]IconVector, len(s.Vectors))
		for name, vector := range s.Vectors {
			cp := IconVector{Paths: make([]IconVectorPath, len(vector.Paths))}
			for i, path := range vector.Paths {
				cp.Paths[i] = IconVectorPath{
					Points:      append([]float32(nil), path.Points...),
					Closed:      path.Closed,
					Fill:        path.Fill,
					StrokeWidth: path.StrokeWidth,
				}
			}
			out.Vectors[name] = cp
		}
	}
	return out
}

// normalizeIconKey reduces camelCase, kebab-case and spaced icon names to one
// comparable lowercase key.
func normalizeIconKey(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + ('a' - 'A'))
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// iconCanonical resolves an icon name, alias, legacy symbol or PUA code point
// to a canonical key present in Glyphs. It returns ok=false for arbitrary text
// glyphs, which callers render with the label font.
func (s IconSet) iconCanonical(icon string) (string, bool, rune) {
	if icon == "" {
		return "", false, 0
	}
	if alias, ok := s.Legacy[icon]; ok {
		icon = alias
	}
	key := normalizeIconKey(icon)
	if target, ok := s.Aliases[key]; ok {
		key = target
	}
	if _, ok := s.Glyphs[key]; ok {
		return key, true, 0
	}
	// A single PUA rune is treated as a Segoe Fluent Icons / MDL2 glyph. If it
	// matches a known mapped glyph, prefer the canonical entry so the
	// deterministic symbol fallback remains available when no icon font loads.
	if r, size := utf8.DecodeRuneInString(icon); size == len(icon) && r >= 0xE000 && r <= 0xF8FF {
		for name, glyph := range s.Glyphs {
			if glyph == r {
				return name, true, r
			}
		}
		if strings.TrimSpace(icon) != "" {
			return "", false, r
		}
	}
	return "", false, 0
}

type resolvedIcon struct {
	Text        string
	Font        wenyi.Font
	IsFontGlyph bool
	// UseVector selects the bundled/custom vector asset for rendering.
	UseVector bool
	Vector    IconVector
}

// resolveIcon maps an icon option value to the exact text and font handle used
// to paint it. When a system icon font was loaded the glyph comes from
// Segoe Fluent Icons / Segoe MDL2 Assets; when only Segoe UI Symbol is available
// a symbol from that face is used; otherwise the deterministic Unicode symbol
// is rendered with the label font.
func (k *Kit) resolveIcon(icon string, fonts *runtimeFonts) resolvedIcon {
	return k.resolveIconVariant(icon, IconVariantRegular, fonts)
}

// resolveIconVariant resolves an icon in the requested regular or filled
// variant. Filled names without a distinct filled glyph/symbol fall back to
// the regular mapping so every icon remains renderable.
func (k *Kit) resolveIconVariant(icon string, variant IconVariant, fonts *runtimeFonts) resolvedIcon {
	if icon == "" {
		return resolvedIcon{}
	}
	canonical, mapped, rawPUA := k.design.Icons.iconCanonical(icon)
	if mapped && canonical != "" {
		symbol, hasSymbol := k.design.Icons.Symbols[canonical]
		if variant == IconVariantFilled {
			if filled, ok := k.design.Icons.FilledSymbols[canonical]; ok && filled != "" {
				symbol, hasSymbol = filled, true
			}
		}
		puaFont := fonts != nil && fonts.icon != 0 && fonts.iconMode == iconFontPUA
		if puaFont && !k.design.Icons.UseVectors {
			if variant == IconVariantFilled {
				if glyph, ok := k.design.Icons.FilledGlyphs[canonical]; ok {
					return resolvedIcon{Text: string(glyph), Font: fonts.icon, IsFontGlyph: true}
				}
			}
			if glyph, ok := k.design.Icons.Glyphs[canonical]; ok {
				return resolvedIcon{Text: string(glyph), Font: fonts.icon, IsFontGlyph: true}
			}
		}
		// Bundled/custom vector fallback: used when no PUA icon font is
		// loaded, when only a Unicode symbol font is present, or when
		// IconSet.UseVectors forces host-independent vectors.
		vectorName := canonical
		if variant == IconVariantFilled {
			if _, ok := k.design.Icons.Vectors[canonical+"fill"]; ok {
				vectorName = canonical + "fill"
			}
		}
		if vector, ok := k.design.Icons.Vectors[vectorName]; ok && len(vector.Paths) > 0 {
			font := fonts.fontForWeight(FontWeightRegular)
			if fonts != nil && fonts.icon != 0 && fonts.iconMode == iconFontSymbol {
				font = fonts.icon
			}
			return resolvedIcon{Text: symbol, Font: font, UseVector: true, Vector: vector}
		}
		if fonts != nil && fonts.icon != 0 && hasSymbol && symbol != "" {
			return resolvedIcon{Text: symbol, Font: fonts.icon, IsFontGlyph: true}
		}
		if hasSymbol && symbol != "" {
			return resolvedIcon{Text: symbol, Font: fonts.fontForWeight(FontWeightRegular)}
		}
	}
	if rawPUA != 0 {
		if fonts != nil && fonts.icon != 0 && fonts.iconMode == iconFontPUA && !k.design.Icons.UseVectors {
			return resolvedIcon{Text: string(rawPUA), Font: fonts.icon, IsFontGlyph: true}
		}
		return resolvedIcon{Text: "□", Font: fonts.fontForWeight(FontWeightRegular)}
	}
	// Custom vector-only names do not need a built-in glyph entry: the vector
	// provider is authoritative for unknown names that resolve to geometry.
	if !mapped {
		key := normalizeIconKey(icon)
		if alias, ok := k.design.Icons.Legacy[icon]; ok {
			key = normalizeIconKey(alias)
		}
		if target, ok := k.design.Icons.Aliases[key]; ok {
			key = target
		}
		vectorName := key
		if variant == IconVariantFilled {
			if _, ok := k.design.Icons.Vectors[key+"fill"]; ok {
				vectorName = key + "fill"
			}
		}
		if vector, ok := k.design.Icons.Vectors[vectorName]; ok && len(vector.Paths) > 0 {
			font := fonts.fontForWeight(FontWeightRegular)
			return resolvedIcon{Text: icon, Font: font, UseVector: true, Vector: vector}
		}
	}
	return resolvedIcon{Text: icon, Font: fonts.fontForWeight(FontWeightRegular)}
}

// iconTextStyle builds the text style for a resolved icon with a given pixel
// size, line box and color. Icons inherit the exact line box of their row so
// they center on the same baseline as adjacent labels.
func (k *Kit) iconTextStyle(fonts *runtimeFonts, icon string, size, lineHeight float32, color wenyi.Color) (wenyi.TextStyle, resolvedIcon) {
	resolved := k.resolveIcon(icon, fonts)
	ts := wenyi.NewTextStyle().
		Font(resolved.Font).
		Size(size).
		LineHeight(lineHeight).
		Color(color)
	return ts, resolved
}

// ResolvedIconText reports the glyph text and font family used for an icon
// with this kit's explicit design, without requiring an installed App. It is a
// diagnostic helper for tooling and tests; Font(0) means the fallback text face
// (or the icon face when using a Unicode symbol fallback).
func (k *Kit) ResolvedIconText(icon string) string {
	if k == nil {
		return New().resolveIcon(icon, nil).Text
	}
	return k.resolveIcon(icon, nil).Text
}

// ResolvedIconVariant reports the glyph text used for an icon in the requested
// regular or filled variant without requiring an installed App. Names without
// a distinct filled mapping fall back to the regular glyph/symbol.
func (k *Kit) ResolvedIconVariant(icon string, variant IconVariant) string {
	if k == nil {
		return New().resolveIconVariant(icon, variant, nil).Text
	}
	return k.resolveIconVariant(icon, variant, nil).Text
}
