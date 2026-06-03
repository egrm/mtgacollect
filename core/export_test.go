package core

import (
	"encoding/csv"
	"strings"
	"testing"
)

var sample = []Row{
	{Qty: 4, Name: "Momo, Friendly Flier", Set: "TLA", CN: "29"}, // comma in name -> must be CSV-quoted
	{Qty: 1, Name: "Abrade", Set: "FDN", CN: "188"},
}

func TestDecklistTXT(t *testing.T) {
	got := DecklistTXT(sample)
	want := "4 Momo, Friendly Flier (TLA) 29\n1 Abrade (FDN) 188\n"
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestMoxfieldCSVHeaderAndQuotingAndLowercaseSet(t *testing.T) {
	out := MoxfieldCSV(sample)
	recs, err := csv.NewReader(strings.NewReader(out)).ReadAll()
	if err != nil {
		t.Fatalf("not valid CSV: %v", err)
	}
	wantHeader := []string{"Count", "Tradelist Count", "Name", "Edition", "Condition", "Language",
		"Foil", "Tags", "Last Modified", "Collector Number", "Alter", "Proxy", "Purchase Price"}
	if strings.Join(recs[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("header mismatch: %v", recs[0])
	}
	// Momo row: Count=4, Name kept intact with comma, Edition lowercased, CN at col 9
	r := recs[1]
	if r[0] != "4" || r[2] != "Momo, Friendly Flier" || r[3] != "tla" || r[9] != "29" {
		t.Fatalf("moxfield row wrong: %v", r)
	}
	// the quoted name must survive a round-trip (the literal output should contain the quotes)
	if !strings.Contains(out, `"Momo, Friendly Flier"`) {
		t.Fatalf("comma name not quoted in raw output:\n%s", out)
	}
}

func TestArchidektCSVHeader(t *testing.T) {
	out := ArchidektCSV(sample)
	recs, err := csv.NewReader(strings.NewReader(out)).ReadAll()
	if err != nil {
		t.Fatalf("not valid CSV: %v", err)
	}
	want := []string{"Quantity", "Name", "Edition Code", "Collector Number", "Condition", "Language", "Foil"}
	if strings.Join(recs[0], ",") != strings.Join(want, ",") {
		t.Fatalf("header mismatch: %v", recs[0])
	}
	if recs[1][0] != "4" || recs[1][1] != "Momo, Friendly Flier" || recs[1][2] != "TLA" || recs[1][3] != "29" {
		t.Fatalf("archidekt row wrong: %v", recs[1])
	}
}
