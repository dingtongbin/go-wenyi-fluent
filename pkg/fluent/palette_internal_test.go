// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

type refTheme struct {
	raw map[string]map[string]any
}

func loadThemeRef(t *testing.T) refTheme {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "fluent_theme_ref.json"))
	if err != nil {
		t.Fatalf("read theme reference: %v", err)
	}
	var decoded map[string]map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode theme reference: %v", err)
	}
	return refTheme{raw: decoded}
}

func (r refTheme) light() map[string]any { return r.raw["light"] }
func (r refTheme) dark() map[string]any  { return r.raw["dark"] }

var (
	refHexRe  = regexp.MustCompile(`^#([0-9a-fA-F]{6})([0-9a-fA-F]{2})?$`)
	refRGBARe = regexp.MustCompile(`^rgba?\(\s*([0-9.]+)\s*,\s*([0-9.]+)\s*,\s*([0-9.]+)(?:\s*,\s*([0-9.]+))?\s*\)$`)
)

func parseRefColor(t *testing.T, value string) wenyi.Color {
	t.Helper()
	if value == "transparent" {
		return wenyi.Color{}
	}
	if m := refHexRe.FindStringSubmatch(value); m != nil {
		parse := func(s string) uint8 {
			v, err := strconv.ParseUint(s, 16, 8)
			if err != nil {
				t.Fatalf("bad hex %q: %v", value, err)
			}
			return uint8(v)
		}
		hex := m[1]
		alpha := uint8(255)
		if m[2] != "" {
			alpha = parse(m[2])
		}
		return wenyi.RGBA(parse(hex[0:2]), parse(hex[2:4]), parse(hex[4:6]), alpha)
	}
	if m := refRGBARe.FindStringSubmatch(value); m != nil {
		channel := func(s string) uint8 {
			f, err := strconv.ParseFloat(s, 64)
			if err != nil {
				t.Fatalf("bad rgba component in %q: %v", value, err)
			}
			return uint8(math.Round(f))
		}
		alpha := float64(1)
		if m[4] != "" {
			var err error
			alpha, err = strconv.ParseFloat(m[4], 64)
			if err != nil {
				t.Fatalf("bad rgba alpha in %q: %v", value, err)
			}
		}
		return wenyi.RGBA(channel(m[1]), channel(m[2]), channel(m[3]), uint8(math.Floor(alpha*255+0.5)))
	}
	t.Fatalf("unrecognized color literal %q", value)
	return wenyi.Color{}
}

func refColor(t *testing.T, theme map[string]any, token string) (wenyi.Color, string) {
	t.Helper()
	raw, ok := theme[token]
	if !ok {
		t.Fatalf("reference JSON has no token %q", token)
	}
	literal, ok := raw.(string)
	if !ok {
		t.Fatalf("token %q is not a string in reference JSON", token)
	}
	return parseRefColor(t, literal), literal
}

func TestPaletteMatchesOfficialResolvedTokens(t *testing.T) {
	ref := loadThemeRef(t)
	palettes := []struct {
		name  string
		p     Palette
		theme map[string]any
	}{
		{"light", LightPalette(), ref.light()},
		{"dark", DarkPalette(), ref.dark()},
	}
	for _, tc := range palettes {
		t.Run(tc.name, func(t *testing.T) {
			values := paletteTokenValues(tc.p)
			if len(values) < 150 {
				t.Fatalf("expected a broad palette, got %d fields", len(values))
			}
			for token, got := range values {
				want, _ := refColor(t, tc.theme, token)
				if got != want {
					t.Errorf("%s: %s = %+v, official reference = %+v", tc.name, token, got, want)
				}
			}
		})
	}
}

func TestPaletteSpotChecksAndCopySemantics(t *testing.T) {
	light := LightPalette()
	dark := DarkPalette()
	if light.Name != "webLightTheme" || light.Dark {
		t.Fatalf("unexpected light metadata: %+v", light.Name)
	}
	if dark.Name != "webDarkTheme" || !dark.Dark {
		t.Fatalf("unexpected dark metadata: %+v", dark.Name)
	}
	checks := []struct {
		label string
		got   wenyi.Color
		want  string
	}{
		{"light brand web #0F6CBD", light.BrandBackground, "#0f6cbd"},
		{"light brand pressed", light.BrandBackgroundPressed, "#0c3b5e"},
		{"light background1", light.Background1, "#ffffff"},
		{"light foreground1", light.Foreground1, "#242424"},
		{"light stroke1", light.Stroke1, "#d1d1d1"},
		{"light compound background #0F6CBD", light.CompoundBrandBackground, "#0f6cbd"},
		{"light focus stroke", light.StrokeFocus2, "#000000"},
		{"dark brand background #115EA3", dark.BrandBackground, "#115ea3"},
		{"dark brand hover #0F6CBD", dark.BrandBackgroundHover, "#0f6cbd"},
		{"dark compound background #479EF5", dark.CompoundBrandBackground, "#479ef5"},
		{"dark background1 #292929", dark.Background1, "#292929"},
		{"dark background2 #1f1f1f", dark.Background2, "#1f1f1f"},
		{"dark foreground1 #ffffff", dark.Foreground1, "#ffffff"},
		{"dark stroke1 #666666", dark.Stroke1, "#666666"},
		{"dark overlay rgba(0,0,0,0.5)", dark.BackgroundOverlay, "rgba(0,0,0,0.5)"},
	}
	for _, c := range checks {
		want := parseRefColor(t, c.want)
		if c.got != want {
			t.Errorf("%s: got %+v want %+v", c.label, c.got, want)
		}
	}
	// Values are copied: mutating a palette value never affects the factory.
	light.Foreground1 = wenyi.RGB(1, 2, 3)
	if fresh := LightPalette(); fresh.Foreground1 != wenyi.HexColor("#242424") {
		t.Errorf("LightPalette did not return a fresh copy")
	}
	if LightPalette() == DarkPalette() {
		t.Errorf("light and dark palettes unexpectedly compare equal")
	}
}

