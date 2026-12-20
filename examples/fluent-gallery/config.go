// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/dingtongbin/go-wenyi/config"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const galleryConfigEnvPrefix = "WENYI_GALLERY_"

// usageError marks startup failures that should terminate with exit code 2
// (invalid CLI/config input) rather than a runtime error exit code 1.
type usageError struct {
	Err error
}

func (e *usageError) Error() string {
	if e == nil || e.Err == nil {
		return "invalid command line or configuration"
	}
	return e.Err.Error()
}

func (e *usageError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func (e *usageError) ExitCode() int { return 2 }

func exitCodeForError(err error) int {
	if err == nil {
		return 0
	}
	var coded interface{ ExitCode() int }
	if errors.As(err, &coded) {
		return coded.ExitCode()
	}
	return 1
}

func galleryLocaleAllowed(locale string) bool {
	return locale == localeEnglish || locale == localeChinese
}

func galleryLocaleValidator(v wenyi.Value) error {
	if !galleryLocaleAllowed(v.String) {
		return fmt.Errorf("locale must be %q or %q", localeEnglish, localeChinese)
	}
	return nil
}

func gallerySectionValidator(v wenyi.Value) error {
	if !isKnownSectionID(v.String) {
		return fmt.Errorf("section must be a known section id")
	}
	return nil
}

func galleryItemsValidator(v wenyi.Value) error {
	if v.Int64 < 1 || v.Int64 > maxGalleryTags {
		return fmt.Errorf("items must be between 1 and %d", maxGalleryTags)
	}
	return nil
}

func galleryConfigSchema() (*config.Schema, error) {
	return config.NewSchema(
		config.StringField("ui.locale", localeEnglish).
			WithEnv("UI_LOCALE").
			WithDescription("UI locale (en or zh-Hans)").
			WithValidate(galleryLocaleValidator),
		config.StringField("ui.section", sectionOverview).
			WithEnv("UI_SECTION").
			WithDescription("Initial gallery section id").
			WithValidate(gallerySectionValidator),
		config.IntField("ui.items", 6).
			WithEnv("UI_ITEMS").
			WithDescription("Initial keyed collection item count").
			WithValidate(galleryItemsValidator),
	)
}

// galleryConfigSources builds the typed config source layers. CLI flags are
// explicit overrides above file and environment layers; file and environment
// sources are validated even when a higher layer overrides them.
func galleryConfigSources(opts options) (config.Sources, error) {
	overrides := make(map[string]wenyi.Value)
	if opts.locale != "" {
		if !galleryLocaleAllowed(opts.locale) {
			return config.Sources{}, fmt.Errorf("unknown locale %q (want %s or %s)", opts.locale, localeEnglish, localeChinese)
		}
		overrides["ui.locale"] = wenyi.StringValue(opts.locale)
	}
	if opts.section != "" {
		index, ok := resolveSectionArg(opts.section)
		if !ok {
			return config.Sources{}, fmt.Errorf("unknown section %q (want an id or index 0..%d)", opts.section, len(sectionCatalog)-1)
		}
		overrides["ui.section"] = wenyi.StringValue(sectionID(index))
	} else if legacyTabExplicit(opts) {
		if opts.tab < 0 || opts.tab > 2 {
			return config.Sources{}, fmt.Errorf("unknown legacy tab %d (want 0, 1 or 2)", opts.tab)
		}
		overrides["ui.section"] = wenyi.StringValue(sectionID(legacyTabSectionIndex(opts.tab)))
	}
	sources := config.Sources{
		File:      opts.configFile,
		EnvPrefix: galleryConfigEnvPrefix,
		EnvLookup: os.LookupEnv,
	}
	if len(overrides) > 0 {
		sources.Overrides = overrides
	}
	return sources, nil
}

func openGalleryConfig(app *wenyi.App, opts options) (*config.Config, error) {
	schema, err := galleryConfigSchema()
	if err != nil {
		return nil, fmt.Errorf("build config schema: %w", err)
	}
	sources, err := galleryConfigSources(opts)
	if err != nil {
		return nil, &usageError{Err: err}
	}
	cfg, err := config.NewWithSources(app, schema, sources)
	if err != nil {
		return nil, &usageError{Err: fmt.Errorf("config: %w", err)}
	}
	return cfg, nil
}
