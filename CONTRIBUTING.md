# 開発に参加するには

tinygo-packages-driver に Issue や Pull Request を出すときの決まり

## 受け付けるもの

不具合の報告や提案は Issue で、修正は Pull Request で受け付ける<br>
セキュリティの問題は Issue に書かず、[SECURITY.md](https://github.com/tamachi-go/.github/blob/main/SECURITY.md) の方法で知らせる

## 準備

[README の「開発」](README.md#開発) を見る

## 決まり

- Go は [Google Go Style Guide](https://google.github.io/styleguide/go/) に従う
- ドキュメントもコードのコメントも、`。` を使わず 1 行に 1 文で書く
  - Markdown の同じ段落の中で改行するときは、行末に `<br>` を付ける
- Go の doc コメントは、Google Go Style Guide と違い、宣言する識別子の名前から書き始めない（例: `// Foo 温度を読む` ではなく `// 温度を読む`）
  - 例外はパッケージの doc で、`// Package foo 説明` の形で書く（`package main` はコマンド名で始める）
- lint は `nolint` で黙らせず、コードを直して通す
  - どうしても必要なときは理由を書く

## 出す前に流すもの

- `make test`・`make test-min-go`・`make lint`・`make spell` がすべて通るか確かめる
  - CI も同じものを流す
  - `make spell` は git が追跡しているファイルだけを見るので、新しいファイルは先に `git add` する
  - `make vulncheck` は必須ではない
- `mise.toml` のツールの版を変えたら、`mise lock` で `mise.lock` も直す
- ワークフローの `uses:` を変えたら、[`gh actions-lock`](https://github.com/github/gh-actions-lock) で `.github/workflows/actions.lock` も直す

## ブランチ・コミット・PR

- ブランチの名前は `種類/snake_case`（例: `fix/cgo_import`）
- コミットのメッセージと PR のタイトルは日本語の Conventional Commits（例: `ci: govulncheck で既知の脆弱性を探す`）
  - 種類は `feat` / `fix` / `docs` / `test` / `refactor` / `chore` / `ci` で、ブランチの名前にも同じものを使う
- PR の本文は「## 概要」「## 補足」の日本語
- マージは squash だけ
- fork からの PR の CI は、メンテナーが承認するまで走らない
