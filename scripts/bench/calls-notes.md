# 呼び出しの計測(`benchcmp calls`)の、edge でない行の原因ごとの一覧(G8)

- 測った rivus: G8 の 2 つ目の PR のコミット(作業ツリーは clean)
- rivus-bench: v0.2.0(`5c4aa164`、`scripts/bench/rivus-bench.version`)
- フラグ: `gmake bench-calls`(`scripts/benchcmp/run.go` の `rivusFlags` = `-numeric-taint` などが付く)。既定のフラグでは測っていない。
- 2 回走らせて `calls.tsv` と `calls.json` が同じバイト列だった。

G6 の最初の数字(Go: 正解の行 264、edge 168、uncertain 3、silent_miss 4、extra 5、暗黙の edge 20、暗黙の edge なし 69。Dart: 394、285、3、15、63、69、22)には、計測の作りによる見かけの分が混ざっていた。`edge` / `implicit_edge` 以外の行(uncertain、silent_miss、implicit_no_edge、extra)を全部見て、次の 3 つに分けた。

- (a) 位置の取り方の違い: rivus に辺はあるのに比べ方が合わせなかった。1 つ目の PR で benchcmp を直した。いまは 0 行。
- (b) 正解の側の抜け: rivus の辺は正しく(正解が持てない辺)、正解に行が無い。`extra_unprobed` として `extra` とは別に数える。
- (c) 本当の抜け・余計な辺: G9・G10 で直すもの。

## 数

