package main

import (
	"os/exec"
	"path/filepath"
	"strconv"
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
	b, _ := exec.Command("sysctl", "-n", "hw.memsize").Output()
	n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return n
}

func ehFAT32(p string) bool {
	var s syscall.Statfs_t
	if syscall.Statfs(p, &s) != nil {
		return false
	}
	var n []byte
	for _, c := range s.Fstypename {
		if c == 0 {
			break
		}
		n = append(n, byte(c))
	}
	return string(n) == "msdos"
}

func discos() []string {
	var r []string
	for _, g := range []string{"/Volumes/*"} {
		m, _ := filepath.Glob(g)
		r = append(r, m...)
	}
	return r
}
