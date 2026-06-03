// Native desktop GUI (Fyne) around the core collection extractor.
// One window: Refresh from Arena, then Save/Copy the exports. No web, single binary.
package main

import (
	"fmt"
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"mtgacollect/core"
)

func main() {
	a := app.New()
	w := a.NewWindow("MTGA Collection Exporter")
	w.Resize(fyne.NewSize(460, 240))

	status := widget.NewLabel("Loading card database…")
	status.Wrapping = fyne.TextWrapWord

	var rows []core.Row
	var db map[uint32]core.Card

	// export buttons start disabled until a successful scan
	saveArchidekt := widget.NewButton("Save Archidekt CSV…", nil)
	saveMoxfield := widget.NewButton("Save Moxfield CSV…", nil)
	copyTxt := widget.NewButton("Copy decklist (.txt)", nil)
	setExportsEnabled := func(on bool) {
		for _, b := range []*widget.Button{saveArchidekt, saveMoxfield, copyTxt} {
			if on {
				b.Enable()
			} else {
				b.Disable()
			}
		}
	}
	setExportsEnabled(false)

	saveFile := func(defaultName, content string) {
		d := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
			if err != nil || wc == nil {
				return
			}
			defer wc.Close()
			if _, err := io.WriteString(wc, content); err != nil {
				dialog.ShowError(err, w)
			}
		}, w)
		d.SetFileName(defaultName)
		d.Show()
	}
	saveArchidekt.OnTapped = func() { saveFile("mtga_collection_archidekt.csv", core.ArchidektCSV(rows)) }
	saveMoxfield.OnTapped = func() { saveFile("mtga_collection_moxfield.csv", core.MoxfieldCSV(rows)) }
	copyTxt.OnTapped = func() {
		a.Clipboard().SetContent(core.DecklistTXT(rows))
		status.SetText(fmt.Sprintf("Copied %d-card decklist to clipboard.", len(rows)))
	}

	refresh := widget.NewButton("⟳  Refresh from Arena", nil)
	refresh.OnTapped = func() {
		refresh.Disable()
		setExportsEnabled(false)
		status.SetText("Reading live memory (the game keeps running)…")
		go func() {
			defer fyne.Do(refresh.Enable)
			pid, err := core.FindPID()
			if err != nil {
				fyne.Do(func() { status.SetText("MTG Arena isn't running. Start it, open Decks → Collection, then retry.") })
				return
			}
			proc, err := core.Open(pid)
			if err != nil {
				fyne.Do(func() { status.SetText("Couldn't read the game: " + err.Error()) })
				return
			}
			defer proc.Close()
			raw, _, err := core.ScanBest(proc, db)
			if err != nil || len(raw) == 0 {
				fyne.Do(func() {
					status.SetText("No collection found. Open Decks → Collection in-game, scroll a few seconds, retry.")
				})
				return
			}
			r, total, _ := core.Assemble(raw, db)
			fyne.Do(func() {
				rows = r
				status.SetText(fmt.Sprintf("✓ %d unique cards · %d total. Game still running. Pick an export below.", len(rows), total))
				setExportsEnabled(true)
			})
		}()
	}

	// load the card DB once at startup
	go func() {
		path := core.FindCardDB()
		if path == "" {
			fyne.Do(func() { status.SetText("Couldn't find the MTGA card database. Is the game installed?") })
			return
		}
		loaded, err := core.LoadCardDB(path)
		if err != nil {
			fyne.Do(func() { status.SetText("Failed to read card database: " + err.Error()) })
			return
		}
		fyne.Do(func() {
			db = loaded
			status.SetText("Ready. Make sure Arena is open on Decks → Collection, then Refresh.")
		})
	}()

	w.SetContent(container.NewVBox(
		refresh,
		status,
		widget.NewSeparator(),
		saveArchidekt,
		saveMoxfield,
		copyTxt,
	))
	w.ShowAndRun()
}
