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

(G17 のあとの数と、残りの `extra` の分け方は、節「G17 のあと: 残りの `extra` 15 行」。Go の組み合わせの `extra` 918 行は、節「Go の組み合わせの `extra` 918 行(G17)」。main の CI で照合した G17 の終わりは、節「G17 のあとの main の呼び出しの数字(G17 の終わりの条件の確認)」。)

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

`static_silent_miss` 17 行(G12(Dart)で 0 になった。下の「G12(Dart)で直したもの」): すべて `implicit: true`、`kind: super-ctor` の行(クラスが持たないコンストラクタが、親クラスのコンストラクタを呼ぶ。`class Mid extends Base {...}`、`class AB extends Base with A, B {}`、`class B extends A {}` など。Base 12、Mid 4、A 1)だった。rivus はその位置に辺も uncertainty も出さなかった。同じ形の `Sub extends Box`(`extension*` の 4 フィクスチャ)には辺があったので、全部の形で出ないのではなく、`withclause`、`classtypealias`、`mixindeclaration`、`mixinonclause`、`typeliteral` のフィクスチャで出なかった。原因は、中身の無いコンストラクタ(フィールドの初期化も本体も無い)を IR に関数として出さないこと(下に書く)。暗黙の行なので、これまでの決まり(暗黙の呼び出しの抜けは `silent_miss` に混ぜない)に沿って、`silent_miss` ではなく静的の欄に数えている。

実行が届かないコードの呼び出しの行もありうる(rivus-bench の DESIGN.md §3)ので、「静的」の数は「ran した呼び出し」の数ではない。基準は、静的の欄のうち `static_edge`(減ったら落とす)と `static_silent_miss`(増えたら落とす)を守る(`calls-baseline.json`。Dart は `static_edge` 109、`static_silent_miss` 0。Go は静的な行が無いので 0 と 0)。`static_uncertain` は読むだけ。`implicit_no_edge` も守られている(Go も Dart も 0)。PR の `-base` の検査は、base の基準にこの 2 欄が無いとき(欄を足す PR 自身)はこの 2 欄を比べない。base に欄がある後は、欄を消すと 0 と読んで落ちる。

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

**G17 のあと(Go)**: 下の Go の表の `extra` 3 行(arraytype 1、rangestmt--func-iterator 2)は、全部消えた(`extra` 3 → 0。`edge` 172、`implicit_edge` 89、`uncertain` 3 と、ほかの行の class は動かない)。表に書いた原因は、G17 の直しの前のもの。候補はどちらも Go の抽出器の呼び出しグラフ(VTA)が作っていた。

- `yield`(22:7)の 44:2、78:2: VTA は、引数を、与えられた呼び出しグラフの辺に沿って仮引数に流す。最初のグラフ(CHA)は、関数値の呼び出し(`for v := range flowSeqflow_iterator_yield(x)` の、返された関数の呼び出し)を、同じシグネチャ `func(func(int) bool)` の関数の全部(`numbers` も)につなぐので、`numbers` の `yield` に、ほかの変種の range の本体が入っていた。VTA を 2 回、2 回目は 1 回目の結果を最初のグラフにして走らせる(`internal/callgraph/callgraph.go`)。VTA は与えたグラフが健全なら健全なので、2 回目も健全。
- `g[0]()`(27:2)の `first`: VTA は、配列の要素の全部を 1 つのノードにする。呼ぶ値が定数のインデックスの要素(`index_load` の `Index`)で、配列がその関数の変数(アドレスが load、store、`index_load`、`index_store` 以外に行かない)のときは、読む位置から後ろ向きに、各経路で一番近い、その要素か配列全体への書き込みを探し、書かれた関数に候補を絞る(`internal/valuecalls/elemstore.go`)。動的なインデックスへの書き込み、アドレスが呼び出しなどに渡る、書かれた値が関数そのものでない(引数、呼び出しの結果)ときは、VTA の候補をそのまま残す。`fs[i]()`(26:2)は動的なインデックスなので、`first`、`second` のまま。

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
| 1 | extra | arraytype 27:2 → `first`(value) | 配列の要素の関数値を区別せず、`g[0]()` に `first` も候補にする(G17 で直した。上の「G17 のあと」) |
| 2 | extra | rangestmt--func-iterator 22:7 → 44:2、55:2(value) | `yield` の呼び先の候補に、フィクスチャのほかの関数リテラル(別の変種のもの)も出す。(a) を直したあとに、イテレータが動いたと見られて数えられるようになった(G17 で直した。上の「G17 のあと」。直す前の rivus-bench の版では 44:2、78:2) |

### Dart

| 数 | class | 内訳 | 原因 |
| ---: | --- | --- | --- |
| 16 | extra | classtypealias 4、mixindeclaration 4、mixinonclause 4、withclause 4(interface) | 呼び出しの位置の `x.who()` / `x.pass(2)`(`x` の型は `Base`)の候補に、実際には呼ばれなかった `Base.who`、`Mid.who`、`Base.pass` が出る。`Base` は具象クラスなので、クラス階層の解析(CHA)では候補から外せない(どのクラスが実際に作られるかは見ていない)。`ma.who()`(`MA = Mid with A`)の `B.who` は、解決したメソッドの宣言元(mixin `A`)を受け手の型にして候補を作るため。どちらも `super` の解決とは別の原因で、G9 の `super` の解決(silent_miss 12 行)では減らない。`classtypealias` が 3 本から 4 本になったのは、`class AB = Base with A, B;` を (これまで見ていなかった)クラスとして数えるようになり、`x.who()` の候補が ほかの 3 つの変種と同じ 4 つ(`A.who`、`B.who`、`Base.who`、`Mid.who`)になったため。 |
| 2 | extra | functiontypealias、generictypealias 27:12 → `name`(value) | 関数型の値の呼び出しの候補に、実際には呼ばれなかった関数を出す |
| 3 | extra | fielddeclaration 14:20 → `init`、switchexpression--guard 17:13 → `arm`、propertyaccess--null-aware 80:23 → `Box.m` | (下の「Dart の `extra` 23 行を 1 行ずつ確かめた」で読み直した: `fielddeclaration` は位置の約束の違い、`switchexpression--guard` は着けない腕、`propertyaccess--null-aware` はいつも `null` のフィールド。「観測が走らなかった分岐」ではない) |
| 8 | implicit_edge | リダイレクトのコンストラクタ(`Dot._`、`Dot.named`)2、補間の `toString` 4(`Tag.toString` 3、`Box.toString` 1)、パターンの `==` / `<` 2 | G12(Dart)で辺にした(下の「G12(Dart)で直したもの」)。`implicit_no_edge` 13 のうちの 8 |
| 5 | implicit_uncertain | `sync*` の本体 1、トップレベル変数・フィールドの初期化(`init`)4 | G12(Dart)で、呼ぶ位置に呼び先の無い呼び出しを出した(`graph:no_candidates`)。`implicit_no_edge` 13 のうちの 5 |
| 9 | implicit_uncertain | `async*` の本体 1、`yield*` 3、コンストラクタの参照 1、`Box.call` 2、`forEach` などのコールバック 1、関数の参照 1 | 辺は無いが、呼ぶ位置に uncertainty がある(`graph:no_candidates`、`Box.call` の 2 行は `analysis:unresolved_callee` も)。G12(Dart)では触っていない |

この表から外した行: `uncertain` の 2 行(declaredidentifier 18:6、functionexpression 29:6 → func-lit、`unresolved_callee`)。#852 で `edge` になった(`analyze -graph` の辺。構造だけの `index` は解けなかったが、解析は関数の値のセルから呼び先を見つける)。今は G9 の対象ではない。数は上の表(Dart `uncertain` 0、G9 のあとの `edge` 303)と `scripts/benchcmp/README.md` の「G9 のあとの main の呼び出しの数字」の節(main の CI。呼び出しのラチェットが `calls-baseline.json` と一致)と合っている。

## G12(Dart)で直したもの(暗黙の呼び出し)

- 測った rivus: main の 05ed900d に、この変更を足したもの。rivus-bench: v0.5.0(`df1134f7`)。フラグ: `gmake bench-calls`(`rivusFlags` の `-numeric-taint` などが付く)。呼び出しの記録(`rivus graph calls`)と、辺・`unresolved` の印は `-numeric-taint` に依らないので、フラグを付けない `rivus analyze -graph` でも同じ辺と印が出ることを、フィクスチャで確かめた。

