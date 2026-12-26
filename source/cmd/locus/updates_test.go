package main

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/updater"
	"github.com/oneo-dev/locus/internal/preferences"
)

const (
	checksSwitch    = "role:switch Check for updates automatically"
	downloadsSwitch = "role:switch Download and install updates automatically"
)

// newerRelease is what NSGo's updater answers when 9.0.0 is out.
func newerRelease(bool) core.UpdateCheck {
	const page = releasesURL + "/tag/v9.0.0"
	return core.UpdateCheck{App: "Locus", Current: "1.0.0", Version: "9.0.0", URL: page,
		Releases: []core.UpdateRelease{{Version: "9.0.0", Page: page, Notes: []core.UpdateNotes{{Text: "- Faster search"}}}}}
}

func updateTestApp() *application {
	a := &application{cfg: preferences.Default()}
	a.cfg.Language = "en"
	a.model.Dispatch = func(func()) {}
	return a
}

func startAboutView(t *testing.T, a *application, opts ...nsgotest.Option) *nsgotest.App {
	t.Helper()
	a.setSettingsCategory("about")
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.cx = nil
		a.rev = nil
		a.settingsCategory = nil
		a.settingsQuery = nil
		// nsgo.Run checks as the app starts, registered before the app's own frame.
		cx.Effect(func() { cx.Untrack(func() { updater.CheckDaily(cx) }) })
		a.ensureScope(cx)
		a.adoptUpdateChoices()
		return a.settings(cx, func() bool { return false })
	}, append([]nsgotest.Option{nsgotest.Size(900, 700)}, opts...)...)
}

// updaterStatus reads the updater's state on the UI thread.
func updaterStatus(app *nsgotest.App, a *application) (s updater.State) {
	app.Post(func() { s = updater.Status(a.cx) })
	app.Settle()
	return s
}

// checkDaily runs NSGo's schedule as coming back to the app a day later does.
func checkDaily(app *nsgotest.App, a *application, day time.Time) {
	app.Clock.SetWallTime(day)
	app.Post(func() { updater.CheckDaily(a.cx) })
	app.Settle()
}

func TestAboutWithoutUpdates(t *testing.T) {
	a := updateTestApp()
	app := startAboutView(t, a, nsgotest.UpdaterState(core.UpdaterState{Managed: core.UpdaterDevelopment}))
	for _, label := range []string{"About", "Locus", "Development build", "This build does not update itself.", "Check for updates", "Check for updates automatically"} {
		if !hasText(app, label) {
			t.Fatalf("missing %q in %v", label, app.Texts())
		}
	}
	var cat string
	app.Post(func() {
		a.checkForUpdates()
		cat = a.getSettingsCategory()
	})
	app.Settle()
	if !a.settingsOpen || cat != "about" || a.updates.checking || len(app.UpdateChecks) != 0 {
		t.Fatalf("check without updates: open=%v category=%q checks=%v", a.settingsOpen, cat, app.UpdateChecks)
	}
}

func TestManualUpdateCheck(t *testing.T) {
	a := updateTestApp()
	app := startAboutView(t, a)
	app.UpdateChecks = nil
	app.Press("text:Check for updates")
	if !hasText(app, "Locus is up to date. Last checked · "+updaterStatus(app, a).LastCheck.Local().Format("2006-01-02 15:04")) {
		t.Fatalf("up to date: %v", app.Texts())
	}
	app.Update = newerRelease
	app.Press("text:Check for updates")
	for _, label := range []string{"Download and install", "Faster search", "New version 9.0.0"} {
		if !hasText(app, label) {
			t.Fatalf("missing %q in %v", label, app.Texts())
		}
	}
	// The user asked, so Locus answers on the page instead of NSGo's alerts.
	if !a.updatePending() || !slices.Equal(app.UpdateChecks, []bool{false, false}) || len(app.Alerts()) != 0 {
		t.Fatalf("pending=%v checks=%v alerts=%v", a.updatePending(), app.UpdateChecks, app.Alerts())
	}
	// A release without a package for this copy opens its page.
	app.Press("text:Download and install")
	if len(app.OpenedURLs) != 1 || app.OpenedURLs[0] != releasesURL+"/tag/v9.0.0" {
		t.Fatalf("opened %v", app.OpenedURLs)
	}
}

func TestUpdateCheckFailure(t *testing.T) {
	a := updateTestApp()
	app := startAboutView(t, a)
	app.Update = func(bool) core.UpdateCheck { return core.UpdateCheck{Err: errors.New("offline")} }
	app.Press("text:Check for updates")
	if !hasText(app, "Update failed · offline") || a.updatePending() {
		t.Fatalf("failure: %v", app.Texts())
	}
	app.Update = nil
	app.Press("text:Check for updates")
	if hasText(app, "Update failed · offline") {
		t.Fatal("a later check kept the failure")
	}
}

func TestUpdateReadyOffersRestart(t *testing.T) {
	a := updateTestApp()
	app := startAboutView(t, a, nsgotest.UpdaterState(core.UpdaterState{Managed: core.UpdaterSelf, Phase: core.UpdateReady}))
	if !hasText(app, "Restart to update") || !hasText(app, "Restart Locus to finish updating.") || !a.updatePending() {
		t.Fatalf("ready: pending=%v %v", a.updatePending(), app.Texts())
	}
	app.Post(a.checkUpdates)
	app.Settle()
	if len(app.UpdateChecks) != 0 {
		t.Fatal("a check replaced the pending relaunch")
	}
}

