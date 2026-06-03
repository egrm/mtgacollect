# mtgacollect

Dump your **MTG Arena** collection from the running game's memory and export it for
Archidekt / Moxfield. Native, cross-platform (macOS + Windows), single self-contained
binary per platform. No web UI, no external runtime dependencies.

## Status — Alpha

Early alpha. The macOS path is built and used; expect rough edges. **The Windows build is
written to the Win32 spec but has not been run or tested on a Windows machine yet** — treat
it as unverified. Bug reports welcome.

## Why memory, not logs

WOTC removed the collection endpoint (`PlayerInventory.GetPlayerCardsV3`) from
`Player.log` in the **August 2021** update. The log still carries decks, wildcards, and
currency — but **not** owned-card counts. The full collection only exists in the game's
Mono heap, stored as a flat array of adjacent little-endian `uint32` pairs
`(grpId, quantity)`.

## How it works

1. Read the **live** game process — no suspend, so it keeps running (no beachball):
   - **macOS:** `task_for_pid` + `mach_vm_read_overwrite` (cgo).
   - **Windows:** `OpenProcess` + `ReadProcessMemory` (syscall, no deps).
2. Walk every readable+writable region as `uint32` pairs (both 4-byte phases). Candidate
   blocks = dense runs of plausible pairs (grpId 1000–500000, qty 1–400).
3. Score each candidate by how many keys are **real grpIds** in the game's local card DB.
   The collection is ~100% valid grpIds; noise arrays score near zero. Highest wins.
4. Map grpIds to names via the game's own SQLite card DB (`Raw_CardDatabase_*.mtga`,
   `Localizations_enUS`), read with a **pure-Go** SQLite driver compiled into the binary
   (no `sqlite3` CLI needed). Strip Unity rich-text tags from names.

Takes ~4s. The game stays running throughout.

## Layout

```
core/   platform-independent: scan, card-DB, exporters
        mem_darwin.go  (cgo / Mach)      mem_windows.go (Win32 syscalls)
cli/    command-line front-end
gui/    Fyne desktop GUI (v2.7.x, native, no webview)
```

## Build

A top-level [`Makefile`](Makefile) wraps the per-platform recipes below
(`make cli`, `make gui`, `make all`, `make clean`). The raw `go build` invocations
are documented here too in case you'd rather not use it.

### macOS
```sh
go build -o mtgacollect-gui ./gui   # or ./cli
codesign -s - --entitlements ent.plist --force mtgacollect-gui
```
The **codesign step is required**: the `com.apple.security.cs.debugger` entitlement is
what lets `task_for_pid` work without sudo or Developer Mode. Re-sign after every build.
Distributing to other Macs needs an Apple Developer ID signature (ad-hoc only works for
the machine that signed it; otherwise Gatekeeper blocks it).

### Windows
```sh
# CLI — pure Go, no C toolchain
go build -o mtgacollect-cli.exe ./cli

# GUI — needs CGO + MinGW-w64 (Fyne's OpenGL bindings are cgo).
# -H windowsgui suppresses the console window when launching the .exe.
go build -ldflags="-H windowsgui" -o mtgacollect-gui.exe ./gui
```
The CLI is pure Go and builds out of the box. The **GUI requires a C compiler** even
on a Windows host — the easiest path is MSYS2's MinGW-w64:
```sh
winget install -e --id MSYS2.MSYS2
C:\msys64\usr\bin\pacman -S --noconfirm --needed mingw-w64-x86_64-gcc
# then prepend C:\msys64\mingw64\bin to PATH (and set CGO_ENABLED=1) before `go build ./gui`
```
No signing/entitlement needed; a same-user process is readable directly. SmartScreen may
warn on an unsigned `.exe` (dismissible).

## Use

Start MTG Arena. In current testing (Steam build, June 2026) the collection block is
resident in memory shortly after the main menu loads — opening **Decks → Collection**
is no longer strictly required for the scan to succeed. If a scan does come back empty,
open Decks → Collection and scroll for a few seconds to force the block to materialize,
then retry.

- **GUI:** run the app, click **Refresh from Arena**, then Save/Copy an export.
- **CLI:** `./mtgacollect-cli [output-dir]` → writes all three files.

## Outputs

- `mtga_collection.txt` — MTGA format (`4 Momo, Friendly Flier (TLA) 29`). Import as a
  deck/text list on Archidekt or Moxfield.
- `mtga_collection_moxfield.csv` — Moxfield collection CSV. Moxfield matches on header
  names (order-independent, spelling exact). Edition = lowercased set code; Collector
  Number disambiguates the printing.
- `mtga_collection_archidekt.csv` — `Quantity, Name, Edition Code, Collector Number, …`.
  Archidekt's importer is a **column-mapper with presets** (no single fixed schema); map
  the columns on import, or feed the Moxfield CSV via its Moxfield preset. Archidekt
  resolves exact printings from **name + set code + collector number** (all present).

## Caveats

- **Tokens, non-primary printings, and Alchemy-rebalanced cards (`A-`/`Y-`) are excluded.**
  Rebalanced cards are digital-only and share their original's name/set/collector number;
  including them would both pollute paper deckbuilders and (because the `A-` marker lives in
  stripped rich-text) inflate counts past a playset. They show up in `unknown_grpids`.
- Quantities are per exact printing and merged across any duplicate grpIds for that printing,
  so counts reflect what you actually own (e.g. `4 Momo, Friendly Flier`). The CLI/GUI report
  both unique-printing and total-card counts.
- Set codes are MTGA's; they match paper for most sets but a few differ (e.g. `DAR`↔`DOM`).
  Collector number usually still pins the right printing.
- Reads are taken without suspending the game. Scan while *not* actively scrolling the
  collection — a torn read mid-UI-update can momentarily surface variant grpIds (harmless:
  duplicates are merged, but scan when idle for the cleanest result).

## Disclaimer

Provided **as is**, with no warranty of any kind and no liability — see [LICENSE](LICENSE).
Use it entirely at your own risk. This project is **not affiliated with, endorsed by, or
associated with Wizards of the Coast or MTG Arena**. It only *reads* the game's memory and
never modifies the game, your account, or any network traffic — but reading game memory may
nonetheless run against MTG Arena's Terms of Service, and you alone are responsible for any
consequences of using it, including to your account. If that isn't acceptable to you, don't
use it.

## License

[MIT](LICENSE) © 2026 Egor Gromyko
