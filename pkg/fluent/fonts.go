// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// platformFontDirs returns the ordered platform font directories used when no
// explicit WithFontDir is configured. Only directories that exist on the host
// contribute loaded files; the list is value data for the current GOOS.
func platformFontDirs() []string {
	home, _ := os.UserHomeDir()
	return platformFontDirsFor(runtime.GOOS, os.Getenv("WINDIR"), home)
}

func platformFontDirsFor(goos, windir, home string) []string {
	var dirs []string
	add := func(dir string) {
		if dir == "" {
			return
		}
		for _, existing := range dirs {
			if existing == dir {
				return
			}
		}
		dirs = append(dirs, dir)
	}
	switch goos {
	case "windows":
		if windir == "" {
			windir = `C:\Windows`
		}
		add(filepath.Join(windir, "Fonts"))
		add(`C:\Windows\Fonts`)
	case "darwin":
		add("/System/Library/Fonts")
		add("/Library/Fonts")
		if home != "" {
			add(filepath.Join(home, "Library", "Fonts"))
		}
	case "android", "ohos":
		add("/system/fonts")
		if home != "" {
			add(filepath.Join(home, ".fonts"))
		}
	default:
		// Linux and other Unix-like hosts.
		add("/usr/share/fonts/truetype/dejavu")
		add("/usr/share/fonts/truetype/liberation")
		add("/usr/share/fonts/truetype/noto")
		add("/usr/share/fonts/truetype")
		add("/usr/share/fonts")
		add("/usr/local/share/fonts")
		if home != "" {
			add(filepath.Join(home, ".local", "share", "fonts"))
			add(filepath.Join(home, ".fonts"))
		}
	}
	return dirs
}

// platformFallbackFiles returns the platform UI font fallback file names for a
// typography weight after the configured FontSpec files. Windows keeps its
// Segoe UI Variable / Segoe UI preference in DefaultFontSpec and has no extra
// fallback list.
func platformFallbackFiles(weight int) []string {
	return platformFallbackFilesFor(runtime.GOOS, weight)
}

func platformFallbackFilesFor(goos string, weight int) []string {
	switch goos {
	case "windows":
		return nil
	case "darwin":
		if weight >= FontWeightBold || weight >= FontWeightSemibold {
			return []string{"SFNS.ttf", "Helvetica.ttc", "HelveticaNeue.ttc"}
		}
		return []string{"SFNS.ttf", "SFNSRounded.ttf", "Helvetica.ttc", "HelveticaNeue.ttc"}
	case "android":
		switch {
		case weight >= FontWeightBold:
			return []string{"Roboto-Bold.ttf", "Roboto-Medium.ttf", "Roboto-Regular.ttf", "DroidSans.ttf"}
		case weight >= FontWeightSemibold:
			return []string{"Roboto-Medium.ttf", "Roboto-Bold.ttf", "Roboto-Regular.ttf", "DroidSans.ttf"}
		default:
			return []string{"Roboto-Regular.ttf", "RobotoStatic-Regular.ttf", "DroidSans.ttf"}
		}
	case "ohos":
		switch {
		case weight >= FontWeightBold:
			return []string{"HarmonyOS_Sans_SC_Bold.ttf", "HarmonyOS_Sans_Bold.ttf", "Roboto-Bold.ttf"}
		case weight >= FontWeightSemibold:
			return []string{"HarmonyOS_Sans_SC_Medium.ttf", "HarmonyOS_Sans_SC_Bold.ttf", "HarmonyOS_Sans_Medium.ttf", "Roboto-Medium.ttf"}
		default:
			return []string{"HarmonyOS_Sans_SC_Regular.ttf", "HarmonyOS_Sans_Regular.ttf", "Roboto-Regular.ttf"}
		}
	default:
		// Linux and other Unix-like hosts.
		switch {
		case weight >= FontWeightBold:
			return []string{"DejaVuSans-Bold.ttf", "LiberationSans-Bold.ttf", "NotoSans-Bold.ttf", "DejaVuSans.ttf"}
		case weight >= FontWeightSemibold:
			return []string{"DejaVuSans-Bold.ttf", "LiberationSans-Bold.ttf", "NotoSans-SemiBold.ttf", "NotoSans-Bold.ttf", "DejaVuSans.ttf"}
		default:
			return []string{"DejaVuSans.ttf", "LiberationSans-Regular.ttf", "NotoSans-Regular.ttf", "NotoSansUI-Regular.ttf", "FreeSans.ttf"}
		}
	}
}

