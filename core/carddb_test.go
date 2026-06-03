package core

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// makeTestDB writes a minimal MTGA-shaped card database and returns its path.
func makeTestDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cards.mtga")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE Cards (GrpId INT, TitleId INT, ExpansionCode TEXT, CollectorNumber TEXT,
		                     IsPrimaryCard INT, IsToken INT, IsRebalanced INT)`,
		`CREATE TABLE Localizations_enUS (LocId INT, Formatted INT, Loc TEXT)`,
		// loc rows: Formatted=1 is the name we want; a Formatted=0 decoy must be ignored
		`INSERT INTO Localizations_enUS VALUES (500,1,'<nobr>Air-Cult</nobr> Elemental'),
		                                       (500,0,'decoy'),
		                                       (501,1,'Momo, Friendly Flier'),
		                                       (502,1,'Some Token'),
		                                       (503,1,'Geological Appraiser'),
		                                       (504,1,'Alt Art Thing')`,
		// real card with markup -> tags stripped
		`INSERT INTO Cards VALUES (1001,500,'HBG','109',1,0,0)`,
		// real card, comma in name
		`INSERT INTO Cards VALUES (1002,501,'TLA','29',1,0,0)`,
		// token -> excluded
		`INSERT INTO Cards VALUES (1003,502,'TLA','300',1,1,0)`,
		// rebalanced -> excluded
		`INSERT INTO Cards VALUES (1004,503,'LCI','150',1,0,1)`,
		// non-primary (alt art) -> excluded
		`INSERT INTO Cards VALUES (1005,504,'NEO','319',0,0,0)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("setup: %v\n%s", err, s)
		}
	}
	return path
}

func TestLoadCardDBFiltersAndStripsTags(t *testing.T) {
	db, err := LoadCardDB(makeTestDB(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(db) != 2 {
		t.Fatalf("expected 2 collectible cards (token/rebalanced/non-primary excluded), got %d: %+v", len(db), db)
	}
	if c := db[1001]; c.Name != "Air-Cult Elemental" || c.Set != "HBG" || c.CN != "109" {
		t.Fatalf("markup not stripped / wrong fields: %+v", c)
	}
	if c := db[1002]; c.Name != "Momo, Friendly Flier" {
		t.Fatalf("comma name wrong: %+v", c)
	}
	for _, excluded := range []uint32{1003, 1004, 1005} {
		if _, ok := db[excluded]; ok {
			t.Fatalf("grpId %d should have been filtered out", excluded)
		}
	}
}