Dart の行の数(前 → 後): `implicit_no_edge` 13 → 0、`implicit_edge` 69 → 77、`implicit_uncertain` 9 → 14、`static_edge` 76 → 109、`static_uncertain` 23 → 7、`static_silent_miss` 17 → 0。`edge` 303、`silent_miss` 0 は動かない。`extra` は 21 → 22(下)。Go の数は動かない。

| 直したもの | 行 | 前 → 後 | 直し方(`extractor/dart/lib/`) |
| --- | ---: | --- | --- |
| クラスが持たないコンストラクタ(`class Mid extends Base {}`、`class AB extends Base with A, B {}`、`class C = Base with M;`)が、親のコンストラクタを呼ぶ | 17 + 16 | `static_silent_miss` 17 → `static_edge`。`AB()` などの呼び出しの行 16 も `static_uncertain` → `static_edge` | 親のコンストラクタが、読んだコードのクラスのものなら、中身が無くても両方を IR に出す(`Program.implicitSuperCtors`)。呼ぶ位置は 1:1(これまでの `Sub extends Box` と同じ)。`with` の中間にできる名前のないクラス(`Base&A`)は飛ばして、書かれた親を呼ぶ。`class C = B with M;`(`ClassTypeAlias`)も同じ |
| リダイレクトのファクトリ(`factory Dot(int n) = Dot._;`)の呼び出し | 2 | `implicit_no_edge` → `implicit_edge` | 呼び出しを、リダイレクト先(連鎖はたどる)のコンストラクタへの呼び出しにした。引数は、ファクトリ自身が先へ渡すのと同じ写し方(数が同じなら位置、違えば名前) |
| 補間の `toString`(`'$t'`) | 4 | `implicit_no_edge` → `implicit_edge` | 文字列の位置に、`toString` の呼び出しを出す(戻り値は使わない。値はこれまでどおり文字列に流れる)。型が SDK のもの(`Object`、`int`、コレクション)は出さない(`Object` では、プログラムのすべての `toString` が候補になる) |
| パターンの `==`(定数パターン)と `<`(関係パターン) | 2 | `implicit_no_edge` → `implicit_edge` | コードが定義した演算子なら、`binop` でなく呼び出しにした。定数パターンは `定数 == 値` の向き。型が SDK のものは今までどおり `binop` |
| トップレベル変数・`static` フィールド・`late` フィールドの初期化(`int g = init();`)を、最初の読みが走らせる | 4 | `implicit_no_edge` → `implicit_uncertain` | 初期化子が呼び出しを持つ変数の読みの位置に、呼び先を持たない呼び出し(`g$init`、受け手は nil)を出す。`rivus graph calls` が `unresolved: no_candidates` と言う。辺にしないのは、正解の呼び先は `init` で、読みから `init` への辺は、`g$init` を通る辺とは別だから |
| `for (x in it)`(`it` の型が `Iterable`)で、`it` が `sync*` の関数が作ったものでありうる | 1 | `implicit_no_edge` → `implicit_uncertain` | `it` の位置に、`Iterable.iterator` を呼ぶ、呼び先を持たない呼び出し(受け手は nil)を出す。nil にするのは、値の流れの行が `match` から `match_caveat` に動くのを避けるため(`it` を渡すと、`sync*` の `yield` を通る 4 行が動いた) |

増えた `extra` 1 行: `constantpattern` の `fixture.dart:37:10` → `Num.==`(2 つ目の `case const Num(5):`)。(読み直して訂正: 正解の走りの全部で `Num.==` は 1 回だけで、同じ定数の 2 つ目の `case` では呼ばれない。観測が走らなかったのではなく、rivus の余計な辺。下の節)

残った `static_uncertain` 7 行(`classdeclaration`、`emptyclassbody`、`objectpattern`、`patternfield`、`patternfieldname`、`typeliteral` 2)は、親を持たないクラスのコンストラクタ(`A()`、`H()`、`Gen<int>()`)への呼び出しで、`analysis:unmodeled_library_call` の位置にあるだけ。この PR の対象外(原因は見ていない)。

値の流れ(`gmake bench-flow`、`-numeric-taint` 付き)の Dart の数は、前後で同じ(`match` 518、`match_caveat` 68、`silent_miss` 0、`false_positive` 0)。行ごとの分類も、前後で 1 行も動かない。既定のフラグ(`BENCH_FLOW_FLAGS=default`)の Dart も `baseline-default.json` と同じ。

## 確かめ方

- `gmake bench-calls` で `bench-out/calls.tsv` を作り、`edge` / `implicit_edge` 以外の全部の行(Go 31 + 暗黙 30、Dart 暗黙 22 を含む)を見た。Dart の extractor は、PATH にあるものが古い(IR の schema が違う)ので、この rivus のソースから `dart compile exe` で作り直して使った。
- (a) か: 行ごとに、`rivus graph calls` の辺を見て、同じ callee への辺が別の位置にあるかを調べた(`defer` 文の位置、range の `for` と `range` の位置、位置の無い辺、`@override` の行)。
- (b) か: 辺の callee の id が `<Type>.new` で、宣言の行にプローブのラベルが無いか。
- 「直し」の前後の `calls.tsv` を比べて、動いた行が上の表の行だけであることを確かめた。

## Dart の `extra` 23 行を 1 行ずつ確かめた(#896 と #918 で 21 → 23 に増えた分)

- 測った rivus: main の 0c4b3da1(作業ツリーは clean)。rivus-bench: v0.5.0(`df1134f7`)。フラグ: `gmake bench-calls`(`BENCH_LANGS=dart`。`rivusFlags` の `-numeric-taint` などが付く。既定のフラグでは測っていない)。
- extractor は、この rivus のソースから `dart compile exe` で作り直したもの(`RIVUS_DART_EXTRACTOR`)。PATH にある `rivus-dart` は古く、それを使うと数が合わない(`暗黙: edge なし` が 13、`extra` が 22 になる)。`calls.sh` は今は PATH の `rivus-dart` を使わず、この rivus のソースから作った extractor(`scripts/bench/dart-extractor.sh`)で測る。
- 数: `calls-baseline.json` と照らした数は、`edge` 303、`implicit_edge` 79、`implicit_no_edge` 0、`silent_miss` 0 で、基準と同じ。基準に無い数は、`extra` 23、`extra_unprobed` 0、暗黙の uncertain 12(基準は照らさず、この節で行ごとに確かめた)。
- 確かめ方: 行ごとに fixture のソース(`fixtures/dart/<fixture>/fixture.dart`)と正解(`truth/dart/<fixture>.calls.jsonl`、`.cfg.jsonl`)を読んだ。rivus-bench の駆動は、`d()` の答えの並びを全部たどる(DESIGN.md §2.1)ので、「観測が走らなかった」のは分岐に行く並びが無いときではなく、その並びで呼ばれないときである。**前の節で「正解の観測で実行しなかった分岐」と書いた 3 行(`switchexpression--guard`、`propertyaccess--null-aware`、`constantpattern`)は、読み直すと原因が違った**(下)。

### 増えた 2 行

| 行 | 増えた PR | fixture のソース | 正解 | 分類 |
| --- | --- | --- | --- | --- |
| `constantpattern` 37:10 → `Num.==` | #896(G12 の `==` / `<` の辺) | `switch (v) { case const Num(5) when d(): ...; case const Num(5): ...; }`。1 つ目と 2 つ目が同じ定数パターン | `Num.==` を呼ぶ行は 35:16 だけ。`.cfg` の 3 つの走り(guard が真、guard が偽、`v` が six)のどれも、`Num.==` の印 8 は 1 回だけ | **rivus の余計な辺**(呼ばれない) |
| `constructorreference` 39:11 → `Box`(7:3) | #918(モデルの `calls` の行から作ったコールバックの辺) | `[5].map(Box.new).toList()`(39 行の `.map(Box.new)`、40 行の `.toList()`) | 呼びは起きる。ただし正解の行は、`map` を呼ぶ 39:11 ではなく、集めて回す `toList` の 40:8(`implicit: true`、`kind: std-callback`、`via_entry: Iterable.toList`)。rivus は 40:8 を `implicit_uncertain` にしている | **実際に呼ばれる。位置の約束の違い**(正解の側の抜けでも、純粋な余計な辺でもない) |

