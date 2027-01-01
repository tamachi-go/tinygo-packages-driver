# tinygo-packages-driver

golangci-lint で TinyGo 向けのコードを解析するための [GOPACKAGESDRIVER](https://pkg.go.dev/golang.org/x/tools/go/packages#hdr-The_driver_protocol)

TinyGo の `machine` などは通常の Go の標準ライブラリになく、gc でもコンパイルできないので、そのままの golangci-lint は型情報を読めずに止まる<br>
このドライバーは `tinygo info` で得た GOROOT とビルドタグでパッケージを探し、ソースから型検査した型情報を golangci-lint に渡す

## 入れ方

Go 1.26 以降が要る

```sh
go install github.com/tamachi-go/tinygo-packages-driver@v0.1.0
```

実行時は `go` と `tinygo` を PATH から呼ぶ

## 使い方

`GOPACKAGESDRIVER` にこのコマンドを指定して golangci-lint を流す<br>
Makefile に書く例:

```makefile
TARGET := xiao-rp2040
# パスに版を入れて、版を上げたら作り直されるようにする
DRIVER_VERSION := v0.1.0
DRIVER := $(CURDIR)/build/tools/$(DRIVER_VERSION)/tinygo-packages-driver

.PHONY: lint
lint: $(DRIVER)
	GOPACKAGESDRIVER='$(DRIVER)' TINYGO_TARGET=$(TARGET) \
		TINYGO_PACKAGES_DRIVER_CACHE='$(CURDIR)/build/cache/tinygo-packages-driver' \
		golangci-lint run ./...

# Go の版を書いたファイル（ここでは mise.toml）が変わったら作り直す
$(DRIVER): mise.toml
	GOBIN='$(dir $(DRIVER))' go install github.com/tamachi-go/tinygo-packages-driver@$(DRIVER_VERSION)
```

| 環境変数                       | 値                                                                                                                                                   |
| ------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TINYGO_TARGET`                | 必須<br>`tinygo build -target` に渡すのと同じ、ボード名か JSON ファイルのパス<br>相対パスは golangci-lint を流したディレクトリから見る               |
| `TINYGO_PACKAGES_DRIVER_CACHE` | 必須<br>型情報などを書き出すディレクトリ<br>なければ作る<br>古いファイルは消さないので、大きくなったらディレクトリごと消す                           |
| `TINYGO_PACKAGES_DRIVER_DEBUG` | `1` にすると、見つけた型エラーをすべて標準エラーに出す<br>普段は出さない、cgo を取り除いた依存の型エラーも出る                                       |

## 制約

- cgo は近似でしか扱わない
  - `import "C"` を取り除き、C を呼ぶ関数の本体と、C の値を使う定数・変数の値を仮のものに置き換える
  - C の型をシグネチャや型宣言に使うパッケージを lint の対象にすると、型エラーとして報告される
- このドライバーの `golang.org/x/tools` は、使う golangci-lint の `go.mod` にある版より新しくできない
  - 型情報の形式が新しくなっていると、golangci-lint が `export data is newer version` で読めない
- Go を上げたら、上げた Go でドライバーを作り直す
  - 古い Go で作ったドライバーは、新しい Go の標準ライブラリを構文解析できないことがある

## 開発

[mise](https://mise.jdx.dev/) を入れて `make setup` を流す<br>
コマンドの一覧は `make help` で出る

Issue や Pull Request を出すときの決まりは [CONTRIBUTING.md](CONTRIBUTING.md) にある

`go.mod` の `go` 行は使う側に求める最低の版で、開発に使う版（`mise.toml`）とは揃えない<br>
最低の版で動くことは `make test-min-go` で確かめる

`make vulncheck` は CI でも PR・main への push・毎日流す<br>
新しい勧告が出ただけで関係ない PR が止まらないよう、必須チェックにはしない<br>
govulncheck の版は `tools/go.mod` にある

`uses:` を変えたら [`gh actions-lock`](https://github.com/github/gh-actions-lock) で `.github/workflows/actions.lock` を作り直す

## ライセンス

[MIT License](LICENSE)
