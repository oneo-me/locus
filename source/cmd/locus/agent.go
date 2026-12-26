package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	agio "github.com/nsgo-dev/nsgo-agio"
	"github.com/nsgo-dev/nsgo-agio/chatview"
	"github.com/nsgo-dev/nsgo-agio/transcript"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/ui/chat"
	locusagent "github.com/oneo-dev/locus/internal/agent"
)

const agentDrawerWidth core.Points = 380

func (a *application) activeAgentBackend() agio.Backend {
	if a.agentBackendOverride != nil {
		return a.agentBackendOverride
	}
	if a.agentRuntime != nil {
		return a.agentRuntime.Backend()
	}
	return nil
}

func (a *application) setAgentConvID(id string) {
	a.agentConvID = id
	if a.agentConvSig != nil && !a.closing && (a.cx == nil || !a.cx.Disposed()) {
		a.agentConvSig.Set(id)
	}
}

func (a *application) trackAgentRuntime() {
	if a.agentRuntimeRev != nil {
		_ = a.agentRuntimeRev.Get()
	}
}

func (a *application) bumpAgentRuntime() {
	if a.agentRuntimeRev != nil && !a.closing && (a.cx == nil || !a.cx.Disposed()) {
		a.agentRuntimeRev.Update(func(n int) int { return n + 1 })
	}
}

func (a *application) ensureAgentReady() {
	if a.model.Root == "" || a.closing {
		return
	}
	if a.agentBackendOverride == nil {
		if !a.cfg.Agent.Configured() {
			return
		}
		if a.agentRuntime == nil || a.agentRuntime.LibraryDir() != a.model.Root {
			if a.agentRuntime != nil {
				_ = a.agentRuntime.Close()
				a.agentRuntime = nil
			}
			var sessionsDir, skillsDir string
			if a.dataDir != "" {
				sessionsDir = filepath.Join(a.dataDir, "agent-sessions")
				skillsDir = filepath.Join(a.dataDir, "agent-skills")
			}
			rt, err := locusagent.New(locusagent.Options{
				LibraryDir:  a.model.Root,
				SessionsDir: sessionsDir,
				SkillsDir:   skillsDir,
				Config:      a.cfg.Agent,
				HTTPClient:  a.agentClient,
			})
			if err != nil {
				a.agentError = err.Error()
				a.bumpAgentRuntime()
				a.invalidate()
				return
			}
			a.agentRuntime = rt
			a.agentError = ""
			a.setAgentConvID("")
			a.bumpAgentRuntime()
		}
	}
	backend := a.activeAgentBackend()
	if backend != nil && a.agentConvID == "" {
		id, err := backend.Create(agio.Create{Dir: a.model.Root})
		if err != nil {
			a.agentError = err.Error()
			a.bumpAgentRuntime()
			a.invalidate()
			return
		}
		a.agentError = ""
		a.setAgentConvID(id)
	}
}

func (a *application) syncAgentConfig() {
	if a.agentRuntime != nil {
		a.agentRuntime.UpdateConfig(a.cfg.Agent)
	}
	if a.agentOpen && a.cfg.Agent.Configured() && a.activeAgentBackend() == nil {
		a.ensureAgentReady()
	}
	a.invalidate()
}

func (a *application) newAgentConversation() {
	if a.model.Root == "" || a.closing {
		return
	}
	backend := a.activeAgentBackend()
	if backend == nil {
		a.ensureAgentReady()
		a.invalidate()
		return
	}
	oldID := a.agentConvID
	id, err := backend.Create(agio.Create{Dir: a.model.Root})
	if err != nil {
		a.errorNotice(err.Error())
		return
	}
	a.setAgentConvID(id)
	if oldID != "" && oldID != id {
		go backend.Remove(oldID)
	}
	a.invalidate()
}

func (a *application) closeAgent() {
	if a.agentRuntime != nil {
		_ = a.agentRuntime.Close()
		a.agentRuntime = nil
	}
	a.agentError = ""
	a.setAgentConvID("")
	a.bumpAgentRuntime()
}

