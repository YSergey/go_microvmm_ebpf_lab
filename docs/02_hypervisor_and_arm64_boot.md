# Hypervisor.framework と ARM64 の起動

## ホストとゲスト物理アドレス

実行対象は Apple Silicon を搭載した Mac です。CLI のビルド条件は `darwin && arm64 && cgo` です。[ビルドスクリプト](../scripts/build_microvmm.sh) はビルド後に、[ハイパーバイザー用の権限](../entitlements.plist) を付けて実行ファイルをアドホック署名します。

| ゲスト物理アドレス | 用途 |
| --- | --- |
| `0x08000000` | GICv3 のディストリビューター |
| `0x080a0000` | GICv3 のリディストリビューター |
| `0x09000000` | PL011 の MMIO 領域（4 KiB） |
| `0x40000000` | ゲスト RAM の先頭（既定の容量は 256 MiB。CLI の `--memory-mib` で指定できます） |

PL011 の割り込みはデバイスツリーに SPI 番号 1 として記述され、HVF には GIC の割り込み ID 33 として渡されます。

## カーネルを起動するまで

1. [`LoadImage`](../internal/arch/arm64/image.go) が非圧縮の Linux ARM64 `Image` を読み込みます。64 バイトのヘッダー、マジック値 `0x644d5241`、RAM 先頭の 2 MiB アラインメントを検査します。通常は `RAM 先頭 + text_offset` に配置し、`image_size` が 0 の旧形式ではオフセットに `0x80000` を使います。ファイル長と `image_size` の大きい方が RAM に収まることを確認し、ロード先の GPA をエントリーアドレスとして返します。
2. [`BuildFDT`](../internal/arch/arm64/fdt.go) が RAM、CPU 1 基、GICv3、ARM アーキテクチャタイマー、PSCI（HVC 経由）、PL011、固定クロックを記述したデバイスツリーを作ります。`/chosen` にはカーネル引数と PL011 を指す `stdout-path` が入ります。VMM はカーネル領域の直後を 8 バイト境界に切り上げて DTB を置きます。
3. [HVF バックエンド](../internal/hypervisor/hvf/vm_darwin_arm64.go) が VM を作成し、`hv_vm_map` で RAM を読み取り・書き込み・実行可能として割り当てます。VMM は [GIC を作成](../internal/hypervisor/hvf/gic_darwin_arm64.go) し、PL011 を MMIO バスに登録してから vCPU 0 を作成します。
4. [`vmm.Run`](../internal/vmm/vmm.go) が `SCTLR_EL1` を `0x30d00800` に設定し、MMU を無効にした状態で起動します。`CPSR = 0x3c5` は例外をマスクした EL1h を指定します。`PC` にカーネルのエントリーアドレス、`X0` に DTB の GPA、`X1` から `X3` に 0 を設定し、vCPU の実行を開始します。

[`hv_vcpu_run`](../internal/hypervisor/hvf/vcpu_darwin_arm64.go) の呼び出しは、vCPU の生成やレジスタ操作と同じ OS スレッドで行います。専用の goroutine を `runtime.LockOSThread` でそのスレッドに固定し、チャネルで操作を受け付けます。

HVF 向けの [VMM テスト](../internal/vmm/vmm_darwin_arm64_test.go) では、ARM64 の短い命令列が PL011 に `V` を書き込み、PSCI の `SYSTEM_OFF` を呼ぶことを確認します。Linux の起動には、別途 [ゲストカーネルの準備](03_linux_ebpf_sandbox_guide.md) が必要です。

## VirtIO デバイスをゲストに公開する条件

現在の起動経路は、PL011 を MMIO バスに登録してデバイスツリーで Linux に通知します。VirtIO-MMIO のノードは `BuildFDT` が `FDTConfig.VirtIOMMIO` から生成します。VMM がバスに登録した領域の先頭アドレスとサイズ、および GIC の SPI 番号をここに渡すと、Linux がトランスポートを検出できます。現在の VMM はこの設定を空のまま渡します。

ディスク上のルートファイルシステムを使うには、VMM へのデバイスの組み込みと、CLI からのディスクイメージの指定が必要です。現行の起動手順は [Kali Linux を起動する](03_linux_ebpf_sandbox_guide.md#kali-linux-を起動する)を参照してください。
