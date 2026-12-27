package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func espacoDisco(p string) (livre, total int64) {
	var s syscall.Statfs_t
	if syscall.Statfs(p, &s) == nil {
		return int64(s.Bavail) * int64(s.Bsize), int64(s.Blocks) * int64(s.Bsize)
	}
	return
}

func memoriaTotal() int64 {
	b, _ := os.ReadFile("/proc/meminfo")
	var kb int64
	if i := strings.Index(string(b), "MemTotal:"); i >= 0 {
		fmt.Sscanf(string(b[i:]), "MemTotal: %d", &kb)
	}
	return kb * 1024
}

func ehFAT32(p string) bool {
	var s syscall.Statfs_t
	return syscall.Statfs(p, &s) == nil && int64(s.Type) == 0x4d44
}

func discos() []string {
	var r []string
	for _, g := range []string{"/media/*/*", "/run/media/*/*", "/mnt/*"} {
		m, _ := filepath.Glob(g)
		r = append(r, m...)
	}
	return r
}
