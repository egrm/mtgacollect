package core

import (
	"encoding/binary"
	"reflect"
	"testing"
)

// fakeProc serves a single byte buffer based at 0 as one rw region.
type fakeProc struct{ buf []byte }

func (f *fakeProc) Regions() ([]Region, error) {
	return []Region{{Base: 0, Size: uint64(len(f.buf))}}, nil
}
func (f *fakeProc) Read(base, size uint64) ([]byte, error) {
	end := base + size
	if end > uint64(len(f.buf)) {
		end = uint64(len(f.buf))
	}
	return f.buf[base:end], nil
}
func (f *fakeProc) Close() {}

// pairs encodes (grpId, qty) uint32 pairs little-endian.
func pairs(p ...uint32) []byte {
	b := make([]byte, len(p)*4)
	for i, v := range p {
		binary.LittleEndian.PutUint32(b[i*4:], v)
	}
	return b
}

func TestScanBestPicksDBValidBlockOverLargerNoise(t *testing.T) {
	// db knows grpIds 2000..2049 (the real collection).
	db := map[uint32]Card{}
	var real []uint32
	for g := uint32(2000); g < 2050; g++ {
		db[g] = Card{Name: "Card", Set: "TST", CN: "1"}
		real = append(real, g, 2) // qty 2
	}

	// A LARGER block of in-range pairs whose grpIds are NOT in db (pure noise).
	var noise []uint32
	for g := uint32(490000); g < 490100; g++ {
		noise = append(noise, g, 1)
	}

	gap := make([]byte, 4*200) // >50 misses to separate blocks
	buf := append(append(append(pairs(noise...), gap...), pairs(real...)...), gap...)

	raw, scanned, err := ScanBest(&fakeProc{buf: buf}, db)
	if err != nil || scanned == 0 {
		t.Fatalf("scan err=%v scanned=%d", err, scanned)
	}
	if len(raw) != 50 {
		t.Fatalf("expected 50 real entries, got %d (noise block wrongly chosen?)", len(raw))
	}
	if raw[2000] != 2 || raw[2049] != 2 {
		t.Fatalf("collection values wrong: %v / %v", raw[2000], raw[2049])
	}
}

func TestWalkAllRejectsOutOfRange(t *testing.T) {
	// keys below kMin and qty above vMax must not form a block.
	var junk []uint32
	for i := 0; i < 200; i++ {
		junk = append(junk, 5, 9999) // key too small, qty too big
	}
	if blocks := walkAll(pairs(junk...)); len(blocks) != 0 {
		t.Fatalf("expected no blocks from junk, got %d", len(blocks))
	}
}

func TestAssembleMergesVariantGrpIdsAndDropsUnknown(t *testing.T) {
	db := map[uint32]Card{
		10: {Name: "Akki Ronin", Set: "NEO", CN: "131"},
		11: {Name: "Akki Ronin", Set: "NEO", CN: "131"}, // variant grpId, same printing
		12: {Name: "Abrade", Set: "VOW", CN: "139"},
	}
	raw := map[uint32]uint32{
		10: 1,
		11: 1,
		12: 3,
		99: 4, // unknown grpId -> dropped from rows, but...
	}
	rows, total, unknown := Assemble(raw, db)

	if unknown != 1 {
		t.Fatalf("unknown=%d want 1", unknown)
	}
	if total != 5 { // mapped only: 1+1+3, the unknown grpId 99 is excluded
		t.Fatalf("total=%d want 5 (mapped only)", total)
	}
	if len(rows) != 2 {
		t.Fatalf("rows=%d want 2 (Akki merged, Abrade)", len(rows))
	}
	// sorted by name: Abrade then Akki Ronin
	if rows[0].Name != "Abrade" || rows[0].Qty != 3 {
		t.Fatalf("row0=%+v", rows[0])
	}
	if rows[1].Name != "Akki Ronin" || rows[1].Qty != 2 {
		t.Fatalf("row1=%+v want merged qty 2", rows[1])
	}
}

// Without a CN tiebreaker the row order within a (name, set) group would come
// from Go's randomized map iteration, making CSV exports differ byte-for-byte
// between runs even when the underlying collection didn't change — exactly
// what we'd see for a player owning multiple basic-land art variants.
func TestAssembleSortsByNameSetThenCNAndIsDeterministic(t *testing.T) {
	db := map[uint32]Card{
		10: {Name: "Forest", Set: "AFR", CN: "281"},
		11: {Name: "Forest", Set: "AFR", CN: "278"},
		12: {Name: "Forest", Set: "AFR", CN: "280"},
		13: {Name: "Forest", Set: "AFR", CN: "279"},
		14: {Name: "Forest", Set: "BLB", CN: "377"},
		15: {Name: "Forest", Set: "BLB", CN: "378"},
	}
	raw := map[uint32]uint32{10: 1, 11: 1, 12: 1, 13: 1, 14: 1, 15: 1}

	first, _, _ := Assemble(raw, db)
	wantCNs := []string{"278", "279", "280", "281", "377", "378"}
	gotCNs := make([]string, len(first))
	for i, r := range first {
		gotCNs[i] = r.CN
	}
	if !reflect.DeepEqual(gotCNs, wantCNs) {
		t.Fatalf("CN order = %v, want %v (sort should break (name,set) ties on CN)", gotCNs, wantCNs)
	}

	// Repeated calls must yield byte-identical row slices regardless of Go's
	// randomized map iteration. 50 trials is enough to catch a regression.
	for i := 0; i < 50; i++ {
		next, _, _ := Assemble(raw, db)
		if !reflect.DeepEqual(first, next) {
			t.Fatalf("Assemble nondeterministic on trial %d:\n first=%+v\n next=%+v", i, first, next)
		}
	}
}
