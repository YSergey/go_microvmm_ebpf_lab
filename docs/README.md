# Go MicroVMM 実装ガイド

このリポジトリは、Apple Silicon の Hypervisor.framework を Go から使い、ARM64 Linux カーネルを起動するための小規模な VMM です。ゲストは vCPU 1 基で動作し、PL011 の送信データはホストの標準出力に流れます。

| ガイド | 内容 |
| --- | --- |
| [アーキテクチャ](01_architecture.md) | パッケージの責務と、ゲスト実行中の処理の流れ |
| [Hypervisor.framework と ARM64 の起動](02_hypervisor_and_arm64_boot.md) | ゲスト物理アドレスの配置、デバイスツリー、起動時のレジスタ設定 |
| [Linux ゲストでの eBPF 実験](03_linux_ebpf_sandbox_guide.md) | ホストでのビルド、カーネルイメージの準備、ゲスト内での実験方法 |

リポジトリ全体の動作環境と HVF テストの実行方法は、[トップレベルの README](../README.md) を参照してください。

## Phase 2 の起動ガイド

- [Kali Linux を起動する](03_linux_ebpf_sandbox_guide.md#kali-linux-を起動する)では、ARM64 カーネルと組み込み initramfs の準備、シリアル出力の確認、終了手順を説明します。
- [VirtIO-MMIO と virtio-blk](01_architecture.md#virtio-mmio-と-virtio-blk)では、ブロックデバイスの実装と起動経路への組み込み状況を説明します。
