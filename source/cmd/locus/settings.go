package main

import (
	"fmt"
	"os"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-me/locus/internal/preferences"
	"github.com/oneo-me/locus/internal/skills"
	"github.com/oneo-me/locus/resources"
)

func (a *application) selectSetting(label string, value *string, options []string, onChanged func(), testID string) core.Node {
	opts := make([]ui.Option[string], len(options))
	for i, opt := range options {
		opt := opt
		opts[i] = ui.Option[string]{
			Value: opt,
			Label: a.optionLabel(opt),
		}
	}
	return ui.Select[string]{
		TestID:  testID,
		Label:   label,
		Options: opts,
		Value:   func() string { a.track(); return *value },
		Style:   core.Style{Width: core.Pt(168)},
		OnChange: func(v string) {
			if *value == v {
				return
			}
			*value = v
			a.saveConfig()
			a.installMenu()
			a.syncCanvasTheme()
			if onChanged != nil {
				onChanged()
			}
			a.invalidate()
		},
	}
}

func (a *application) languageSetting() core.Node {
	opts := make([]ui.Option[string], len(languageOptions))
	for i, opt := range languageOptions {
		opts[i] = ui.Option[string]{
			Value: opt,
			Label: a.languageLabel(opt),
		}
	}
	return ui.Select[string]{
		TestID:  "setting-language",
		Label:   a.msg().Language(),
		Options: opts,
		Value:   func() string { a.track(); return a.cfg.Language },
		Style:   core.Style{Width: core.Pt(168)},
		OnChange: func(v string) {
			if a.cfg.Language == v {
				return
			}
			a.cfg.Language = v
			a.saveConfig()
			a.installMenu()
			a.syncCanvasTheme()
			a.invalidate()
		},
	}
}

func (a *application) settingsDialog(cx *core.Scope) core.Node {
	return ui.SettingsDialog{
		TestID: "settings-dialog",
		Label:  a.msg().Settings(),
		Inset:  ui.ShellHeaderHeight(cx),
		Open: func() bool {
			a.track()
			return a.settingsOpen
		},
		OnOpenChange: func(open bool, _ base.Reason) {
			a.settingsOpen = open
			a.invalidate()
		},
		Content: func(narrow func() bool) core.Node {
			return a.settings(cx, narrow)
		},
	}
}

func (a *application) settings(cx *core.Scope, narrow func() bool) core.Node {
	a.ensureSettingsSignals(cx)
	key := core.NewMemo(cx, func() string {
		a.track()
		m := a.msg()
		var ver, notes string
		if a.updates.found != nil {
			ver, notes = a.updates.found.Version, a.updates.found.Notes
		}
		return fmt.Sprintf("%s\x00%s\x00%s\x00%d\x00%s\x00%s\x00%s\x00%d",
			m.Settings(), a.cfg.Language, a.model.Root,
			a.updates.phase, a.updates.err, ver, notes, a.state.UpdateChecked.UnixNano())
	})
	return core.Dynamic(func(cx *core.Scope) core.Node {
		key.Get()
		var node core.Node
		cx.Untrack(func() {
			node = a.buildSettings(cx, narrow)
		})
		return node
	})
}

