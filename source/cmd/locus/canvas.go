package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/canvas"
	"github.com/oneo-dev/locus/internal/library"
)

// canvasAccess restricts a canvas WebView to its own custom-scheme origin,
// blocking arbitrary top-level navigations and media capture requests.
type canvasAccess struct{}

func (canvasAccess) Allows(req core.AccessRequest) bool {
	if req.Permission == core.AccessWebView && req.Method == "" {
		return strings.HasPrefix(req.Resource, canvas.Scheme+"://")
	}
	return false
}

func (canvasAccess) WebHosts() []string   { return nil }
func (canvasAccess) WebSchemes() []string { return nil }

// canvasLinkScript intercepts link clicks inside a canvas page and forwards
// them to the Go host via window.nsgo.postMessage so locus://, relative note,
// and external URLs open through Locus instead of navigating the WebView.
const canvasLinkScript = `(function(){
if (window.__locusLinkHook) return;
window.__locusLinkHook = true;
document.addEventListener('click', function(e) {
  if (e.defaultPrevented || e.button !== 0) return;
  var a = e.target && e.target.closest ? e.target.closest('a[href]') : null;
  if (!a) return;
  var raw = a.getAttribute('href');
  if (!raw || raw.startsWith('#')) return;
  var target = raw;
  if (!raw.startsWith('locus://')) {
    try {
      var u = new URL(raw, location.href);
      if (u.href === location.href) return;
      if (u.protocol === 'http:' || u.protocol === 'https:' || u.protocol === 'mailto:') {
        target = u.href;
      }
    } catch (_) {}
  }
  e.preventDefault();
  if (window.nsgo && window.nsgo.postMessage) {
    window.nsgo.postMessage(JSON.stringify({type: 'locus:link', url: target}));
  }
}, true);
})();`

func (a *application) serveCanvasRequest(req *core.WebSchemeRequest) *core.WebSchemeResponse {
	if req == nil {
		return &core.WebSchemeResponse{Status: http.StatusBadRequest}
	}
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}
	httpReq, err := http.NewRequest(method, req.URL, nil)
	if err != nil {
		return &core.WebSchemeResponse{Status: http.StatusBadRequest}
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, httpReq)
	res := rec.Result()
	headers := make(map[string]string, len(res.Header))
	for k, vals := range res.Header {
		if len(vals) > 0 {
			headers[k] = strings.Join(vals, ", ")
		}
	}
	return &core.WebSchemeResponse{
		Status:  rec.Code,
		Headers: headers,
		Body:    rec.Body.Bytes(),
	}
}

func (a *application) syncCanvas() {
	note := library.Find(a.model.Notes, a.model.Selected)
	key := ""
	if note != nil && note.Canvas != "" {
		key = a.model.Root + "\x00" + note.Path
	}
	if key == a.canvasKey {
		return
	}
	a.canvasKey = key
	a.canvasGeneration++
	ticket := a.canvasGeneration
	a.canvasError = ""
	a.canvasLoading = false
	a.setCanvasURL("")
	a.router.Close(a.session)
	a.session = nil
	if key == "" {
		a.invalidate()
		return
	}
	root, p, title := a.model.Root, note.Path, note.Title
	a.canvasLoading = true
	a.invalidate()
	go func() {
		session, err := a.router.Open(root, p, title)
		a.post(func() {
			if a.closing || ticket != a.canvasGeneration {
				a.router.Close(session)
				return
			}
			a.canvasLoading = false
			if err != nil {
				a.canvasError = err.Error()
				a.errorNotice(err.Error())
				a.invalidate()
				return
			}
			a.session = session
			a.setCanvasURL(session.URL())
			a.invalidate()
		})
	}()
}

