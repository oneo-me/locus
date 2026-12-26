package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-dev/locus/internal/library"
)

func (a *application) uploadIcon(note string) {
	if a.choosing || a.cx == nil || a.cx.Disposed() {
		return
	}
	a.choosing = true
	a.invalidate()
	root := a.model.Root
	title := a.msg().UploadIcon()
	a.cx.PickFiles(core.PickFilesOptions{
		Title:     title,
		TypesName: "PNG",
		Types:     []string{".png"},
	}, func(files []core.File, err error) {
		if err != nil || len(files) != 1 || files[0].Path == "" {
			a.choosing = false
			if err != nil {
				a.errorNotice(a.msg().IconUploadFailed() + ": " + err.Error())
			}
			a.invalidate()
			return
		}
		filePath := files[0].Path
		go func() {
			changed := false
			data, err := library.PrepareIcon(filePath)
			if err == nil {
				var lib *library.Library
				lib, err = library.Open(root)
				if err == nil {
					err = lib.SetIcon(note, data)
					lib.Close()
					changed = err == nil
				}
			}
			a.post(func() {
				a.choosing = false
				if a.model.Root != root {
					a.invalidate()
					return
				}
				if err != nil {
					a.errorNotice(a.msg().IconUploadFailed() + ": " + err.Error())
				} else if changed {
					a.successNotice(a.msg().IconUpdated())
					a.model.Refresh()
				}
				a.invalidate()
			})
		}()
	})
}
