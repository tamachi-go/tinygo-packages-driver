# mise を有効化していないシェル（lefthook など）からでも固定バージョンのツールを使う
RUN := mise exec --

# テストの順番やキャッシュに頼って通っていないかを見るため、毎回並びを変えてキャッシュを使わずに流す
GO_TEST_FLAGS := -shuffle=on -count=1

.DEFAULT_GOAL := help

.PHONY: help
help: ## コマンド一覧を表示する
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN { FS = ":.*?## " } { printf "  %-14s %s\n", $$1, $$2 }'

.PHONY: setup
setup: ## ツールのインストールと Git フックの設定
	mise install
	$(RUN) lefthook install

# テストは TinyGo か golangci-lint がないと飛ばすので、先に呼んで、なければここで落とす
.PHONY: test
test: ## テストする（実際の TinyGo と golangci-lint も呼ぶ）
	$(RUN) tinygo version
	$(RUN) golangci-lint version
	$(RUN) go test $(GO_TEST_FLAGS) ./...

# GOTOOLCHAIN は tinygo と golangci-lint が呼ぶ go にも効くので、GOROOT もその版になる
.PHONY: test-min-go
test-min-go: ## go.mod の go 行の版（使う側に求める最低の版）でテストする
	@v=$$($(RUN) go list -m -f '{{.GoVersion}}') && GOTOOLCHAIN=go$$v $(MAKE) test

.PHONY: lint
lint: ## golangci-lint・actionlint
	$(RUN) golangci-lint run ./...
	$(RUN) actionlint

# 新しい勧告が出ただけで結果が変わるので、lint や lefthook には入れず CI の govulncheck.yml で流す
# 使っている Go の標準ライブラリで照合するため、GOTOOLCHAIN=local で mise.toml の Go から切り替わらないようにする
# mise で入れると Go を上げても前の Go で作ったものが残り、新しい標準ライブラリを読めないことがあるので、go tool で今の Go から作る
# govulncheck は環境変数 GOVERSION を実際の Go の版より優先し、脆弱性を見逃すので、mise が入れた分も含めて外す
.PHONY: vulncheck
vulncheck: ## govulncheck で既知の脆弱性を探す（ネットワークが要る）
	GOTOOLCHAIN=local $(RUN) env -u GOVERSION go tool -modfile=tools/go.mod govulncheck -show version ./...

.PHONY: fmt
fmt: ## gofmt / goimports で整形する
	$(RUN) golangci-lint fmt ./...

.PHONY: spell
spell: ## cspell でスペルチェックする（追跡しているファイル全体）
	mise run spell