(この表の go の行は G9 のこの変更のあとの数、dart は #852 のあとの数。Dart の `uncertain` 2 行が `edge` になり、`calls-baseline.json` と同じ。rivus 7106aaae に G8 の 1 つ目の PR を足した作業ツリーで測った。)

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: edge なし |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 290 | 0 | 13 | 20 | 40 | 69 | 22 |
| go | 264 | 175 | 0 | 0 | 5 | 0 | 59 | 30 |

G6 から動いた行:

| 言語 | 原因 | 行 | G6 での class → いま |
| --- | --- | ---: | --- |
| go | (a) `defer`: 正解の site は実行した位置、rivus の辺は `defer` 文(正解の `stmt`) | 31 行 | implicit_no_edge → implicit_edge。`extra` 4 本(deferstmt--goexit 3、--named-result 1)も、行に合って消えた |
| go | (a) range-over-func の本体: 正解の callee は `for`、rivus の宣言は `range` | 4 行 | silent_miss 3 + uncertain 1 → edge。同時に、`yield` の呼び先の候補だった余計な 2 本が `extra` に出た(下の (c)) |
| go | (a) 位置の無い辺(range-over-func が呼ぶイテレータ、パッケージが呼ぶ `init`) | 8 行 | implicit_no_edge → implicit_edge |
| dart | (a) 注釈付きのメソッド(`@override`)の宣言の行 | 3 行 | silent_miss 2 + uncertain 1 → edge(`extra` 3 本も合って消えた) |
| dart | (b) プローブの無いコンストラクタ | 40 行 | extra → extra_unprobed |

(a) の根拠は、`calls.tsv` の前後の差分が、この表の行だけであること(ほかの行の class は動かない。Dart の `Mid` の `extra` は callee の行番号の表記だけが変わった)。

## (b) 正解の側の抜け: `extra_unprobed` 40 行(Dart)

rivus-bench は、本体のあるフィクスチャの関数にだけプローブ(`p('fixture.dart:L:C name')`)を入れ、プローブのある関数への呼び出しだけを正解に記録する。本体の無い、名前の無い(`<Type>.new`)コンストラクタは、プローブが無いので、呼ばれても正解に行が出ない。次の形がそうである。

- 宣言の無い既定のコンストラクタ(`class Box {}` の `Box()`。rivus は宣言の位置を `1:1` にする)。
- 本体の無い宣言のコンストラクタ(`Box();`、`Tag(this.n);`、`const Cst(this.n);`)。
- 初期化子リストだけで本体の無いコンストラクタ(`const K(this.a) : b = 2;`)。
- `extension type Meters(int n)` の表現のコンストラクタ。

呼び先の型ごとの数: Box 26、Sub 4、Counter 2、Cst 2、K 2、Tag 2、A 1、Meters 1(計 40)。

どれも、フィクスチャのソースの行にプローブのラベルが無いことと、rivus の callee の id が `<Type>.new` であることで決める(`CallResult.unprobed`。型の名前や数には頼らない)。名前のあるコンストラクタ(`Dot.named`)、本体のあるコンストラクタ、メソッドは、プローブがあれば (b) にならない。

**rivus-bench に返すこと**: 本体の無いコンストラクタ(既定のもの、`C();`、`C(this.x);`、初期化子リストだけのもの、`extension type` の表現のコンストラクタ)への呼び出しは、正解に入らない。コンストラクタ呼び出しを正解に入れるなら、これらにも行を出す(プローブか、宣言の位置を持つ記録)。入れないなら、「コンストラクタの呼び出しは、本体を持つものだけを記録する」とドキュメントに書く。いまは、計測の側が上のルールで分けている。

## (c) 本当の抜け・余計な辺(G9・G10 で直すもの)

### Go

(G9 の 2 つ目の変更のあと。`silent_miss` と `uncertain` は 0 行。`errors.Unwrap(w).Error()`(fmt-error 33:7)は、VTA が型を見られず候補 0 にしていた呼び出しに、型の階層(CHA)の候補を戻して、`edge` になった。同じ直しで chantype 26:3 の `first`、`second`(関数値の呼び先、`uncertain`)も `edge` になった。)

| 数 | class | 内訳 | 原因 |
| ---: | --- | --- | --- |
| 5 | implicit_no_edge | errors-as 2、errors-is 2、errors-unwrap 1 | `errors.As` / `errors.Is` / `errors.Unwrap` が呼ぶ `Unwrap` / `Is` / `As` のメソッド(標準ライブラリの中の呼び出し)の辺が無い |
| 11 | implicit_no_edge | fmt-error 5、fmt-format 2、fmt-gostring 1、fmt-string 3 | `fmt` が呼ぶ `Error` / `String` / `Format` / `GoString`(標準ライブラリの中の呼び出し)の辺が無い。fmt-error 28〜31 行の `Errorf("%w")` を含む |
| 6 | implicit_no_edge | sort-sort(`sort.Sort` が呼ぶ `Len`、`Less`、`Swap`) | 同上。36 行目の 3 行には `unmodeled_library_call` の uncertainty が付く |
| 7 | implicit_no_edge | slices-indexfunc 1、slices-sortfunc 2、sort-search 1、sort-slice 2、strings-map 1 | 標準ライブラリが呼ぶコールバック(関数リテラル)の辺が無い |
| 1 | implicit_no_edge | rangestmt--func-std | 標準ライブラリのイテレータ(`slices.Values`)が呼ぶ range-over-func の本体の辺が無い |
| 1 | extra | fmt-error 33:7 → `flowE.Error`(interface) | `errors.Unwrap(w).Error()` の呼び先を、型の階層(CHA)の候補に戻した。正解は `E.Error` だけで、同じ型の階層の `flowE.Error` も候補になる(過大近似。G9 の直しの結果) |
| 1 | extra | chantype 26:3 → `fixture`(value) | `uncertain` だった chantype の呼び出しが CHA の候補に戻った結果、正解に無い候補(`fixture`)も付いた(過大近似) |
| 1 | extra | arraytype 27:2 → `first`(value) | 配列の要素の関数値を区別せず、`g[0]()` に `first` も候補にする |
| 2 | extra | rangestmt--func-iterator 22:7 → 44:2、55:2(value) | `yield` の呼び先の候補に、フィクスチャのほかの関数リテラル(別の変種のもの)も出す。(a) を直したあとに、イテレータが動いたと見られて数えられるようになった |

### Dart

| 数 | class | 内訳 | 原因 |
| ---: | --- | --- | --- |
| 12 | silent_miss | classtypealias、mixindeclaration、mixinonclause、withclause の各 3 行(31:18 → `Mid.who`、`B.who`、46:18 → `A.who`) | mixin の `super.who()` が、mixin を適用した順で決まる呼び先に届かない(`super` を、`on` の型の `Base.who` だけに解決する) |
| 1 | silent_miss | forelement--for-pattern 9:9 → `m2` | パターンの `for` の要素の中の呼び出しの辺が無い |
| 15 | extra | classtypealias 3、mixindeclaration 4、mixinonclause 4、withclause 4(interface) | 実際には呼ばれなかったインターフェースの候補(`Base.who`、`Mid.who`、`B.who`、`Base.pass`)。mixin の適用の順を使っていない。上の silent_miss と同じ根 |
| 2 | extra | functiontypealias、generictypealias 27:12 → `name`(value) | 関数型の値の呼び出しの候補に、実際には呼ばれなかった関数を出す |
| 3 | extra | fielddeclaration 14:20 → `init`、switchexpression--guard 17:13 → `arm`、propertyaccess--null-aware 80:23 → `Box.m` | 正解の観測で実行しなかった分岐の呼び出し(`static` フィールドの遅延初期化、取らなかった `switch` の腕、`null` で飛ばした `?.`)。rivus の辺は誤りとは限らない(正解は 1 回の実行の観測) |
| 22 | implicit_no_edge | async\*/sync\* の本体 2、`yield*` 3、トップレベル変数・フィールドの初期化(`init`)4、パターンの `==` / `<` 2、リダイレクトのコンストラクタ(`Dot._`、`Dot.named`)2、コンストラクタの参照 1、補間と `toString` 4(`Tag.toString` 3、`Box.toString` 1)、`Box.call` 2、`forEach` などのコールバック 1、関数の参照 1 | 暗黙の呼び出し(ジェネレータの反復、遅延初期化、パターンの演算子、補間の `toString` など)の辺が無い |

この表から外した行: `uncertain` の 2 行(declaredidentifier 18:6、functionexpression 29:6 → func-lit、`unresolved_callee`)。#852 で `edge` になった(`analyze -graph` の辺。構造だけの `index` は解けなかったが、解析は関数の値のセルから呼び先を見つける)。今は G9 の対象ではない。数は上の表(Dart `uncertain` 0、`edge` 290)と `scripts/benchcmp/README.md` の「G8 のあとの main の時間と呼び出しの数字」の表(main の CI)と合っている。

## 確かめ方

- `gmake bench-calls` で `bench-out/calls.tsv` を作り、`edge` / `implicit_edge` 以外の全部の行(Go 31 + 暗黙 30、Dart 暗黙 22 を含む)を見た。Dart の extractor は、PATH にあるものが古い(IR の schema が違う)ので、この rivus のソースから `dart compile exe` で作り直して使った。
- (a) か: 行ごとに、`rivus graph calls` の辺を見て、同じ callee への辺が別の位置にあるかを調べた(`defer` 文の位置、range の `for` と `range` の位置、位置の無い辺、`@override` の行)。
- (b) か: 辺の callee の id が `<Type>.new` で、宣言の行にプローブのラベルが無いか。
- 「直し」の前後の `calls.tsv` を比べて、動いた行が上の表の行だけであることを確かめた。