func (a *application) buildSettings(cx *core.Scope, narrow func() bool) core.Node {
	m := a.msg()
	colors := ui.ColorsOf(cx)
	item := func(id, title string, control core.Node) ui.SettingsItem {
		return ui.SettingsItem{ID: id, Title: title, Control: control}
	}
	categories := []ui.SettingsCategory{
		{
			ID:      "general",
			Section: m.Application(),
			Icon:    lucide.Settings,
			Title:   m.General(),
			Groups: []ui.SettingsGroup{{
				ID: "library",
				Items: []ui.SettingsItem{
					{
						ID:          "library",
						Title:       m.Library(),
						Description: a.libraryDescription(),
						Control: ui.Button{
							Text:     m.SelectLibrary(),
							Variant:  ui.ButtonSecondary,
							Disabled: func() bool { a.track(); return a.choosing },
							OnPress:  a.chooseLibrary,
						},
					},
					item("editor", m.Editor(), a.selectSetting(m.Editor(), &a.cfg.Editor, []string{"system", "visual-studio-code"}, nil, "setting-editor")),
					item("export", m.ExportDirectory(), ui.Input{
						TestID:      "setting-export",
						Label:       m.ExportDirectory(),
						Placeholder: "~/Downloads",
						Value:       func() string { a.track(); return a.cfg.Export },
						Style:       core.Style{Width: core.Pt(192)},
						OnChange: func(v string) {
							if a.cfg.Export != v {
								a.cfg.Export = v
								a.saveConfig()
							}
						},
					}),
				},
			}},
		},
		{
			ID:      "appearance",
			Section: m.Application(),
			Icon:    lucide.Palette,
			Title:   m.Appearance(),
			Groups: []ui.SettingsGroup{{
				ID: "appearance",
				Items: []ui.SettingsItem{
					item("theme", m.Theme(), a.selectSetting(m.Theme(), &a.cfg.Theme, []string{"system", "light", "dark"}, nil, "setting-theme")),
					item("language", m.Language(), a.languageSetting()),
				},
			}},
		},
		a.aboutCategory(cx),
		{
			ID:      "agents",
			Section: m.Integrations(),
			Icon:    lucide.Bot,
			Title:   m.Agents(),
			Groups: []ui.SettingsGroup{
				{
					ID: "builtin-agent",
					Items: []ui.SettingsItem{
						item("agent-api-url", m.ApiURL(), ui.Input{
							TestID:      "setting-agent-url",
							Label:       m.ApiURL(),
							Placeholder: preferences.DefaultAgentBaseURL,
							Value:       func() string { a.track(); return a.cfg.Agent.BaseURL },
							Style:       core.Style{Width: core.Pt(220)},
							OnChange: func(v string) {
								if a.cfg.Agent.BaseURL != v {
									a.cfg.Agent.BaseURL = v
									a.saveConfig()
									a.syncAgentConfig()
								}
							},
						}),
						item("agent-api-key", m.ApiKey(), ui.Input{
							TestID:      "setting-agent-key",
							Label:       m.ApiKey(),
							Placeholder: "sk-…",
							Masked:      true,
							Value:       func() string { a.track(); return a.cfg.Agent.APIKey },
							Style:       core.Style{Width: core.Pt(220)},
							OnChange: func(v string) {
								if a.cfg.Agent.APIKey != v {
									a.cfg.Agent.APIKey = v
									a.saveConfig()
									a.syncAgentConfig()
								}
							},
						}),
						item("agent-model", m.Model(), ui.Input{
							TestID:      "setting-agent-model",
							Label:       m.Model(),
							Placeholder: "gpt-4.1-mini",
							Value:       func() string { a.track(); return a.cfg.Agent.Model },
							Style:       core.Style{Width: core.Pt(220)},
							OnChange: func(v string) {
								if a.cfg.Agent.Model != v {
									a.cfg.Agent.Model = v
									a.saveConfig()
									a.syncAgentConfig()
								}
							},
						}),
					},
				},
				{
					ID: "skills",
					Items: []ui.SettingsItem{
						item("library-skill", m.InstallAuthoringSkill(), ui.Button{
							Text:     m.InstallInLibrary(),
							Variant:  ui.ButtonSecondary,
							Disabled: func() bool { a.track(); return a.model.Root == "" },
							OnPress:  func() { a.installSkill(a.model.Root) },
						}),
						item("global-skill", m.InstallAuthoringSkillGlobally(), ui.Button{
							Text:    m.InstallGlobally(),
							Variant: ui.ButtonSecondary,
							OnPress: func() {
								home, err := os.UserHomeDir()
								if err != nil {
									a.errorNotice(err.Error())
								} else {
									a.installSkill(home)
								}
							},
						}),
					},
				},
			},
		},
		{
			ID:      "mcp",
			Section: m.Integrations(),
			Icon:    lucide.Radio,
			Title:   "MCP",
			Groups: []ui.SettingsGroup{{
				ID: "connection",
				Items: []ui.SettingsItem{
					item("enable", m.EnableReadOnlyDiscovery(), ui.Switch{
						TestID:  "setting-mcp-enable",
						Label:   m.EnableReadOnlyDiscovery(),
						Checked: func() bool { a.track(); return a.cfg.MCP },
						OnChange: func(on bool) {
							a.cfg.MCP = on
							a.saveConfig()
							a.restartMCP()
							a.invalidate()
						},
					}),
					item("port", m.Port(), ui.NumberInput{
						TestID: "setting-mcp-port",
						Label:  m.Port(),
						Min:    1,
						Max:    65535,
						Step:   1,
						Value:  func() float64 { a.track(); return float64(a.cfg.Port) },
						Style:  core.Style{Width: core.Pt(168)},
						OnChange: func(v float64) {
							if port := int(v); a.cfg.Port != port {
								a.cfg.Port = port
								a.saveConfig()
							}
						},
					}),
					item("apply", m.ApplyConnection(), ui.Button{
						Text:    m.ApplyConnection(),
						Variant: ui.ButtonSecondary,
						OnPress: a.restartMCP,
					}),
					item("status", m.Status(), core.Text{
						ContentFunc: func() string {
							a.track()
							status := a.msg().Stopped()
							if a.service != nil {
								status = a.service.Address + "/mcp"
							}
							if a.mcpError != "" {
								status = a.mcpError
							}
							return status
						},
						Style:     ui.TypeBody.Merge(core.Style{Width: core.Pt(192)}),
						StyleFunc: ui.Colored(colors.Muted),
					}),
				},
			}},
		},
	}

	return ui.Settings{
		TestID:            "settings-view",
		Categories:        categories,
		Category:          a.settingsCategory,
		Query:             a.settingsQuery,
		Narrow:            narrow,
		Title:             m.Settings(),
		SearchLabel:       m.SearchSettings(),
		SearchPlaceholder: m.SearchSettingsPlaceholder(),
		ResultsTitle:      m.SearchResults(),
		EmptyText:         m.NoMatchingSettings(),
		CloseLabel:        m.CloseSettings(),
		OnClose:           a.toggleSettings,
	}
}

func (a *application) libraryDescription() string {
	if a.model.Root == "" {
		return a.msg().ChooseALibrary()
	}
	return a.model.Root
}

func (a *application) installSkill(root string) {
	go func() {
		bundled, err := resources.LocusSkillFS()
		if err == nil {
			err = skills.InstallFS(root, bundled)
		}
		a.post(func() {
			if err != nil {
				a.errorNotice(err.Error())
			} else {
				a.successNotice(a.msg().SkillInstalled())
			}
		})
	}()
}
