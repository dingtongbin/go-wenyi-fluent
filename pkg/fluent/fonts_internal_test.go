// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestPlatformFontDirsPerOS(t *testing.T) {
	win := platformFontDirsFor("windows", `C:\Win`, `C:\Users\a`)
	if len(win) == 0 || win[0] != filepath.Join(`C:\Win`, "Fonts") {
		t.Errorf("windows font dirs = %v", win)
	}
	mac := platformFontDirsFor("darwin", "", "/Users/a")
	if len(mac) < 2 || mac[0] != "/System/Library/Fonts" {
		t.Errorf("darwin font dirs = %v", mac)
	}
	linux := platformFontDirsFor("linux", "", "/home/a")
	foundDejaVu := false
	for _, dir := range linux {
		if dir == "/usr/share/fonts/truetype/dejavu" {
			foundDejaVu = true
		}
	}
	if !foundDejaVu || len(linux) < 4 {
		t.Errorf("linux font dirs = %v", linux)
	}
	android := platformFontDirsFor("android", "", "")
	if len(android) == 0 || android[0] != "/system/fonts" {
		t.Errorf("android font dirs = %v", android)
	}
	ohos := platformFontDirsFor("ohos", "", "")
	if len(ohos) == 0 || ohos[0] != "/system/fonts" {
		t.Errorf("ohos font dirs = %v", ohos)
	}
	if current := platformFontDirs(); len(current) == 0 {
		t.Errorf("platformFontDirs() empty for GOOS %s", runtime.GOOS)
	}
}

func TestPlatformFallbackFilesPerOS(t *testing.T) {
	if files := platformFallbackFilesFor("windows", FontWeightRegular); len(files) != 0 {
		t.Errorf("windows extra fallback = %v, want none (Segoe preference in DefaultFontSpec)", files)
	}
	mac := platformFallbackFilesFor("darwin", FontWeightRegular)
	if len(mac) == 0 || mac[0] != "SFNS.ttf" {
		t.Errorf("darwin regular fallback = %v", mac)
	}
	linux := platformFallbackFilesFor("linux", FontWeightRegular)
	if len(linux) == 0 || linux[0] != "DejaVuSans.ttf" {
		t.Errorf("linux regular fallback = %v", linux)
	}
	linuxBold := platformFallbackFilesFor("linux", FontWeightBold)
	if len(linuxBold) == 0 || linuxBold[0] != "DejaVuSans-Bold.ttf" {
		t.Errorf("linux bold fallback = %v", linuxBold)
	}
	android := platformFallbackFilesFor("android", FontWeightRegular)
	if len(android) == 0 || android[0] != "Roboto-Regular.ttf" {
		t.Errorf("android regular fallback = %v", android)
	}
	androidBold := platformFallbackFilesFor("android", FontWeightBold)
	if len(androidBold) == 0 || androidBold[0] != "Roboto-Bold.ttf" {
		t.Errorf("android bold fallback = %v", androidBold)
	}
	ohos := platformFallbackFilesFor("ohos", FontWeightRegular)
	if len(ohos) == 0 || ohos[0] != "HarmonyOS_Sans_SC_Regular.ttf" {
		t.Errorf("ohos regular fallback = %v", ohos)
	}
}

func TestFontSpecCloneAndSourceWeightRouting(t *testing.T) {
	data := []byte{1, 2, 3}
	src := FontSource{Name: "regular", Data: data}
	spec := FontSpec{}
	spec.addSource(FontWeightRegular, src)
	spec.addSource(FontWeightMedium, FontSource{Name: "medium", Path: "m.ttf"})
	spec.addSource(FontWeightSemibold, FontSource{Name: "semibold", Path: "s.ttf"})
	spec.addSource(FontWeightBold, FontSource{Name: "bold", Path: "b.ttf"})
	if len(spec.RegularSources) != 2 || spec.RegularSources[1].Name != "medium" {
		t.Errorf("regular sources = %+v", spec.RegularSources)
	}
	if len(spec.SemiboldSources) != 1 || spec.SemiboldSources[0].Name != "semibold" {
		t.Errorf("semibold sources = %+v", spec.SemiboldSources)
	}
	if len(spec.BoldSources) != 1 || spec.BoldSources[0].Name != "bold" {
		t.Errorf("bold sources = %+v", spec.BoldSources)
	}
	cloned := spec.clone()
	cloned.RegularSources[0].Data[0] = 9
	if spec.RegularSources[0].Data[0] != 1 {
		t.Errorf("FontSpec.clone shared source data")
	}
}

func TestFontWeightFallbackChain(t *testing.T) {
	// Missing semibold/bold faces fall back to the next lighter loaded face.
	rf := &runtimeFonts{regular: 11}
	if got := rf.fontForWeight(FontWeightSemibold); got != 11 {
		t.Errorf("semibold fallback = %v, want regular", got)
	}
	if got := rf.fontForWeight(FontWeightBold); got != 11 {
		t.Errorf("bold fallback = %v, want regular", got)
	}
	rf.semibold = 22
	if got := rf.fontForWeight(FontWeightBold); got != 22 {
		t.Errorf("bold fallback = %v, want semibold", got)
	}
	if got := rf.fontForWeight(FontWeightSemibold); got != 22 {
		t.Errorf("semibold = %v, want semibold", got)
	}
	rf.bold = 33
	if got := rf.fontForWeight(FontWeightBold); got != 33 {
		t.Errorf("bold = %v, want bold", got)
	}
	var nilFonts *runtimeFonts
	if got := nilFonts.fontForWeight(FontWeightBold); got != 0 {
		t.Errorf("nil fonts weight = %v, want 0 (wenyi default)", got)
	}
}
