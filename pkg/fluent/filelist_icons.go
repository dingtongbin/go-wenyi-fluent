// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"sync"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// fileIconSet holds the two shared shell icon textures for one App. Folder
// rows draw folder; every non-folder row draws file, so a file never needs
// filename or extension classification.
type fileIconSet struct {
	folder *wenyi.Texture
	file   *wenyi.Texture
}

// fileIconRegistry maps each installed App to its shell icon textures. Kits
// derived with WithPalette/WithDesign share the registry pointer, matching the
// per-App font registry pattern and avoiding duplicate SHGetFileInfo work.
type fileIconRegistry struct {
	mu    sync.Mutex
	byApp map[*wenyi.App]*fileIconSet
}

func newFileIconRegistry() *fileIconRegistry {
	return &fileIconRegistry{byApp: make(map[*wenyi.App]*fileIconSet)}
}

func (k *Kit) ensureFileIconRegistry() *fileIconRegistry {
	if k == nil {
		return nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.icons == nil {
		k.icons = newFileIconRegistry()
	}
	return k.icons
}

// fileIconsFor lazily loads the native shell folder and generic file icons
// once per App and uploads them as textures. On platforms or environments
// where system icons are unavailable the set keeps nil textures and
// FileListView falls back to plain neutral vector shapes.
func (k *Kit) fileIconsFor(app *wenyi.App) *fileIconSet {
	if k == nil || app == nil {
		return nil
	}
	registry := k.ensureFileIconRegistry()
	if registry == nil {
		return nil
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if icons, ok := registry.byApp[app]; ok {
		return icons
	}
	icons := &fileIconSet{}
	// Load folder first: it is the most visible icon and shares the one-time
	// shell initialization cost with the generic file icon below.
	if icon, err := wenyi.LoadSystemIcon(wenyi.SystemIconFolder); err == nil {
		if texture, err := app.NewTexture(wenyi.TextureDesc{
			Width:  icon.Width,
			Height: icon.Height,
			Pixels: icon.Pixels,
		}); err == nil {
			icons.folder = texture
		}
	}
	if icon, err := wenyi.LoadSystemIcon(wenyi.SystemIconFile); err == nil {
		if texture, err := app.NewTexture(wenyi.TextureDesc{
			Width:  icon.Width,
			Height: icon.Height,
			Pixels: icon.Pixels,
		}); err == nil {
			icons.file = texture
		}
	}
	if registry.byApp == nil {
		registry.byApp = make(map[*wenyi.App]*fileIconSet)
	}
	registry.byApp[app] = icons
	return icons
}

func (v *FileListView) refreshSystemIcons() {
	if v == nil || v.el == nil {
		return
	}
	app := v.el.App()
	if app == nil {
		return
	}
	if icons := v.kit.fileIconsFor(app); icons != nil {
		v.folderIcon = icons.folder
		v.fileIcon = icons.file
	}
}
