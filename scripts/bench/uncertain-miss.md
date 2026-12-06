# uncertainty つきの見逃し(`uncertain_miss`)11 行: 行ごとの原因

- 測った rivus: 511ab831(作業ツリーは clean)
- rivus-bench: v0.2.0(`5c4aa164`、`scripts/bench/rivus-bench.version`)
- 数: Dart 4 行、Go 7 行(計 11 行)。タスクの見込みと同じ。

流れを数える `uncertain_miss` は、正解に流れがあり、rivus が報告せず、その関数(と、そこから呼ばれるフィクスチャの関数)に uncertainty がある行である(`scripts/benchcmp/compare.go`)。この文書は解析を直さない。行ごとに、付いている uncertainty、本当の原因、呼び出しの辺の抜けか値の流れか、を調べた記録である。

## 確かめ方

- `gmake bench-flow`(`-numeric-taint` 付き。`scripts/benchcmp/run.go` が付ける)で `rows.tsv` を作り、`class = uncertain_miss` の行を取り出した。`gmake bench-calls`(同じフラグ)で `calls.tsv` も作った。Dart の extractor は、PATH にあるものが古い(IR の schema が違う)ので、この rivus のソースから `dart compile exe` で作り直して使った。
- 行ごとに、`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint -detail summary` を、benchcmp と同じルール(`scripts/benchcmp/rules.go.yaml.tmpl`、`rules.dart.yaml`)でフィクスチャにかけ、結果の `uncertainties` のうち `fixture.go` / `fixture.dart` の中にあるもの(benchcmp が数えるもの)を読んだ。
- 原因の確認は、同じ形の小さな Go のコードで `source()` から `sink()` への流れが出るかを見た(下の「Go の確かめ」)。いずれも `-numeric-taint` 付き。**既定のフラグ(`-numeric-taint` なし)では確かめていない**(フィクスチャの値が `int` なので、既定では数値で止まり、この表とは別の話になる)。
- 呼び出しの辺: `calls.tsv` の正解は `fixture()` の呼び出しで、`flow_*` のバリアントの呼び出しは含まない。したがって「同じ位置」は、同じ構文の `fixture()` 側の位置である(構文の仲間であって、行の位置の一致ではない)。

## 一覧

「付いている uncertainty」は、その行の関数にあるもの(位置は fixture の行:列)。どの行も、finding は 0 件(経路が出ない)。

### Go(7 行)

