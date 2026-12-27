//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func semJanela(*exec.Cmd) {}
func prenderFilho(int)    {}

func avisarErro(string) {
	fmt.Println("\n  Aperte Enter para fechar.")
	_, _ = fmt.Scanln()
}

func mostrarIcone(_, _ func()) func() { return func() {} }
