# go_microvmm_ebpf_lab

macOS の Hypervisor.framework を Go から利用する小規模な仮想マシンモニターと、eBPF を実験するためのリポジトリです。

## ドキュメント

- [作業の引き継ぎ](SESSION.md)では、環境の確認から最初のテストまでの手順を案内します。
- [技術ガイド一覧](docs/README.md)から、設計、ARM64 の起動、Linux の eBPF 実験に関する文書を参照できます。

## 動作環境

- Hypervisor.framework が利用できる macOS 搭載の Mac
- `go.mod` に記載されたバージョンの Go
- Xcode Command Line Tools（C コンパイラなど）と macOS 標準の `codesign`

## テスト

リポジトリのルートで次のコマンドを実行します。各 Go パッケージのテストバイナリをビルドし、`entitlements.plist` を使ってアドホック署名してから実行します。

```sh
./scripts/test_hvf.sh
```