func (a *application) canvasView(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.Show{
		When: func() bool {
			return a.getCanvasURL() != ""
		},
		Then: func(cx *core.Scope) core.Node {
			return core.Func(func(cx *core.Scope) core.Node {
				cx.ProvideAccess(canvasAccess{})
				return core.WebView{
					TestID:                          "canvas-webview",
					Ref:                             a.webRef,
					SourceFunc:                      func() core.WebSource { return core.WebSrc(a.getCanvasURL()) },
					InjectedJavaScriptBeforeContent: canvasLinkScript,
					Style:                           ui.FillRest,
					OnOpenWindow: func(req core.WebWindowRequest) {
						if req.URL != "" {
							a.openLink(req.URL)
						}
					},
					OnMessage: func(data string) {
						var msg struct {
							Type string `json:"type"`
							URL  string `json:"url"`
						}
						if json.Unmarshal([]byte(data), &msg) == nil && msg.Type == "locus:link" && msg.URL != "" {
							a.openLink(msg.URL)
						}
					},
					OnLoad: func(core.WebNavigation) {
						a.syncCanvasTheme()
					},
					OnError: func(err error) {
						if err == nil {
							return
						}
						if we, ok := err.(*core.WebError); ok && we.URL != "" && we.URL != a.getCanvasURL() {
							if strings.HasPrefix(we.URL, "locus://") {
								a.openLink(we.URL)
							}
							return
						}
						a.canvasError = err.Error()
						a.errorNotice(err.Error())
						a.invalidate()
					},
				}
			})
		},
		Else: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				a.track()
				if a.canvasError != "" {
					return core.View{
						Style: core.Style{Padding: core.All(16)},
						Children: []core.Node{
							core.Text{
								Content:   a.canvasError,
								Style:     ui.TypeBody,
								StyleFunc: ui.Colored(colors.Danger),
							},
						},
					}
				}
				return core.View{
					Style: core.Style{Padding: core.All(16)},
					Children: []core.Node{
						core.Text{
							Content:   a.msg().Loading(),
							Style:     ui.TypeBody,
							StyleFunc: ui.Colored(colors.Muted),
						},
					},
				}
			})
		},
	}
}

func (a *application) exportCanvas() {
	if a.session == nil || a.exporting {
		return
	}
	a.exporting = true
	a.invalidate()
	session := a.session
	directory := a.cfg.Export
	if directory == "" {
		home, _ := os.UserHomeDir()
		directory = filepath.Join(home, "Downloads")
	}
	if strings.HasPrefix(directory, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			a.exporting = false
			a.errorNotice(err.Error())
			return
		}
		directory = filepath.Join(home, directory[2:])
	}
	if !filepath.IsAbs(directory) {
		a.exporting = false
		a.errorNotice("Export directory must be an absolute path")
		return
	}
	go func() {
		target, err := session.Export(directory)
		a.post(func() {
			a.exporting = false
			if err != nil {
				a.errorNotice(err.Error())
			} else {
				a.successNotice(a.msg().Exported() + ": " + target)
			}
			a.invalidate()
		})
	}()
}

func (a *application) syncCanvasTheme() {
	if a.webRef == nil || a.getCanvasURL() == "" {
		return
	}
	mode := a.cfg.Theme
	value, _ := json.Marshal(mode)
	script := `(function(){document.documentElement.classList.toggle('dark', ` + string(value) + ` === 'dark' || (` + string(value) + ` === 'system' && matchMedia('(prefers-color-scheme:dark)').matches)); document.documentElement.style.colorScheme = ` + string(value) + ` === 'system' ? 'light dark' : ` + string(value) + `; return true;})()`
	a.webRef.Evaluate(script, nil)
}

func (a *application) openLink(target string) {
	if strings.HasPrefix(target, "locus://") {
		p, err := library.ParseAddress(target)
		if err != nil {
			a.errorNotice(err.Error())
		} else if library.Find(a.model.Notes, p) != nil {
			a.navigate(p)
			a.selectNote(p)
		}
		a.invalidate()
		return
	}
	parsed, err := url.Parse(target)
	if err == nil && parsed.Scheme == "" && parsed.Host == "" && parsed.Path != "" {
		p, resolveErr := resourcePath(a.model.Selected, target)
		if resolveErr == nil {
			note := strings.TrimSuffix(p, "/index.md")
			if library.Find(a.model.Notes, note) != nil {
				a.navigate(note)
				a.selectNote(note)
				return
			}
			root := a.model.Root
			go func() {
				lib, err := library.Open(root)
				if err != nil {
					return
				}
				_, err = lib.Resource(p)
				full := filepath.Join(lib.Path, filepath.FromSlash(p))
				lib.Close()
				if err == nil {
					a.post(func() {
						if a.cx != nil && !a.cx.Disposed() {
							desktop.RevealFile(a.cx, full, nil)
						}
					})
				}
			}()
			return
		}
	}
	if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https" || parsed.Scheme == "mailto") {
		if a.cx != nil && !a.cx.Disposed() {
			a.cx.OpenURL(target, func(opened bool) {
				if !opened {
					a.errorNotice("Failed to open URL: " + target)
				}
			})
		}
	}
}
