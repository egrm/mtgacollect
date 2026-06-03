// Package core holds the platform-independent logic for extracting an MTG Arena
// collection from the running game: memory block detection, card-DB mapping, and
// export formatting. Platform-specific process memory access lives in mem_*.go.
package core

import (
	"encoding/binary"
	"sort"
)

const (
	kMin, kMax = 1000, 500000 // plausible grpId range
	vMin, vMax = 1, 400       // plausible quantity range
	minBlock   = 30           // min entries for a run to count
	MaxRegion  = 512 << 20    // skip regions larger than this
)

// Card is a resolved printing.
type Card struct{ Name, Set, CN string }

// Row is one collection line: a quantity of a specific printing.
type Row struct {
	Qty           uint32
	Name, Set, CN string
}

// Region is a contiguous readable+writable span of the target's address space.
type Region struct{ Base, Size uint64 }

// Process is a handle to another process's memory. Implemented per-platform.
type Process interface {
	Regions() ([]Region, error)
	Read(base, size uint64) ([]byte, error)
	Close()
}

// walkAll returns every qualifying {grpId:qty} block within data (uint32 pairs, both phases).
func walkAll(data []byte) []map[uint32]uint32 {
	n := len(data) / 4
	var blocks []map[uint32]uint32
	flush := func(m map[uint32]uint32) {
		if len(m) >= minBlock {
			blocks = append(blocks, m)
		}
	}
	for phase := 0; phase < 2; phase++ {
		curr := map[uint32]uint32{}
		misses := 0
		for i := phase; i < n-1; i += 2 {
			k := binary.LittleEndian.Uint32(data[i*4:])
			v := binary.LittleEndian.Uint32(data[i*4+4:])
			if k >= kMin && k < kMax && v >= vMin && v <= vMax {
				curr[k] = v
				misses = 0
			} else {
				misses++
			}
			if misses > 50 {
				flush(curr)
				curr = map[uint32]uint32{}
				misses = 0
			}
		}
		flush(curr)
	}
	return blocks
}

func validCount(block map[uint32]uint32, db map[uint32]Card) int {
	n := 0
	for k := range block {
		if _, ok := db[k]; ok {
			n++
		}
	}
	return n
}

// ScanBest reads all rw regions and returns the pair-block with the most real grpIds.
// The collection is ~100% valid grpIds; noise arrays score near zero.
func ScanBest(p Process, db map[uint32]Card) (raw map[uint32]uint32, scanned int, err error) {
	regions, err := p.Regions()
	if err != nil {
		return nil, 0, err
	}
	best := map[uint32]uint32{}
	bestScore := 0
	for _, r := range regions {
		if r.Size == 0 || r.Size > MaxRegion {
			continue
		}
		data, err := p.Read(r.Base, r.Size)
		if err != nil || len(data) == 0 {
			continue
		}
		scanned++
		for _, block := range walkAll(data) {
			if s := validCount(block, db); s > bestScore {
				bestScore, best = s, block
			}
		}
	}
	return best, scanned, nil
}

// Assemble maps a raw {grpId:qty} block to sorted rows, dropping unknown grpIds.
// Quantities are merged by exact printing (name, set, collector number): MTGA can
// expose more than one grpId for the same printing, and a non-suspended read taken
// mid-UI-update can momentarily surface variant grpIds — both must collapse to one row.
func Assemble(raw map[uint32]uint32, db map[uint32]Card) (rows []Row, total, unknown int) {
	type key struct{ name, set, cn string }
	merged := map[key]uint32{}
	for grp, qty := range raw {
		c, ok := db[grp]
		if !ok {
			unknown++
			continue
		}
		merged[key{c.Name, c.Set, c.CN}] += qty
		total += int(qty)
	}
	for k, qty := range merged {
		rows = append(rows, Row{qty, k.name, k.set, k.cn})
	}
	// (name, set, cn) is the merge key, so it's also the sort key — without CN
	// as a tiebreaker, basic-land art variants within the same (name, set) get
	// ordered by Go's randomized map iteration, making diffs across runs noisy.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Name != rows[j].Name {
			return rows[i].Name < rows[j].Name
		}
		if rows[i].Set != rows[j].Set {
			return rows[i].Set < rows[j].Set
		}
		return rows[i].CN < rows[j].CN
	})
	return rows, total, unknown
}
