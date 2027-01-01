# tinygo-packages-driver

作業の決まりは CONTRIBUTING.md にある<br>
ここは Claude Code 向けの入口で、作業のたびに要るものを取り込み、AI だけに要る注意を足す

@README.md

@CONTRIBUTING.md

## AI だけに要る注意

- 作業は `~/tamachi-go/tinygo-packages-driver-worktrees/` の下に作った worktree で行う
- `go test` を直接流すと、TinyGo や golangci-lint が PATH にないときにそれを使うテストが飛ばされたまま通るので、`make test` で確かめる
- 決まりを足すときは CONTRIBUTING.md に書き、ここにだけある決まりを作らない
