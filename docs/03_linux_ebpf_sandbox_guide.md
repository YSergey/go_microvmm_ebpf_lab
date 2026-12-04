# Linux ゲストでの eBPF 実験

MicroVMM は ARM64 Linux カーネルを起動し、ゲストのシリアル出力をホストへ渡します。eBPF プログラムのロード、検証、実行はゲストの Linux カーネルが担当します。このリポジトリには eBPF ローダーや実験用のルートファイルシステムが含まれていないため、以下の手順ではゲストの `/init` に実験処理を組み込みます。

## ホストの準備

- Apple Silicon を搭載し、Hypervisor.framework の GIC API を利用できる macOS が必要です。
- [`go.mod`](../go.mod) に記載された Go、Xcode Command Line Tools、macOS 標準の `codesign` を用意し、cgo を有効にします。
- リポジトリのルートから [ビルドスクリプト](../scripts/build_microvmm.sh) を実行します。既定の出力先は `bin/microvmm` です。

```sh
bash scripts/build_microvmm.sh
```

## ゲストの準備

1. Linux を ARM64 向けにビルドし、非圧縮の `arch/arm64/boot/Image` を用意します。PL011 ドライバーとコンソールをカーネルに組み込みます（`CONFIG_SERIAL_AMBA_PL011=y`、`CONFIG_SERIAL_AMBA_PL011_CONSOLE=y`）。
2. eBPF のロードに必要な `CONFIG_BPF=y` と `CONFIG_BPF_SYSCALL=y` を有効にします。使用するプログラムの種類やアタッチ先に合わせて設定を追加します。ゲストカーネルの BTF を使う CO-RE プログラムには、たとえば `CONFIG_DEBUG_INFO_BTF=y` が必要です。
3. `CONFIG_INITRAMFS_SOURCE` で initramfs をカーネルに組み込みます。実行可能な `/init`、ARM64 用のローダー（`bpftool` など）、eBPF オブジェクトを入れます。動的リンクされた実行ファイルを使う場合は、必要な共有ライブラリや動的リンカーも用意します。
4. `/init` からゲスト内で必要な権限を使ってローダーを起動し、プログラムをロードします。アタッチが必要な場合は、対象のフックにアタッチしてイベントを発生させ、結果と終了ステータスをコンソールに出力します。実験終了後はゲストに電源断を要求します。

[`microvmm` の CLI](../cmd/microvmm/main.go) が受け付ける引数は `Image` のパス 1 個で、カーネル引数は `console=ttyAMA0` に固定されています。外部 initrd のロード、仮想ディスク、仮想ネットワーク、標準入力から UART への転送は現行の実行経路にありません。実験に必要なファイルと操作は、起動前に組み込んでください。

## 起動と結果の確認

用意した `Image` のパスを指定します。

```sh
./bin/microvmm /path/to/arch/arm64/boot/Image
```

PL011 の送信データがホストの標準出力に流れます。eBPF のロードや実行の成否は、`/init` が出力した結果を確認してください。ゲストが PSCI の `SYSTEM_OFF` を呼ぶと VMM の実行ループが終了します。ホストコマンドの終了ステータスは VMM の実行結果を示すため、ゲスト内の eBPF 処理の結果はシリアル出力から判断します。

起動時のデバイス構成は [Hypervisor.framework と ARM64 の起動](02_hypervisor_and_arm64_boot.md) を参照してください。
