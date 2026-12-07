# Go の計測の「手元と CI で 2 行ずれる」は、ずれではなかった(基準の `match_caveat` が古い)

#946(00190 の PR 1/2)は「CI の基準は手元より 2 多い」として、`baseline.json` の Go の `match_caveat` を 75→81、`baseline-default.json` を 35→38 に直した(手元の増え分 +6・+3 を足した)。Rust の 7 行の差([`rust-platform-diff.md`](rust-platform-diff.md))と同じく、macOS と Linux で Go の分類が 2 行違うのではないか、という疑いを調べた。

## 結論

**macOS と Linux で、Go の分類は 1 行も違わない。** 2 行のずれは、基準のファイルの古い数である。

- `match_caveat` は**ラチェットが見ない**(`scripts/benchcmp/ratchet.go`: 「MatchCaveat is for reading only: it is never judged」。`counts()` は `silent_miss`・`false_positive`・`match` だけを返す)。だから `make bench-baseline` で書き直されたときの数のまま、あとで解析が変わって実際の数が動いても、CI は落ちず、基準も直されない。
- Go の `match_caveat` の実際の数は、CI でも手元でも **73**(`-numeric-taint` 付き)、既定のフラグで **34**。基準の 75・35 は、どこかの時点では実測だったが、そのあと 2 と 1 動いたまま放置されていた(どの変更で動いたかは調べていない)。#946 の「CI の基準は手元より 2 多い」の「CI の基準」は、CI の測った数ではなく、`baseline*.json` の数である。
- よって #946 の `match_caveat` の基準の更新(75→81、35→38)は、実測(79、37)ではなく古い数に増え分を足した値になる。実測に合わせるなら 79 と 37。ただしこの列は誰も判定しないので、どちらでも CI は通る。

## 突き合わせ

- 対象: rivus `3382266a`(main)、rivus-bench v0.5.0(`df1134f7`)、`-numeric-taint` 付き(`benchcmp` が渡す既定の `rivusFlags`)と、既定のフラグ(`-default-flags`)の 2 通り。
- CI の行: Pages が公開する、main のその commit の `latest/rows.tsv` と `latest/default/rows.tsv`(`summary.md` の `platform: Linux/x86_64`、rivus の commit が同じことを確かめた)。ジョブのログには行が出ないので、これを使った。
- 手元の行: macOS(`Darwin`、arm64)で `benchcmp -lang go` を直接流した。さらに `GOOS=linux GOARCH=amd64` を付けても流した。
- Go の 844 行の先頭の 10 欄(言語から分類まで)と残りの欄を、`diff` で比べた。**3 組(Darwin、`GOOS=linux`、CI)すべてで差は 0 行**(既定のフラグも、Darwin と CI で差は 0 行)。
- クラスごとの数(3 組とも同じ): `-numeric-taint` 付きは match 357、match_caveat **73**、uncertain_miss 14、uncertain_false_positive 12、control_ok 299、implicit_reported 6、implicit_not_reported 83。既定のフラグは match 163、match_caveat **34**、uncertain_miss 11、uncertain_false_positive 6、control_ok 139、implicit_reported 3、implicit_not_reported 14。silent_miss と false_positive は 0。

## 原因の候補のうち、効かなかったもの

- OS と arch で選ばれるファイル(`_linux.go`、`//go:build`)や `runtime.GOOS` の分岐: `GOOS=linux GOARCH=amd64` を付けて解析しても、手元の行と同じ。rivus-bench の Go のフィクスチャに、そういう分岐で結果が動くものは無い。
- 非決定性(順序、時計): 3 組で 1 行も動かない。

## 扱いと、手元で CI と同じ数を出す方法

- 手元で CI と同じ数が出る。環境変数も要らない(`gmake bench-flow BENCH_LANGS=go` の既定のまま。`GOOS`・`GOARCH` は影響しない)。Rust と違って、CPU の種類で数は変わらない。
- Go の `match_caveat` の基準を実測に合わせたいなら、`make bench-baseline` と `make bench-baseline-default` を流して書き直す(別のタスク)。ラチェットが見ない列なので、急ぎではない。#946 の更新を、実測に合わせた数(79、37)にするのも同じ。
- rivus の側の不具合ではない。直すコードは無い。
- 副産物: 古い基準が放置される穴は、`match_caveat` を判定しない作り(`ratchet.go`)から来る。判定に足す(数が動いたら基準の更新を求める)か、基準から外すかは、別の話として決める。
