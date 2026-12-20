package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/ui"
)

// notice is a toast queued before the UI scope mounts or awaiting flush into
// the Toaster.
type notice struct {
	title       string
	description string
	kind        ui.ToastType
	action      string
	onAction    func()
}

// errorNotice queues an error toast. Multi-line messages use the first line
// as the title and the remaining lines as the description.
func (a *application) errorNotice(message string) {
	if message == "" {
		return
	}
	title, description := message, ""
	if i := strings.IndexByte(message, '\n'); i >= 0 {
		title, description = message[:i], strings.TrimSpace(message[i+1:])
	}
	a.notices = append(a.notices, notice{title: title, description: description, kind: ui.ToastError})
	a.flushNotices()
	a.invalidate()
}

// successNotice queues a confirmation toast.
func (a *application) successNotice(message string) {
	if message == "" {
		return
	}
	a.notices = append(a.notices, notice{title: message, kind: ui.ToastSuccess})
	a.flushNotices()
	a.invalidate()
}

// actionNotice queues a toast that stays until the user closes it or runs
// its action, for outcomes that ask the user to do something.
func (a *application) actionNotice(title, description, action string, onAction func()) {
	a.notices = append(a.notices, notice{title: title, description: description, kind: ui.ToastInfo, action: action, onAction: onAction})
	a.flushNotices()
	a.invalidate()
}

// flushNotices delivers queued notices to the NSGo Toaster once mounted.
func (a *application) flushNotices() {
	if a.toaster == nil || a.cx == nil || a.cx.Disposed() {
		return
	}
	for _, n := range a.notices {
		content := ui.ToastContent{
			ID:          n.title,
			Type:        n.kind,
			Title:       n.title,
			Description: n.description,
		}
		if n.action != "" {
			content.Action = n.action
			content.OnAction = n.onAction
			content.Duration = -1
		}
		a.toaster.Show(content)
	}
	a.notices = a.notices[:0]
}

// invalidate notifies reactive bindings that application state changed.
func (a *application) invalidate() {
	if a.rev != nil && !a.closing && (a.cx == nil || !a.cx.Disposed()) {
		a.rev.Update(func(n int) int { return n + 1 })
	}
}