func (a *application) toggleAgent() {
	if a.model.Root == "" || a.closing {
		return
	}
	a.agentOpen = !a.agentOpen
	if a.agentOpen && (a.cfg.Agent.Configured() || a.agentBackendOverride != nil) {
		a.ensureAgentReady()
	}
	a.invalidate()
}

func (a *application) openAgentSettings() {
	a.setSettingsCategory("agents")
	a.setSettingsQuery("")
	if !a.settingsOpen {
		a.toggleSettings()
	} else {
		a.invalidate()
	}
}

func (a *application) agentButton(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.IconButton{
		TestID:    "action-agent",
		Icon:      lucide.Sparkles,
		LabelFunc: func() string { a.track(); return a.msg().Agent() },
		Disabled:  func() bool { a.track(); return a.model.Root == "" },
		Tint: func() core.Color {
			a.track()
			if a.agentOpen {
				return colors.Accent()
			}
			return colors.Text()
		},
		OnPress: a.toggleAgent,
	}
}

func (a *application) agentDrawer(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)

	// Keep the chat subtree stable across unrelated workspace updates (such as
	// selecting notes) so drafts, scroll position, and chatview.Bind survive.
	modeKey := core.NewMemo(cx, func() string {
		a.track()
		a.trackAgentRuntime()
		if !a.cfg.Agent.Configured() && a.agentBackendOverride == nil {
			return "unconfigured"
		}
		if a.agentError != "" {
			return "error:" + a.agentError
		}
		if a.activeAgentBackend() == nil {
			return "pending"
		}
		var rev int
		if a.agentRuntimeRev != nil {
			rev = a.agentRuntimeRev.Get()
		}
		return fmt.Sprintf("ready:%d", rev)
	})

	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			Height:     core.Pct(100),
			MinHeight:  core.Pt(0),
			FlexShrink: core.NoShrink,
		},
		Children: []core.Node{
			core.View{
				Style:     core.Style{Width: core.Pt(1), Height: core.Pct(100), FlexShrink: core.NoShrink},
				StyleFunc: ui.Filled(colors.Border),
			},
			core.View{
				TestID:    "agent-drawer",
				LabelFunc: func() string { a.track(); return a.msg().AgentPanel() },
				Style: core.Style{
					Width:      core.Pt(agentDrawerWidth),
					Height:     core.Pct(100),
					MinHeight:  core.Pt(0),
					FlexShrink: core.NoShrink,
				},
				StyleFunc: ui.Filled(colors.Surface),
				Children: []core.Node{
					a.agentDrawerHeader(cx),
					core.View{
						Style: ui.FillRest.Merge(core.Style{MinHeight: core.Pt(0)}),
						Children: []core.Node{
							core.Dynamic(func(cx *core.Scope) core.Node {
								key := modeKey.Get()
								switch {
								case key == "unconfigured":
									return a.agentUnconfiguredView(cx)
								case strings.HasPrefix(key, "error:"):
									return a.agentErrorView(cx, strings.TrimPrefix(key, "error:"))
								case key == "pending":
									cx.Post(func() {
										if a.agentOpen && !a.closing {
											a.ensureAgentReady()
											a.invalidate()
										}
									})
									return core.View{Style: ui.FillRest}
								default:
									var backend agio.Backend
									cx.Untrack(func() { backend = a.activeAgentBackend() })
									if backend == nil {
										return core.View{Style: ui.FillRest}
									}
									return core.Func(func(cx *core.Scope) core.Node {
										model := chatview.Bind(cx, backend)
										return a.agentChat(cx, model)
									})
								}
							}),
						},
					},
				},
			},
		},
	}
}

