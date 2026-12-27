package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	k32     = syscall.NewLazyDLL("kernel32.dll")
	pDisco  = k32.NewProc("GetDiskFreeSpaceExW")
	pMem    = k32.NewProc("GlobalMemoryStatusEx")
	pVolume = k32.NewProc("GetVolumeInformationW")
)

func espacoDisco(p string) (livre, total int64) {
	s, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return
	}
	pDisco.Call(uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(&livre)), uintptr(unsafe.Pointer(&total)), 0)
	return
}

func memoriaTotal() int64 {
	var m struct {
		tam, carga                  uint32
		total, livre, a, b, c, d, e uint64
	}
	m.tam = uint32(unsafe.Sizeof(m))
	pMem.Call(uintptr(unsafe.Pointer(&m)))
	return int64(m.total)
}

func ehFAT32(p string) bool {
	raiz, err := syscall.UTF16PtrFromString(filepath.VolumeName(p) + `\`)
	if err != nil {
		return false
	}
	buf := make([]uint16, 64)
	pVolume.Call(uintptr(unsafe.Pointer(raiz)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return strings.HasPrefix(syscall.UTF16ToString(buf), "FAT")
}

// discos lista pendrives e discos conectados.
func discos() []string {
	var r []string
	m, _, _ := k32.NewProc("GetLogicalDrives").Call()
	for i := 0; i < 26; i++ {
		if m&(1<<i) == 0 {
			continue
		}
		d := string(rune('A'+i)) + `:\`
		p, _ := syscall.UTF16PtrFromString(d)
		t, _, _ := k32.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(p)))
		if t == 2 || t == 3 { // removível ou fixo
			r = append(r, d)
		}
	}
	return r
}