**`constantpattern` 37:10**: 同じ定数 `const Num(5)` を同じ値に 2 度比べる 2 つの `case` で、Dart のコンパイラは 2 つ目の `==` を呼ばない(1 つ目の結果を使い回す)。正解の走り 3 つのどれでも `Num.==` は 1 回(`guard` が偽で 2 つ目の `case` に落ちる走り `[true,false]` でも 1 回)。だから観測が走らなかったのではなく、本当に呼ばれない。rivus は `case` ごとに `==` の辺を出す。直し方の案: 同じ switch の中で、同じ値に対する、ソースの上で同じ定数式(`const Num(5)` が文字どおり同じ)のパターンは、2 つ目以降に `==` の辺を出さない(1 つ目の辺で足りる)。コンパイラの使い回しはドキュメント化された決まりではない(実装の振る舞い)ので、「辺を出さない」は精度を上げる代わりに、保守的でなくなる。出し続けて受け入れる選択も取れる。価値は小さい(`==` のオーバーライドが switch のなかで 2 度書かれる形だけ)。

**`constructorreference` 39:11**: `map` は遅延で、`Box.new` は `toList` が回すときに呼ばれる。rivus の辺は、`map` の呼び出しの位置に「引数の関数値が呼ばれる」辺を置く(`internal/graphdb/dartcalls.go`。モデルの `Iterable.map` の `calls` の行の `fn` は引数 0)。正解は、実際に回した側(`toList`)の位置に置く。呼びは本当に起きるので、正解の側の抜けではない。rivus-bench に返すものは無い(行は有り、位置の約束が違うだけ)。直し方の案は 2 つ: (1) `benchcmp` で、`implicit` の `std-callback` の行(`via_entry` が遅延のイテレータを回す側)の呼び先と同じ辺が、その `site` と同じ文の中にあれば `extra` に数えない。計測だけを変える。(2) rivus の側で、遅延のイテレータ(`map` / `where` / `expand` の結果)の辺を、回す側(`toList` / `forEach` / `for-in`)の位置に動かす。`map` の結果が変数に入って別の文で回されると、位置が追えなくなる(辺がなくなる)ので、勧めない。(1) を勧める。同じ形で `implicit_uncertain` になっている 40:8 は、(1) をやると、辺で埋まるかどうかを別に決める(辺の位置を `toList` に置かないと `edge` にならない)。

### 前からある 21 行

前の節の表(G9 のあとのもの)の行と同じで、行は 1 つも動いていない。ここでは、同じ分け方で 1 行ずつ読み直した結果だけを書く。「正解の側の抜け」と読める行は無かった(rivus-bench に返すものは、下の最後の節)。

| 数 | fixture(行) | 分類 | 理由 |
| ---: | --- | --- | --- |
| 8 | `classtypealias`(62:18 の `x.who()` → `Mid.who`、`Base.who`)、`mixindeclaration`(78:18)、`mixinonclause`(64:18)、`withclause`(64:18)。(1 fixture に 2 行、4 fixture で 8 行) | **rivus の余計な辺**(呼ばれない) | `x` は `AB()` か `BA()`(`Base` の宣言の型)。`Base` と `Mid` は、`AB` などの親としてだけ使われて、`Base()` / `Mid()` で作られることは無い。だから `x.who()` が `Base.who` / `Mid.who` を呼ぶことは無い。rivus は、`Base` のサブタイプの全部(CHA)から候補を作るので出る。|
| 4 | 同じ 4 fixture の `ma.who()`(`classtypealias` 64:19、`mixindeclaration` 80:19、`mixinonclause` 66:19、`withclause` 66:19)→ `B.who` | **rivus の余計な辺** | `ma` の型は `MA = Mid with A`。呼ばれるのは `A.who`(そこから `super.who()` で `Mid.who`)で、`B.who` は連鎖に無い。rivus は、解決したメソッドの宣言元(mixin `A`)を受け手の型にして候補を作る。`A` を適用するクラスには `AB` があり、`AB.who` は `B.who` に解決されるので、`B.who` が入る |
| 4 | 同じ 4 fixture の `x.pass(2)`(`classtypealias` 65:19、`mixindeclaration` 81:19、`mixinonclause` 67:19、`withclause` 67:19)→ `Base.pass` | **rivus の余計な辺** | 作られるのは `AB`、`BA`、`MA` で、どれも `pass` は mixin `A` のものに解決される(`B` は `pass` を持たない)。`Base.pass` は呼ばれない。1 つ目と同じ理由(CHA) |
| 1 | `fielddeclaration` 14:20 → `init`(`late int l = init();`) | **実際に呼ばれる。位置の約束の違い** | 正解は、`late` の初期化子の呼びを、読み(22:17)の位置に `lazy-init` として持つ(`stmt` は宣言 14:3)。Dart の VM は、`late` の accessor の枠に位置が無い(DESIGN.md §2.3)ので、宣言の位置 14:20 の行は取れない。rivus は宣言の位置に辺を出し、読みの位置 22:17 は `implicit_uncertain`(`graph:no_candidates`)にする。呼びは起きている。正解の側の抜けでも、純粋な余計な辺でもない。同じ形の `static int s = init();`(13:20)には、rivus の辺が無い(`late` の分だけ辺があり、`static` には無い。理由は見ていない) |
| 1 | `switchexpression--guard` 17:13 → `arm`(`_ => arm(4)`) | **rivus の余計な辺**(到達できない) | `v` は 7 か 2 で、どちらも `> 1` に合うので、`_` の腕には着かない(`> 1 when d()` が偽でも次の `> 1` が受ける)。前の節の「取らなかった `switch` の腕」ではなく、そもそも着けない腕。値の範囲を見ないと除けない |
| 1 | `propertyaccess--null-aware` 80:23 → `Box.m`(`b?.next?.m(a)`) | **rivus の余計な辺**(呼ばれない) | `Box.next` は fixture のどこにも代入されず、いつも `null` なので、`?.m` は走らない。前の節の「`null` で飛ばした `?.`」は、`d()` で `null` になるのではなく、フィールドがいつも `null`。フィールドの値を見ないと除けない(辺として間違ってはいない: `next` に `Box` が入る別の使い方では呼ばれる) |
| 2 | `functiontypealias`、`generictypealias` 27:12 → `name`(`final Op f = o; f(1)`) | **rivus の余計な辺** | `Op` は `int Function(int)`、`name` は `String Function(String)`。`f` の型が `Op` なので、`name` が `f` に入ることは無い(`final Op f = o` は、型を確かめる下向きの変換)。`o is Op` の分岐を見なくても、`f` の宣言の型だけで外せる |

数の合計: 8 + 4 + 4 + 1 + 1 + 1 + 2 = 21(CHA の 3 行は 4 fixture ずつなので 16 行、ほかに 5 行)。

### 分類のまとめ(23 行)

| 分類 | 行 |
| --- | ---: |
| 正解の側の抜け(実際に呼ばれるのに、正解に行が無い) | 0 |
| 実際に呼ばれる。位置の約束の違い(正解は別の位置に行を持つ) | 2(`constructorreference` 39:11、`fielddeclaration` 14:20) |
| rivus の余計な辺(呼ばれない) | 21(CHA 16、型で外せる 2、定数パターンの使い回し 1、到達できない腕 1、フィールドがいつも `null` 1) |

### 直せる rivus の余計な辺の案(直すのは別のタスク)

