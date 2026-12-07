# 呼び出しの計測(`benchcmp calls`)の、edge でない行の原因ごとの一覧(G8)

- 測った rivus: G8 の 2 つ目の PR のコミット(作業ツリーは clean)
- rivus-bench: v0.3.0(`a9301d17`、`scripts/bench/rivus-bench.version`。この記録を書いたときは v0.2.0 の `5c4aa164`。v0.3.0 に上げても、下の数も `calls.tsv` も同じ)
- フラグ: `gmake bench-calls`(`scripts/benchcmp/run.go` の `rivusFlags` = `-numeric-taint` などが付く)。既定のフラグでは測っていない。
- 2 回走らせて `calls.tsv` と `calls.json` が同じバイト列だった。

G6 の最初の数字(Go: 正解の行 264、edge 168、uncertain 3、silent_miss 4、extra 5、暗黙の edge 20、暗黙の edge なし 69。Dart: 394、285、3、15、63、69、22)には、計測の作りによる見かけの分が混ざっていた。`edge` / `implicit_edge` 以外の行(uncertain、silent_miss、implicit_no_edge、extra)を全部見て、次の 3 つに分けた。

- (a) 位置の取り方の違い: rivus に辺はあるのに比べ方が合わせなかった。1 つ目の PR で benchcmp を直した。いまは 0 行。
- (b) 正解の側の抜け: rivus の辺は正しく(正解が持てない辺)、正解に行が無い。`extra_unprobed` として `extra` とは別に数える。
- (c) 本当の抜け・余計な辺: G9 で、明示の呼び出しのサイレントな抜け(`silent_miss`)は Go・Dart とも 0 になった。残りは、暗黙の呼び出しの `implicit_no_edge`、`uncertain`、`extra` で、G10 で扱う。

## 数

