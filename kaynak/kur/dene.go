//go:build !windows

package main

import (
	"fmt"
	"maymunadasi/cekirdek"
	"os"
)

func main() {
	var e error
	if os.Args[1] == "kaldir" {
		e = cekirdek.Kaldir(os.Args[2])
	} else {
		s := ""
		e = cekirdek.Kur(os.Args[1], os.Args[2], os.Args[3], "", func(y int, t string) {
			if t != s {
				s = t
				fmt.Println(y, t)
			}
		})
	}
	fmt.Println("sonuç:", e)
}