| 行(fixture / 流れ) | 正解 | 付いている uncertainty | 原因 | 呼び出しの辺(`calls.tsv`) |
| --- | --- | --- | --- | --- |
| deferstmt--panic / `flow_panic_value` | `fixture.go:35:7` → `39:2`。`panic(a)` の値を defer の関数の `recover()` で受け、戻り値にして `sink` | `unsupported_construct` `flowRecover$1` 28:15: `recover(): the value of a panic is not followed` | モデルが無い: panic の値が `recover()` に渡る流れを見ていない | 同じ構文: 暗黙の辺(`panic` 15:3、関数の終わり 18:1 → defer の関数)は `implicit_no_edge`(暗黙の行。見逃しに数えない) |
| deferstmt--recover-indirect / `flow_indirect_recover` | `fixture.go:49:7` → `53:2`。2 つの defer の関数のうち、直接 `recover()` する方が受ける | `unsupported_construct` `flowIndirect$1` 38:15、`flowTry` 33:16(同じ文言) | 同上(panic → recover の流れが無い)。「直接の呼び出しだけが recover する」という違いは、その手前の段階で見えていない | 同じ構文: `implicit_no_edge` が 4 行(panic と関数の終わりから 2 つの defer の関数へ) |
| forstmt--loopvar-closure / `flow_loopvar_first` | `fixture.go:28:17` → `34:2`。ループ変数 `v` を捕まえた閉包を `fs` に積み、あとで `fs[0]()` | 29:19 `assumed_call` と `depth_limit`(`capture_unbound`)、33:12 `dynamic_dispatch` | 閉包が外へ出る(スライスに入れる)と、捕まえた値が呼び出しの位置で結ばれない | 同じ構文の `fixture()` 側に抜けは無い(辺は全部 `edge`) |
| funclit--returned / `flow_returned_capture` | `fixture.go:36:7` → `41:2`。`flowCounter(a)` が返す閉包 `c` を呼んで `n` を返す | 29:9 `assumed_call` と `depth_limit`(`capture_unbound`) | 同上(閉包を返す) | 同じ構文の `fixture()` 側に抜けは無い |
| rangestmt--func-iterator / `flow_iterator_yield` | `fixture.go:40:7` → `47:2`。`range flowSeq(x)` の本体に、`yield(n)` で値が渡る | 35:8 `dynamic_dispatch`(`yield(n)`)、44:11 `assumed_call` と `depth_limit`(`capture_unbound`、本体の閉包が 2 つ捕まえる) | 同上(range の本体は閉包として `flowSeq` に渡る。`yield` の引数が本体の `v` に結ばれない) | **抜けがある**: `fixture()` 側の `yield(i)`(22:7)→ range の本体(7:2)が `uncertain`(`dynamic_dispatch`)。`range`(7:2)→ `numbers` は `implicit_no_edge` |
| rangestmt--loopvar-closure / `flow_loopvar_capture` | `fixture.go:27:13` → `35:2`。range のループ変数 `v` を捕まえた閉包を積み、`fs[0]()` | 30:19 `assumed_call` と `depth_limit`(`capture_unbound`)、34:12 `dynamic_dispatch` | 同上(閉包をスライスに積む) | 抜けは無い |
| sendstmt--func-value / `flow_func_captured` | `fixture.go:38:7` → `48:2`。閉包 `f` をチャネルに送り、受けた `g` を呼ぶ | 39:7 `assumed_call` と `depth_limit`(`capture_unbound`)、47:8 `dynamic_dispatch` | 同上(閉包をチャネルに送る) | 同じ構文: `go run(...)`(11:2)→ `run` は `implicit_edge`(辺はある)。`f()`(23:3)の辺は `edge` |

### Dart(4 行)

| 行(fixture / 流れ) | 正解 | 付いている uncertainty | 原因 | 呼び出しの辺(`calls.tsv`) |
| --- | --- | --- | --- | --- |
| forelement--for-pattern / `flow_for_pattern_bind` | `fixture.dart:33:13` → `35:3`。`[for (var (x, y) = (a, 0); y < 1; y++) x]` の `x` が `l[0]` に入る | `unsupported_construct` 34:14: `collection for ForPartsWithPatternImpl` | IR に無い構文: パターンで変数を宣言する `for`(要素)を extractor が出せず、`for` ごと落ちる | **抜けがある**: `fixture()` 側の `m2()`(9:9)が `silent_miss`(辺も uncertainty も、その位置に無い。uncertainty は 8:14 の `for` にある) |
| forstatement--for-pattern / `flow_forpat_first` | `fixture.dart:18:13` → `25:3`。`for (var (i, j) = (a, b); d(); )` の `i` を本体で `x` に | `unsupported_construct` 21:3: `for loop ForPartsWithPatternImpl` | IR に無い構文: パターンで変数を宣言する `for`(文)。本体ごと落ちる | 抜けは無い(`fixture()` 側の `d()` などは、`for` の外で辺がある) |
| forstatement--for-pattern / `flow_forpat_second` | `fixture.dart:32:13` → `38:3`。同上の `j` | 同上(34:3) | 同上 | 同上 |
| ifelement--case / `flow_case_bind` | `fixture.dart:52:13` → `55:3`。`[0, if (o case int v) v]` の `v` が `l.last` に入る | `unsupported_construct` 54:35: `a variable that the extractor does not know (int v)` | IR に無い構文: `if` の要素の `case` のパターンが宣言する変数 `v`(extractor が変数を知らない) | 抜けは無い |

同じフィクスチャの `forstatement--for-pattern` の `forpat_skip`(`for` の外の `x` が流れる行)は、`for` が落ちても `x` が上書きされないので、正しく検出される(`match`)。`ifelement--case` の `case-test` は暗黙の流れの行(`implicit_not_reported`)で、この文書の 11 行に入らない。

### Go の確かめ

同じ形の小さなコード(`source()` の値を返り値や閉包に通して `sink`)を `-numeric-taint` 付きで解析した結果:

