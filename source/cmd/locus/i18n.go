package main

import (
	"strings"

	"github.com/oneo-dev/locus/cmd/locus/locales"
)

// languageOptions are the values Settings stores. Language names are endonyms
// drawn by languageLabel, not catalog entries. Older files may still say
// auto, english, or chinese; explicitCatalog normalizes those names.
var languageOptions = []string{"system", "en", "zh-Hans", "zh-Hant", "ja", "ko"}

// explicitCatalog maps a stored preference to a catalog language tag. Legacy
// names stay readable. system, auto, and unrecognized values follow the OS
// locale.
func explicitCatalog(preference string) (string, bool) {
	switch preference {
	case "en", "english":
		return "en", true
	case "zh-Hans", "chinese":
		return "zh-Hans", true
	case "zh-Hant", "traditional-chinese":
		return "zh-Hant", true
	case "ja", "japanese":
		return "ja", true
	case "ko", "korean":
		return "ko", true
	default:
		return "", false
	}
}

// normalizeLocaleTag cleans a POSIX or BCP 47 locale string before matching
// against the NSGo catalog.
func normalizeLocaleTag(locale string) string {
	locale = strings.TrimSpace(locale)
	locale = strings.ReplaceAll(locale, "_", "-")
	if cut := strings.IndexAny(locale, ".@"); cut >= 0 {
		locale = locale[:cut]
	}
	if locale == "" || strings.EqualFold(locale, "C") || strings.EqualFold(locale, "POSIX") {
		return ""
	}
	return locale
}

// catalogForLocale resolves a system locale string to one of Locus's catalog
// languages using NSGo's CLDR catalog matcher.
func catalogForLocale(locale string) string {
	tag := normalizeLocaleTag(locale)
	if tag == "" {
		return locales.Source
	}
	return locales.Catalog.Match(tag)
}

// messagesFor resolves a stored language preference and system locale to the
// corresponding generated NSGo Messages bundle.
func messagesFor(preference, locale string) locales.Messages {
	if explicit, ok := explicitCatalog(preference); ok {
		return locales.In(explicit)
	}
	return locales.In(catalogForLocale(locale))
}

// applyLocale syncs the configured language preference to the NSGo scope so
// Locus's catalog and NSGo's built-in packages follow it reactively.
func (a *application) applyLocale() {
	if a.cx == nil || a.cx.Disposed() {
		return
	}
	if code, ok := explicitCatalog(a.cfg.Language); ok {
		a.cx.SetLocale(code)
	} else {
		a.cx.SetLocale("")
	}
}

// msg returns the active generated NSGo Messages bundle, tracking reactive
// locale changes when mounted under a scope.
func (a *application) msg() locales.Messages {
	if a.cx != nil && !a.cx.Disposed() {
		return locales.For(a.cx)
	}
	if code, ok := explicitCatalog(a.cfg.Language); ok {
		return locales.In(code)
	}
	return locales.In(locales.Source)
}

// optionLabel translates a preference option identifier using the active
// locale catalog, leaving unrecognized identifiers as-is.
func (a *application) optionLabel(value string) string {
	m := a.msg()
	switch value {
	case "system", "auto":
		return m.System()
	case "light":
		return m.Light()
	case "dark":
		return m.Dark()
	case "visual-studio-code":
		return m.VisualStudioCode()
	default:
		return value
	}
}

func (a *application) languageLabel(code string) string {
	switch code {
	case "en", "english":
		return "English"
	case "zh-Hans", "chinese":
		return "简体中文"
	case "zh-Hant", "traditional-chinese":
		return "繁體中文"
	case "ja", "japanese":
		return "日本語"
	case "ko", "korean":
		return "한국어"
	case "", "system", "auto":
		return a.msg().System()
	default:
		return a.optionLabel(code)
	}
}

func (a *application) galleryErrorText(err string) string {
	m := a.msg()
	switch err {
	case "Include at least one image in the gallery.":
		return m.IncludeAtLeastOneImage()
	case "Include only local images with alt text in the gallery.":
		return m.IncludeOnlyLocalImages()
	default:
		return err
	}
}