func refPx(t *testing.T, theme map[string]any, token string) float32 {
	t.Helper()
	raw, ok := theme[token]
	if !ok {
		t.Fatalf("reference JSON has no token %q", token)
	}
	s, ok := raw.(string)
	if !ok {
		t.Fatalf("token %q is not a string", token)
	}
	if strings.HasSuffix(s, "px") {
		s = strings.TrimSuffix(s, "px")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("token %q: %v", token, err)
	}
	return float32(v)
}

func TestOfficialGlobalTokens(t *testing.T) {
	ref := loadThemeRef(t)
	theme := ref.light()

	radii := map[string]float32{
		"borderRadiusNone": RadiusNone, "borderRadiusSmall": RadiusSmall, "borderRadiusMedium": RadiusMedium,
		"borderRadiusLarge": RadiusLarge, "borderRadiusXLarge": RadiusXLarge, "borderRadius2XLarge": Radius2XLarge,
		"borderRadius3XLarge": Radius3XLarge, "borderRadius4XLarge": Radius4XLarge, "borderRadius5XLarge": Radius5XLarge,
		"borderRadius6XLarge": Radius6XLarge,
	}
	for token, got := range radii {
		if want := refPx(t, theme, token); got != want {
			t.Errorf("%s = %v, reference %v", token, got, want)
		}
	}
	if RadiusCircular != 10000 {
		t.Errorf("RadiusCircular = %v, reference 10000", RadiusCircular)
	}

	spacings := map[string]float32{
		"spacingHorizontalNone": SpacingNone, "spacingHorizontalXXS": SpacingXXS, "spacingHorizontalXS": SpacingXS,
		"spacingHorizontalSNudge": SpacingSNudge, "spacingHorizontalS": SpacingS, "spacingHorizontalMNudge": SpacingMNudge,
		"spacingHorizontalM": SpacingM, "spacingHorizontalL": SpacingL, "spacingHorizontalXL": SpacingXL,
		"spacingHorizontalXXL": SpacingXXL, "spacingHorizontalXXXL": SpacingXXXL,
		"spacingVerticalXXS": SpacingXXS, "spacingVerticalM": SpacingM, "spacingVerticalXXXL": SpacingXXXL,
	}
	for token, got := range spacings {
		if want := refPx(t, theme, token); got != want {
			t.Errorf("%s = %v, reference %v", token, got, want)
		}
	}

	strokes := map[string]float32{
		"strokeWidthThin": StrokeThin, "strokeWidthThick": StrokeThick,
		"strokeWidthThicker": StrokeThicker, "strokeWidthThickest": StrokeThickest,
	}
	for token, got := range strokes {
		if want := refPx(t, theme, token); got != want {
			t.Errorf("%s = %v, reference %v", token, got, want)
		}
	}

	fontSizes := map[string]float32{
		"fontSizeBase100": FontSizeBase100, "fontSizeBase200": FontSizeBase200, "fontSizeBase300": FontSizeBase300,
		"fontSizeBase400": FontSizeBase400, "fontSizeBase500": FontSizeBase500, "fontSizeBase600": FontSizeBase600,
		"fontSizeHero700": FontSizeHero700, "fontSizeHero800": FontSizeHero800, "fontSizeHero900": FontSizeHero900,
		"fontSizeHero1000": FontSizeHero1000,
	}
	for token, got := range fontSizes {
		if want := refPx(t, theme, token); got != want {
			t.Errorf("%s = %v, reference %v", token, got, want)
		}
	}

	lineHeights := map[string]float32{
		"lineHeightBase100": LineHeightBase100, "lineHeightBase200": LineHeightBase200,
		"lineHeightBase300": LineHeightBase300, "lineHeightBase400": LineHeightBase400,
		"lineHeightBase500": LineHeightBase500, "lineHeightBase600": LineHeightBase600,
		"lineHeightHero700": LineHeightHero700, "lineHeightHero800": LineHeightHero800,
		"lineHeightHero900": LineHeightHero900, "lineHeightHero1000": LineHeightHero1000,
	}
	for token, got := range lineHeights {
		if want := refPx(t, theme, token); got != want {
			t.Errorf("%s = %v, reference %v", token, got, want)
		}
	}

	weights := map[string]int{
		"fontWeightRegular": FontWeightRegular, "fontWeightMedium": FontWeightMedium,
		"fontWeightSemibold": FontWeightSemibold, "fontWeightBold": FontWeightBold,
	}
	for token, got := range weights {
		want := int(theme[token].(float64))
		if got != want {
			t.Errorf("%s = %d, reference %d", token, got, want)
		}
	}
}

