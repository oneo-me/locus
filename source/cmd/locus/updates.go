package main

import (
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"
)

const releasesURL = "https://github.com/oneo-dev/locus/releases"

// updateFlow is what the About page knows beyond updater.Status: the check
// the user asked for and how it ended. NSGo's updater owns everything else,
// including the daily schedule, the automatic preferences and the last check.
type updateFlow struct {
	checking bool
	current  bool // the last check the user asked for found nothing newer
	err      string
}

// adoptUpdateChoices moves the automatic update choices v0.2026.1 kept in
// settings.yaml to NSGo's updater. A choice this copy cannot apply, as in a
// development build, stays for one that can.
func (a *application) adoptUpdateChoices() {
	managed := updater.CapabilityOf(a.cx).Managed
	moved := false
	if on := a.cfg.UpdateChecks; on != nil && (managed == updater.ManagedSelf || managed == updater.ManagedPage) {
		updater.SetAutomaticChecks(a.cx, *on)
		a.cfg.UpdateChecks, moved = nil, true
	}
	if on := a.cfg.UpdateDownloads; on != nil && managed == updater.ManagedSelf {
		updater.SetAutomaticDownloads(a.cx, *on)
		a.cfg.UpdateDownloads, moved = nil, true
	}
	if moved {
		a.saveConfig()
	}
}

// updatesEnabled reports whether this copy checks for updates. Development
// builds and copies a package manager owns do not.
func (a *application) updatesEnabled() bool {
	if a.cx == nil || a.cx.Disposed() {
		return false
	}
	managed := updater.CapabilityOf(a.cx).Managed
	return managed == updater.ManagedSelf || managed == updater.ManagedPage
}

// checkForUpdates opens About and checks as the user asked.
func (a *application) checkForUpdates() {
	a.openAbout()
	a.checkUpdates()
}

// openAbout shows the About page in Settings.
func (a *application) openAbout() {
	a.setSettingsCategory("about")
	a.setSettingsQuery("")
	a.settingsOpen, a.commandsOpen = true, false
	a.invalidate()
}

// checkUpdates asks for a newer release and reports on the About page, unless
// a check, download, or pending relaunch is under way.
func (a *application) checkUpdates() {
	a.findUpdate(func(u updater.Update) { a.updates.current = !u.Found() })
}

// installUpdate downloads the newest release, then offers a relaunch; one the
// user puts off installs as Locus quits. A copy that cannot replace itself
// opens the release's page instead.
func (a *application) installUpdate() {
	a.findUpdate(func(u updater.Update) {
		switch {
		case !u.Found():
			a.updates.current = true
		case u.Size == 0:
			a.openLink(u.Page)
		default:
			updater.Download(a.cx, u, func(err error) { a.updateDownloaded(u.Version, err) })
		}
	})
}

// findUpdate checks for a newer release and hands found the answer unless the
// check failed.
func (a *application) findUpdate(found func(updater.Update)) {
	if !a.updatesEnabled() || a.updates.checking || updater.Status(a.cx).Phase != updater.PhaseIdle {
		return
	}
	a.updates = updateFlow{checking: true}
	a.invalidate()
	updater.Find(a.cx, false, func(u updater.Update) {
		a.updates.checking = false
		if u.Err != nil {
			a.updates.err = u.Err.Error()
		} else {
			found(u)
		}
		a.invalidate()
	})
}

// updateDownloaded reports how a download the user asked for ended.
func (a *application) updateDownloaded(version string, err error) {
	if err != nil {
		a.updateFailed(err)
		return
	}
	updater.InstallOnQuit(a.cx)
	if !a.settingsOpen || a.getSettingsCategory() != "about" {
		m := a.msg()
		a.actionNotice("Locus "+version, m.RestartToFinishUpdating(), m.Restart(), a.relaunchForUpdate)
	}
}

func (a *application) updateFailed(err error) {
	a.updates.err = err.Error()
	a.errorNotice(a.msg().UpdateFailed() + "\n" + err.Error())
}

func (a *application) relaunchForUpdate() {
	updater.Install(a.cx, func(err error) {
		if err != nil {
			a.updateFailed(err)
		}
	})
}

// updatePending reports a release the user has not installed or relaunched
// into yet, which the Settings button highlights.
func (a *application) updatePending() bool {
	if !a.updatesEnabled() {
		return false
	}
	s := updater.Status(a.cx)
	return s.Available.Version != "" || s.Phase == updater.PhaseReady
}