| 形 | 流れが出るか |
| --- | --- |
| 閉包を作ってその場で呼ぶ(`c := func() int { return a }; sink(c())`) | 出る |
| 閉包を返して呼ぶ(`mk(a)()`、`n++` ありも) | 出ない |
| 閉包をスライスに入れる / `append` する / ループで積む | 出ない |
| 閉包をチャネルで送って受けて呼ぶ | 出ない |
| 閉包を関数の引数に渡し、その中で呼ぶ | 出ない |
| `range` over func(`yield(n)` の値を本体で使う) | 出ない |
| `recover()` で panic の値を受ける | 出ない |
| defer の閉包が引数を捕まえ、名前付きの戻り値に書く(panic なし) | 出る |

つまり、流れが落ちるのは、閉包が「作った場所から離れた場所で呼ばれる」ときと、`recover()` の値のとき。呼び先の辺は(`calls.tsv` のとおり)ほぼ解けていて、辺は在るが捕まえた値が結ばれない。

## 原因ごとのまとめと、扱うゴールの案

どのゴールがどの項目かは、このリポジトリに書かれていない(タスクに G8〜G11 の名前だけがある)ので、以下の割り当ては内容からの案であり、決めるのは計画の側である。

| まとまり | 行 | 数 | 呼び出しの辺か値の流れか | ゴールの案 |
| --- | --- | ---: | --- | --- |
| 1. 閉包が外へ出ると、捕まえた値が呼び出しで結ばれない(`capture_unbound`) | Go の forstmt--loopvar-closure、funclit--returned、rangestmt--loopvar-closure、sendstmt--func-value、rangestmt--func-iterator | 5 | 値の流れ。辺は(rangestmt--func-iterator の `yield` → 本体の 1 つを除いて)解けている | 関数値の呼び出しの扱いなので G9・G10(呼び出しの抜け)の近く。ただし抜けているのは辺ではなく捕まえた値の束縛なので、辺の直しだけでは足りない。rangestmt--func-iterator は、辺(`yield` → range の本体)の抜けも別にある |
| 2. panic の値が `recover()` に渡らない | Go の deferstmt--panic、deferstmt--recover-indirect | 2 | 値の流れ(モデルが無い)。暗黙の辺は暗黙の行 | 「急がないもの」。panic と defer の暗黙の辺が別の項目にある |
| 3. パターンの宣言を extractor が出せない(`for` のパターン、`if` の `case` の変数) | Dart の forelement--for-pattern、forstatement--for-pattern(2 行)、ifelement--case | 4 | IR の構文。forelement では `for` の中の呼び出し(`m2()`)の辺も抜ける | Dart の extractor の項目(G11 が Dart の構文の穴なら、そこ)。急ぎではない。どれも流れの上の一部の構文の話 |

## uncertainty が原因と合っているか

11 行とも、付いている uncertainty は原因を指している。誤った uncertainty は見つからなかった。

- Go のまとまり 1: `capture_unbound`(「捕まえた値が結ばれず、流れは追わない」)と `assumed_call` が、この見逃しをそのまま言っている。
- Go のまとまり 2: `recover(): the value of a panic is not followed` が、そのとおりの原因である。
- Dart: `unsupported_construct` が、落ちた構文の名前(`ForPartsWithPatternImpl`、`int v`)まで言っている。

気づいた点(見逃しの種類の誤りではないが、書いておく):

- Dart の forelement--for-pattern の `m2()`(9:9)は、`calls.tsv` で `silent_miss` になっている。`for` の要素の中の呼び出しが落ちているのに、その位置には uncertainty が無く、`for` の位置(8:14)にだけある。呼び出しの位置の側から見ると、サイレントな抜けである。
- Go の rangestmt--func-iterator の `fixture()` 側は、辺が `uncertain`(`dynamic_dispatch`)なので、位置を合わせた uncertainty は付いている。

## 範囲について

解析、extractor、benchcmp、`baseline.json`、`caveats-dart.md`、`false-positives-go.md`、`element-notes.md` は変えていない。この文書は、脆弱性の詳細ではなく、フィクスチャの構文の話に留めた。
