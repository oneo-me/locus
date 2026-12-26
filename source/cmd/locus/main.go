package main

import (
	"context"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/nsgo-dev/nsgo"
	agio "github.com/nsgo-dev/nsgo-agio"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"
	locusagent "github.com/oneo-dev/locus/internal/agent"
	"github.com/oneo-dev/locus/internal/canvas"
	"github.com/oneo-dev/locus/internal/discovery"
	"github.com/oneo-dev/locus/internal/library"
	"github.com/oneo-dev/locus/internal/preferences"
	locusui "github.com/oneo-dev/locus/internal/ui"
	"github.com/oneo-dev/locus/internal/workspace"
)

type application struct {
	cx                  *core.Scope
	rev                 *core.Signal[int]
	treeRev             *core.Signal[int]
	imagesRev           *core.Signal[int]
	iconsRev            *core.Signal[int]
	agentRuntimeRev     *core.Signal[int]
	agentConvSig        *core.Signal[string]
	canvasURLSig        *core.Signal[string]
	canvasURLVal        string
	sidebarOpen         *core.Signal[bool]
	sidebarWidth        *core.Signal[core.Points]
	articleScrollY      *core.Signal[core.Points]
	settingsCategory    *core.Signal[string]
	settingsQuery       *core.Signal[string]
	settingsCategoryVal string
	settingsQueryVal    string
	treeSelection       *ui.Selection
	toaster             *ui.Toaster
	webRef              *core.Ref
	postOverride        func(func())
	devOverride         *bool

	model                      workspace.Model
	expanded                   map[string]bool
	cursor                     int
	treeRoot                   string
	renderedSource             string
	parsedDoc                  textview.Document
	documentKey                string
	galleries                  map[string]galleryBlock
	galleryPreview             galleryItem
	galleryPreviewOpen         bool
	attachmentBlocks           map[string]attachmentBlock
	articleScrollRoot          string
	articleScrollNote          string
	choosing, closing          bool
	quitting                   bool
	index                      map[string]*library.Note
	children                   map[string][]string
	roots                      []string
	cfg                        preferences.Config
	dataDir                    string
	writer                     *preferences.Writer
	state                      preferences.State
	statePath                  string
	stateWritable              bool
	restore                    bool
	notices                    []notice
	reportedError              string
	watchCancel                context.CancelFunc
	watchRoot                  string
	watchGeneration            uint64
	service                    *discovery.Service
	mcpKey, mcpError           string
	router                     canvas.Router
	schemeRegistered           bool
	session                    *canvas.Session
	canvasKey                  string
	canvasGeneration           uint64
	canvasError                string
	canvasLoading              bool
	settingsOpen, commandsOpen bool
	graphOpen                  bool
	graphState                 *locusui.GraphState
	graphLinks                 []library.Relation
	graphAttachments           []library.Attachment
	graphLinksKey              string
	graphTicket                uint64
	graphDirty                 bool
	graphDataCache             locusui.GraphData
	history                    []string
	historyIndex               int
	exporting                  bool
	agentOpen                  bool
	agentRuntime               *locusagent.Runtime
	agentBackendOverride       agio.Backend
	agentClient                *http.Client
	agentConvID                string
	agentError                 string
	images                     map[string]*decodedBitmap
	imageMu                    sync.Mutex
	imageLoad                  map[string]*decodedBitmap
	imageReady                 chan struct{}
	iconRoot                   string
	iconProjection             *library.Note
	iconTicket                 uint64
	noteIcons                  map[string]*decodedBitmap
	imageKey                   string
	imageTicket                uint64
	updates                    updateFlow
}

// migrateDataDirectory moves the former data directory to its current location
// once, leaving both untouched when the current location already exists.
func migrateDataDirectory(legacy, data string) {
	if _, err := os.Lstat(data); !errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err := os.Rename(legacy, data); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("move %s to %s: %v", legacy, data, err)
	}
}