func (a *application) agentDrawerHeader(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{Width: core.Pct(100), FlexShrink: core.NoShrink},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Height:     core.Pt(40),
					Padding:    core.Symmetric(0, 12),
					Gap:        6,
				},
				Children: []core.Node{
					ui.Icon(lucide.Sparkles, 15, colors.Muted),
					core.Text{
						ContentFunc: func() string { a.track(); return a.msg().Agent() },
						MaxLines:    1,
						Style:       ui.TypeLabel.Merge(core.Style{FontWeight: ui.Bold}),
						StyleFunc:   ui.Colored(colors.Text),
					},
					ui.Spacer{},
					ui.IconButton{
						TestID:    "agent-new-conversation",
						Icon:      lucide.SquarePen,
						IconSize:  15,
						LabelFunc: func() string { a.track(); return a.msg().NewConversation() },
						Disabled: func() bool {
							a.track()
							a.trackAgentRuntime()
							return a.activeAgentBackend() == nil || (!a.cfg.Agent.Configured() && a.agentBackendOverride == nil)
						},
						OnPress: a.newAgentConversation,
					},
					ui.IconButton{
						TestID:    "agent-close",
						Icon:      lucide.X,
						IconSize:  16,
						LabelFunc: func() string { a.track(); return a.msg().Close() },
						OnPress: func() {
							a.agentOpen = false
							a.invalidate()
						},
					},
				},
			},
			core.View{
				Style:     core.Style{Width: core.Pct(100), Height: core.Pt(1), FlexShrink: core.NoShrink},
				StyleFunc: ui.Filled(colors.Border),
			},
		},
	}
}

func (a *application) agentUnconfiguredView(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID: "agent-unconfigured",
		Style: ui.FillRest.Merge(core.Style{
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(24),
			Gap:            12,
		}),
		Children: []core.Node{
			ui.Icon(lucide.Sparkles, 24, colors.Muted),
			core.Text{
				ContentFunc: func() string { a.track(); return a.msg().ConfigureAgent() },
				Style:       ui.TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter}),
				StyleFunc:   ui.Colored(colors.Muted),
			},
			ui.Button{
				TestID:   "agent-open-settings",
				TextFunc: func() string { a.track(); return a.msg().OpenAgentSettings() },
				Variant:  ui.ButtonSecondary,
				OnPress:  a.openAgentSettings,
			},
		},
	}
}

func (a *application) agentErrorView(cx *core.Scope, message string) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID: "agent-error",
		Style: ui.FillRest.Merge(core.Style{
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(24),
			Gap:            12,
		}),
		Children: []core.Node{
			ui.Icon(lucide.CircleAlert, 22, colors.Danger),
			core.Text{
				Content:   message,
				Style:     ui.TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter}),
				StyleFunc: ui.Colored(colors.Danger),
			},
			ui.Button{
				TestID:   "agent-open-settings",
				TextFunc: func() string { a.track(); return a.msg().OpenAgentSettings() },
				Variant:  ui.ButtonSecondary,
				OnPress:  a.openAgentSettings,
			},
		},
	}
}

func (a *application) agentChat(cx *core.Scope, m *chatview.Model) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		convID := a.agentConvSig.Get()
		if convID == "" {
			cx.Post(func() {
				if a.agentOpen && !a.closing && a.agentConvID == "" {
					a.ensureAgentReady()
					a.invalidate()
				}
			})
			return core.View{Style: ui.FillRest}
		}
		return a.agentConversationView(cx, m, convID)
	})
}

