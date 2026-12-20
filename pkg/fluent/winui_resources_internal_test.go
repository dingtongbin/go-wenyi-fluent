// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

type winUIResourcesRef struct {
	Source struct {
		Repository string   `json:"repository"`
		Commit     string   `json:"commit"`
		Retrieved  string   `json:"retrieved"`
		Files      []string `json:"files"`
	} `json:"source"`
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
}

func loadWinUIResourcesRef(t *testing.T) winUIResourcesRef {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "winui3_resources_ref.json"))
	if err != nil {
		t.Fatalf("read WinUI resources reference: %v", err)
	}
	var ref winUIResourcesRef
	if err := json.Unmarshal(data, &ref); err != nil {
		t.Fatalf("decode WinUI resources reference: %v", err)
	}
	if ref.Source.Repository == "" || len(ref.Source.Commit) != 40 || ref.Source.Retrieved == "" || len(ref.Source.Files) == 0 {
		t.Fatalf("WinUI resources reference is missing provenance: %+v", ref.Source)
	}
	return ref
}

// parseXAMLColor parses a #RGB, #ARGB, #RRGGBB or #AARRGGBB XAML literal into
// the kit's straight RGBA color (XAML stores alpha first).
func parseXAMLColor(t *testing.T, literal string) wenyi.Color {
	t.Helper()
	if !strings.HasPrefix(literal, "#") {
		t.Fatalf("XAML color %q lacks #", literal)
	}
	hex := literal[1:]
	switch len(hex) {
	case 6:
		return wenyi.RGBA(hexByte(t, hex[0:2]), hexByte(t, hex[2:4]), hexByte(t, hex[4:6]), 0xFF)
	case 8:
		return wenyi.RGBA(hexByte(t, hex[2:4]), hexByte(t, hex[4:6]), hexByte(t, hex[6:8]), hexByte(t, hex[0:2]))
	default:
		t.Fatalf("unsupported XAML color literal %q", literal)
		return wenyi.Color{}
	}
}

func hexByte(t *testing.T, s string) uint8 {
	t.Helper()
	var out uint8
	for i := 0; i < len(s); i++ {
		c := s[i]
		var v uint8
		switch {
		case c >= '0' && c <= '9':
			v = c - '0'
		case c >= 'a' && c <= 'f':
			v = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			v = c - 'A' + 10
		default:
			t.Fatalf("bad hex digit %q in %q", c, s)
		}
		out = out<<4 | v
	}
	return out
}

func TestWinUIResourcesMatchOfficialReference(t *testing.T) {
	ref := loadWinUIResourcesRef(t)
	for _, tc := range []struct {
		name  string
		p     Palette
		theme map[string]string
	}{
		{"light", LightPalette(), ref.Light},
		{"dark", DarkPalette(), ref.Dark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := tc.p.WinUI()
			fields := map[string]struct {
				token string
				got   wenyi.Color
			}{
				"TextPrimary":                {"TextFillColorPrimary", res.TextPrimary},
				"TextSecondary":              {"TextFillColorSecondary", res.TextSecondary},
				"TextTertiary":               {"TextFillColorTertiary", res.TextTertiary},
				"TextDisabled":               {"TextFillColorDisabled", res.TextDisabled},
				"TextInverse":                {"TextFillColorInverse", res.TextInverse},
				"LayerFillDefault":           {"LayerFillColorDefault", res.LayerFillDefault},
				"LayerFillAlt":               {"LayerFillColorAlt", res.LayerFillAlt},
				"CardFillDefault":            {"CardBackgroundFillColorDefault", res.CardFillDefault},
				"CardFillSecondary":          {"CardBackgroundFillColorSecondary", res.CardFillSecondary},
				"CardStroke":                 {"CardStrokeColorDefault", res.CardStroke},
				"CardStrokeSolid":            {"CardStrokeColorDefaultSolid", res.CardStrokeSolid},
				"SurfaceStrokeDefault":       {"SurfaceStrokeColorDefault", res.SurfaceStrokeDefault},
				"SurfaceStrokeFlyout":        {"SurfaceStrokeColorFlyout", res.SurfaceStrokeFlyout},
				"DividerStroke":              {"DividerStrokeColorDefault", res.DividerStroke},
				"SolidBackgroundBase":        {"SolidBackgroundFillColorBase", res.SolidBackgroundBase},
				"SolidBackgroundSecondary":   {"SolidBackgroundFillColorSecondary", res.SolidBackgroundSecondary},
				"SolidBackgroundTertiary":    {"SolidBackgroundFillColorTertiary", res.SolidBackgroundTertiary},
				"ControlFillDefault":         {"ControlFillColorDefault", res.ControlFillDefault},
				"ControlFillSecondary":       {"ControlFillColorSecondary", res.ControlFillSecondary},
				"ControlFillTertiary":        {"ControlFillColorTertiary", res.ControlFillTertiary},
				"ControlFillDisabled":        {"ControlFillColorDisabled", res.ControlFillDisabled},
				"ControlStrokeDefault":       {"ControlStrokeColorDefault", res.ControlStrokeDefault},
				"ControlStrokeSecondary":     {"ControlStrokeColorSecondary", res.ControlStrokeSecondary},
				"ControlStrongStrokeDefault": {"ControlStrongStrokeColorDefault", res.ControlStrongStrokeDefault},
				"ControlStrongFillDefault":   {"ControlStrongFillColorDefault", res.ControlStrongFillDefault},
				"SubtleFillSecondary":        {"SubtleFillColorSecondary", res.SubtleFillSecondary},
				"SubtleFillTertiary":         {"SubtleFillColorTertiary", res.SubtleFillTertiary},
				"FocusStrokeOuter":           {"FocusStrokeColorOuter", res.FocusStrokeOuter},
				"FocusStrokeInner":           {"FocusStrokeColorInner", res.FocusStrokeInner},
				"AttentionBackground":        {"SystemFillColorAttentionBackground", res.AttentionBackground},
				"SuccessBackground":          {"SystemFillColorSuccessBackground", res.SuccessBackground},
				"CautionBackground":          {"SystemFillColorCautionBackground", res.CautionBackground},
				"CriticalBackground":         {"SystemFillColorCriticalBackground", res.CriticalBackground},
				"SuccessIcon":                {"SystemFillColorSuccess", res.SuccessIcon},
				"CautionIcon":                {"SystemFillColorCaution", res.CautionIcon},
				"CriticalIcon":               {"SystemFillColorCritical", res.CriticalIcon},
			}
			if len(fields) != len(tc.theme) {
				t.Errorf("WinUIResources field count = %d, reference token count = %d", len(fields), len(tc.theme))
			}
			for field, check := range fields {
				literal, ok := tc.theme[check.token]
				if !ok {
					t.Errorf("reference missing token %q for field %s", check.token, field)
					continue
				}
				want := parseXAMLColor(t, literal)
				if check.got != want {
					t.Errorf("%s %s = %+v, official %s = %+v", tc.name, field, check.got, check.token, want)
				}
			}
		})
	}
	if LightPalette().WinUI() == DarkPalette().WinUI() {
		t.Errorf("light and dark WinUI resources should differ")
	}
}