func (a *application) ensureScope(cx *core.Scope) {
	if a.cx == nil {
		a.cx = cx
		a.applyLocale()
	}
	if a.rev == nil {
		a.rev = core.NewSignal(cx, 0)
	}
	if a.treeRev == nil {
		a.treeRev = core.NewSignal(cx, 0)
	}
	if a.imagesRev == nil {
		a.imagesRev = core.NewSignal(cx, 0)
	}
	if a.iconsRev == nil {
		a.iconsRev = core.NewSignal(cx, 0)
	}
	if a.agentRuntimeRev == nil {
		a.agentRuntimeRev = core.NewSignal(cx, 0)
	}
	if a.agentConvSig == nil {
		a.agentConvSig = core.NewSignal(cx, a.agentConvID)
	}
	if a.canvasURLSig == nil {
		a.canvasURLSig = core.NewSignal(cx, a.canvasURLVal)
	}
	if a.sidebarOpen == nil {
		a.sidebarOpen = core.NewSignal(cx, !a.state.Collapsed)
	}
	if a.sidebarWidth == nil {
		w := core.Points(252)
		if a.state.SidebarWidth >= 252 {
			w = core.Points(a.state.SidebarWidth)
		}
		a.sidebarWidth = core.NewSignal(cx, w)
	}
	if a.articleScrollY == nil {
		a.articleScrollY = core.NewSignal(cx, core.Points(0))
	}
	a.ensureSettingsSignals(cx)
	if a.treeSelection == nil {
		a.treeSelection = ui.NewSelection(cx, false)
	}
	if a.toaster == nil {
		a.toaster = ui.NewToaster(cx)
	}
	if a.webRef == nil {
		a.webRef = &core.Ref{}
	}
	if a.graphState == nil {
		a.graphState = locusui.NewGraphState(cx)
	}
	if !a.schemeRegistered {
		a.schemeRegistered = true
		if err := cx.ServeSchemeRequest(canvas.Scheme, a.serveCanvasRequest); err != nil {
			a.errorNotice(err.Error())
		}
	}
}

func (a *application) ensureSettingsSignals(cx *core.Scope) {
	if a.settingsCategory == nil {
		a.settingsCategory = core.NewSignal(cx, a.settingsCategoryVal)
	}
	if a.settingsQuery == nil {
		a.settingsQuery = core.NewSignal(cx, a.settingsQueryVal)
	}
}

func (a *application) getSettingsCategory() string {
	if a.settingsCategory != nil {
		return a.settingsCategory.GetUntracked()
	}
	return a.settingsCategoryVal
}

func (a *application) setSettingsCategory(cat string) {
	a.settingsCategoryVal = cat
	if a.settingsCategory != nil && (a.cx == nil || !a.cx.Disposed()) {
		a.settingsCategory.Set(cat)
	}
}

func (a *application) setSettingsQuery(q string) {
	a.settingsQueryVal = q
	if a.settingsQuery != nil && (a.cx == nil || !a.cx.Disposed()) {
		a.settingsQuery.Set(q)
	}
}

func (a *application) getCanvasURL() string {
	if a.canvasURLSig != nil {
		return a.canvasURLSig.Get()
	}
	return a.canvasURLVal
}

func (a *application) setCanvasURL(u string) {
	a.canvasURLVal = u
	if a.canvasURLSig != nil && (a.cx == nil || !a.cx.Disposed()) {
		a.canvasURLSig.Set(u)
	}
}

func (a *application) track() {
	if a.rev != nil {
		_ = a.rev.Get()
	}
}

func (a *application) trackTree() {
	if a.treeRev != nil {
		_ = a.treeRev.Get()
	}
}

func (a *application) bumpTree() {
	if a.treeRev != nil && !a.closing && (a.cx == nil || !a.cx.Disposed()) {
		a.treeRev.Update(func(n int) int { return n + 1 })
	}
}

func (a *application) trackImages() {
	if a.imagesRev != nil {
		_ = a.imagesRev.Get()
	}
}

func (a *application) bumpImages() {
	if a.imagesRev != nil && !a.closing && (a.cx == nil || !a.cx.Disposed()) {
		a.imagesRev.Update(func(n int) int { return n + 1 })
	}
}

func (a *application) trackIcons() {
	if a.iconsRev != nil {
		_ = a.iconsRev.Get()
	}
}

func (a *application) bumpIcons() {
	if a.iconsRev != nil && !a.closing && (a.cx == nil || !a.cx.Disposed()) {
		a.iconsRev.Update(func(n int) int { return n + 1 })
	}
}