func (a *application) agentConversationView(cx *core.Scope, m *chatview.Model, convID string) core.Node {
	colors := ui.ColorsOf(cx)
	state := chat.NewConversationState(cx)
	draft := core.NewSignal(cx, "")

	conv := func() *agio.Conversation { return m.Conversation(convID) }
	turns := core.NewMemoFunc(cx, func() []string {
		ts := conv().Turns
		ids := make([]string, len(ts))
		for i, t := range ts {
			ids[i] = t.ID
		}
		return ids
	}, slices.Equal).Get

	send := func() {
		text := strings.TrimSpace(draft.GetUntracked())
		if text == "" {
			return
		}
		draft.Set("")
		state.JumpToLatest()
		var wantModel string
		if a.agentRuntime != nil {
			wantModel = a.agentRuntime.ModelKey()
		}
		m.Do(func(b agio.Backend) error {
			if wantModel != "" {
				if c := b.State().Conversation(convID); c != nil && c.Model != wantModel {
					_ = b.Choose(convID, agio.Choice{Model: &wantModel})
				}
			}
			return b.Send(convID, agio.Message{Text: text})
		}, func(err error) {
			if err != nil && !cx.Disposed() && draft.GetUntracked() == "" {
				draft.Set(text)
			}
		})
	}

	bannerText := func() string {
		s := m.State()
		var parts []string
		if s.Err != "" {
			parts = append(parts, s.Err)
		}
		if c := s.Conversation(convID); c != nil && c.Err != "" {
			parts = append(parts, c.Err)
		}
		if n := m.Notice(); n != "" {
			parts = append(parts, n)
		}
		return strings.Join(parts, "\n")
	}

	return core.View{
		Style: ui.FillRest.Merge(core.Style{MinHeight: core.Pt(0)}),
		Children: []core.Node{
			core.View{
				Style: ui.FillRest.Merge(core.Style{MinHeight: core.Pt(0)}),
				Children: []core.Node{
					chat.Conversation{
						State:     state,
						JumpLabel: a.msg().JumpToLatest(),
						TestID:    "agent-conversation",
						Children: []core.Node{
							core.Each(turns, func(id string) string { return id }, func(cx *core.Scope, id func() string, _ func() int) core.Node {
								tid := core.Untracked(cx, id)
								return a.agentTurnView(cx, m, convID, state, tid)
							}),
						},
					},
				},
			},
			core.View{
				Style: core.Style{
					Width:      core.Pct(100),
					Padding:    core.All(12),
					Gap:        8,
					FlexShrink: core.NoShrink,
				},
				Children: []core.Node{
					core.Show{
						When: func() bool { return bannerText() != "" },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "agent-error-banner",
								Style: core.Style{
									Direction:    core.Row,
									AlignItems:   core.AlignCenter,
									Gap:          6,
									Padding:      core.Symmetric(6, 10),
									CornerRadius: ui.RadiusControl,
									BorderWidth:  1,
								},
								StyleFunc: func() core.Style {
									return core.Style{
										Background:  ui.Alpha(colors.Danger(), 0.08),
										BorderColor: ui.Alpha(colors.Danger(), 0.25),
									}
								},
								Children: []core.Node{
									ui.Icon(lucide.CircleAlert, 14, colors.Danger),
									core.Text{
										ContentFunc: bannerText,
										Selectable:  core.SelectableOn,
										Style:       ui.TypeCaption.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
										StyleFunc:   ui.Colored(colors.Danger),
									},
								},
							}
						},
					},
					chat.Composer{
						TestID:          "agent-composer",
						Label:           a.msg().Agent(),
						PlaceholderFunc: func() string { a.track(); return a.msg().AgentPlaceholder() },
						SendLabel:       a.msg().Send(),
						StopLabel:       a.msg().Stop(),
						State:           state,
						Draft:           draft.Get,
						OnDraftChange:   draft.Set,
						Running: func() bool {
							c := conv()
							return c.Running || c.Starting
						},
						SendDisabled: func() bool {
							s := m.State()
							return s.Err != "" || (!s.Ready() && !conv().Bound)
						},
						OnSend: send,
						OnStop: func() {
							m.Do(func(b agio.Backend) error { return b.Stop(convID) }, nil)
						},
					},
				},
			},
		},
	}
}

