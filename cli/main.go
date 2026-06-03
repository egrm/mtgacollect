// Command-line collection exporter. Writes txt + Archidekt CSV + Moxfield CSV.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"mtgacollect/core"
)

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", a...)
	os.Exit(1)
}

func main() {
	outDir := "."
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}

	dbPath := core.FindCardDB()
	if dbPath == "" {
		die("could not find the MTGA card database (is the game installed?)")
	}
	db, err := core.LoadCardDB(dbPath)
	if err != nil {
		die("load card DB: %v", err)
	}

	pid, err := core.FindPID()
	if err != nil {
		die("%v — start the game and let it reach the main menu, then retry", err)
	}
	fmt.Fprintf(os.Stderr, "MTGA pid=%d — reading live memory (game stays running)...\n", pid)

	proc, err := core.Open(pid)
	if err != nil {
		die("%v", err)
	}
	defer proc.Close()

	raw, scanned, err := core.ScanBest(proc, db)
	if err != nil {
		die("scan: %v", err)
	}
	if len(raw) == 0 {
		die("no collection block found. Wait until Arena is fully loaded at the main menu, then retry.")
	}
	fmt.Fprintf(os.Stderr, "scanned %d regions\n", scanned)

	rows, total, unknown := core.Assemble(raw, db)

	outputs := map[string]string{
		"mtga_collection.txt":           core.DecklistTXT(rows),
		"mtga_collection_archidekt.csv": core.ArchidektCSV(rows),
		"mtga_collection_moxfield.csv":  core.MoxfieldCSV(rows),
	}
	for name, content := range outputs {
		p := filepath.Join(outDir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			die("write %s: %v", p, err)
		}
	}

	fmt.Printf("unique=%d total=%d unknown_grpids=%d\n", len(rows), total, unknown)
	for name := range outputs {
		fmt.Printf("wrote %s\n", filepath.Join(outDir, name))
	}
}