func TestPageOnlyCopyOpensTheRelease(t *testing.T) {
	a := updateTestApp()
	app := startAboutView(t, a, nsgotest.UpdaterState(core.UpdaterState{Managed: core.UpdaterPage, AutomaticChecks: true}))
	app.Update = newerRelease
	app.Press("text:Check for updates")
	app.Press("text:Details")
	if len(app.OpenedURLs) != 1 || app.OpenedURLs[0] != releasesURL+"/tag/v9.0.0" {
		t.Fatalf("opened %v", app.OpenedURLs)
	}
}

func TestSettingsTogglesReachNSGo(t *testing.T) {
	a := updateTestApp()
	app := startAboutView(t, a, nsgotest.Environment(core.Environment{OS: core.OSLinux}))
	if !slices.Equal(app.UpdateChecks, []bool{true}) {
		t.Fatalf("checks at launch %v", app.UpdateChecks)
	}
	app.Press(checksSwitch)
	app.Press(downloadsSwitch)
	if s := updaterStatus(app, a); s.AutomaticChecks || !s.AutomaticDownloads {
		t.Fatalf("status %+v", s)
	}
	day := time.Now().AddDate(0, 0, 2)
	checkDaily(app, a, day)
	if len(app.UpdateChecks) != 1 {
		t.Fatalf("checks after opting out %v", app.UpdateChecks)
	}
	app.Press(checksSwitch)
	checkDaily(app, a, day)
	if len(app.UpdateChecks) != 2 {
		t.Fatalf("checks after opting in %v", app.UpdateChecks)
	}
}

// updaterStorage is the partition NSGo's updater keeps its schedule in.
func updaterStorage(cx *core.Scope) (storage core.Storage) {
	part := cx.Child()
	part.Run(func() { part.ProvideStorage("nsgo.updater", 0); storage = part.Storage() })
	part.Dispose()
	return storage
}

func TestLastCheckSurvivesRestart(t *testing.T) {
	a := updateTestApp()
	app := startAboutView(t, a)
	app.Press("text:Check for updates")
	checked := updaterStatus(app, a).LastCheck
	kept := map[string]string{}
	app.Post(func() {
		storage := updaterStorage(a.cx)
		for _, key := range storage.Keys() {
			kept[key], _ = storage.GetItem(key)
		}
	})
	app.Settle()

	next := updateTestApp()
	next.setSettingsCategory("about")
	restarted := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		storage := updaterStorage(cx)
		for key, value := range kept {
			if err := storage.SetItem(key, value); err != nil {
				t.Error(err)
			}
		}
		next.ensureScope(cx)
		return next.settings(cx, func() bool { return false })
	}, nsgotest.Size(900, 700))
	if want := "Last checked · " + checked.Local().Format("2006-01-02 15:04"); checked.IsZero() || !hasText(restarted, want) {
		t.Fatalf("missing %q in %v", want, restarted.Texts())
	}
}

func TestBackgroundUpdateAlertFollowsLanguage(t *testing.T) {
	for language, want := range map[string]string{"en": "A new version of Locus is available", "ko": "Locus의 새 버전이 있습니다"} {
		a := updateTestApp()
		a.cfg.Language = language
		app := startAboutView(t, a)
		app.Update = newerRelease
		checkDaily(app, a, time.Now().AddDate(0, 0, 2))
		if alerts := app.Alerts(); len(alerts) != 1 || alerts[0].Title != want {
			t.Fatalf("%s: alerts %+v, want %q", language, alerts, want)
		}
	}
}

func TestSwitchingLibrariesKeepsDailyChecks(t *testing.T) {
	a := updateTestApp()
	a.dataDir = t.TempDir()
	app := startAboutView(t, a)
	t.Cleanup(a.stop)
	app.Post(func() { a.openLibrary(t.TempDir()) })
	app.Settle()
	checkDaily(app, a, time.Now().AddDate(0, 0, 2))
	if !slices.Equal(app.UpdateChecks, []bool{true, true}) {
		t.Fatalf("checks across a library switch %v", app.UpdateChecks)
	}
}

func TestAdoptsLegacyUpdateChoices(t *testing.T) {
	off, on := false, true
	a := updateTestApp()
	a.cfg.UpdateChecks, a.cfg.UpdateDownloads = &off, &on
	path := filepath.Join(t.TempDir(), "settings.yaml")
	_, store, err := preferences.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a.writer = preferences.NewWriter(store, func(err error) {
		if err != nil {
			t.Error(err)
		}
	})
	app := startAboutView(t, a, nsgotest.Environment(core.Environment{OS: core.OSLinux}))
	if s := updaterStatus(app, a); s.AutomaticChecks || !s.AutomaticDownloads || len(app.UpdateChecks) != 0 {
		t.Fatalf("status %+v checks %v", s, app.UpdateChecks)
	}
	a.writer.Close()
	if cfg, _, err := preferences.Load(path); err != nil || cfg.UpdateChecks != nil || cfg.UpdateDownloads != nil {
		t.Fatalf("saved %+v %v", cfg, err)
	}

	// A development build cannot apply them, so it keeps them for a copy that can.
	dev := updateTestApp()
	dev.cfg.UpdateChecks = &off
	startAboutView(t, dev, nsgotest.UpdaterState(core.UpdaterState{Managed: core.UpdaterDevelopment}))
	if dev.cfg.UpdateChecks == nil {
		t.Fatal("a development build dropped the choice")
	}
}
