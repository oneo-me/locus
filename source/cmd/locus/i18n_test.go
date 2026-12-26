package main

import (
	"embed"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/cmd/locus/locales"
	"github.com/oneo-dev/locus/internal/preferences"
	"go.yaml.in/yaml/v3"
)

//go:embed locales/*.yaml
var testLocaleFiles embed.FS

func TestTranslateFollowsPreferenceAndLocale(t *testing.T) {
	cases := []struct {
		preference string
		locale     string
		want       string
	}{
		{"en", "zh-Hant-TW", "Settings"},
		{"english", "zh-Hant-TW", "Settings"},
		{"zh-Hans", "ja-JP", "设置"},
		{"chinese", "ja-JP", "设置"},
		{"zh-Hant", "en-US", "設定"},
		{"traditional-chinese", "en-US", "設定"},
		{"ja", "zh-CN", "設定"},
		{"japanese", "zh-CN", "設定"},
		{"ko", "en-US", "설정"},
		{"korean", "en-US", "설정"},
		{"auto", "zh-CN", "设置"},
		{"system", "zh-Hans-CN", "设置"},
		{"system", "zh-CN", "设置"},
		{"system", "zh-SG", "设置"},
		{"system", "zh", "设置"},
		{"system", "zh-Hans-TW", "设置"},
		{"system", "zh-Hant-TW", "設定"},
		{"system", "zh-Hant-HK", "設定"},
		{"system", "zh-TW", "設定"},
		{"system", "zh-HK", "設定"},
		{"system", "zh-MO", "設定"},
		{"system", "zh_TW.UTF-8", "設定"},
		{"system", "zh-Hant-CN", "設定"},
		{"system", "ja-JP", "設定"},
		{"system", "ja_JP.UTF-8", "設定"},
		{"system", "ko-KR", "설정"},
		{"system", "ko_KR.UTF-8", "설정"},
		{"system", "en-US", "Settings"},
		{"system", "yue-Hant-HK", "Settings"},
		{"system", "C", "Settings"},
		{"system", "POSIX", "Settings"},
		{"system", "", "Settings"},
		{"", "ko", "설정"},
		{"fr", "zh-TW", "設定"},
	}
	for _, tc := range cases {
		if got := messagesFor(tc.preference, tc.locale).Settings(); got != tc.want {
			t.Errorf("messagesFor(%q, %q).Settings() = %q, want %q", tc.preference, tc.locale, got, tc.want)
		}
	}

	zh := locales.In("zh-Hans")
	if zh.Settings() != "设置" ||
		zh.System() != "跟随系统" ||
		zh.ApplyConnection() != "应用连接设置" ||
		zh.ModifiedFiles() != "已修改的文件" ||
		zh.VisualStudioCode() != "VS Code" ||
		zh.Agents() != "Agent" {
		t.Fatalf("unexpected zh-Hans messages: settings=%q system=%q agents=%q", zh.Settings(), zh.System(), zh.Agents())
	}
}

func TestReactiveLocaleSwitching(t *testing.T) {
	a := &application{cfg: preferences.Default()}
	a.cfg.Language = "auto"

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.start(cx, "")
		return a.root(cx)
	}, nsgotest.Size(800, 600), nsgotest.Locale("ja-JP"))

	if a.cfg.Language != "system" {
		t.Fatalf("expected auto preference to normalize to system, got %q", a.cfg.Language)
	}
	if !hasText(app, "ライブラリを開く") {
		t.Fatalf("expected Japanese system locale text, got %v", app.Texts())
	}

	app.Post(func() {
		a.cfg.Language = "ko"
		a.saveConfig()
		a.invalidate()
	})
	app.Settle()
	if !hasText(app, "라이브러리 열기") {
		t.Fatalf("expected Korean text after switching language, got %v", app.Texts())
	}

	app.Post(func() {
		a.cfg.Language = "zh-Hant"
		a.saveConfig()
		a.invalidate()
	})
	app.Settle()
	if !hasText(app, "打開文件庫") {
		t.Fatalf("expected Traditional Chinese text after switching language, got %v", app.Texts())
	}
}

func TestLanguageCatalogs(t *testing.T) {
	catalogCodes := locales.Catalog.Languages()
	wantCodes := []string{"en", "ja", "ko", "zh-Hans", "zh-Hant"}
	sorted := slices.Clone(catalogCodes)
	slices.Sort(sorted)
	if !slices.Equal(sorted, wantCodes) {
		t.Fatalf("catalog languages = %v, want %v", sorted, wantCodes)
	}

	catalogs := map[string]map[string]string{}
	for _, code := range catalogCodes {
		data, err := testLocaleFiles.ReadFile("locales/" + code + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		var file map[string]any
		if err := yaml.Unmarshal(data, &file); err != nil {
			t.Fatal(err)
		}
		// A mapping supplies a package of NSGo's own words, not Locus's.
		entries := map[string]string{}
		for id, value := range file {
			if message, ok := value.(string); ok {
				entries[id] = message
			}
		}
		catalogs[code] = entries
	}
	formats := regexp.MustCompile(`\{[^}]+\}`)
	english := catalogs["en"]
	for _, code := range catalogCodes {
		if code == "en" {
			continue
		}
		if len(catalogs[code]) != len(english) {
			t.Errorf("%s has %d messages, English has %d", code, len(catalogs[code]), len(english))
		}
		for id, en := range english {
			got, ok := catalogs[code][id]
			if !ok || got == "" || en == "" {
				t.Errorf("%s missing %s", code, id)
				continue
			}
			a, b := formats.FindAllString(en, -1), formats.FindAllString(got, -1)
			slices.Sort(a)
			slices.Sort(b)
			if !slices.Equal(a, b) {
				t.Errorf("%s format mismatch %s", code, id)
			}
		}
	}
	simplifiedOnly := "设简库记笔载复导显标传败现读终默认随浅观题语辑录侧应装编写启态无仅视刷进链须请没见选开关闭写国门"
	for id, message := range catalogs["zh-Hant"] {
		if strings.Contains(message, "简体中文") {
			continue
		}
		for _, r := range message {
			if strings.ContainsRune(simplifiedOnly, r) {
				t.Errorf("traditional %s = %q contains simplified %q", id, message, string(r))
			}
		}
	}
}
