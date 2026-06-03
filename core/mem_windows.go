//go:build windows

package core

// Windows process memory access via Win32 (OpenProcess / VirtualQueryEx /
// ReadProcessMemory) using syscall + LazyDLL only — no external dependencies.
// No special entitlement is needed: a same-user process is readable directly
// (no admin unless Arena runs elevated). Reading does not suspend the target.
//
// NOTE: written to the documented Win32 contract; verify on a Windows box.

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcess      = kernel32.NewProc("OpenProcess")
	procCloseHandle      = kernel32.NewProc("CloseHandle")
	procVirtualQueryEx   = kernel32.NewProc("VirtualQueryEx")
	procReadProcessMem   = kernel32.NewProc("ReadProcessMemory")
	procCreateToolhelp32 = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW  = kernel32.NewProc("Process32FirstW")
	procProcess32NextW   = kernel32.NewProc("Process32NextW")
)

const (
	processVMRead           = 0x0010
	processQueryInformation = 0x0400
	memCommit               = 0x1000
	pageReadWrite           = 0x04
	pageGuard               = 0x100
	pageNoAccess            = 0x01
	th32csSnapProcess       = 0x00000002
)

type memoryBasicInformation struct {
	BaseAddress       uintptr
	AllocationBase    uintptr
	AllocationProtect uint32
	_                 uint32
	RegionSize        uintptr
	State             uint32
	Protect           uint32
	Type              uint32
	_                 uint32
}

type windowsProc struct{ h uintptr }

func Open(pid int) (Process, error) {
	h, _, err := procOpenProcess.Call(uintptr(processVMRead|processQueryInformation), 0, uintptr(pid))
	if h == 0 {
		return nil, fmt.Errorf("OpenProcess failed: %v", err)
	}
	return &windowsProc{h: h}, nil
}

func (w *windowsProc) Regions() ([]Region, error) {
	var out []Region
	var addr uintptr
	for {
		var mbi memoryBasicInformation
		r, _, _ := procVirtualQueryEx.Call(w.h, addr,
			uintptr(unsafe.Pointer(&mbi)), unsafe.Sizeof(mbi))
		if r == 0 {
			break
		}
		readable := mbi.State == memCommit &&
			mbi.Protect&pageGuard == 0 && mbi.Protect&pageNoAccess == 0 &&
			mbi.Protect&pageReadWrite != 0
		if readable {
			out = append(out, Region{Base: uint64(mbi.BaseAddress), Size: uint64(mbi.RegionSize)})
		}
		next := mbi.BaseAddress + mbi.RegionSize
		if next <= addr {
			break
		}
		addr = next
	}
	return out, nil
}

func (w *windowsProc) Read(base, size uint64) ([]byte, error) {
	buf := make([]byte, size)
	var read uintptr
	r, _, err := procReadProcessMem.Call(w.h, uintptr(base),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(size), uintptr(unsafe.Pointer(&read)))
	if r == 0 {
		return nil, fmt.Errorf("ReadProcessMemory failed at 0x%x: %v", base, err)
	}
	return buf[:read], nil
}

func (w *windowsProc) Close() { procCloseHandle.Call(w.h) }

type processEntry32 struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

// FindPID returns the MTGA.exe process id via a Toolhelp snapshot.
func FindPID() (int, error) {
	snap, _, _ := procCreateToolhelp32.Call(uintptr(th32csSnapProcess), 0)
	if snap == 0 || snap == ^uintptr(0) {
		return 0, fmt.Errorf("CreateToolhelp32Snapshot failed")
	}
	defer procCloseHandle.Call(snap)

	var e processEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	r, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&e)))
	for r != 0 {
		if syscall.UTF16ToString(e.ExeFile[:]) == "MTGA.exe" {
			return int(e.ProcessID), nil
		}
		r, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&e)))
	}
	return 0, fmt.Errorf("MTG Arena not running")
}