func main() {
	directory := flag.String("library", "", "Markdown library directory")
	flag.Parse()
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	data := filepath.Join(home, ".locus")
	migrateDataDirectory(filepath.Join(home, ".oneo", "locus"), data)
	cfg, store, loadErr := preferences.Load(filepath.Join(data, "settings.yaml"))
	a := &application{
		cursor:        -1,
		cfg:           cfg,
		dataDir:       data,
		statePath:     filepath.Join(data, "state.yaml"),
		stateWritable: true,
		restore:       true,
		historyIndex:  -1,
	}
	if loadErr != nil {
		a.errorNotice(loadErr.Error())
	}
	a.state, err = preferences.LoadState(a.statePath)
	if err != nil {
		a.stateWritable = false
		a.errorNotice(err.Error())
	}
	if err := os.MkdirAll(data, 0700); err != nil {
		log.Fatal(err)
	}

	rootDir := cfg.Library
	if *directory != "" {
		rootDir = *directory
		a.restore = false
	}

	nsgo.Run(func(cx *core.Scope) core.Node {
		a.ensureScope(cx)
		desktop.SetTitle(cx, "Locus")
		desktop.OnReopen(cx, a.showWindow)
		desktop.OnQuitRequest(cx, func(*desktop.QuitRequest) {
			a.quitting = true
			a.saveState()
		})
		if w := desktop.MainWindow(cx); w != nil {
			w.OnClosing(cx, func(e *desktop.WindowClosing) {
				a.saveState()
				if a.retainWindowOnClose() {
					e.Cancel()
					w.Hide()
				}
			})
			w.OnClose(cx, a.stop)
		}
		cx.Cleanup(func() {
			a.stop()
			if a.writer != nil {
				a.writer.Close()
			}
		})
		if store != nil {
			a.writer = preferences.NewWriter(store, func(err error) {
				if err != nil {
					a.post(func() { a.errorNotice(err.Error()) })
				}
			})
		}
		a.start(cx, rootDir)
		a.startUpdates()
		return a.root(cx)
	},
		nsgo.WindowSize(980, 820),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 980, MinHeight: 820}),
		nsgo.WindowTitleBar(core.TitleBarHidden, ui.HeaderHeight),
		nsgo.WindowMaterial(core.WindowMaterialSidebar),
	)
}

func (a *application) isDevelopment() bool {
	if a.devOverride != nil {
		return *a.devOverride
	}
	return core.App().Development
}

// retainWindowOnClose reports whether closing the main window hides the
// retained workspace instead of quitting. Packaged macOS builds keep the app
// active in the Dock, while development runs exit so they leave no Dock
// activity behind.
func (a *application) retainWindowOnClose() bool {
	return runtime.GOOS == "darwin" && !a.quitting && !a.isDevelopment()
}

func (a *application) showWindow() {
	if a.cx == nil || a.cx.Disposed() || a.closing || a.quitting {
		return
	}
	if w := desktop.MainWindow(a.cx); w != nil {
		w.Show()
		w.Focus()
	}
}

func (a *application) post(fn func()) {
	if a.postOverride != nil {
		a.postOverride(fn)
		return
	}
	if a.cx != nil && !a.cx.Disposed() {
		a.cx.Post(func() {
			if !a.closing {
				fn()
			}
		})
	}
}

func (a *application) start(cx *core.Scope, root string) {
	a.ensureScope(cx)
	if a.cfg.Theme == "" && a.cfg.Language == "" && a.cfg.Port == 0 {
		a.cfg = preferences.Default()
	}
	// Canonical codes keep the language select matched. The file is left as
	// loaded until the next user-initiated save.
	if code, ok := explicitCatalog(a.cfg.Language); ok {
		a.cfg.Language = code
	} else if a.cfg.Language == "auto" || a.cfg.Language == "" {
		a.cfg.Language = "system"
	}
	a.applyLocale()
	a.model.Dispatch = func(fn func()) { a.post(fn) }
	a.model.Changed = a.changed
	a.resetTree()
	a.applyAppearance()
	a.installMenu()
	if a.state.SidebarWidth >= 252 {
		a.sidebarWidth.Set(core.Points(a.state.SidebarWidth))
	}
	a.sidebarOpen.Set(!a.state.Collapsed)
	if root != "" {
		a.model.Open(root)
	}
}

