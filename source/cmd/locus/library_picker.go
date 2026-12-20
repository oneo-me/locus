package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// libraryPicker shows the centered library-selection page inside PlainShell
// without changing the workspace's sidebar presentation.
func (a *application) libraryPicker(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.PlainShell{
		TestID: "library-picker",
		Content: []core.Node{
			core.View{
				Style: ui.FillRest.Merge(core.Style{
					Padding:        core.All(32),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            16,
				}),
				Children: []core.Node{
					core.Text{
						Content:   "Locus",
						Style:     ui.TypeHeading,
						StyleFunc: ui.Colored(colors.Text),
					},
					core.Text{
						ContentFunc: func() string { a.track(); return a.msg().ChooseALibrary() },
						Style:       ui.TypeTitle,
						StyleFunc:   ui.Colored(colors.Text),
					},
					core.Text{
						ContentFunc: func() string { a.track(); return a.msg().OpenAMarkdownLibrary() },
						Style:       ui.TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter}),
						StyleFunc:   ui.Colored(colors.Muted),
					},
					ui.Button{
						TextFunc: func() string { a.track(); return a.msg().OpenLibrary() },
						Variant:  ui.ButtonPrimary,
						Disabled: func() bool { a.track(); return a.choosing },
						OnPress:  a.chooseLibrary,
						TestID:   "picker-open-library",
					},
					ui.Button{
						TextFunc: func() string { a.track(); return a.msg().Settings() },
						Variant:  ui.ButtonGhost,
						OnPress:  a.toggleSettings,
						TestID:   "picker-settings",
					},
				},
			},
		},
	}
}
