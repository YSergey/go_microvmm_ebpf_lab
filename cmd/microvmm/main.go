//go:build darwin && arm64 && cgo

package main

//go:generate go build -o microvmm .
//go:generate codesign --force --sign - --entitlements ../../entitlements.plist microvmm

import (
	"log"
	"os"

	"github.com/YSergey/go_microvmm_ebpf_lab/internal/vmm"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: microvmm <arm64 Image>")
	}
	image, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if err := vmm.Run(image, "console=ttyAMA0", os.Stdout); err != nil {
		log.Fatal(err)
	}
}
