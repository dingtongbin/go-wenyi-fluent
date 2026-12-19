// SPDX-License-Identifier: Apache-2.0

package main

import (
	"embed"
	"fmt"

	"github.com/dingtongbin/go-wenyi/i18n"
)

// The gallery ships both locale catalogs inside the binary. The active locale
// and catalog table live in the per-App i18n.Service native slice; nothing in
// this package stores a package-global current locale.

//go:embed catalogs/en.json catalogs/zh-Hans.json
var galleryCatalogFS embed.FS

var galleryCatalogLocales = []string{localeEnglish, localeChinese}

func installGalleryCatalogs(svc *i18n.Service) error {
	if svc == nil {
		return fmt.Errorf("gallery catalogs: nil i18n service")
	}
	for _, locale := range galleryCatalogLocales {
		path := "catalogs/" + locale + ".json"
		data, err := galleryCatalogFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded catalog %s: %w", path, err)
		}
		if err := svc.LoadJSONCatalog(locale, data); err != nil {
			return fmt.Errorf("load catalog %s: %w", path, err)
		}
	}
	return nil
}
