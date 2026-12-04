# アーキテクチャ

## パッケージの責務

| パッケージ | 責務 |
| --- | --- |
| [`cmd/microvmm`](../cmd/microvmm/main.go) | ARM64 `Image` を読み込み、カーネル引数、RAM 容量、標準出力を渡して VMM を起動します。 |
| [`internal/vmm`](../internal/vmm/vmm.go) | ゲスト RAM、カーネル、デバイスツリー、GIC、PL011、vCPU を組み立て、ゲスト実行と終了処理を管理します。 |
| [`internal/arch/arm64`](../internal/arch/arm64/image.go) | Linux の `Image` ヘッダーを解釈してカーネルをロードし、ゲストに渡す [デバイスツリー](../internal/arch/arm64/fdt.go) を生成します。 |
| [`internal/memory`](../internal/memory/memory.go) | 匿名メモリマッピングでゲスト RAM を確保し、ゲスト物理アドレス（GPA）で指定された範囲へのアクセスを検査します。 |
| [`internal/hypervisor`](../internal/hypervisor/types.go) | VM、vCPU、GIC のインターフェースと、ゲスト実行がホストに戻った理由を表す型を定義します。 |
| [`internal/hypervisor/hvf`](../internal/hypervisor/hvf/vm_darwin_arm64.go) | cgo を介して Hypervisor.framework を呼び出し、VM、メモリマッピング、GIC、vCPU を管理します。 |
| [`internal/device/bus`](../internal/device/bus/bus.go) と [`internal/device/serial`](../internal/device/serial/pl011.go) | MMIO バスは GPA に対応するデバイスへアクセスを振り分けます。PL011 は UART のレジスタと送信 FIFO をエミュレートします。 |

## VirtIO-MMIO と virtio-blk

[`internal/device/virtio`](../internal/device/virtio/mmio.go) の MMIO トランスポートは、機能交渉、スプリットキューの設定、キュー通知、割り込みの状態と ACK を扱います。キュー通知を受けると、[virtio-blk](../internal/device/virtio/blk.go) がゲスト RAM のディスクリプタを介してブロック要求を処理します。書き込み先を渡さずに構成すると、読み取り専用のデバイスとして動作します。

[`BuildFDT`](../internal/arch/arm64/fdt.go) は `FDTConfig.VirtIOMMIO` に指定された MMIO 範囲と SPI から `virtio,mmio` ノードを生成できます。現在の起動経路では VMM がこの項目を空のまま渡し、MMIO バスには PL011 を登録します。virtio-blk を公開するには、VMM がトランスポートをバスに登録し、同じ範囲と SPI を FDT の設定に渡します。トランスポートの `SetIRQ` で GIC への割り込み通知も接続します。

## ゲスト実行の流れ

`BootConfig.Run` は RAM にカーネルとデバイスツリーを配置し、HVF に RAM をマップします。GIC を作成して PL011 を MMIO バスに登録した後、vCPU を生成し、起動レジスタを設定します。配置とレジスタの詳細は [ARM64 の起動手順](02_hypervisor_and_arm64_boot.md) を参照してください。

```mermaid
flowchart TD
    CLI["microvmm"] --> Run["vmm.Run"]
    Run --> CPU["HVF で vCPU を実行"]
    CPU --> Exit{"ゲスト実行がホストに戻る"}
    Exit -->|MMIO| Bus["MMIO バスから PL011 へ"]
    Bus --> Output["送信データを出力"]
    Output --> CPU
    Exit -->|HVC| PSCI["PSCI を処理"]
    PSCI -->|処理を継続| CPU
    PSCI -->|SYSTEM_OFF| Stop["ゲスト実行を終了"]
    Exit -->|WFI または仮想タイマー| CPU
    Exit -->|キャンセルまたは未対応| Error["エラーを返す"]
```

- **MMIO**。HVF が返す例外シンドロームからアクセス幅や対象レジスタを取り出します。VMM は MMIO バス経由で読み書きし、読み出し結果をゲストのレジスタに反映します。PL011 の送信データを出力先に書き出し、PC を 4 バイト進めます。PL011 の割り込みは GIC の割り込み ID 33 に接続されます。
- **HVC**。[PSCI 処理](../internal/vmm/psci.go) は `PSCI_VERSION`、`PSCI_FEATURES`、`SYSTEM_OFF`、`SYSTEM_RESET` を扱います。通常の応答は `X0` に書き戻し、PC は追加で進めません。`SYSTEM_OFF` で実行ループを正常に抜け、`SYSTEM_RESET` ではエラーを返します。
- **WFI と仮想タイマー**。WFI で実行が戻った場合は PC を 4 バイト進めます。仮想タイマー通知では PC を更新せずに vCPU の実行を再開します。

実行ループを抜けると、vCPU、VM、ゲスト RAM の順に解放します。解放時のエラーも呼び出し元に返します。
