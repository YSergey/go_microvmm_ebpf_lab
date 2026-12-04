# go_microvmm_ebpf_lab

macOS の Hypervisor.framework を Go から利用する小規模な仮想マシンモニターと、eBPF を実験するためのリポジトリです。

## ドキュメント

- [作業の引き継ぎ](SESSION.md)では、環境の確認から最初のテストまでの手順を案内します。
- [技術ガイド一覧](docs/README.md)から、設計、ARM64 の起動、Linux の eBPF 実験に関する文書を参照できます。

## Phase 2 の起動ガイド

Phase 2 では VirtIO-MMIO と virtio-blk のデバイス実装を追加しました。組み込み initramfs を使った Kali Linux の準備、起動、シリアル出力の確認は、[Kali Linux を起動する](docs/03_linux_ebpf_sandbox_guide.md#kali-linux-を起動する)を参照してください。

VirtIO の起動経路への組み込み状況は、[アーキテクチャ](docs/01_architecture.md#virtio-mmio-と-virtio-blk)に記載しています。

## 動作環境

- Hypervisor.framework が利用できる macOS 搭載の Mac
- `go.mod` に記載されたバージョンの Go
- Xcode Command Line Tools（C コンパイラなど）と macOS 標準の `codesign`

## テスト

リポジトリのルートで次のコマンドを実行します。各 Go パッケージのテストバイナリをビルドし、`entitlements.plist` を使ってアドホック署名してから実行します。

```sh
./scripts/test_hvf.sh
```
