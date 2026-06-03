# mtgacollect — build recipes for the two target platforms (Windows + macOS).
#
# Usage:
#   make            # alias for `make all`
#   make all        # cli + gui for the host OS
#   make cli        # CLI only
#   make gui        # GUI only (CGO; needs MinGW-w64 on Windows, Xcode CLT on macOS)
#   make sign       # macOS: codesign the GUI with ent.plist (no-op on Windows)
#   make clean      # remove built binaries
#
# Host detection: OS is set automatically by mingw32-make/gnumake on Windows.
# Override with `make GOOS=windows` if cross-building (CLI cross-builds fine;
# GUI cross-builds require a working CGO cross-toolchain — out of scope here).

ifeq ($(OS),Windows_NT)
  HOST_OS    := windows
  CLI_BIN    := mtgacollect-cli.exe
  GUI_BIN    := mtgacollect-gui.exe
  GUI_LDFLAG := -ldflags=-H=windowsgui
  EXE        := .exe
else
  HOST_OS    := darwin
  CLI_BIN    := mtgacollect-cli
  GUI_BIN    := mtgacollect-gui
  GUI_LDFLAG :=
  EXE        :=
endif

GO ?= go

.PHONY: all cli gui sign clean help

all: cli gui

cli:
	$(GO) build -o $(CLI_BIN) ./cli

gui:
	CGO_ENABLED=1 $(GO) build $(GUI_LDFLAG) -o $(GUI_BIN) ./gui

# macOS: re-sign the GUI with the debugger entitlement (required for task_for_pid).
# Re-run after every `make gui`. On Windows this is a no-op.
sign:
ifeq ($(HOST_OS),darwin)
	codesign -s - --entitlements ent.plist --force $(GUI_BIN)
	codesign -s - --entitlements ent.plist --force $(CLI_BIN)
else
	@echo "sign: nothing to do on Windows"
endif

clean:
	-rm -f mtgacollect-cli mtgacollect-cli.exe mtgacollect-gui mtgacollect-gui.exe

help:
	@echo "targets: all (default), cli, gui, sign (macOS), clean"
	@echo "host detected as: $(HOST_OS)"
