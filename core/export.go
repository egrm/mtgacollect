package core

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

// DecklistTXT renders MTGA format: "4 Momo, Friendly Flier (TLA) 29".
// Archidekt and Moxfield both import this directly.
func DecklistTXT(rows []Row) string {
	var b strings.Builder
	for _, r := range rows {
		if r.Set != "" && r.CN != "" {
			fmt.Fprintf(&b, "%d %s (%s) %s\n", r.Qty, r.Name, r.Set, r.CN)
		} else {
			fmt.Fprintf(&b, "%d %s\n", r.Qty, r.Name)
		}
	}
	return b.String()
}

func toCSV(header []string, rows []Row, fn func(Row) []string) string {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Write(header)
	for _, r := range rows {
		w.Write(fn(r))
	}
	w.Flush()
	return buf.String()
}

// ArchidektCSV renders Archidekt's collection CSV.
func ArchidektCSV(rows []Row) string {
	return toCSV(
		[]string{"Quantity", "Name", "Edition Code", "Collector Number", "Condition", "Language", "Foil"},
		rows, func(r Row) []string {
			return []string{strconv.Itoa(int(r.Qty)), r.Name, r.Set, r.CN, "Near Mint", "English", ""}
		})
}

// MoxfieldCSV renders Moxfield's collection CSV. Moxfield matches on header names
// (order-independent); Edition is the lowercased set code, Foil is "foil"|"".
func MoxfieldCSV(rows []Row) string {
	return toCSV(
		[]string{"Count", "Tradelist Count", "Name", "Edition", "Condition", "Language",
			"Foil", "Tags", "Last Modified", "Collector Number", "Alter", "Proxy", "Purchase Price"},
		rows, func(r Row) []string {
			return []string{strconv.Itoa(int(r.Qty)), "0", r.Name, strings.ToLower(r.Set), "NM",
				"English", "", "", "", r.CN, "False", "False", ""}
		})
}