func (a *application) resetTree() {
	a.treeRoot = ""
	a.expanded = map[string]bool{}
	a.cursor = -1
	if a.treeSelection != nil {
		a.treeSelection.Clear()
	}
	a.bumpTree()
}

func (a *application) changed() {
	if a.closing {
		return
	}
	if a.model.Error != nil {
		if message := a.model.Error.Error(); message != a.reportedError {
			a.reportedError = message
			a.errorNotice(message)
		}
	} else {
		a.reportedError = ""
	}
	if !a.model.Loading && a.model.Error == nil && a.model.Root != "" {
		a.rebuildIndex()
		a.restoreTreeExpansion()
		if a.watchRoot != a.model.Root {
			if a.watchCancel != nil {
				a.watchCancel()
			}
			a.watchRoot = a.model.Root
			a.watchGeneration++
			generation := a.watchGeneration
			ctx, cancel := context.WithCancel(context.Background())
			a.watchCancel = cancel
			root := a.model.Root
			go library.Watch(ctx, root, func() {
				a.post(func() {
					if generation == a.watchGeneration {
						a.imageKey = ""
						a.invalidateGraphRelations()
						a.model.Refresh()
					}
				})
			}, func(err error) {
				a.post(func() {
					if generation == a.watchGeneration {
						a.errorNotice(err.Error())
					}
				})
			})
		}
		if a.mcpKey != a.model.Root {
			a.mcpKey = a.model.Root
			a.restartMCP()
		}
		if a.graphOpen {
			a.loadGraphRelations()
		}
		if a.restore {
			a.restore = false
			if a.state.Library == a.model.Root && library.Find(a.model.Notes, a.state.Selected) != nil {
				if _, saved := a.state.ExpandedNodes[a.model.Root]; saved {
					a.focusNote(a.state.Selected)
				} else {
					a.selectNote(a.state.Selected)
				}
			}
		}
	}
	a.graphDirty = true
	a.syncCanvas()
	a.loadImages()
	a.loadNoteIcons()
	a.bumpTree()
	a.invalidate()
}

func (a *application) openLibrary(root string) {
	a.agentOpen = false
	a.closeAgent()
	a.stopUpdates()
	a.rememberTreeExpansion()
	a.restore = false
	a.history = nil
	a.historyIndex = -1
	a.invalidateGraphRelations()
	if a.watchCancel != nil {
		a.watchCancel()
		a.watchCancel = nil
	}
	a.watchRoot = ""
	a.watchGeneration++
	a.resetTree()
	a.model.Open(root)
	a.cfg.Library = root
	a.saveConfig()
	a.restartMCP()
	a.invalidate()
}

func (a *application) chooseLibrary() {
	if a.choosing || a.cx == nil || a.cx.Disposed() {
		return
	}
	a.choosing = true
	a.invalidate()
	a.cx.PickDirectories(core.PickDirectoriesOptions{
		Title: a.msg().OpenLibrary(),
	}, func(dirs []core.Directory, err error) {
		a.choosing = false
		if err != nil {
			a.errorNotice(err.Error())
		} else if len(dirs) == 1 && dirs[0].Path != "" {
			a.openLibrary(dirs[0].Path)
		}
		a.invalidate()
	})
}

func (a *application) saveConfig() {
	if a.writer != nil {
		a.writer.Submit(a.cfg)
	}
	a.applyLocale()
	a.applyAppearance()
}

func (a *application) saveState() {
	if !a.stateWritable || a.statePath == "" {
		return
	}
	a.rememberTreeExpansion()
	width := float32(252)
	if a.sidebarWidth != nil {
		width = float32(a.sidebarWidth.GetUntracked())
	}
	collapsed := false
	if a.sidebarOpen != nil {
		collapsed = !a.sidebarOpen.GetUntracked()
	}
	state := preferences.State{
		ExpandedNodes:    a.state.ExpandedNodes,
		Library:          a.model.Root,
		Selected:         a.model.Selected,
		SidebarWidth:     width,
		Collapsed:        collapsed,
		GraphAttachments: a.state.GraphAttachments,
	}
	if err := preferences.SaveState(a.statePath, state); err != nil {
		log.Print(err)
		a.errorNotice(err.Error())
	}
}