// loadUpdateNotes reads the found release's notes when the manifest keeps
// them in a file of their own; updater.Status carries them afterwards.
func (a *application) loadUpdateNotes() {
	if !a.updatesEnabled() {
		return
	}
	if notes := updater.Status(a.cx).Available.Notes; notes.Markdown == "" && notes.Size > 0 {
		updater.LoadNotes(a.cx, notes, func(string, error) {})
	}
}

// appVersion is the running version, empty for builds without one.
func appVersion() string {
	info := core.App()
	if info.Development {
		return ""
	}
	return info.Version
}

// updateStatus describes the update state in the About page.
func (a *application) updateStatus() string {
	m := a.msg()
	if !a.updatesEnabled() {
		return m.ThisBuildDoesNotUpdateItself()
	}
	s := updater.Status(a.cx)
	switch {
	case s.Phase == updater.PhaseDownloading:
		return m.DownloadingUpdate()
	case a.updates.checking:
		return m.CheckingForUpdates()
	case a.updates.err != "":
		return m.UpdateFailed() + " · " + a.updates.err
	case s.Phase == updater.PhaseReady || s.Phase == updater.PhaseInstalling:
		return m.RestartToFinishUpdating()
	case s.Available.Version != "":
		return m.NewVersion() + " " + s.Available.Version
	}
	checked := m.NotCheckedYet()
	if !s.LastCheck.IsZero() {
		checked = m.LastChecked() + " · " + s.LastCheck.Local().Format("2006-01-02 15:04")
	}
	if a.updates.current {
		return m.UpToDate() + " " + checked
	}
	return checked
}

// updateAction builds the control that moves the update forward.
func (a *application) updateAction() core.Node {
	m := a.msg()
	enabled := a.updatesEnabled()
	var s updater.State
	if enabled {
		s = updater.Status(a.cx)
	}
	switch {
	case s.Phase == updater.PhaseDownloading:
		return ui.Progress{
			Value: func() float32 { return float32(updater.Status(a.cx).Fraction() * 100) },
			Label: m.DownloadingUpdate(),
			Style: core.Style{Width: core.Pt(160)},
		}
	case a.updates.checking:
		return ui.Button{
			Text:     m.Checking(),
			Variant:  ui.ButtonSecondary,
			Disabled: func() bool { return true },
		}
	case s.Phase == updater.PhaseReady || s.Phase == updater.PhaseInstalling:
		return ui.Button{
			Text:     m.RestartToUpdate(),
			Variant:  ui.ButtonPrimary,
			Disabled: func() bool { return s.Phase == updater.PhaseInstalling },
			OnPress:  a.relaunchForUpdate,
		}
	case s.Available.Version != "" && s.Capability.Managed == updater.ManagedPage:
		return ui.Button{
			Text:    m.UpdateDetails(),
			Variant: ui.ButtonPrimary,
			OnPress: func() { a.openLink(s.Available.Page) },
		}
	case s.Available.Version != "":
		return ui.Button{
			Text:    m.DownloadAndInstall(),
			Variant: ui.ButtonPrimary,
			OnPress: a.installUpdate,
		}
	default:
		return ui.Button{
			Text:     m.CheckForUpdatesButton(),
			Variant:  ui.ButtonSecondary,
			Disabled: func() bool { return !enabled },
			OnPress:  a.checkUpdates,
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
	var status updater.State
	enabled := a.updatesEnabled()
	if enabled {
		status = updater.Status(a.cx)
	}
	if notes := status.Available.Notes.Markdown; notes != "" {
		ver := status.Available.Version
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
				Label:    m.CheckForUpdatesAutomatically(),
				Disabled: func() bool { return !enabled },
				Checked:  func() bool { return enabled && updater.Status(a.cx).AutomaticChecks },
				OnChange: func(on bool) { updater.SetAutomaticChecks(a.cx, on) },
			},
		},
		ui.SettingsItem{
			ID:          "automatic-downloads",
			Title:       m.DownloadAndInstallUpdatesAutomatically(),
			Description: m.UpdatesInstallInBackground(),
			Control: ui.Switch{
				Label:    m.DownloadAndInstallUpdatesAutomatically(),
				Disabled: func() bool { return status.Capability.Managed != updater.ManagedSelf },
				Checked:  func() bool { return enabled && updater.Status(a.cx).AutomaticDownloads },
				OnChange: func(on bool) { updater.SetAutomaticDownloads(a.cx, on) },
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
