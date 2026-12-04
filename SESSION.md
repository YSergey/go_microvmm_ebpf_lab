# 作業の引き継ぎ

この文書では、初めてこのリポジトリを開く人に向けて、現行の構成と動作確認の手順を案内します。

## 最初に読む文書

1. [README](README.md)で、プロジェクトの目的と必要な環境を確認します。
2. [アーキテクチャ](docs/01_architecture.md)で、仮想マシンモニターと eBPF 実験の構成を把握します。
3. [Hypervisor.framework と ARM64 の起動](docs/02_hypervisor_and_arm64_boot.md)で、macOS ホストからゲストを起動する流れを確認します。

各ガイドは[技術ガイド一覧](docs/README.md)からも参照できます。

## macOS 側の動作を確認する

1. Hypervisor.framework の GIC API が使える Apple Silicon 搭載の Mac を用意します。
   `go.mod` に記載されたバージョンの Go、Xcode Command Line Tools、macOS 標準の `codesign` が必要です。
2. リポジトリのルートで、次のコマンドを実行します。

   ```sh
   ./scripts/test_hvf.sh
   ```

3. スクリプトが終了コード `0` で終わることを確認します。
   失敗した場合は、ビルド、署名、テスト実行のどの段階で止まったかを出力から確認します。

## Phase 2 の現状

VirtIO-MMIO トランスポートと virtio-blk はデバイスパッケージに実装されています。
現在の VMM の起動経路では PL011 を MMIO バスに登録します。
virtio-blk をゲストから使うには、VMM でのデバイス登録とデバイスツリーへの掲載が必要です。
CLI は `--kernel`、`--cmdline`、`--memory-mib` に対応しています。シリアル出力は標準出力で確認できます。raw TTY による対話操作には、標準入力と PL011 の受信側をつなぐ処理が必要です。

## Linux ゲストを起動する

1. [Linux ゲストでの eBPF 実験](docs/03_linux_ebpf_sandbox_guide.md)に沿って、非圧縮の ARM64 Linux `Image` を用意します。
2. リポジトリのルートでビルドし、用意した `Image` のパスを指定して起動します。

   ```sh
   bash scripts/build_microvmm.sh
   ./bin/microvmm /path/to/arch/arm64/boot/Image
   ```

3. ホストの標準出力でゲストの起動ログを確認します。終了手順と Kali の準備は[起動ガイド](docs/03_linux_ebpf_sandbox_guide.md#kali-linux-を起動する)を参照してください。
   eBPF 実験の結果は、ゲストの `/init` がシリアルコンソールに出力した内容で確認します。

## 次の作業に引き継ぐ

作業を中断するときは、確認した環境、実行したコマンドと結果、次に試す手順を作業メモに残します。
ゲスト起動や eBPF 実験まで進めた場合は、どのガイドのどの手順まで確認したかも記録します。
