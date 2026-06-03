//go:build darwin

package core

/*
#include <mach/mach.h>
#include <mach/mach_vm.h>
#include <stdlib.h>
static int tfp(int pid, mach_port_t *task) { return task_for_pid(mach_task_self(), pid, task); }
static int vmregion(mach_port_t task, mach_vm_address_t *addr, mach_vm_size_t *sz,
                    vm_region_basic_info_data_64_t *info) {
    mach_msg_type_number_t cnt = VM_REGION_BASIC_INFO_COUNT_64;
    mach_port_t obj;
    return mach_vm_region(task, addr, sz, VM_REGION_BASIC_INFO_64,
                          (vm_region_info_t)info, &cnt, &obj);
}
static int vmread(mach_port_t task, mach_vm_address_t addr, void *buf,
                  mach_vm_size_t sz, mach_vm_size_t *out) {
    return mach_vm_read_overwrite(task, addr, sz, (mach_vm_address_t)buf, out);
}
*/
import "C"

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"unsafe"
)

type darwinProc struct{ task C.mach_port_t }

// Open acquires the task port via task_for_pid. Requires the binary to be codesigned
// with com.apple.security.cs.debugger (no sudo / Developer Mode needed). Does NOT
// suspend the target — the game keeps running while we read.
func Open(pid int) (Process, error) {
	var task C.mach_port_t
	if kr := C.tfp(C.int(pid), &task); kr != 0 {
		return nil, fmt.Errorf("task_for_pid failed (kr=%d): binary must be codesigned with the debugger entitlement", int(kr))
	}
	return &darwinProc{task: task}, nil
}

func (d *darwinProc) Regions() ([]Region, error) {
	var out []Region
	var addr C.mach_vm_address_t = 1
	var size C.mach_vm_size_t
	var info C.vm_region_basic_info_data_64_t
	for {
		a := addr
		if C.vmregion(d.task, &a, &size, &info) != 0 {
			break
		}
		addr = a + size
		if (info.protection&C.VM_PROT_READ) != 0 && (info.protection&C.VM_PROT_WRITE) != 0 {
			out = append(out, Region{Base: uint64(a), Size: uint64(size)})
		}
	}
	return out, nil
}

func (d *darwinProc) Read(base, size uint64) ([]byte, error) {
	buf := make([]byte, size)
	var got C.mach_vm_size_t
	if C.vmread(d.task, C.mach_vm_address_t(base), unsafe.Pointer(&buf[0]), C.mach_vm_size_t(size), &got) != 0 {
		return nil, fmt.Errorf("mach_vm_read failed at 0x%x", base)
	}
	return buf[:uint64(got)], nil
}

func (d *darwinProc) Close() {}

// FindPID returns the MTGA game process id via pgrep.
func FindPID() (int, error) {
	out, err := exec.Command("pgrep", "-f", "MTGA.app/Contents/MacOS/MTGA").Output()
	if err != nil {
		return 0, fmt.Errorf("MTG Arena not running")
	}
	for _, line := range strings.Fields(string(out)) {
		if pid, err := strconv.Atoi(line); err == nil {
			return pid, nil
		}
	}
	return 0, fmt.Errorf("could not parse MTGA pid")
}