func (a *application) stop() {
	if a.closing {
		return
	}
	a.closing = true
	a.stopUpdates()
	a.closeAgent()
	if a.watchCancel != nil {
		a.watchCancel()
	}
	if a.service != nil {
		a.service.Close()
		a.service = nil
	}
	a.canvasGeneration++
	a.setCanvasURL("")
	a.router.CloseAll()
	a.session = nil
}

func (a *application) applyAppearance() {
	if a.cx == nil || a.cx.Disposed() {
		return
	}
	switch a.cfg.Theme {
	case "light":
		a.cx.SetAppearance(core.AppearanceLight)
	case "dark":
		a.cx.SetAppearance(core.AppearanceDark)
	default:
		a.cx.SetAppearance(core.AppearanceSystem)
	}
	a.invalidate()
}

func (a *application) restartMCP() {
	a.mcpKey = a.model.Root
	if a.service != nil {
		a.service.Close()
		a.service = nil
	}
	a.mcpError = ""
	if !a.cfg.MCP {
		a.invalidate()
		return
	}
	service, err := discovery.Start(a.model.Root, a.cfg.Port)
	if err != nil {
		a.mcpError = err.Error()
		a.errorNotice(err.Error())
	} else {
		a.service = service
	}
	a.invalidate()
}

func (a *application) navigate(p string) {
	if a.graphOpen {
		a.graphOpen = false
	}
	if a.model.Selected != p {
		if a.historyIndex+1 < len(a.history) {
			a.history = a.history[:a.historyIndex+1]
		}
		a.history = append(a.history, p)
		a.historyIndex = len(a.history) - 1
	}
	a.model.Select(p)
	a.invalidate()
}

func (a *application) back(delta int) {
	for i := a.historyIndex + delta; i >= 0 && i < len(a.history); i += delta {
		if library.Find(a.model.Notes, a.history[i]) != nil {
			a.historyIndex = i
			a.selectNote(a.history[i])
			return
		}
	}
}

func (a *application) refresh() {
	a.imageKey = ""
	a.canvasKey = ""
	a.invalidateGraphRelations()
	a.model.Refresh()
	a.syncCanvas()
	a.invalidate()
}

func (a *application) toggleSettings() {
	a.settingsOpen = !a.settingsOpen
	a.commandsOpen = false
	a.invalidate()
}

func (a *application) installMenu() {
	if a.cx == nil || a.cx.Disposed() || !desktop.IsAvailable(a.cx) {
		return
	}
	m := a.msg()
	desktop.SetApplicationMenu(a.cx, []desktop.MenuItem{
		{
			Label: "Locus",
			Items: []desktop.MenuItem{
				{Label: m.Settings(), Shortcut: "mod+,", OnSelect: a.toggleSettings},
				{Label: m.CheckForUpdates(), OnSelect: a.checkForUpdates},
				{Separator: true},
				{Role: core.MenuQuit},
			},
		},
		{
			Label: m.File(),
			Items: []desktop.MenuItem{
				{Label: m.OpenLibrary(), Shortcut: "mod+o", OnSelect: a.chooseLibrary},
				{Label: m.Refresh(), Shortcut: "mod+r", OnSelect: a.refresh},
				{Role: core.MenuClose},
			},
		},
		{
			Label: "Edit",
			Items: []desktop.MenuItem{
				{Role: core.MenuUndo},
				{Role: core.MenuRedo},
				{Separator: true},
				{Role: core.MenuCut},
				{Role: core.MenuCopy},
				{Role: core.MenuPaste},
				{Role: core.MenuSelectAll},
			},
		},
		{
			Label: m.View(),
			Items: []desktop.MenuItem{
				{
					Label:    m.SearchNotes(),
					Shortcut: "mod+f",
					OnSelect: func() {
						a.commandsOpen = !a.commandsOpen
						a.invalidate()
					},
				},
				{Label: m.Agent(), Shortcut: "mod+shift+a", OnSelect: a.toggleAgent},
			},
		},
	})
}