func (a *application) agentTurnView(cx *core.Scope, m *chatview.Model, convID string, state *chat.ConversationState, tid string) core.Node {
	colors := ui.ColorsOf(cx)
	current := func() *transcript.Turn {
		for _, t := range m.Conversation(convID).Turns {
			if t.ID == tid {
				return t
			}
		}
		return &transcript.Turn{ID: tid}
	}
	final := func() *transcript.Segment { return current().Final() }
	markdown := func(text func() string) core.Node {
		return ui.TextView{
			MarkdownFunc: text,
			Selectable:   true,
			OnLinkPress:  func(e textview.LinkPressEvent) { a.openLink(e.URL) },
		}
	}

	return chat.Turn{
		Conversation: state,
		TestID:       "agent-turn-" + tid,
		Status:       func() chat.Status { return agentChatStatus(current().Status) },
		Summary:      func() string { a.track(); return a.msg().Worked() },
		Working:      func() string { a.track(); return a.msg().Working() },
		Prompt: func(cx *core.Scope) core.Node {
			t := core.Untracked(cx, current)
			return core.Text{
				Content:    t.Prompt,
				Selectable: core.SelectableOn,
				Style:      ui.TypeBody.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
				StyleFunc:  ui.Colored(colors.Text),
			}
		},
		Steps: func() []chat.Step {
			return a.agentTurnSteps(current(), func(s string) chat.View {
				return func(cx *core.Scope) core.Node {
					return markdown(func() string { return s })
				}
			})
		},
		HasFinal: func() bool { return final() != nil },
		Final: func(cx *core.Scope) core.Node {
			return markdown(func() string {
				if f := final(); f != nil {
					return f.Text
				}
				return ""
			})
		},
		Footer: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				t := current()
				if t.Err == "" {
					return core.Group(nil)
				}
				return core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
					Children: []core.Node{
						ui.Icon(lucide.CircleAlert, 14, colors.Danger),
						core.Text{
							Content:    t.Err,
							Selectable: core.SelectableOn,
							Style:      ui.TypeCaption.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
							StyleFunc:  ui.Colored(colors.Danger),
						},
					},
				}
			})
		},
		Actions: func(cx *core.Scope) core.Node {
			return chat.Actions{
				TestID: "agent-turn-actions-" + tid,
				Text: func() string {
					if f := final(); f != nil {
						return f.Text
					}
					return ""
				},
			}
		},
		ShowActions: func() bool {
			t := current()
			return t.Status != transcript.Running && t.Final() != nil
		},
	}
}

func (a *application) agentTurnSteps(t *transcript.Turn, markdown func(string) chat.View) []chat.Step {
	final := t.Final()
	msg := a.msg()
	var out []chat.Step
	var group []*transcript.Segment
	flush := func() {
		if len(group) == 0 {
			return
		}
		title := msg.Worked()
		if len(group) == 1 && group[0].Kind == transcript.Thinking {
			title = msg.Thought()
		}
		step := chat.Step{ID: "g-" + group[0].ID, Title: title}
		for _, s := range group {
			step.Activities = append(step.Activities, agentActivity(msg.Thought(), msg.ToolActivity(), s))
		}
		out = append(out, step)
		group = nil
	}
	for _, s := range t.Segments {
		if s == final {
			continue
		}
		if s.Kind == transcript.Text {
			flush()
			out = append(out, chat.Step{ID: s.ID, Message: markdown(s.Text)})
			continue
		}
		group = append(group, s)
	}
	flush()
	return out
}

func agentActivity(thoughtLabel, toolLabel string, s *transcript.Segment) chat.Activity {
	act := chat.Activity{
		ID:     s.ID,
		Status: agentChatStatus(s.Status),
	}
	body := strings.TrimRight(s.Text, "\n")
	if s.Kind == transcript.Thinking {
		act.Icon = lucide.Brain
		act.Action = thoughtLabel
		if body != "" {
			act.Content = func(cx *core.Scope) core.Node {
				return core.Text{
					Content:    body,
					Selectable: core.SelectableOn,
					Style:      ui.TypeCaption.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc:  ui.Colored(ui.ColorsOf(cx).Muted),
				}
			}
		}
		return act
	}
	act.Icon = lucide.Wrench
	act.Action = s.Tool
	if act.Action == "" {
		act.Action = toolLabel
	}
	act.Detail = s.Preview
	if strings.TrimSpace(body) != "" {
		act.Mono = true
		act.MaxHeight = 240
		act.Content = func(cx *core.Scope) core.Node {
			return core.Text{
				Content:    body,
				Selectable: core.SelectableOn,
				Style: ui.TypeCaption.Merge(core.Style{
					FontFamily: core.FontMonospace,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
				}),
				StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted),
			}
		}
	}
	return act
}

func agentChatStatus(s transcript.Status) chat.Status {
	switch s {
	case transcript.Completed:
		return chat.Completed
	case transcript.Failed:
		return chat.Failed
	case transcript.Cancelled:
		return chat.Cancelled
	default:
		return chat.Running
	}
}
