package core

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, compiled in (no cgo, no external binary)
)

var tagRE = regexp.MustCompile(`<[^>]*>`)

// dbGlobs returns candidate globs for the game's local card database per OS.
func dbGlobs() []string {
	const tail = "MTGA_Data/Downloads/Raw/Raw_CardDatabase_*.mtga"
	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		return []string{
			filepath.Join(home, "Library/Application Support/Steam/steamapps/common/MTGA", tail),
		}
	case "windows":
		return []string{
			filepath.FromSlash("C:/Program Files/Wizards of the Coast/MTGA/" + tail),
			filepath.FromSlash("C:/Program Files (x86)/Steam/steamapps/common/MTGA/" + tail),
			filepath.FromSlash("C:/Program Files (x86)/Wizards of the Coast/MTGA/" + tail),
		}
	}
	return nil
}

// FindCardDB locates the Raw_CardDatabase SQLite file, or "" if not found.
func FindCardDB() string {
	for _, g := range dbGlobs() {
		if m, _ := filepath.Glob(g); len(m) > 0 {
			return m[0]
		}
	}
	return ""
}

// LoadCardDB builds grpId -> Card from the game's local SQLite card database.
func LoadCardDB(path string) (map[uint32]Card, error) {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=ro&immutable=1", path))
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT c.GrpId, l.Loc, c.ExpansionCode, c.CollectorNumber
		FROM Cards c JOIN Localizations_enUS l ON c.TitleId = l.LocId
		WHERE l.Formatted = 1 AND c.IsPrimaryCard = 1 AND c.IsToken = 0 AND c.IsRebalanced = 0`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[uint32]Card{}
	for rows.Next() {
		var grp uint32
		var name, set, cn sql.NullString
		if err := rows.Scan(&grp, &name, &set, &cn); err != nil {
			continue
		}
		if _, ok := out[grp]; ok {
			continue
		}
		out[grp] = Card{
			Name: strings.TrimSpace(tagRE.ReplaceAllString(name.String, "")),
			Set:  set.String,
			CN:   cn.String,
		}
	}
	return out, rows.Err()
}