1. **CHA の 16 行(最大)**: (a) `ma.who()` のように、受け手の静的な型(`MA`)で呼び先を引く。宣言元の mixin(`A`)を受け手の型にしない(4 行)。(b) 作られるクラス(`X()` のような生成式がある、または工場のコンストラクタが返す型)だけを候補にする(RTA)。`Base` と `Mid` は、親としてしか現れないので外れ、`x.who()` の 8 行と `x.pass(2)` の 4 行のうち、`Base.who`、`Mid.who`、`Base.pass` が消える。ただし、RTA は「読んでいないコードが作るクラス」を落とす(`closed-world-dart.md` と同じ前提。根のパッケージだけが対象で、読んでいない依存や公開ライブラリのサブクラスは見えない)ので、保守的でなくなる。(a) は安全(精度が上がるだけ)。(b) は `closed-world-dart.md` の方針に合わせて決める。
2. **関数型の型で外す(2 行)**: コールバック・関数値の呼び(`f(1)`)の候補は、宣言の型(`Op`)と、候補の関数の型の合うものに絞る(`String Function(String)` は `int Function(int)` に入らない)。型が分からない関数(型を省略した関数リテラルなど)は残す。IR に関数の型があるかは見ていない。
3. **定数パターンの使い回し(1 行)**: 上の `constantpattern` の案。
4. **`late` の初期化子の辺の位置(1 行)と、`map` の遅延(1 行)**: 計測の側で、`implicit` の `lazy-init`(`stmt` が同じ行)と `std-callback` に合わせる案(`benchcmp`)。rivus の側を直すものではない。
5. **直せないもの(2 行)**: `switchexpression--guard` の到達できない腕と、`propertyaccess--null-aware` のいつも `null` のフィールドは、値の範囲・フィールドの値を見る解析が要る。直さず、辺を出し続けるのがよい(出さないと、別の使い方でサイレントな抜けになる)。

### rivus-bench に返すこと

**無し。** 23 行のどれも、「呼ばれるのに正解に行が無い」ものではなかった。位置の約束の違いの 2 行(`constructorreference` 39:11、`fielddeclaration` 14:20)は、正解の行は有り、位置が rivus と違うだけで、rivus-bench の抜けではない(前の節の「取らなかった分岐」の書き方は誤りで、上で直した)。

### 位置の約束の違いの 2 行を、計測の側で合わせた(G17)

上の 2 行(`constructorreference` 39:11、`fielddeclaration` 14:20)は、案 (1) で、`benchcmp` の側で合わせた(rivus の辺の位置は変えていない)。`implicit` の `kind: lazy-init` と `kind: std-callback` で、辺が無い行に限り、`extra` になるはずの辺のうち、呼び先が同じで同じ文の中にあるものを、その行の辺とみなす(`lazy-init` は辺の行が `stmt` の行と同じ、`std-callback` は行が `stmt` を持たないので `site` の行かその 1 つ前。`scripts/benchcmp/README.md`)。

数(Dart。Go と Rust は動かない): `extra` 23 → 21、`implicit_edge` 79 → 81、`implicit_uncertain` 12 → 10。動いた行は `constructorreference` 40:8(`implicit_uncertain` → `implicit_edge`)と 39:11 の `extra`、`fielddeclaration` 22:17(`implicit_uncertain` → `implicit_edge`)と 14:20 の `extra` だけ。`fielddeclaration` 25:18(`static`)は辺が無いので、`implicit_uncertain` のまま。

### 案 1(a)を直した: mixin のメソッドを受け手の静的な型で引く(G17)

`ma.who()`(`ma` の型は `MA = Mid with A`)の候補に `B.who` が入っていたのは、`MethodInvocation` の呼び出しの候補を、解決したメソッドの宣言元(mixin `A`)のサブタイプから作っていたため(`Program.candidates` の `receiver` が `null` で、`A` を適用するほかのクラス `class AB = Base with A, B;` が `B.who` を継ぐ)。`extractor/dart/lib/exprs.dart` の `_staticReceiverClass` で、受け手の式の静的な型(`MA`)が宣言元のサブタイプなら、それを `receiver` にして候補を作る(`MA` とそのサブタイプの実装だけ)。`this` や `super`、型が無い・クラスでない・拡張型の受け手は、これまでどおり宣言元から作る。

消えた行(4 行。ほかの行は 1 行も動かない): `classtypealias` 64:19、`mixindeclaration` 80:19、`mixinonclause` 66:19、`withclause` 66:19 → `B.who`(interface)。

数(Dart。Go と Rust は動かない): `extra` 21 → 17。`edge` 303、`implicit_edge` 81、`static_edge` 109、`silent_miss` 0、`implicit_no_edge` 0、`static_silent_miss` 0 は同じ。値の流れ(`-numeric-taint` 付きと、`BENCH_FLOW_FLAGS=default` の既定のフラグ)の Dart の `rows.tsv` は、前後で同じ。

案 2(関数型で絞る 2 行)は残した。候補は `internal/valuecalls` の `resolve` → `funcsOf` が、`Object o = name; ... o = inc;` の φ をたどって見つける(`name` も `o` に流れるので候補に入る)。IR には関数の型が無い(Dart の extractor の `typeId` は、関数型を全部 `Function` にする)ので、絞るには、呼ばれる値の宣言の関数型と、候補の関数の型を IR に足し(`rivus.ir/3` に上げる)、`internal/valuecalls` で合わない候補を外すことになる。版を上げると 3 つの extractor と読み手の全部にかかるので、別のタスクにする。

### 案 2 を直した: 関数値の呼び出しの候補を、呼ばれる値の宣言の関数型で絞る(G17)

`final Op f = o; f(1)`(`functiontypealias`、`generictypealias` の 27:12)の候補に `name`(`String Function(String)`)が入っていたのは、`internal/valuecalls` が `o` の φ をたどって、流れてきた関数を全部候補にしていたため。Dart の型は健全なので、静的な型が `Op`(`int Function(int)`)の変数が持つ値の型は、`Op` の部分型に限る。

- IR を `rivus.ir/3` に上げた。値の呼び出しの callee に `func_type`(呼ばれる値の静的な型のキー)、記録 `func_type`(`id`、その型の関数 `funcs`、その型が部分型でない呼び出しの型 `not_subtype_of`)を足した。部分型かどうかは Dart の extractor が analyzer の `TypeSystem.isSubtypeOf` で決める(`extractor/dart/lib/functypes.dart`)。Go と Rust の extractor は版の文字列だけを変えた(書くものは無い)。
- `internal/valuecalls` は、流れてきた関数のうち、呼び出しの型が `not_subtype_of` にある型の関数を外す。全部が外れるときは外さない(値は見ていないところから来ている)。記録の無い関数は外さない。
- キーを持つのは、宣言の型が値の型と同じ関数だけ: ライブラリの関数、static のメソッド、コンストラクタ、閉包。インスタンスメソッド(`covariant` の引数で、取り出した値の型が宣言より広くなる)と、型引数を含む型(ジェネリックの関数・ジェネリックのクラスのメンバ。値の型は宣言に見えない具体化)と、解決しなかった型には付けない。別の解析のコンテキストの型どうし(`-C` が複数パッケージの親のとき)は比べない。
- 記録の大きさ: rivus 自身の Dart extractor の IR(4.8 MB)で、`func_type` の記録は 45 行、26 KB。

消えた行(2 行。ほかの行は 1 行も動かない): `functiontypealias` 27:12、`generictypealias` 27:12 → `name`(value)。

数(Dart。Go は動かない。Rust は測っていない): `extra` 17 → 15。`edge` 303、`implicit_edge` 81、`static_edge` 109、`silent_miss` 0、`implicit_no_edge` 0、`static_silent_miss` 0 は同じ。値の流れ(`-numeric-taint` 付きと、`BENCH_FLOW_FLAGS=default` の既定のフラグ)の Go・Dart は `baseline.json` / `baseline-default.json` と同じ。組み合わせ(`combos.json`)も `combos-baseline.json` と同じ。

### 受け手の静的な型で候補を作るのを、メソッド以外の呼び出しにも広げた(G17)

案 1(a)の `_staticReceiverClass` は `MethodInvocation` だけに使っていた。`extractor/dart/lib/exprs.dart` の `_call` で、受け手の式(`_receiverOf`)から引くようにして、getter(`PropertyAccess`・`PrefixedIdentifier`)、setter、二項・前置の演算子、`[]` / `[]=`、カスケードの区切り(`realTarget`)にも使う。`this`・`super`・受け手を書かない呼び出し、複合代入(`a.x += b` の `+`)、パターンの中の呼び出しは、これまでどおり宣言元から作る。

rivus-bench の行は 1 行も動かない(bench の fixture に、mixin のメンバを getter や演算子で呼ぶ形が無い)。`testdata/dart/cases/recvtype` で、`MA = Mid with A` の受け手への 7 つの形の呼び出しが `B` のメンバに行かないことを確かめた(直す前は 6 つの形で `B` の辺も出ていた)。値の流れ(`-numeric-taint` 付きと既定のフラグ)と組み合わせの Dart の数も、基準と同じ。

## G17 のあと: 残りの `extra` 15 行

