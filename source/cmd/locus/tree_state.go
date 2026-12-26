package main

import (
	"slices"

	"github.com/oneo-dev/locus/internal/library"
)

func (a *application) isExpanded(p string) bool {
	return a.expanded[p]
}

func (a *application) setExpanded(p string, open bool) {
	if a.expanded == nil {
		a.expanded = map[string]bool{}
	}
	if open {
		a.expanded[p] = true
	} else {
		delete(a.expanded, p)
	}
	a.bumpTree()
}

// Only a successfully loaded library owns the live tree's expansion state.
// Closing during an initial scan or a failed open must preserve its saved state.
func (a *application) rememberTreeExpansion() {
	if a.treeRoot == "" {
		return
	}
	if a.state.ExpandedNodes == nil {
		a.state.ExpandedNodes = make(map[string][]string)
	}
	var paths []string
	for p, open := range a.expanded {
		if open {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	a.state.ExpandedNodes[a.treeRoot] = paths
}

func (a *application) restoreTreeExpansion() {
	if a.expanded == nil {
		a.expanded = map[string]bool{}
	}
	if a.treeRoot != a.model.Root {
		clear(a.expanded)
		for _, path := range a.state.ExpandedNodes[a.model.Root] {
			a.expanded[path] = true
		}
		a.treeRoot = a.model.Root
	}
	// Include descendants of collapsed parents, but discard removed branches.
	branches := make(map[string]bool)
	var walk func([]*library.Note)
	walk = func(notes []*library.Note) {
		for _, note := range notes {
			if len(note.Children) > 0 {
				branches[note.Path] = true
				walk(note.Children)
			}
		}
	}
	walk(a.model.Notes)
	for path := range a.expanded {
		if !branches[path] {
			delete(a.expanded, path)
		}
	}
	a.bumpTree()
}