// loadRuntimeFonts loads explicit font sources, configured platform/system
// font files and the platform UI fallback chain for text weights, plus the
// configured icon font files. Missing or rejected entries are skipped so text
// degrades predictably to the next face and finally to wenyi's default font.
func loadRuntimeFonts(app *wenyi.App, dir string, design Design) *runtimeFonts {
	rf := &runtimeFonts{}
	if app == nil {
		return rf
	}
	roots := platformFontDirs()
	if dir != "" {
		roots = []string{dir}
	}
	loadFile := func(variant, path, label string) wenyi.Font {
		if path == "" {
			return 0
		}
		st, err := os.Stat(path)
		if err != nil || st.IsDir() || st.Size() == 0 {
			return 0
		}
		font, loadErr := app.LoadFontFile(path)
		if loadErr != nil || font == 0 {
			return 0
		}
		if label == "" {
			label = filepath.Base(path)
		}
		rf.loaded = append(rf.loaded, variant+"="+label)
		return font
	}
	loadSource := func(variant string, source FontSource) wenyi.Font {
		label := strings.TrimSpace(source.Name)
		if len(source.Data) > 0 {
			if label == "" {
				label = "bytes"
			}
			font, err := app.LoadFontBytes(source.Data)
			if err == nil && font != 0 {
				rf.loaded = append(rf.loaded, variant+"="+label)
				return font
			}
		}
		if source.Path != "" {
			pathLabel := label
			if pathLabel == "" || (len(source.Data) > 0 && pathLabel == "bytes") {
				pathLabel = filepath.Base(source.Path)
			}
			return loadFile(variant, source.Path, pathLabel)
		}
		return 0
	}
	loadEntry := func(variant, entry string) wenyi.Font {
		if entry == "" {
			return 0
		}
		if filepath.IsAbs(entry) || strings.ContainsAny(entry, `/\`) {
			return loadFile(variant, entry, filepath.Base(entry))
		}
		for _, root := range roots {
			if root == "" {
				continue
			}
			if font := loadFile(variant, filepath.Join(root, entry), entry); font != 0 {
				return font
			}
		}
		return 0
	}
	loadWeight := func(variant string, sources []FontSource, files, fallback []string) wenyi.Font {
		for _, source := range sources {
			if font := loadSource(variant, source); font != 0 {
				return font
			}
		}
		for _, entry := range files {
			if font := loadEntry(variant, entry); font != 0 {
				return font
			}
		}
		for _, entry := range fallback {
			if font := loadEntry(variant, entry); font != 0 {
				return font
			}
		}
		return 0
	}

	rf.regular = loadWeight("regular", design.Fonts.RegularSources, design.Fonts.RegularFiles,
		platformFallbackFiles(FontWeightRegular))
	rf.semibold = loadWeight("semibold", design.Fonts.SemiboldSources, design.Fonts.SemiboldFiles,
		platformFallbackFiles(FontWeightSemibold))
	rf.bold = loadWeight("bold", design.Fonts.BoldSources, design.Fonts.BoldFiles,
		platformFallbackFiles(FontWeightBold))

	for _, name := range design.Icons.Files {
		if name == "" {
			continue
		}
		if font := loadEntry("icons", name); font != 0 {
			rf.icon = font
			rf.iconFile = name
			lower := strings.ToLower(name)
			if strings.Contains(lower, "seguisym") {
				rf.iconMode = iconFontSymbol
			} else {
				rf.iconMode = iconFontPUA
			}
			break
		}
	}
	return rf
}