- 測った rivus: G17 の stack の 3 つ目の PR のコミット(作業ツリーは clean)。rivus-bench: v0.7.0(`63a3c462`)。フラグ: `gmake bench-calls`(`BENCH_LANGS=go,dart`。`rivusFlags` の `-numeric-taint` などが付く。既定のフラグでは測っていない)。Dart の extractor は、このソースから作ったもの(`scripts/bench/dart-extractor.sh`)。
- 行ごとに、fixture のソースと、`rivus graph calls` の行(`kind`、`candidates`)を見た。

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: edge なし | 暗黙: uncertain | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 303 | 0 | 0 | 15 | 0 | 81 | 0 | 10 | 109 | 7 | 0 |
| go | 264 | 172 | 3 | 0 | 0 | 0 | 89 | 0 | 0 | 0 | 0 | 0 |

G17 で消えた行: 位置の約束の違い 2(計測の側で合わせた)、案 1(a) 4(`ma.who()` → `B.who`)、案 2 の 2(`f(1)` → `name`)。23 → 15。

### 分け方(15 行)

| 分類 | 行 | `rivus graph calls` での見え方 | 残す理由 |
| --- | ---: | --- | --- |
| 正解の側の抜け | 0 | — | — |
| 位置の約束の違い | 0 | — | — |
| 実行されない分岐の辺 | 2 | `switchexpression--guard` 17:13 → `arm`: `static`、候補 1。`propertyaccess--null-aware` 80:23 → `Box.m`: `interface`、候補 1 | 書かれたコードとしては正しい辺。着けない腕(`v` が 7 か 2 で `_` に来ない)と、いつも `null` のフィールドの `?.` は、値の範囲・フィールドの値を見ないと除けない。除くと、別の値で走る同じ形がサイレントな抜けになる。`kind` と `candidates` では見分けられない(見分ける形をしていない: 分岐を走るかは rivus が判断しない事実) |
| 本当に余計な辺: CHA | 12 | `x.who()` → `Base.who`、`Mid.who`(`interface`、候補 4)、`x.pass(2)` → `Base.pass`(`interface`、候補 2)。4 fixture ずつ | `Base x = AB(); if (d()) x = BA();` の `x` の宣言の型は `Base` で、候補は `Base` のサブタイプの全部の実装。`Base` と `Mid` は作られない。除くには、受け手に流れるクラス(`AB()`、`BA()` の生成)をたどる(値の流れで受け手の型を絞る)か、作られるクラスだけを候補にする(RTA)ことになる。RTA は読んでいないコードが作るクラスを落とす(`closed-world-dart.md`)。受け手の流れで絞るのは、Rust の `Fn::call` の絞り込み(`internal/valuecalls/narrow.go`)と同じ形の別の機能になる。どちらもこのタスクではしない。`kind: interface` と `candidates` の数(2 以上)で、受け手の型による過大近似と分かる |
| 本当に余計な辺: 定数パターンの使い回し | 1 | `constantpattern` 37:10 → `Num.==`: `interface`、候補 1 | 同じ `switch` で同じ定数 `const Num(5)` を 2 度比べるとき、Dart の VM は 2 つ目の `==` を呼ばない。言語の決まりではなく実装の振る舞いなので、辺を出し続ける(出さないと、実装が変わったときにサイレントな抜けになる)。`kind` と `candidates` では見分けられない |

rivus-bench に返すこと: **無し**(正解の側の抜けは 0 行)。

### 宣言元の SDK の実装が候補に無いこと

`Object o; o.toString()` の候補は、読んだコードの `toString` だけ(例: `P.toString`)で、`o` が `toString` を上書きしないクラス(`String` など)のときに走る `Object.toString` は候補に無い。`rivus graph calls` の行では、`name`(宣言のメンバ、`dart:core#Object.toString`)が SDK のものであることは分かるが、SDK の実装が走りうるかどうかは書かれていない。

調べたこと(`source()` の値を `Object` として渡し、`sink(o.toString())`。`-no-builtin-sources-sinks` と自分のルール):

- 解析は抜けない。動的な呼び出しで宣言のメンバにモデルがあれば、モデルと候補の両方を当てる(`internal/taint/calls.go` の `modelled` の分岐)。`Object.toString` には `dart-core.yaml` に `recv → result` のモデルがあり、finding が出た。
- モデルが無いときは、呼び出しに `dynamic_dispatch` の不確かさが付く(候補が読んだコードのものだけであることを言う)。
- 計測の行には出ない。rivus-bench の正解は fixture の関数にだけプローブを置くので、SDK の実装は正解の行にならない。

結論: **候補の一覧には足さない**。SDK の実装を、本体の無い候補として `candidates` に入れると、`Object` / `Iterable` などで宣言されたメンバの呼び出しの全部(`toString`、`==`、`hashCode`、`iterator` など)で候補の数と辺が増えるが、解析はモデルと `dynamic_dispatch` ですでに扱っているので、得るものが無い。グラフの読み手が見分けたいときは、`rivus.calls/1` の行に「宣言が読まないライブラリ(`dart:`)にあり、その実装が走りうる」ことを言う欄を足すのがよい(足すだけなので版は上げない)。それは別のタスクにする(要るかは、グラフの使い手が決める)。

見つけたもの(このタスクでは直していない。次の節で直した): `Object o; o == p` で、`P` が `==` を上書きしていても、`==` は `binop` になり、`P.==` への辺が無い(`_binary` は、宣言の `==`(`Object.==`)の本体を読んでいるときだけ呼び出しにする)。文字列の補間の `'$o'`(`Object`)も呼び出しにしないが、こちらは `_implicitToString` の注に書かれた選択。

### `Object` の `==` を上書きした `==` への辺と、受け手を書かない呼び出しの絞り込み(G17)

上の「見つけたもの」(`Object o; o == p` が `binop` になり、`P.==` への辺が無い)を直した。`extractor/dart/lib/exprs.dart` の `_binary` は、宣言の演算子の本体を読んでいるときだけ呼び出しにしていた。宣言が SDK のもの(`Object.==`)でも、読んだコードのクラスがそれを上書きしていれば(`Program.candidates` が空でない)、上書きを候補にした `dynamic` の呼び出しにする。受け手の静的な型が `Object`・`Object?`・型引数のとき(宣言元の `Object` から候補を作る)と、`dynamic` のとき(analyzer は要素を出さないので、`Object.==` を引く)。`String` や `int` の受け手は、読んだコードにそのサブタイプが無いので、これまでどおり `binop`。`x == null` と `null == x` は、言語が `==` を呼ばずに null と比べるので、`binop` のまま。関係パターン(`case == c`、`case != c`)も同じ規則にした(`patterns.dart`。マッチする値が `Object` なら上書きした `==` を呼ぶ)。SDK の実装を候補に足さないのは、上の節の結論のとおり。