(この表は G9 の パターンの `for` の本体の呼び出しと、Go の `no_candidates` を uncertainty に数える変更のあとの数で、`calls-baseline.json` と同じ。#852 で Dart の `uncertain` 2 行が `edge` になった分も入っている。)

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 303 | 0 | 0 | 21 | 0 | 69 | 22 | 76 | 23 | 17 |
| go | 264 | 172 | 3 | 0 | 3 | 0 | 59 | 30 | 0 | 0 | 0 |

(rivus-bench v0.5.0 での数。v0.4.0 までは `extra_unprobed` が Dart 40 で、「静的」の 3 列は無かった。下の「v0.5.0」の節。)

G6 から動いた行:

| 言語 | 原因 | 行 | G6 での class → いま |
| --- | --- | ---: | --- |
| go | (a) `defer`: 正解の site は実行した位置、rivus の辺は `defer` 文(正解の `stmt`) | 31 行 | implicit_no_edge → implicit_edge。`extra` 4 本(deferstmt--goexit 3、--named-result 1)も、行に合って消えた |
| go | (a) range-over-func の本体: 正解の callee は `for`、rivus の宣言は `range` | 4 行 | silent_miss 3 + uncertain 1 → edge。同時に、`yield` の呼び先の候補だった余計な 2 本が `extra` に出た(下の (c)) |
| go | (a) 位置の無い辺(range-over-func が呼ぶイテレータ、パッケージが呼ぶ `init`) | 8 行 | implicit_no_edge → implicit_edge |
| dart | (a) 注釈付きのメソッド(`@override`)の宣言の行 | 3 行 | silent_miss 2 + uncertain 1 → edge(`extra` 3 本も合って消えた) |
| dart | (c) mixin の中の `super.who()`(G9): 適用の順で決まる呼び先に辺ができた | 12 行 | silent_miss → edge。`extra` は 15 本から 16 本になった(下の (c) の `extra`) |
| dart | (c) パターンを宣言する古典的な `for`(`for (var (i, j) = (0, 3); ...)`)の中の呼び出し(G9): `ForPartsWithPattern` が `unsupported` に落ちていたのを、パターンを束縛して本体・条件・更新を lower するようにした | 1 行 | silent_miss → edge(forelement--for-pattern 9:9 → `m2`) |
| dart | (b) プローブの無いコンストラクタ | 40 行 | extra → extra_unprobed |

(a) の根拠は、`calls.tsv` の前後の差分が、この表の行だけであること(ほかの行の class は動かない。Dart の `Mid` の `extra` は callee の行番号の表記だけが変わった)。

## v0.5.0: `derived: static` の行(G12)

- 測った rivus: main の b39ba163 に、この PR の benchcmp の変更だけを足したもの。rivus-bench: v0.5.0(`df1134f7`)。フラグ: `gmake bench-calls`(`rivusFlags` の `-numeric-taint` などが付く。既定のフラグでは測っていない)。

v0.5.0 は、Dart の正解に、本体の無いコンストラクタへの呼び出しの行を 116 行足した(`"derived": "static"`。実行で見た行ではなく、源から読んだ行)。benchcmp はこの行を、実行で取った行と分けて数える(`static_edge` 76、`static_uncertain` 23、`static_silent_miss` 17。計 116)。実行で取った行の数(上の表の左から 7 つ目までと「暗黙」の 2 欄)は v0.4.0 と同じで、`calls-baseline.json` は動かない。Go に静的な行は無い。

`extra_unprobed` は 40 から 0 になった。v0.4.0 の 40 本は、v0.5.0 では静的な行に合う(`static_edge` 76 の一部)ので、`extra_unprobed` に残る辺は無い。合わせるには、静的な行に限って比べ方を 2 つ広げた(`scripts/benchcmp/README.md`): (1) コンパイラが作るコンストラクタは、rivus が呼び先を `1:1` に置き、行はクラスの宣言(`3:7`)に置く。名前が同じなら合う。(2) クラスの暗黙のコンストラクタが親のコンストラクタを呼ぶ行(`kind: super-ctor`)は、rivus が呼ぶ位置を `1:1` に置く(`extension*` の `Sub extends Box` の 4 本。呼び先は比べる)。

`static_uncertain` 23 行: rivus は辺を持たないが、その位置に `analysis:unmodeled_library_call` がある(`classtypealias`、`mixindeclaration`、`mixinonclause`、`withclause`、`objectpattern`、`typeliteral` などの `AB()`、`BA()`、`MA()`、`A()` の呼び出し)。

`static_silent_miss` 17 行: すべて `implicit: true`、`kind: super-ctor` の行(クラスが持たないコンストラクタが、親クラスのコンストラクタを呼ぶ。`class Mid extends Base {...}`、`class AB extends Base with A, B {}`、`class B extends A {}` など。Base 12、Mid 4、A 1)。rivus はその位置に辺も uncertainty も出さない。同じ形の `Sub extends Box`(`extension*` の 4 フィクスチャ)には辺があるので、全部の形で出ないのではない。出ないのは `withclause`、`classtypealias`、`mixindeclaration`、`mixinonclause`、`typeliteral` のフィクスチャ。原因は見ていない(このタスクは rivus の解析を直さない)。暗黙の行なので、これまでの決まり(暗黙の呼び出しの抜けは `silent_miss` に混ぜない)に沿って、`silent_miss` ではなく静的の欄に数えている。

実行が届かないコードの呼び出しの行もありうる(rivus-bench の DESIGN.md §3)ので、「静的」の数は「ran した呼び出し」の数ではない。基準は、いまは静的の欄を守らない。守るなら `static_edge` と `static_silent_miss` を `calls-baseline.json` に足す(PR の `-base` の検査が、基準に無い欄を 0 と読むので、足す PR は警告扱いにしないと落ちる)。それは別の PR にした。

## (b) 正解の側の抜け: `extra_unprobed` 40 行(Dart)

rivus-bench は、本体のあるフィクスチャの関数にだけプローブ(`p('fixture.dart:L:C name')`)を入れ、プローブのある関数への呼び出しだけを正解に記録する。本体の無い、名前の無い(`<Type>.new`)コンストラクタは、プローブが無いので、呼ばれても正解に行が出ない。次の形がそうである。

- 宣言の無い既定のコンストラクタ(`class Box {}` の `Box()`。rivus は宣言の位置を `1:1` にする)。
- 本体の無い宣言のコンストラクタ(`Box();`、`Tag(this.n);`、`const Cst(this.n);`)。
- 初期化子リストだけで本体の無いコンストラクタ(`const K(this.a) : b = 2;`)。
- `extension type Meters(int n)` の表現のコンストラクタ。

呼び先の型ごとの数: Box 26、Sub 4、Counter 2、Cst 2、K 2、Tag 2、A 1、Meters 1(計 40)。

v0.3.0 からは、rivus-bench が本体の無いコンストラクタの一覧(`truth/dart/_bodiless_ctors.json`。範囲は rivus-bench の DESIGN.md §3)を持つので、それで決める(`CallResult.unprobed`、`dartBodiless`)。それまでは、フィクスチャのソースの行にプローブのラベルが無いことと、rivus の callee の id が `<Type>.new` であることからの推測だった。一覧に切り替える前と後で、`calls.tsv` は 722 行とも同じ(`extra_unprobed` 40、`extra` 21(Dart)。動いた行は 0)。一覧は名前のあるコンストラクタ(`Box.named();`)も持つが、いまのフィクスチャでは、辺の出る名前のあるものは無い。名前のあるコンストラクタ、本体のあるコンストラクタ、メソッドは、一覧に無いので (b) にならない。

**rivus-bench に返したこと(v0.3.0 で一覧が入った。下は返したときの文)**: 本体の無いコンストラクタ(既定のもの、`C();`、`C(this.x);`、初期化子リストだけのもの、`extension type` の表現のコンストラクタ)への呼び出しは、正解に入らない。コンストラクタ呼び出しを正解に入れるなら、これらにも行を出す(プローブか、宣言の位置を持つ記録)。入れないなら、「コンストラクタの呼び出しは、本体を持つものだけを記録する」とドキュメントに書く。いまは、計測の側が上のルールで分けている。

## (c) 残りの抜け・余計な辺(G9 のあと。`silent_miss` は 0、残りは G10 で直すもの)

明示の呼び出しの `silent_miss` は、Go も Dart も 0(Go の `errors.Unwrap` の結果の `u.Error()` は #866 で `uncertain` になり、Dart の mixin の `super.who()` は #865、パターンの `for` は #867 で `edge` になった)。暗黙の呼び出しで辺の無い行(Go 30、Dart 22)は、G12 で「呼ぶ位置に uncertainty がある」`implicit_uncertain`(Go 4、Dart 9)と、「辺も uncertainty も無い」`implicit_no_edge`(Go 26、Dart 13)に分けた(分類の付け替えだけで、`edge`、`implicit_edge`、明示の行は動かない)。G12 の終わりの条件は後者が 0 になること。Go の `implicit_no_edge` 26 行の内訳は 4 + 11 + 3 + 7 + 1、Dart の 13 行は 1 + 4 + 2 + 2 + 4(同じ内容を `scripts/benchcmp/README.md` の「G9 のあとの main の呼び出しの数字」にも書く)。

**G12 のあと(Go)**: 下の Go の表のうち、`implicit_no_edge` と `implicit_uncertain` の行(fmt、errors、sort、slices、strings、range-over-func の標準ライブラリのイテレータ。計 30 行)は、全部 `implicit_edge` になった(`implicit_no_edge` 0、`implicit_uncertain` 0、`implicit_edge` 89、`edge` 172、`extra` 3)。表に書いた原因は、G12 の直しの前のもの。直しは `internal/frontend/goir/stdcalls.go`(標準ライブラリの関数の表と、引数の型・関数値の読み取り)と、`rivus graph calls` の `implicit` の辺・`implicit_callee_unknown` の印。

### Go

| 数 | class | 内訳 | 原因 |
| ---: | --- | --- | --- |
| 4 | implicit_no_edge | errors-as 2、errors-is 2 | `errors.As` / `errors.Is` / `errors.Unwrap` が呼ぶ `Unwrap` / `Is` / `As` のメソッド(標準ライブラリの中の呼び出し)の辺が無い |
| 11 | implicit_no_edge | fmt-error 5、fmt-format 2、fmt-gostring 1、fmt-string 3 | `fmt` が呼ぶ `Error` / `String` / `Format` / `GoString`(標準ライブラリの中の呼び出し)の辺が無い。fmt-error 28〜31 行の `Errorf("%w")` を含む |
| 3 | implicit_no_edge | sort-sort(`sort.Sort` が呼ぶ `Len`、`Less`、`Swap`。uncertainty の付かない 3 行) | 同上 |
| 4 | implicit_uncertain | errors-unwrap 1(28:7)、sort-sort 3(36:2、`Len`、`Less`、`Swap`) | 同上。呼ぶ位置に `unmodeled_library_call` の uncertainty が付く |
| 7 | implicit_no_edge | slices-indexfunc 1、slices-sortfunc 2、sort-search 1、sort-slice 2、strings-map 1 | 標準ライブラリが呼ぶコールバック(関数リテラル)の辺が無い |
| 1 | implicit_no_edge | rangestmt--func-std | 標準ライブラリのイテレータ(`slices.Values`)が呼ぶ range-over-func の本体の辺が無い |
| 2 | uncertain | chantype 26:3 → `first`、`second`(`unresolved_callee`。呼び出しの記録の `no_candidates` も同じ位置に出る) | チャネルを通った関数値の呼び先が解決できない |
| 1 | uncertain | fmt-error 33:7 → `E.Error`(`u := errors.Unwrap(w); u.Error()`、`no_candidates`) | 標準ライブラリの関数が返したインターフェースの値の呼び出し。呼び先の型が分からず候補が 0 で、辺は張れない。呼ぶ位置に、呼び出しの記録(`rivus graph calls`)が `unresolved: no_candidates` を出す(`detail` は `graph:no_candidates`)。分析の uncertainty は、値が流れた関数にしか出ない(この関数には値が流れない)ので、計測は呼び出しの記録のこの印も uncertainty に数える(G9 の直し)。値が流れる場合(`testdata/go-unwrap`)も、分析は呼ぶ位置に uncertainty を出さない(G10 のタスクで直す) |
| 1 | extra | arraytype 27:2 → `first`(value) | 配列の要素の関数値を区別せず、`g[0]()` に `first` も候補にする |
| 2 | extra | rangestmt--func-iterator 22:7 → 44:2、55:2(value) | `yield` の呼び先の候補に、フィクスチャのほかの関数リテラル(別の変種のもの)も出す。(a) を直したあとに、イテレータが動いたと見られて数えられるようになった |

### Dart

| 数 | class | 内訳 | 原因 |
| ---: | --- | --- | --- |
| 16 | extra | classtypealias 4、mixindeclaration 4、mixinonclause 4、withclause 4(interface) | 呼び出しの位置の `x.who()` / `x.pass(2)`(`x` の型は `Base`)の候補に、実際には呼ばれなかった `Base.who`、`Mid.who`、`Base.pass` が出る。`Base` は具象クラスなので、クラス階層の解析(CHA)では候補から外せない(どのクラスが実際に作られるかは見ていない)。`ma.who()`(`MA = Mid with A`)の `B.who` は、解決したメソッドの宣言元(mixin `A`)を受け手の型にして候補を作るため。どちらも `super` の解決とは別の原因で、G9 の `super` の解決(silent_miss 12 行)では減らない。`classtypealias` が 3 本から 4 本になったのは、`class AB = Base with A, B;` を (これまで見ていなかった)クラスとして数えるようになり、`x.who()` の候補が ほかの 3 つの変種と同じ 4 つ(`A.who`、`B.who`、`Base.who`、`Mid.who`)になったため。 |
| 2 | extra | functiontypealias、generictypealias 27:12 → `name`(value) | 関数型の値の呼び出しの候補に、実際には呼ばれなかった関数を出す |
| 3 | extra | fielddeclaration 14:20 → `init`、switchexpression--guard 17:13 → `arm`、propertyaccess--null-aware 80:23 → `Box.m` | 正解の観測で実行しなかった分岐の呼び出し(`static` フィールドの遅延初期化、取らなかった `switch` の腕、`null` で飛ばした `?.`)。rivus の辺は誤りとは限らない(正解は 1 回の実行の観測) |
| 13 | implicit_no_edge | `sync*` の本体 1、トップレベル変数・フィールドの初期化(`init`)4、パターンの `==` / `<` 2、リダイレクトのコンストラクタ(`Dot._`、`Dot.named`)2、補間と `toString` 4(`Tag.toString` 3、`Box.toString` 1) | 暗黙の呼び出し(ジェネレータの反復、遅延初期化、パターンの演算子、補間の `toString`)の辺も uncertainty も無い |
| 9 | implicit_uncertain | `async*` の本体 1、`yield*` 3、コンストラクタの参照 1、`Box.call` 2、`forEach` などのコールバック 1、関数の参照 1 | 辺は無いが、呼ぶ位置に uncertainty がある(`graph:no_candidates`、`Box.call` の 2 行は `analysis:unresolved_callee` も) |

この表から外した行: `uncertain` の 2 行(declaredidentifier 18:6、functionexpression 29:6 → func-lit、`unresolved_callee`)。#852 で `edge` になった(`analyze -graph` の辺。構造だけの `index` は解けなかったが、解析は関数の値のセルから呼び先を見つける)。今は G9 の対象ではない。数は上の表(Dart `uncertain` 0、G9 のあとの `edge` 303)と `scripts/benchcmp/README.md` の 「G9 のあとの main の呼び出しの数字」の節(main の CI。呼び出しのラチェットが `calls-baseline.json` と一致)と合っている。

## 確かめ方

- `gmake bench-calls` で `bench-out/calls.tsv` を作り、`edge` / `implicit_edge` 以外の全部の行(Go 31 + 暗黙 30、Dart 暗黙 22 を含む)を見た。Dart の extractor は、PATH にあるものが古い(IR の schema が違う)ので、この rivus のソースから `dart compile exe` で作り直して使った。
- (a) か: 行ごとに、`rivus graph calls` の辺を見て、同じ callee への辺が別の位置にあるかを調べた(`defer` 文の位置、range の `for` と `range` の位置、位置の無い辺、`@override` の行)。
- (b) か: 辺の callee の id が `<Type>.new` で、宣言の行にプローブのラベルが無いか。
- 「直し」の前後の `calls.tsv` を比べて、動いた行が上の表の行だけであることを確かめた。
