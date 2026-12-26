package main

import (
	"context"
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"
)

const (
	// updateInterval is the time between background checks.
	updateInterval = 24 * time.Hour
	// updateFirstDelay lets launch work finish before the first check.
	updateFirstDelay = 10 * time.Second
	// updateRetry is how often a running app asks whether a check is due.
	updateRetry = time.Hour
	releasesURL = "https://github.com/oneo-dev/locus/releases"
)

// updatePhase is where the update flow stands.
type updatePhase int

const (
	updateIdle updatePhase = iota
	updateChecking
	updateCurrent
	updateAvailable
	updateDownloading
	updateReady
	updateFailed
)

// availableUpdate is a newer signed release. install downloads it, checks
// its signature, and prepares the update; the new version runs after a relaunch.
type availableUpdate struct {
	Version, Notes string
	install        func(context.Context, func(downloaded, total int64)) error
}

// updateFlow is the About page's update state. It belongs to the UI thread;
// checks and downloads run in goroutines and post their outcomes back.
type updateFlow struct {
	enabled  bool
	check    func(context.Context) (*availableUpdate, error)
	relaunch func()
	phase    updatePhase
	found    *availableUpdate
	progress float64
	err      string
	notified string // the version a toast already announced
	cancel   context.CancelFunc
	timer    *time.Timer
	// post returns work to the UI thread; nil uses the scope. Tests replace it.
	post func(func())
}

// postUpdate returns an outcome of a check or download to the UI thread.
func (a *application) postUpdate(fn func()) {
	if a.updates.post != nil {
		a.updates.post(fn)
	} else {
		a.post(fn)
	}
}

// checkNSGoRelease asks NSGo's updater for a newer release than the running one.
func (a *application) checkNSGoRelease(ctx context.Context) (*availableUpdate, error) {
	if a.cx == nil || a.cx.Disposed() {
		return nil, nil
	}
	done := make(chan updater.Update, 1)
	a.post(func() {
		if a.cx == nil || a.cx.Disposed() {
			done <- updater.Update{}
			return
		}
		updater.Find(a.cx, false, func(u updater.Update) {
			done <- u
		})
	})
	var u updater.Update
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case u = <-done:
	}
	if u.Err != nil {
		return nil, u.Err
	}
	if !u.Found() {
		return nil, nil
	}
	notes := u.Notes.Markdown
	if notes == "" && u.Notes.Size > 0 {
		notesCh := make(chan string, 1)
		a.post(func() {
			if a.cx == nil || a.cx.Disposed() {
				notesCh <- ""
				return
			}
			updater.LoadNotes(a.cx, u.Notes, func(md string, _ error) {
				notesCh <- md
			})
		})
		select {
		case <-ctx.Done():
		case notes = <-notesCh:
		}
	}
	return &availableUpdate{
		Version: u.Version,
		Notes:   notes,
		install: func(ctx context.Context, progress func(downloaded, total int64)) error {
			errCh := make(chan error, 1)
			stopPoll := make(chan struct{})
			defer close(stopPoll)
			a.post(func() {
				if a.cx == nil || a.cx.Disposed() {
					errCh <- context.Canceled
					return
				}
				updater.Download(a.cx, u, func(err error) {
					if err == nil && a.cx != nil && !a.cx.Disposed() {
						updater.InstallOnQuit(a.cx)
					}
					errCh <- err
				})
			})
			ticker := time.NewTicker(100 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case err := <-errCh:
					return err
				case <-ticker.C:
					a.post(func() {
						if a.cx == nil || a.cx.Disposed() {
							return
						}
						st := updater.Status(a.cx)
						if st.Total > 0 && progress != nil {
							progress(st.Loaded, st.Total)
						}
					})
				}
			}
		},
	}, nil
}

func (a *application) relaunchForUpdate() {
	if a.updates.relaunch != nil {
		a.updates.relaunch()
		return
	}
	if a.cx == nil || a.cx.Disposed() {
		return
	}
	updater.Install(a.cx, func(err error) {
		if err != nil {
			desktop.RequestRestart(a.cx)
		}
	})
}

// startUpdates enables the flow for builds that can replace themselves and
// schedules the first background check. Development builds and package-managed
// installs stay disabled.
func (a *application) startUpdates() {
	if a.cx == nil || a.cx.Disposed() {
		return
	}
	cap := updater.CapabilityOf(a.cx)
	a.updates.enabled = cap.Managed == updater.ManagedSelf
	a.updates.check = a.checkNSGoRelease
	if a.updates.enabled {
		a.updates.timer = time.AfterFunc(updateFirstDelay, func() { a.postUpdate(a.backgroundUpdateCheck) })
	}
}