検討した 2 つ(#967 と #968 のレビューのフォローアップ):

- **複合代入とパターンの中の呼び出しを、受け手の静的な型で絞る: した。** 受け手の式がソースに無いので、`_receiverTypeOf` で型を引く: 複合代入(`a.x += b` の `+`)は左辺が読む型(`readType`)、関係パターン(`case < c`)はマッチする値の型(`matchedValueType`)、オブジェクトパターンのフィールドの getter(`case MA(name: var n)`)はパターンの型。定数パターンの `==` は前から定数の型で作っている。`MA = Mid with A` の受け手で、`B` のメンバが候補から消えることを `testdata/dart/cases/recvtype` とテスト(`extractor/dart/test/receiver_type_implicit_test.dart`)で確かめた。
- **tear-off を受け手の型で絞る(bound 関数の id に受け手のクラスを含める): しない。** 理由:
  - 絞れるのは、受け手の型が宣言元の真のサブタイプで、そのサブタイプが継ぐ実装が宣言元のサブタイプ全体より少ないとき(mixin の適用)だけ。rivus-bench の fixture にこの形の tear-off は無く、行は 1 行も動かない。
  - 残る辺は過大近似で、抜けではない(`kind: dynamic`、候補が 2 つ以上で見分けられる)。
  - id に受け手のクラスを入れるには、クラスのキー(`<library>#<Name>`)を関数の id の中に書くことになる。関数の id はいま `#` が 1 つで、読み手は最後の `#` で名前を切り出している(例: `cmd/rivus/dart_recvtype_test.go`)。名前だけにすると、別のライブラリの同じ名前のクラスで 1 つの関数を共有してしまう。bound 関数も受け手のクラスごとに増える。
  - やるなら、id の形を決める別のタスクにする。

数(Dart。`gmake bench-calls` と `gmake bench-flow`、`BENCH_LANGS=dart`。`rivusFlags` の `-numeric-taint` などが付く。値の流れは `BENCH_FLOW_FLAGS=default` の既定のフラグでも測った): `calls.tsv`、`rows.tsv`(両方のフラグ)、`combo-rows.tsv`、`combo-calls.tsv`、`combos.json` は、直す前の extractor と同じバイト列。`edge` 303、`silent_miss` 0、`extra` 15 のまま(bench の fixture に、`Object` や `dynamic` の受け手で上書きした `==` を呼ぶ形が無い)。

## Go の組み合わせの `extra` 918 行(G17)

- 測った rivus: main の c937c8ce(直す前)と、それにこの変更を足したもの。rivus-bench: v0.7.0(`63a3c462`)。フラグ: `gmake bench-flow`(組み合わせの `combo-calls.tsv`・`combo-rows.tsv`・`combos.json` も書く)と `gmake bench-calls`。どちらも `rivusFlags` の `-numeric-taint` などが付く。値の流れは `BENCH_FLOW_FLAGS=default` の既定のフラグでも測った(組み合わせは既定のフラグでは測らない)。
- 行ごとに、fixture のソースと、`rivus debug extract -text` の IR(呼び出しの `candidates`)を見た。

`extra` 918 は、`forstmt--loopvar-closure`、`rangestmt--loopvar-closure`、`sendstmt--func-value` に 306 本ずつ。306 本は「9 つの文脈 × 34 本」ではなく、**呼び出し 18 か所 × 余計な候補 17 本**(`combo-calls.tsv` の `extra` の行は文脈の欄が空で、fixture ごとに 1 回数える)。各 fixture は、9 つの文脈(`call`・`generic`・`file`・`pkg`・`closure`・`iface`・`field`・`elem`・`ref`)ごとに、流れのある変種(E)と流れの無い変種(C)の 2 つの関数を持ち、どの関数も自分の閉包を作って、自分のスライスかチャネルから読んで呼ぶ。呼ぶ値の型はどれも `func() int` なので、抽出器の呼び出しグラフ(VTA)は 18 か所のどれにも、fixture の 18 個の閉包の全部を候補にしていた。正しいのは、同じ関数の閉包 1 個(`edge`)で、残りの 17 個が `extra`。

### 余計な辺の中身(fixture ごと、呼び出しごと)

各行の `extra` は、その fixture の 18 個の閉包(下の「正しい呼び先」の列の 18 個)のうち、その行の正しい呼び先を除いた 17 個(18 行とも、正しい呼び先と余計な 17 個を合わせると fixture の 18 個の閉包になることを確かめた)。`carrier.go` は文脈 `file`(同じパッケージの別のファイル)、`carrier/carrier.go` は文脈 `pkg`(別のパッケージ)。

| fixture | 呼び出し(E の 9 か所) | 正しい呼び先 | 呼び出し(C の 9 か所) | 正しい呼び先 |
| --- | --- | --- | --- | --- |
| `forstmt--loopvar-closure`(`r := fs[0]()`。`fs` は `for i, v := ...` の本体で `fs = append(fs, func() int { return v })`) | `fixture.go` 21:7、43:7、66:8、83:7、106:7、120:7、139:7、`carrier.go` 14:7、`carrier/carrier.go` 14:7 | 同じ関数の閉包: `fixture.go` 17:19、39:19、62:20、79:19、102:19、116:19、135:19、`carrier.go` 10:19、`carrier/carrier.go` 10:19 | `fixture.go` 150:7、172:7、195:8、212:7、235:7、249:7、268:7、`carrier.go` 25:7、`carrier/carrier.go` 25:7 | `fixture.go` 146:19、168:19、191:20、208:19、231:19、245:19、264:19、`carrier.go` 21:19、`carrier/carrier.go` 21:19 |
| `rangestmt--loopvar-closure`(`r := fs[0]()`。`fs` は `for _, v := range s` の本体で append) | `fixture.go` 22:7、45:7、69:8、87:7、111:7、126:7、146:7、`carrier.go` 15:7、`carrier/carrier.go` 15:7 | `fixture.go` 18:19、41:19、65:20、83:19、107:19、122:19、142:19、`carrier.go` 11:19、`carrier/carrier.go` 11:19 | `fixture.go` 158:7、181:7、205:8、223:7、247:7、262:7、282:7、`carrier.go` 27:7、`carrier/carrier.go` 27:7 | `fixture.go` 154:19、177:19、201:20、219:19、243:19、258:19、278:19、`carrier.go` 23:19、`carrier/carrier.go` 23:19 |
| `sendstmt--func-value`(`ch := make(chan func() int, 1); ch <- f; g := <-ch; r := g()`) | `fixture.go` 24:7、49:7、75:8、95:7、121:7、138:7、160:7、`carrier.go` 17:7、`carrier/carrier.go` 17:7 | `fixture.go` 16:7、41:7、67:8、87:7、113:7、130:7、152:7、`carrier.go` 9:7、`carrier/carrier.go` 9:7 | `fixture.go` 174:7、199:7、225:8、245:7、271:7、288:7、310:7、`carrier.go` 31:7、`carrier/carrier.go` 31:7 | `fixture.go` 166:7、191:7、217:8、237:7、263:7、280:7、302:7、`carrier.go` 23:7、`carrier/carrier.go` 23:7 |

(E・C の 9 か所の並びは、文脈 `call`、`generic`、`closure`、`iface`、`field`、`elem`、`ref`、`file`、`pkg` の順。)

### 分け方(918 行)

| 分類 | 行 | 根拠 |
| --- | ---: | --- |
| 正解の側の抜け | 0 | 余計な候補は、ほかの関数が作って、ほかの関数のスライスやチャネルにだけ入る閉包。その関数のスライスやチャネルは、関数の外に出ない(引数にも戻り値にもフィールドにもならない)ので、どの実行でも呼ばれない |
| 位置の約束の違い | 0 | 18 か所とも、正しい呼び先の辺は `edge` に合っている。余計な候補の呼び先は、別の関数の閉包(位置をずらしても合う行が無い) |
| 実行されない分岐の辺 | 0 | 呼び出しの前に分岐が無い(ループは本体を必ず回す) |
| 本当に余計な辺 | 918 | VTA は、スライスの要素とチャネルで送る値を、型ごとに 1 つのノードにする(`fs` の要素と、ほかの関数の `[]func() int` の要素を区別しない)。下で直した |

rivus-bench に返すこと: **無し**(正解の側の抜けは 0 行)。

### どの絞り込みが効くか

| 案 | 効くか | 理由 |
| --- | --- | --- |
| `internal/valuecalls/elemstore.go`(00214、定数のインデックスの要素) | 効かない | 配列の変数(`[2]func()`)の、定数のインデックスの要素への書き込みを追う。ここの `fs` はスライスで、要素は `append` で入る。チャネルは対象外 |
| 関数型で絞る(`functype.go`、Dart の案 2) | 効かない | 18 個の閉包はどれも `func() int` で、型では区別できない |
| `capture-unbound.md` の案 2(閉包の値のセルに捕まえた値を置く) | 効かない | 捕まえた値の束縛の話で、呼び出しの候補(辺)は変えない |
| 関数の中だけで使うスライス・チャネルが持つ値で絞る(この変更、`internal/valuecalls/localstore.go`) | 効く | 下 |

### 直したもの

`internal/valuecalls/localstore.go`: 呼ぶ値が、スライスの要素の読み(`index_load`)か、チャネルからの受け取り(`chan.recv`)で、そのスライスやチャネルが関数の中で作られ(nil、`make`、複合リテラル、`append` の結果)、関数の中だけで使われる(読み、要素への書き込み、`append`、送る、受け取る、`len`、`cap`、`close` のほかに行かない)とき、関数がそれに入れた値(`append` の要素、要素への書き込み、送った値)の関数に候補を絞る。どの要素を読むかは区別しない(ループの `append` が入れた全部の繰り返しの閉包が候補)。関数の外から来たもの・外へ出るもの(引数、戻り値、呼び出しに渡す、メモリに書く、部分スライス、閉包が捕まえる)、ほかのスライスの要素の `append`(`append(fs, gs...)`)、関数そのものでない値(引数、呼び出しの結果)、VTA の候補に無い関数が出るときは、VTA の候補をそのまま残す。

絞った呼び出しで、スライスやチャネルが 2 つ以上の値を持ちうる(入れる所が 2 つ以上か、ループの中で入れる)ときは、呼び出しに `ir.Callee.ValueElems` を立て、解析はその呼び出しを通る流れに `container_element_imprecision` を付ける。`forstmt--loopvar-closure` の流れの無い変種(C)は、ループの 2 回目の `v` に源を入れる(`i, v = i+1, ctxSrc`)が、`fs[0]` は 1 回目の閉包で、`v` は 10 のまま。rivus は、ループで作った閉包を、全部の繰り返しの `v` を捕まえた 1 つの閉包として扱うので、流れがあると言う。直す前は、候補が 18 個あることの `dynamic_dispatch` がこの行を `uncertain_false_positive` にしていた。候補が 1 個になると、ほかの印が無いので `false_positive` になる(印を付ける前に測って、組み合わせで 8 行、`iface` は別の `dynamic_dispatch` が残るので 9 行のうち 8 行)。本当の原因は「どの繰り返しの閉包を読むかを区別しない」ことなので、それを言う印にした。

### 数

組み合わせ(Go、`combos.json`): `extra` 918 → 0。呼び出しの行は、この 918 行が消えたほかは 1 行も動かない(`edge`・`implicit_edge`・`silent_miss` などは文脈ごとに同じ)。値の流れは、文脈ごとに `match` +1、`match_caveat` −1(`sendstmt--func-value` の流れのある変種。`iface` は `dynamic_dispatch` が残る)。`silent_miss` 0、`false_positive` 0 は同じ。印が動いた行: `forstmt--loopvar-closure` の 18 行(E・C)は `dynamic_dispatch` → `container_element_imprecision`(`iface` の 2 行は両方)、`rangestmt--loopvar-closure` の 16 行は `container_element_imprecision,dynamic_dispatch` → `container_element_imprecision`(class は同じ)。

本体の行(`rows.tsv`、Go): `-numeric-taint` 付きで `match` 371 → 373、`match_caveat` 69 → 67(`sendstmt--func-value` の `func-captured` と `func-captured-string`)。既定のフラグで `match` 170 → 171、`match_caveat` 32 → 31(`func-captured-string`)。`forstmt--loopvar-closure` と `rangestmt--loopvar-closure` の 8 行は、上と同じく印だけが動いた。呼び出し(`calls.tsv`)は Go・Dart とも 1 行も動かない(本体の fixture の呼び出しは、ここで余計な候補を持っていなかった)。Dart の値の流れ・組み合わせも基準と同じ。

### 残る過大近似

この 3 つの fixture に残る `extra` は無い。上の「VTA の候補をそのまま残す」形(スライスやチャネルが関数の外に出る、など)では、型ごとの候補が残る。そうした呼び出しは `rivus graph calls` の `kind: value` で `candidates` が 2 つ以上なので、値の型による過大近似と見分けられる(解析は `dynamic_dispatch` を付ける)。`testdata/go/cases/calleeloop` の `SliceEscapes`、`ChanEscapes`、`AppendSpread`、`Param`、`SubSlice` がその形で、候補が VTA のままであることをテスト(`internal/taint/calleeloop_test.go`)で固定した。

## G17 のあとの main の呼び出しの数字(G17 の終わりの条件の確認)

G17(graph の余計な辺を減らす)の終わりの条件は、(1) 本当に余計な辺が 0 か、残る辺の全部に理由があること、(2) `extra` がラチェットで守られていること、(3) 明示と暗黙の呼び出しの数字が悪くならないこと。G17 の作業(Go の 3 行 #954(00193)、`extra` のラチェット #945(00195)、Dart の残り #965〜#968・#974、Go の組み合わせの `extra` 918 → 0 #976)が全部入った main の push(5e198c3c、#976 のマージ)の CI の run で、手元ではなく CI の実測で照合した。

### main の run

| run | rivus | rivus-bench | 何を見たか |
| --- | --- | --- | --- |
| CI https://github.com/yagihash/rivus/actions/runs/47943903060 | 5e198c3c | v0.7.0(`63a3c462`) | `bench-flow (go)`・`bench-flow (dart)`・`bench-flow (rust)` の `calls-summary.md` の表と `calls-ratchet` のログ、`bench-combos (go)`・`bench-combos (dart)` の `combos-ratchet` のログ |
| CI(この PR、#978)https://github.com/yagihash/rivus/actions/runs/47945600200 | 232986b1(5e198c3c にこの文書を足しただけ。解析・抽出器・基準は 5e198c3c と同じ) | v0.7.0(`63a3c462`) | 上と同じジョブのログ。PR なので `-base` の照合も走り、どれも `ok (the baseline is not worse than the one of the base)` |
| Pages https://github.com/yagihash/rivus/actions/runs/47940182855 | d5f71793(#975 のあと。#976 の前) | v0.7.0(`63a3c462`) | 公開された `coverage.json` の `calls` と `latest/calls.tsv`(Dart の `extra` の行の突き合わせに使った。#976 は Go の `internal/valuecalls` だけの変更で、Dart の数は 5e198c3c の CI と同じ) |

どちらも `-numeric-taint` などの `rivusFlags` が付く(`scripts/benchcmp/run.go`。既定のフラグの run(`bench-flow-default`)は呼び出しを数えない)。CI は言語ごとのジョブ、Pages は 3 つの言語を 1 つのジョブで測る。5e198c3c の Pages の run(https://github.com/yagihash/rivus/actions/runs/47943903127)は、この節を書いたときにはまだ走っていて、使っていない。

ラチェットのログ(CI の run。どれも push なので `-base` は `skipped (no BASE_SHA: not a pull request)`):

- `bench-flow (go)`: `benchcmp calls-ratchet: ok (the same as the baseline; go: 264 lines)`、`benchcmp ratchet: ok (the same as the baseline)`
- `bench-flow (dart)`: `benchcmp calls-ratchet: ok (the same as the baseline; dart: 394 lines)`、`benchcmp ratchet: ok (the same as the baseline)`
- `bench-flow (rust)`: `benchcmp calls-ratchet: ok (the same as the baseline; rust: 451 lines)`
- `bench-combos (go)`: `benchcmp combos-ratchet: ok (the same as the baseline; go: 9 contexts, 3177 flow rows, 4469 calls lines)`
- `bench-combos (dart)`: `benchcmp combos-ratchet: ok (the same as the baseline; dart: 8 contexts, 3872 flow rows, 4544 calls lines)`

本体の fixture の呼び出し(CI の run の `calls-summary.md` の表):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 303 | 0 | 0 | 15 | 0 | 82 | 9 | 0 | 109 | 7 | 0 |
| go | 264 | 172 | 3 | 0 | 0 | 0 | 89 | 0 | 0 | 0 | 0 | 0 |
| rust | 451 | 263 | 3 | 4 | 20 | 0 | 91 | 9 | 81 | 0 | 0 | 0 |

`calls-baseline.json` の Go・Dart の 7 つの欄(`silent_miss`、`implicit_no_edge`、`edge`、`implicit_edge`、`static_edge`、`static_silent_miss`、`extra`)と全部同じ(ラチェットが `ok` なのもこのため)。

組み合わせ(`combos-baseline.json`。`combos-ratchet` が `ok` で、文脈ごとの数が基準と同じ): 呼び出しの `extra` は Go・Dart とも 0(組み合わせの `extra` は文脈の欄が空で、言語ごとに 1 つの数)。文脈ごとの `silent_miss`・`implicit_no_edge`・`static_silent_miss` は全部の文脈で 0。`edge` / 暗黙の `edge` は、Go が `call`・`generic`・`file`・`pkg`・`closure`・`iface`・`ref` で 519 / 56、`field`・`elem` で 166 / 56、Dart が `call`・`generic`・`file`・`pkg`・`closure`・`iface` で 601 / 86、`field`・`elem` で 117 / 86。

2 回の run で同じか: 同じ。5e198c3c の CI と #978 の CI で、Go・Dart の `calls-summary.md` の表の行とラチェットのログ(`calls-ratchet`・`combos-ratchet` の行の数・文脈の数を含む)は同じ。d5f71793 の Pages の `coverage.json` の `calls`(Go・Dart・Rust)も、上の表と全部の欄で同じ。

### Dart の `extra` 15 行を、節「G17 のあと: 残りの `extra` 15 行」と突き合わせた

Pages の `latest/calls.tsv`(d5f71793 の Pages の run 47940182855 が公開したもの)の `class` が `extra` の Dart の行を、節「G17 のあと: 残りの `extra` 15 行」の「分け方(15 行)」の表と 1 行ずつ突き合わせた。15 行とも表にあり、**載っていない行は無い**。`kind` と `candidates` は、5e198c3c のソースから作った rivus と Dart の extractor で、fixture ごとに `rivus analyze -numeric-taint -graph`(`-lang dart -allow-deps-under <rivus-bench>/harness`、`benchcmp` と同じ引数)のあと `rivus graph calls` を走らせて見た(手元。CI の数は上の表)。

| fixture | 呼ぶ位置 | 余計な呼び先(`calls.tsv` の callee) | 分類(上の節) | `kind` / `candidates` | 利用者が見分けられるか |
| --- | --- | --- | --- | --- | --- |
| `classtypealias` | 62:18 `x.who()` | 4:3 `Base.who`、19:3 `Mid.who` | 本当に余計な辺: CHA | `interface` / 4 | 見分けられる: 候補が 4 つで、受け手の宣言の型(`Base`)のサブタイプの全部の実装と分かる |
| `classtypealias` | 65:19 `x.pass(2)` | 10:3 `Base.pass` | 本当に余計な辺: CHA | `interface` / 2 | 見分けられる: 候補が 2 つ |
| `mixindeclaration` | 78:18 `x.who()` | 4:3 `Base.who`、19:3 `Mid.who` | 本当に余計な辺: CHA | `interface` / 4 | 同上 |
| `mixindeclaration` | 81:19 `x.pass(2)` | 10:3 `Base.pass` | 本当に余計な辺: CHA | `interface` / 2 | 同上 |
| `mixinonclause` | 64:18 `x.who()` | 4:3 `Base.who`、19:3 `Mid.who` | 本当に余計な辺: CHA | `interface` / 4 | 同上 |
| `mixinonclause` | 67:19 `x.pass(2)` | 10:3 `Base.pass` | 本当に余計な辺: CHA | `interface` / 2 | 同上 |
| `withclause` | 64:18 `x.who()` | 4:3 `Base.who`、19:3 `Mid.who` | 本当に余計な辺: CHA | `interface` / 4 | 同上 |
| `withclause` | 67:19 `x.pass(2)` | 10:3 `Base.pass` | 本当に余計な辺: CHA | `interface` / 2 | 同上 |
| `constantpattern` | 37:10 | 18:3 `Num.==` | 本当に余計な辺: 定数パターンの使い回し | `interface` / 1 | 見分けられない: 候補は 1 つで、2 つ目の比べを VM が省くのは実装の振る舞い(言語の決まりではない) |
| `propertyaccess--null-aware` | 80:23 `?.m()` | 31:3 `Box.m` | 実行されない分岐の辺 | `interface` / 1 | 見分けられない: 書かれたコードとしては正しい辺で、いつも `null` かは値を見ないと分からない |
| `switchexpression--guard` | 17:13 | 3:1 `arm` | 実行されない分岐の辺 | `static` / 1 | 見分けられない: 着けない腕の呼び出しで、辺そのものは正しい |

(行の数え方: `calls.tsv` の行は呼び先ごとなので、CHA の 8 か所で 12 行、ほかの 3 行と合わせて 15 行。`constantpattern` の callee の 18:3 は、`rivus graph calls` の `decl` では 17:3(注釈の行)で、`benchcmp` が正解の宣言の行に合わせる。)

見分けられない 3 行は、どれも辺としては書かれたコードのとおりで、除くと別の値で走る同じ形がサイレントな抜けになる(上の節の「残す理由」)。CHA の 12 行は過大近似で、`kind: interface` と `candidates` 2 以上で見分けられる。

### G9 の終わりとの比べ(明示・暗黙の呼び出し)

G9 の終わり(`scripts/benchcmp/README.md`「G9 のあとの main の呼び出しの数字」、a562b7e3、rivus-bench v0.2.0)と、いま(5e198c3c、v0.7.0):

| 言語 | 欄 | G9 の終わり → いま | 悪くなったか |
| --- | --- | --- | --- |
| go | 正解の行 | 264 → 264 | — |
| go | edge / uncertain / silent_miss(明示) | 172 / 3 / 0 → 172 / 3 / 0 | いいえ(同じ) |
| go | 暗黙: edge / edge なし | 59 / 30 → 89 / 0(暗黙: uncertain 0) | いいえ(G12 で 30 行が edge に) |
| go | extra | 3 → 0 | いいえ(G17 で 0) |
| dart | 正解の行 | 394 → 394 | — |
| dart | edge / uncertain / silent_miss(明示) | 303 / 0 / 0 → 303 / 0 / 0 | いいえ(同じ) |
| dart | 暗黙: edge / edge なし | 69 / 22 → 82 / 0(暗黙: uncertain 9) | いいえ(暗黙の行 91 は同じで、edge が 13 増え、edge なしが 0 に) |
| dart | extra / extra_unprobed | 21 / 40 → 15 / 0 | いいえ(`extra_unprobed` 40 は rivus-bench v0.5.0 で正解に入った。上の「v0.5.0」の節) |
| dart | 静的: edge / uncertain / silent_miss | (G9 では無い欄)→ 109 / 7 / 0 | — (v0.5.0 で足された欄。最初は 76 / 23 / 17) |

Dart の暗黙の `edge` は、節「G17 のあと: 残りの `extra` 15 行」の表では 81(`暗黙: uncertain` 10)だった。そのあと 1ef2e31f(`sync*` の関数の辺を、呼んだ位置から反復の位置に移す)で 1 行が `implicit_uncertain` から `implicit_edge` に動き、`calls-baseline.json` の `implicit_edge` も 81 → 82 になった。良くなる向きで、`extra` は動いていない。

### 終わりの条件

| 条件 | 満たしたか | main の run の根拠 | 足りないもの |
| --- | --- | --- | --- |
| 本当に余計な辺が 0 か、全部に理由がある(Go) | 満たした: 本体 0、組み合わせ 0 | CI の `bench-flow (go)` の表(`extra` 0)、`bench-combos (go)` の `combos-ratchet: ok`(基準の `extra` 0) | 無し |
| 本当に余計な辺が 0 か、全部に理由がある(Dart) | 満たした: 本体 15 行は全部、節「G17 のあと: 残りの `extra` 15 行」に理由がある。組み合わせ 0 | CI の `bench-flow (dart)` の表(`extra` 15)、Pages の `latest/calls.tsv` の 15 行との突き合わせ(上)、`bench-combos (dart)` の `combos-ratchet: ok` | 無し。ただし 15 行のうち CHA の 12 行は直せる過大近似として残している(受け手に流れるクラスで絞るか RTA。上の節で、このゴールではしないとした) |
| `extra` がラチェットで守られている | 満たした | `calls-baseline.json` の `extra`(Go 0、Dart 15)と `combos-baseline.json` の `extra`(Go・Dart 0)を、CI の `calls-ratchet` と `combos-ratchet` が毎回照合し、どちらも `ok` | 無し |
| 明示と暗黙の呼び出しの数字が悪くならない | 満たした | CI の `calls-ratchet: ok`(`silent_miss`・`implicit_no_edge`・`edge`・`implicit_edge`・`static_*` も基準と同じ)。G9 の終わりとの比べ(上の表)で、悪くなった欄は無い | 無し |
| 過大近似として残す辺が利用者に見分けられる | 一部: CHA の 12 行は見分けられる。3 行は見分けられない | 上の表(`kind`・`candidates`) | 実行されない分岐の 2 行と定数パターンの 1 行は、`rivus graph calls` の形では見分けられない(辺は書かれたコードとしては正しく、走るかは rivus が判断しない事実)。直していない |

Rust は G19 の範囲で、ここでは数だけ書く: `extra` 20、`silent_miss` 4、`implicit_no_edge` 81(CI の `bench-flow (rust)`、`calls-ratchet: ok (the same as the baseline; rust: 451 lines)`)。
