# Go MicroVMM 実装ガイド

このリポジトリは、Apple Silicon の Hypervisor.framework を Go から使い、ARM64 Linux カーネルを起動するための小規模な VMM です。ゲストは vCPU 1 基で動作し、PL011 の送信データはホストの標準出力に流れます。

| ガイド | 内容 |
| --- | --- |
| [アーキテクチャ](01_architecture.md) | パッケージの責務と、ゲスト実行中の処理の流れ |
| [Hypervisor.framework と ARM64 の起動](02_hypervisor_and_arm64_boot.md) | ゲスト物理アドレスの配置、デバイスツリー、起動時のレジスタ設定 |
| [Linux ゲストでの eBPF 実験](03_linux_ebpf_sandbox_guide.md) | ホストでのビルド、カーネルイメージの準備、ゲスト内での実験方法 |

リポジトリ全体の動作環境と HVF テストの実行方法は、[トップレベルの README](../README.md) を参照してください。