var refVarRe = regexp.MustCompile(`^var\(--([A-Za-z0-9]+)\)$`)

func resolveRefValue(t *testing.T, theme map[string]any, value any) string {
	t.Helper()
	switch v := value.(type) {
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		if m := refVarRe.FindStringSubmatch(v); m != nil {
			raw, ok := theme[m[1]]
			if !ok {
				t.Fatalf("typography variable %q missing in reference theme", m[1])
			}
			return resolveRefValue(t, theme, raw)
		}
		return v
	default:
		t.Fatalf("unexpected typography value type %T", value)
		return ""
	}
}

func TestTypographyRolesMatchOfficialStyles(t *testing.T) {
	ref := loadThemeRef(t)
	theme := ref.light()

	// typography is stored at the top level of the reference JSON, not inside
	// a theme object.
	data, err := os.ReadFile(filepath.Join("testdata", "fluent_theme_ref.json"))
	if err != nil {
		t.Fatal(err)
	}
	var top struct {
		Typography map[string]map[string]any `json:"typography"`
	}
	if err := json.Unmarshal(data, &top); err != nil {
		t.Fatal(err)
	}
	if len(top.Typography) != len(roleSpecs) {
		t.Fatalf("role count mismatch: official %d, kit %d", len(top.Typography), len(roleSpecs))
	}
	parsePx := func(s string) float32 {
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "px"), 64)
		if err != nil {
			t.Fatalf("bad px %q: %v", s, err)
		}
		return float32(v)
	}
	for name, rawRole := range top.Typography {
		role := TextRole(name)
		spec, exists := roleSpecs[role]
		if !exists {
			t.Fatalf("official role %q missing from kit", name)
		}
		size := parsePx(resolveRefValue(t, theme, rawRole["fontSize"]))
		lineHeight := parsePx(resolveRefValue(t, theme, rawRole["lineHeight"]))
		weightValue, err := strconv.Atoi(resolveRefValue(t, theme, rawRole["fontWeight"]))
		if err != nil {
			t.Fatalf("role %s weight: %v", name, err)
		}
		if spec.FontSize != size || spec.LineHeight != lineHeight || spec.Weight != weightValue {
			t.Errorf("role %s: kit %+v, official size=%v line=%v weight=%d", name, spec, size, lineHeight, weightValue)
		}
		if strings.Contains(fmtAny(rawRole["fontFamily"]), "fontFamilyBase") == false {
			t.Errorf("role %s does not use fontFamilyBase: %v", name, rawRole["fontFamily"])
		}
	}
	// Unknown roles fall back to Body1.
	if Typography(TextRole("unknown")).Role != Body1 {
		t.Errorf("unknown role did not fall back to Body1")
	}
}

func fmtAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

var refShadowRe = regexp.MustCompile(`(\d+)(?:px)? (\d+)(?:px)? (\d+)px (rgba\([^)]*\))`)

func TestShadowsMatchOfficialSpec(t *testing.T) {
	ref := loadThemeRef(t)
	for _, tc := range []struct {
		name  string
		p     Palette
		theme map[string]any
	}{
		{"light", LightPalette(), ref.light()},
		{"dark", DarkPalette(), ref.dark()},
	} {
		for _, level := range []int{ShadowLevel2, ShadowLevel4, ShadowLevel8, ShadowLevel16, ShadowLevel28, ShadowLevel64} {
			raw, ok := tc.theme["shadow"+strconv.Itoa(level)]
			if !ok {
				t.Fatalf("missing shadow%d", level)
			}
			// The official CSS shadow is two comma-separated shadows, but each
			// has an rgba() with its own comma; use regex matches instead.
			matches := refShadowRe.FindAllStringSubmatch(raw.(string), -1)
			if len(matches) != 2 {
				t.Fatalf("shadow%d: expected 2 layers, parsed %d from %q", level, len(matches), raw)
			}
			spec := tc.p.Shadow(level)
			layers := []ShadowLayer{spec.Ambient, spec.Key}
			for i, m := range matches {
				ox, _ := strconv.Atoi(m[1])
				oy, _ := strconv.Atoi(m[2])
				blur, _ := strconv.Atoi(m[3])
				layer := layers[i]
				if layer.OffsetX != float32(ox) || layer.OffsetY != float32(oy) || layer.Blur != float32(blur) {
					t.Errorf("%s shadow%d layer %d geometry: got %+v want offset (%d,%d) blur %d", tc.name, level, i, layer, ox, oy, blur)
				}
				if want := parseRefColor(t, m[4]); layer.Color != want {
					t.Errorf("%s shadow%d layer %d color: got %+v want %+v", tc.name, level, i, layer.Color, want)
				}
			}
		}
	}
}
