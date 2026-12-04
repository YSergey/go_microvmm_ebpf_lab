//go:build darwin && arm64 && cgo

package main

//go:generate go build -o microvmm .
//go:generate codesign --force --sign - --entitlements ../../entitlements.plist microvmm

import (
	"flag"
	"log"
	"os"

	"github.com/YSergey/go_microvmm_ebpf_lab/internal/vmm"
)

func main() {
	kernel := flag.String("kernel", "", "arm64 Linux Image")
	cmdline := flag.String("cmdline", "console=ttyAMA0", "Linux kernel command line")
	memoryMiB := flag.Uint64("memory-mib", 256, "guest RAM in MiB")
	flag.Parse()
	if *kernel == "" && flag.NArg() == 1 {
		*kernel = flag.Arg(0)
	} else if *kernel == "" || flag.NArg() != 0 {
		log.Fatal("usage: microvmm --kernel <arm64 Image>")
	}
	image, err := os.ReadFile(*kernel)
	if err != nil {
		log.Fatal(err)
	}
	config, err := vmm.NewBootConfig(*cmdline, *memoryMiB)
	if err != nil {
		log.Fatal(err)
	}
	if err := config.Run(image, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