// stopUpdates cancels a running check or download and the next check.
func (a *application) stopUpdates() {
	if a.updates.timer != nil {
		a.updates.timer.Stop()
	}
	if a.updates.cancel != nil {
		a.updates.cancel()
	}
}

// backgroundUpdateCheck checks when automatic checks are on and the last
// successful check is a day old, then asks again in an hour.
func (a *application) backgroundUpdateCheck() {
	switch a.updates.phase {
	case updateIdle, updateCurrent, updateFailed:
		if a.cfg.UpdateChecks && time.Since(a.state.UpdateChecked) >= updateInterval {
			a.checkUpdates(false)
		}
	}
	a.updates.timer = time.AfterFunc(updateRetry, func() { a.postUpdate(a.backgroundUpdateCheck) })
}

// checkForUpdates opens About and checks as the user asked.
func (a *application) checkForUpdates() {
	a.openAbout()
	a.checkUpdates(true)
}

// openAbout shows the About page in Settings.
func (a *application) openAbout() {
	a.setSettingsCategory("about")
	a.setSettingsQuery("")
	a.settingsOpen, a.commandsOpen = true, false
	a.invalidate()
}

// checkUpdates asks for a newer release unless a check, download, or pending
// relaunch is under way. A background find is announced, or installed when
// automatic downloads are on; a manual check reports on the About page.
func (a *application) checkUpdates(manual bool) {
	u := &a.updates
	if !u.enabled || u.check == nil {
		return
	}
	switch u.phase {
	case updateChecking, updateDownloading, updateReady:
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	u.phase, u.err, u.cancel = updateChecking, "", cancel
	a.invalidate()
	check := u.check
	go func() {
		found, err := check(ctx)
		a.postUpdate(func() {
			cancel()
			if err != nil {
				u.phase, u.err = updateFailed, err.Error()
				a.invalidate()
				return
			}
			a.state.UpdateChecked = time.Now()
			if found == nil {
				u.phase, u.found = updateCurrent, nil
				a.invalidate()
				return
			}
			u.phase, u.found = updateAvailable, found
			a.invalidate()
			switch {
			case !manual && a.cfg.UpdateDownloads:
				a.installUpdate()
			case !manual && u.notified != found.Version:
				u.notified = found.Version
				m := a.msg()
				a.actionNotice(fmt.Sprintf("Locus %s", found.Version), m.NewVersionAvailable(), m.UpdateDetails(), a.openAbout)
			}
		})
	}()
}

// installUpdate downloads and installs the found release, then offers a
// relaunch. A failure leaves the running app as it was.
func (a *application) installUpdate() {
	u := &a.updates
	if u.phase != updateAvailable || u.found == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	u.phase, u.progress, u.err, u.cancel = updateDownloading, 0, "", cancel
	a.invalidate()
	found := u.found
	go func() {
		err := found.install(ctx, func(downloaded, total int64) {
			if total > 0 {
				progress := float64(downloaded) / float64(total)
				a.postUpdate(func() { u.progress = progress; a.invalidate() })
			}
		})
		a.postUpdate(func() {
			cancel()
			if err != nil {
				u.phase, u.err = updateAvailable, err.Error()
				a.errorNotice(a.msg().UpdateFailed() + "\n" + err.Error())
				return
			}
			u.phase = updateReady
			a.invalidate()
			if !a.settingsOpen || a.getSettingsCategory() != "about" {
				m := a.msg()
				a.actionNotice(fmt.Sprintf("Locus %s", found.Version), m.RestartToFinishUpdating(), m.Restart(), a.relaunchForUpdate)
			}
		})
	}()
}

// updatePending reports a release the user has not installed or relaunched
// into yet, which the Settings button highlights.
func (a *application) updatePending() bool {
	return a.updates.phase == updateAvailable || a.updates.phase == updateReady
}

// appVersion is the running version, empty for builds without one.
func appVersion() string {
	info := core.App()
	if info.Development {
		return ""
	}
	return info.Version
}

// updateStatus describes the flow in the About page.
func (a *application) updateStatus() string {
	u := &a.updates
	m := a.msg()
	switch {
	case !u.enabled:
		return m.ThisBuildDoesNotUpdateItself()
	case u.phase == updateChecking:
		return m.CheckingForUpdates()
	case u.phase == updateAvailable && u.err != "":
		return m.UpdateFailed() + " · " + u.err
	case u.phase == updateAvailable:
		return m.NewVersion() + " " + u.found.Version
	case u.phase == updateDownloading:
		return m.DownloadingUpdate() + fmt.Sprintf(" %d%%", int(u.progress*100))
	case u.phase == updateReady:
		return m.RestartToFinishUpdating()
	case u.phase == updateFailed:
		return m.UpdateFailed() + " · " + u.err
	}
	checked := m.NotCheckedYet()
	if !a.state.UpdateChecked.IsZero() {
		checked = m.LastChecked() + " · " + a.state.UpdateChecked.Local().Format("2006-01-02 15:04")
	}
	if u.phase == updateCurrent {
		return m.UpToDate() + " " + checked
	}
	return checked
}

// updateAction builds the control that moves the flow forward.
func (a *application) updateAction() core.Node {
	u := &a.updates
	m := a.msg()
	switch u.phase {
	case updateChecking:
		return ui.Button{
			Text:     m.Checking(),
			Variant:  ui.ButtonSecondary,
			Disabled: func() bool { return true },
		}
	case updateAvailable:
		return ui.Button{
			Text:    m.DownloadAndInstall(),
			Variant: ui.ButtonPrimary,
			OnPress: a.installUpdate,
		}
	case updateDownloading:
		return ui.Progress{
			Value: func() float32 { a.track(); return float32(a.updates.progress * 100) },
			Label: m.DownloadingUpdate(),
			Style: core.Style{Width: core.Pt(160)},
		}
	case updateReady:
		return ui.Button{
			Text:    m.RestartToUpdate(),
			Variant: ui.ButtonPrimary,
			OnPress: a.relaunchForUpdate,
		}
	default:
		return ui.Button{
			Text:     m.CheckForUpdatesButton(),
			Variant:  ui.ButtonSecondary,
			Disabled: func() bool { a.track(); return !a.updates.enabled },
			OnPress:  func() { a.checkUpdates(true) },
		}
	}
}

// aboutCategory is the About page: the running version, update status and
// release notes, and the automatic update preferences.
func (a *application) aboutCategory(cx *core.Scope) ui.SettingsCategory {
	colors := ui.ColorsOf(cx)
	m := a.msg()
	version := appVersion()
	if version == "" {
		version = m.DevelopmentBuild()
	}
	items := []ui.SettingsItem{
		{ID: "status", Title: m.SoftwareUpdate(), Description: a.updateStatus(), Control: a.updateAction()},
	}
	if u := &a.updates; u.found != nil && u.found.Notes != "" && u.phase >= updateAvailable && u.phase <= updateReady {
		notes := u.found.Notes
		ver := u.found.Version
		items = append(items, ui.SettingsItem{
			ID:          "notes",
			Title:       m.ReleaseNotes(),
			Description: notes,
			Content: core.View{
				Style: core.Style{Width: core.Pct(100), Gap: 8},
				Children: []core.Node{
					core.Text{
						Content:   m.ReleaseNotes() + " · " + ver,
						Style:     ui.TypeLabel,
						StyleFunc: ui.Colored(colors.Text),
					},
					ui.TextView{
						Markdown:   notes,
						Selectable: true,
						OnLinkPress: func(e textview.LinkPressEvent) {
							a.openLink(e.URL)
						},
					},
				},
			},
		})
	}
	items = append(items,
		ui.SettingsItem{
			ID:          "automatic-checks",
			Title:       m.CheckForUpdatesAutomatically(),
			Description: m.AutomaticChecksDescription(),
			Control: ui.Switch{
				Label:   m.CheckForUpdatesAutomatically(),
				Checked: func() bool { a.track(); return a.cfg.UpdateChecks },
				OnChange: func(on bool) {
					a.cfg.UpdateChecks = on
					a.saveConfig()
					a.invalidate()
				},
			},
		},
		ui.SettingsItem{
			ID:          "automatic-downloads",
			Title:       m.DownloadAndInstallUpdatesAutomatically(),
			Description: m.UpdatesInstallInBackground(),
			Control: ui.Switch{
				Label:   m.DownloadAndInstallUpdatesAutomatically(),
				Checked: func() bool { a.track(); return a.cfg.UpdateDownloads },
				OnChange: func(on bool) {
					a.cfg.UpdateDownloads = on
					a.saveConfig()
					a.invalidate()
				},
			},
		},
	)
	return ui.SettingsCategory{
		ID:      "about",
		Section: m.Application(),
		Icon:    lucide.Info,
		Title:   m.About(),
		Groups: []ui.SettingsGroup{
			{
				ID: "app",
				Items: []ui.SettingsItem{{
					ID:          "version",
					Title:       "Locus",
					Description: version,
					Keywords:    []string{m.Version()},
					Control: ui.Button{
						Text:    m.ReleaseHistory(),
						Variant: ui.ButtonSecondary,
						OnPress: func() { a.openLink(releasesURL) },
					},
				}},
			},
			{
				ID:    "updates",
				Title: m.Updates(),
				Items: items,
			},
		},
	}
}
