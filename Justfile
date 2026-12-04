set shell := ["zsh", "-euo", "pipefail", "-c"]

# ビルド＋Hypervisor.framework entitlement 署名
build:
    bash scripts/build_microvmm.sh

# 全パッケージ vet + 署名済み実機 HVF テスト
test:
    CGO_ENABLED=1 go vet ./...
    CGO_ENABLED=1 bash scripts/test_hvf.sh

# カーネル Image + initramfs（最小 eBPF シェル）を起動
run-ebpf kernel="guest/Image" initramfs="guest/initramfs.cpio.gz" mem="512": build
    ./bin/microvmm \
      --kernel "{{kernel}}" \
      --initramfs "{{initramfs}}" \
      --memory-mib {{mem}} \
      --cmdline "console=ttyAMA0 earlycon=pl011,0x09000000 rdinit=/init"

# Kali ARM64 カーネル + .raw ディスク（APFS CoW コピー）を対話起動（終了は Ctrl-A x）
run-kali kernel="guest/kali-Image" disk="guest/kali-work.raw" root="/dev/vda1" mem="1024": build
    ./bin/microvmm \
      --kernel "{{kernel}}" \
      --disk "{{disk}}" \
      --memory-mib {{mem}} \
      --cmdline "console=ttyAMA0 earlycon=pl011,0x09000000 root={{root}} rw"
