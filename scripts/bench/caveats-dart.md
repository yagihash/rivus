# Dart の「正しく検出(注意つき)」の行: 原因ごとの一覧

この文書は、Dart の `match_caveat` の行(と `uncertain_*` の行)それぞれの uncertainty の種類と、原因のステップ(どの命令で付いたか)を書き、原因ごとに直し方の案を書く。解析は直さない。
今の数は「今の数」の節。rivus-bench v0.2.0 の 38 行の記録は、下の「前の数」に残してある。

## 今の数(G18 1: rivus 5e198c3c、rivus-bench v0.7.0)

### 測り方

- rivus 5e198c3c(main、作業ツリーは clean)、rivus-bench v0.7.0(`63a3c462`、`scripts/bench/rivus-bench.version`)。手元の Darwin/arm64。
- 既定のフラグ: `BENCH_LANGS=dart BENCH_FLOW_FLAGS=default BENCH_COMBOS=without BENCH_ANALYSIS_DIR=<dir> scripts/bench/flow.sh <out>`(`-no-builtin-sources-sinks -no-project-rules`。`-numeric-taint` なし。string の行だけ: 460 行)。
- `-numeric-taint` 付き: `BENCH_LANGS=dart BENCH_COMBOS=without BENCH_ANALYSIS_DIR=<dir> scripts/bench/flow.sh <out>`(benchcmp の `rivusFlags`。int と string の全部の行: 1137 行)。
- Dart の extractor は、このソースから `scripts/bench/dart-extractor.sh` で作ったもの。
- 原因は、行ごとの `analyze` の結果(`BENCH_ANALYSIS_DIR` の `<fixture>.analysis.json`)の、その行の関数を sink に持つ finding の `uncertainties`(種類と位置)と、フィクスチャのソースで決めた。

### 数

| フラグ | `match` | `match_caveat` | `uncertain_miss` | `uncertain_false_positive` | `silent_miss` | `false_positive` | 基準 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| 既定(string の行) | 239 | **30** | 0 | 0 | 0 | 0 | `baseline-default.json` の Dart と同じ |
| `-numeric-taint` 付き(int と string の行) | 526 | **60** | 0 | 0 | 0 | 0 | `baseline.json` の Dart と同じ |

- `-numeric-taint` 付きの 60 行は、既定の 30 行(`<id>-string`)と、同じフィクスチャの int の版(`<id>`)の 30 行。int の行と string の行は、どれも同じ文に同じ種類の注が付く(位置の行番号だけが違う)。だから、下の表は 30 行で書き、行数は「既定 / `-numeric-taint` 付き」で書く。
- `uncertain_*` の行は、どちらのフラグでも 0。`uncertain-miss.md` の Dart の 4 行は、今は残っていない。

### 結論

- 30 行 = 要素の注(`container_element_imprecision`)26 行 + `global_var` 2 行 + `dynamic_dispatch` 1 行 + `unresolved_callee` 1 行。
- 要素の注 26 行は、原因のステップで 9 つに分かれる(下の表の F1・F2・K1〜K4・E1・L・M)。注が要らない(区別すれば外れる)のは K1〜K4・E1・M・F2 の 17 行、注が正しくて直さないのは F1・L の 9 行。
- いちばん多く消える直しは **K1・K2(コレクションのリテラルの `if`・`?x`・`for` の要素の位置。9 行 / 18 行)**。直す場所は `extractor/dart`。同じ仕組みを延ばせば K3・K4・M の 5 行 / 10 行も消える(下の「推す直し」)。

### 30 行の原因

分け方は、Go の一覧(`scripts/benchcmp/README.md` の「既定のフラグの Go の uncertainty つきの行と `match_caveat`」、#970)の記号に合わせた。Go に同じ原因があるものは Go の記号(E1、F、I)を使い、Dart だけの原因は、`element-notes.md` の「Dart」の節の K・L・M を引き継ぎ、O・P を足した(N は「N の形」と紛れるので使わない)。

| 原因(uncertainty の種類) | ステップ | 行数(既定 / `-numeric-taint`) | 行(fixture / 行の id。既定の行は id に `-string` が付く) | 注は |
| --- | --- | ---: | --- | --- |
| `container_element_imprecision` | F1. 順: ループ(`for`-in、`await for`)が要素を順に取り出して上書きし、`break` で止まりうる(U の形) | 6 / 12 | forstatement--for-in `forin-first`・`forin-second`、foreachpartswithidentifier `foreachid-first`・`foreachid-second`、forstatement--await-for `awaitfor-first`・`awaitfor-second` | 正しい: どの要素が残るかが、何周目で止まるかで決まる |
| `container_element_imprecision` | F2. 順: `yield*` を通るジェネレータの要素を `for` で読む(N の形) | 1 / 2 | yieldstatement--yield-star `yield-star-value` | 要らない: 要素は 1 つ。`yield*` を数えないので残っている |
| `container_element_imprecision` | K1. リストのリテラルの条件つきの要素(`if`、`if case`、`?x`)のあとで、`l.last` を読む | 4 / 8 | ifelement--if `ifel-skip`・`ifel-then`、ifelement--case `case-bind`、nullawareelement `null-aware-elem` | 要らない: 条件つきの要素の位置は決まる。`last` に来うる要素は 2 つで、どちらも分かる |
| `container_element_imprecision` | K2. リストのリテラルの `for` の要素(`for (;;)`、`for`-in、`await for`、`for` のパターン)を、`l.last` か `l[0]` で読む | 5 / 10 | forelement--for-3 `for-3-body`・`for-3-body-second`、forelement--for-in `for-in-elem`、forelement--await-for `await-for-elem`、forelement--for-pattern `for-pattern-bind` | 要らない: `for` の要素は、どれも本体の 1 つの式から来る |
| `container_element_imprecision` | K3. spread(`...a`、`...?b`)で作ったリストを `l[0]`・`l[1]` で読む | 2 / 4 | spreadelement `spread-all`・`spread-aware` | 要らない(元のリストの長さが分かるとき): `a`・`b` は長さ 1 のリテラル |
| `container_element_imprecision` | K4. リストパターンの `...rest` を `rest[0]` で読む | 1 / 2 | restpatternelement `rest-take` | 要らない(元のリストの長さが分かるとき): `rest[0]` は元の `l[1]` |
| `container_element_imprecision` | E1. map の定数の整数のキー(リテラル `{1: …, 2: …}` と、map パターン `{2: var v}`) | 2 / 4 | mappattern `mappat-key`、mappatternentry `mapentry-value` | 要らない: Go では #970 で外した形 |
| `container_element_imprecision` | L. 定数でないインデックス・キー(`l[k & 1] = a`、`m[k & 1]`、`{k & 1: a}`) | 3 / 6 | assignmentexpression--index `index-store`、mapliteralentry `entry-value`、setormapliteral--map `map-value` | 正しい: 書く(読む)要素が分からない |
| `container_element_imprecision` | M. `Set` のリテラルの `first` / `last` | 2 / 4 | setormapliteral--set `set-first`・`set-last` | 要らない: `first` はいつも最初の要素、`last` はどれかの要素 |
| `dynamic_dispatch` | I. 条件で 2 つの関数リテラルから選んだ関数値の呼び出し(`(g)(a)`) | 1 / 2 | functionexpressioninvocation `invoke-arg` | 正しい: 候補は 2 つで、どちらが呼ばれるかは条件で決まる |
| `unresolved_callee` | O. 暗黙のコール参照(`call` を持つオブジェクトを関数の型の変数に入れる)を通る呼び出し | 1 / 2 | implicitcallreference `call-through-ref` | 抽出器が構文を式にできていない(`unsupported_construct`)。直せる |
| `global_var` | P. パッケージ変数・static フィールドに書いて、読み戻す | 2 / 4 | toplevelvariabledeclaration `top-level-write-read`、prefixedidentifier `prefixed-static` | 設計の注: パッケージ変数は共有の状態として、読みに必ず付ける。**理由つきで残す**(ユーザーの決め、2026-12-08。下の「直し方の案と、直さない理由」の P) |

(F1 6 + F2 1 + K1 4 + K2 5 + K3 2 + K4 1 + E1 2 + L 3 + M 2 = 26、+ I 1 + O 1 + P 2 = 30。`-numeric-taint` 付きはそれぞれ倍で 60。)

### 行ごとの注の位置

「注の位置」は、既定のフラグの `analyze` の finding の `uncertainties`(行:桁)。ソースは各フィクスチャの `fixture.dart`。int の行(`-numeric-taint` 付きだけ)は、同じ形の文の、ファイルの前のほうの位置に付く。

| 原因 | fixture / id | 注の位置と、その命令 |
| --- | --- | --- |
| F1 | forstatement--for-in / forin-first-string | 64:3 `for (final e in [sourceString(), "c20"])` |
| F1 | forstatement--for-in / forin-second-string | 78:3 `for (final e in ["c10", sourceString()])` |
| F1 | foreachpartswithidentifier / foreachid-first-string | 63:3 `for (e in [sourceString(), "c20"])` |
| F1 | foreachpartswithidentifier / foreachid-second-string | 76:3 `for (e in ["c10", sourceString()])` |
| F1 | forstatement--await-for / awaitfor-first-string | 90:3 `yield a`、88:66 ジェネレータの本体、101:3 `await for (final e in gen…(a, b))`(`yield a; yield b` の 2 回) |
| F1 | forstatement--await-for / awaitfor-second-string | 113:3 `yield b`、110:67 ジェネレータの本体、123:3 `await for` |
| F2 | yieldstatement--yield-star / yield-star-value-string | 76:5 `yield* inner(v)`、74:36 `outer` の本体、81:3 `for (final x in outer(a))` |
| K1 | ifelement--if / ifel-skip-string | 90:14 `[sourceString(), if (c >= 0 && d()) "c20"]`(`l.last`) |
| K1 | ifelement--if / ifel-then-string | 82:40 `["c10", if (c >= 0 && d()) sourceString()]`(`l.last`) |
| K1 | ifelement--case / case-bind-string | 74:52 `["", if (o case String v when v != "") v]`(`l.last`) |
| K1 | nullawareelement / null-aware-elem-string | 64:18 `["", ?n]`(`l.last`) |
| K2 | forelement--for-3 / for-3-body-string | 53:46 `["", for (var i = 0; i < 1; i++) a + b]`(`l.last`) |
| K2 | forelement--for-3 / for-3-body-second-string | 62:46(同じ形) |
| K2 | forelement--for-in / for-in-elem-string | 58:18・58:39 `["", for (final x in src) x]`(`src` は `[a]` か `[]`。`l.last`) |
| K2 | forelement--await-for / await-for-elem-string | 53:71 `[await for (final x in genv…(a)) x]`、54:14 `l[0]` |
| K2 | forelement--for-pattern / for-pattern-bind-string | 42:52 `[for (var (x, y) = (a, 0); y < 1; y++) x]`、43:14 `l[0]` |
| K3 | spreadelement / spread-all-string | 68:14 `[...a, ...?b]`、69:14 `l[0] + l[1]` |
| K3 | spreadelement / spread-aware-string | 77:20、78:14(同じ形) |
| K4 | restpatternelement / rest-take-string | 34:16 `rest[0]`(`l = ["c10", sourceString()]`、`[_, ...var rest]`) |
| E1 | mappattern / mappat-key-string | 31:24 `{1: "c10", 2: sourceString()}`、33:15 `{2: var v}` |
| E1 | mappatternentry / mapentry-value-string | 31:24、33:15(同じ形) |
| L | assignmentexpression--index / index-store-string | 51:3 `l[k & 1] = a`、52:13 `l[0]` |
| L | mapliteralentry / entry-value-string | 68:14 `{0: a, 1: ""}`、69:14 `m[k & 1]` |
| L | setormapliteral--map / map-value-string | 70:14 `{k & 1: a, 2: ""}`、71:14 `m[0]` |
| M | setormapliteral--set / set-first-string | 61:22 `<String>{a, b}`(`s.first * 2 + s.last`) |
| M | setormapliteral--set / set-last-string | 70:25(同じ形) |
| I | functionexpressioninvocation / invoke-arg-string | 72:16 `(g)(a)`(`g = c >= 0 && d() ? f1 : f2`。候補 2) |
| O | implicitcallreference / call-through-ref-string | 167:14 `f(a)`(`final String Function(String) f = o;` の 166:37 に `unsupported_construct`: `ImplicitCallReferenceImpl`) |
| P | toplevelvariabledeclaration / top-level-write-read-string | 57:13 `final r = topflow_…;`(56:3 で `a` を書いた直後の読み) |
| P | prefixedidentifier / prefixed-static-string | 293:12 `return _s;`(static ゲッター `s`。310:3 で static セッターが `c` を書き、313:13 で読む) |

### 直し方の案と、直さない理由

| 原因 | 直す場所 | 消える行(既定 / `-numeric-taint`) | 案、または直さない理由 |
| --- | --- | ---: | --- |
| K1・K2 | `extractor/dart`(`lib/elemidx.dart` の続き) | **9 / 18** | 下の「推す直し」。**直した**(G18、00224。下の「直したこと」) |
| K3 | `extractor/dart` | 2 / 4 | K1・K2 の仕組みで、spread の元が長さの分かるリテラル(関数の中で作って外に出ないもの)なら、その `[k]` を新しいリストの `[位置のずれ + k]` に写す。`...?b` も、`b` がリテラルなら同じ。**直した**(G18、00226。下の「直したこと: K3・K4・M」) |
| K4 | `extractor/dart` | 1 / 2 | `...rest` は新しいリストなので、元のリストの長さが分かるなら、`rest[k]` = 元の `[k + 前の要素の数]` の `index_load` / `index_store`(`Index` つき)に展開できる。長さが分からないときは、G15 のとおり `view` の `copy`(`[]`)のまま(そうしないと `rest-take` がサイレントな見逃しになる)。**直した**(G18、00226。下の「直したこと: K3・K4・M」) |
| M | `extractor/dart` | 2 / 4 | `Set` のリテラルにも要素の式ごとのセルを付け、`first` を最初の要素のセル、`last` を全部の要素のセルの合流として読む(重複が消えると、`last` は前の要素になりうる)。**直した**(G18、00226。下の「直したこと: K3・K4・M」) |
| E1 | `extractor/dart` | 2 / 4 | Go の `internal/frontend/goir/mapelem.go`(#970)と同じ条件で、定数の整数のキーの keyed の `index_load` / `index_store`(map パターン `{2: var v}` を含む)に `Index` を付ける。`internal/taint` は #970 で keyed の `Index` を扱える。map のキーと値は 00200 の範囲なので、そちらと合わせる。**直した**(G18、00229。下の「直したこと: E1」) |
| F2 | `internal/taint/seqdart.go` | 1 / 2 | `genYields` が `yield*` を数えない。ループの外の `yield*` 1 つで、その先のジェネレータの `yield` が 1 つなら、1 つと数える。**直した**(G18、00230。下の「直したこと: F2」) |
| O | `extractor/dart/lib/exprs.dart` | 1 / 2 | `ImplicitCallReference`(`o` を関数の型に入れる)を、`o.call` のメソッドの tear-off と同じに書く(tear-off はもう書ける)。同じフィクスチャの `unsupported_construct` 5 か所も消える。**直した**(G18、00225。下の「直したこと: O」) |
| P | `internal/taint`(`transfer.go` の `globalNote`) | 0 / 0 | **直さない**(ユーザーの決め、2026-12-08。00250)。どの読みにも `global_var` を付ける今の設計のまま。理由: (1) 動くのは Dart の 1〜2 行(既定 / `-numeric-taint`)だけ。(2) 「同じ関数で書いたあと、間に呼び出しも `await` も無く読むなら付けない」は、理屈では正しい(isolate の中では、その間にほかのコードは走らない)。しかし「間に呼び出しが無い」を判定するには、暗黙の呼び出し(getter、setter、演算子、文字列の補間の `toString` など)まで数える必要があり、数え忘れると注を誤って外す(見逃しを隠す)。得るもの(1〜2 行)に対して危険が大きい。`prefixed-static` は、さらにセッター・ゲッターの中まで見る必要がある。(3) Go は goroutine があり、間にほかのコードが走りうるので、同じ前提がそもそも成り立たない(Go の `global_var` は、注意つきの行にはなく、暗黙の流れの行に付く) |
| F1 | 直さない | — | U の形で、`d()` が何周目で `break` するかで残る要素が変わる。rivus はループの回を数えないので、注は言っているとおり(Go の「順の注」の U の形と同じで、`seqdrop` も外さない形)。消すには、ループを回ごとに分けて追う必要があり、行の割に大きい |
| L | 直さない | — | `k & 1` は定数でない式で、フィクスチャは「定数で決まらないインデックス・キー」の形として書いている。`final k = 20` を畳めば定数になるが、行の意図に反するし、rivus は局所の `final` を定数として畳まない。注は正しい |
| I | 直さない(いまは) | — | 候補 2 つ(`f1`、`f2`)はどちらも読んで、値を運ぶ流れは出ている。呼び先が条件で決まることを言う注で、Go の H の `dynamic-first`・`dynamic-second`(2 つの型から選ぶ)と同じ判断が要る。00219(#977)は、受け手の型が 1 つに決まる Go の呼び出しで、この形ではない |

#### 推す直し: K1・K2(リストのリテラルの要素の位置の候補)

- 流れ: `final l = ["", if (c) a]` や `final l = ["", for (…) x]` のように、条件つきの要素や `for` の要素を含むリストのリテラルは、G15 の `[k]` を付けない(`elemidx.dart` の「an element that a spread, an `if` or a `for` puts into a literal is not at a place that is known」)。要素は全部 `[]` に入り、`l.last`(`dart:core#List.last` のモデルは `recv` → `result`)や `l[0]` の読みに要素の注が付く。
- 直し: 関数の中で作り、外に出ないリスト(呼び出しに渡さない、返さない、閉包が捕まえない、作ったあとに書かない。Go の `mapelem.go` の map の条件と同じ考え)のリテラルについて、`extractor/dart` が、要素の**式**ごとにセル(`Index`)を決める。
  - 条件の無い要素と、条件の無い要素だけのあとの `if`・`if case`・`?x` の要素は、位置が決まる(`ifel-then` の `sourceString()`、`ifel-skip` の `"c20"`、`null-aware-elem` の `n`、`case-bind` の `v` は、どれもあれば位置 1)。
  - `for` の要素は、何回回っても本体の 1 つの式の値なので、全部を 1 つのセルに入れる(`for` のあとに要素が続くリテラルは、位置が決まらないので今のまま `[]`)。
  - 読み(`l[k]`、`l.first`、`l.last`)は、その位置に来うる式のセルの読みを合流(phi)させたものとして書く。`ifel-skip` の `l.last` は位置 0(`sourceString()`)か位置 1(`"c20"`)、`for-3-body` の `l.last` は位置 0(`""`)か `for` のセル、`for-pattern-bind`・`await-for-elem` の `l[0]` は `for` のセルだけ。合流は分岐の合流と同じ「どれかの値」の答えで、要素を区別しないことの注ではない。
- `internal/taint` は、`[k]` のセルだけを通る経路に注を付けない(`element-notes.md` の A。G15 で Dart の C の 4 行もこれで外れた)ので、変えずに済む見込み。ただし `for` の要素のセルへの書き込みはループの中なので、`seqmark.go` / `seqdart.go` の順の注が付かないかを確かめる(付くなら `seqdart.go` にも手が要る)。
- 消える行: K1 4 + K2 5 = 既定 9 行、`-numeric-taint` 付き 18 行(`match_caveat` → `match`)。対照(`ctrl-*`)は、読む位置の候補が狭くなるだけなので、`control_ok` から動かない見込み(`[sourceString(), "c20"].last` のような形は、今より精密になる)。
- 続き: 同じ「リテラルの形から位置の候補を出す」仕組みで、K3(2 / 4)・K4(1 / 2)・M(2 / 4)も消せる。合わせると 14 行 / 28 行。

#### 直したこと: K1・K2(G18、00224)

- `extractor/dart/lib/elemidx.dart` の `_litCells`: `if`・`if case`・`?x`・`for` の要素を含むリストのリテラルで、条件の無い要素のあとに、最後の要素として 1 つだけ条件つきの要素か `for` の要素がある形に、要素の式ごとのセル(`Index`)を付ける。`if` の 2 つの枝は同じ位置、`for` の本体は 1 つのセル。リストは `final l = [...]`(か `var l`)の値で、使うのが同じ関数の中の `l[k]`・`l.first`・`l.last` の読みだけのとき(`_staysHere`。呼び出しに渡す、返す、閉包が捕まえる、`l[k] = v` と書く、ほかのメソッドを呼ぶ、のどれかがあれば付けない)。ほかの形は今のまま `[]`。
- 読み: `l[k]` は、`k` が `for` の要素の位置か、それより後なら、`for` のセルを読む(`_readElem`)。`for` を最後の要素に限るので、どの `l[k]` も来うるセルは 1 つ。`l.first`・`l.last` は今のまま `dart:core#List` のモデル(`recv` → `result`)で、リストの全部のセル(`[k]` だけ)を読む。来うるセルの合流より広いが、`[k]` のセルだけを読むので注は付かない(`[a, b].last` と同じ)。
- `for` の要素のセルへの書き込みはループの中だが、書くのは `[k]` のセルなので要素の注が出ず、`seqmark.go` の順の印も付かない。
- `for-in-elem` の 2 つ目の注(58:18、`src = c && d() ? [a] : <String>[]` を回す `for` の読み)は、`[k]` では消えないので、`internal/taint/seqdart.go` の `fewElements` で外した: 回すコレクションが、関数の中で作った要素が高々 1 つのリテラルの φ なら、どれであっても順は無い。
- 測った数(rivus-bench v0.8.0): 既定のフラグで `match` 239 → 248、`match_caveat` 30 → 21。`-numeric-taint` 付きで `match` 526 → 544、`match_caveat` 60 → 42。combos は各文脈で `match` 178 → 185、`match_caveat` 21 → 14。ほかの行、呼び出しの数は動いていない。テストは `testdata/dart/cases/litcells`(`cmd/rivus/dart_litcells_test.go`)。

#### 直したこと: K3・K4・M(G18、00226)

- `extractor/dart/lib/elemidx.dart`: K1・K2 と同じ仕組み(関数の中で作って外に出ないリスト)を 3 つに延ばした。
  - K3: `_litCells` が spread `...a`・`...?b` を受ける。`a` が、同じ関数の `final a = [...]`(要素が全部ふつうの式で 8 個以下、読みは `a[k]`・`first`・`last` と spread だけ)なら、新しいリストの位置 `ずれ + k` に、`a[k]` を読んで書く(`_collection` が `index_load`・`index_store` を `Index` つきで出す)。長さが分からない元(引数、呼び出しに渡す、別の式)の spread は、今のまま 1 つの `[]`。そのあとに `if`・`?x`・`for` の要素が 1 つ続く形も位置が決まる。
  - K4: `if (l case [..., ...var rest, ...])` で `l` が上の形のリテラルなら、`rest` を新しいリスト(`alloc`)にして、`rest[k]` を元の `l[k + 前の要素の数]` として書く(`patterns.dart`)。長さが分からないときは、今のまま `view` の `copy`。
  - M: `Set` のリテラル(要素が全部ふつうの式で 8 個以下、`first`・`last` だけで読む)の要素に、式ごとのセルを付ける(`_setCells`)。`first`・`last` は `dart:core` のモデルのままで、全部のセルを読む(合流。`[k]` のセルだけなので注は付かない)。`for (x in s)` などほかの読みがあれば付けない。
- 測った数(rivus-bench v0.10.0。手元の Darwin/arm64): 既定のフラグ(`-numeric-taint` なし)で `match` 249 → 254、`match_caveat` 20 → 15。`-numeric-taint` 付きで `match` 546 → 556、`match_caveat` 40 → 30。combos は各文脈で、`-numeric-taint` 付きで `match` 346 → 352、`match_caveat` 26 → 20、既定のフラグ(`flow_default`)で `match` 160 → 163、`match_caveat` 13 → 10。`silent_miss`・`false_positive` は 0 のまま、対照の行は動いていない。動いたのは `spread-all`・`spread-aware`・`rest-take`・`set-first`・`set-last`(と `-string`)。テストは `testdata/dart/cases/litcells`(`cmd/rivus/dart_litcells_test.go`)に足した。注が外れる形(`*N`)と、残る形(元のリストが外に出る、長さが分からない、`Set` を `for` で読む。`*U`)、位置が違えば流れない形(`*C`)。

#### 直したこと: E1(G18、00229)

- `extractor/dart/lib/elemidx.dart`: map のリテラルの定数の整数のキーごとにセル(`Index` = k+1、keyed の `index_store`)を付け、そのキーを読む形に同じ `Index` を付ける。セルを分けるのは、`_mapCells` が次を全部満たすときだけ(Go の `mapelem.go` と同じ考えで、いちばん狭い形)。
  - リテラルの要素が全部 `key: value` で、キーが全部違う `int` のリテラル(0 以上 8 未満。8 個以下)。
  - リテラルが、同じ関数の `final m = {…}`(または `var`)の値で、`m` の使いが `m[k]`(`k` は定数。書き込みでない)と、`if (m case {k: …, …})` の全体のパターン(キーが全部定数)だけ。書き込み(`m[k] = v`、ループの中も)、`remove` などのメソッド、ほかの呼び出しへの引数、返す、閉包が捕まえる、定数でないキーの読み、別のキーの読みがあれば、その map は今のまま `[]` と注。
  - 読みの側は、`_mapOf` が同じ変数の宣言からリテラルを見つけ、同じ `_mapCells` で決める(`exprs.dart` の `m[k]` は `_readElem`、`patterns.dart` の map パターンは `_caseValue`)。書き込みを認めないので、Go の「書き込みが読みに届く道」の分析は要らない。
- 測った数(rivus-bench v0.13.0。手元の Darwin/arm64、Dart の行だけ): `-numeric-taint` 付き(`gmake bench-flow` と同じフラグ)で `match` 556 → 560、`match_caveat` 30 → 26(`mappat-key`・`mapentry-value` の int と string の 4 行)。既定のフラグ(`BENCH_FLOW_FLAGS=default`。string の行だけ)で `match` 254 → 256、`match_caveat` 15 → 13(`mappat-key-string`・`mapentry-value-string`)。combos は各文脈で、`-numeric-taint` 付きの `match` が 352 → 356(`call` 系 188 → 190 など)、`match_caveat` は 20 → 16・11 → 9、既定のフラグ(`flow_default`)で `match` 163 → 165、`match_caveat` 10 → 8。`silent_miss`・`false_positive`・呼び出しの `extra` は動かず、L の行(`entry-value`・`map-value`)と対照の行も動いていない。
- テストは `testdata/dart/cases/litcells/lib/mapcells.dart`(`cmd/rivus/dart_litcells_test.go` が `litcells.dart` と一緒に読む)。注が外れる形(リテラルと map パターン、`m[k]` の定数の読み、`if` の要素の中の map パターン)、別のキーを読めば流れない形、残る形(リテラルや読みの定数でないキー、同じキーが 2 つ、`int` でないキー、8 以上のキー、書き込み、ループで書く、`remove`、呼び出しに渡す、パターンのあとに定数でないキーで読む)。
- 残る穴: 書き込み(`m[k] = v`)のある map と、`switch` で map パターンに合わせる形は、まだ分けない。

#### 直したこと: F2(G18、00230)

- `internal/taint/seqdart.go`: `genYields` が、ループの外の `yield*`(`iter.start` / `iter.next` のあとの `index_store`)を、その先のジェネレータの `genYields` の値として数える(`yield` と組なら足す)。先は、静的な呼び(`Static`)か、候補が 1 つに決まる関数値の呼び(`outer` が捕まえた局所関数 `inner` など)の結果を `iter.start` に渡しているときだけ。呼び先が決まらない、ループの中、再帰(数えている最中の関数に戻る。-1 を仮に置く)、先が -1 のときは、今までどおり -1 で注が残る。同じ呼び先の決め方を、`yield*` の `iter.next` の注(`singleElement`)にも使う(`outer` の本体の注が外れるのに要る)。
- 測った数(rivus-bench v0.13.0。手元の Darwin/arm64、Dart の行だけ): `-numeric-taint` 付き(`gmake bench-flow` と同じフラグ)で `match` 560 → 562、`match_caveat` 26 → 24(`yield-star-value` の int と string)。既定のフラグ(`BENCH_FLOW_FLAGS=default`。string の行だけ)で `match` 256 → 257、`match_caveat` 13 → 12(`yield-star-value-string`)。直しは既定のフラグでも効く。combos は各文脈で、`-numeric-taint` 付きの `match` が 356 → 358、`match_caveat` 16 → 14、既定のフラグ(`flow_default`)で `match` 165 → 166、`match_caveat` 8 → 7。`silent_miss`・`false_positive` は 0 のまま、`rows.tsv` を行ごとに比べて動いたのは `yield-star-value`(と `-string`)の 2 行(既定のフラグは 1 行)だけ。
- テストは `internal/taint/seqdart_test.go`(`TestDartGeneratorYields` に、1 つの `yield*`、`yield*` の `yield*`、`yield` と `yield*` の組、ループの中、再帰(自分、2 つの関数で互いに)、ループの `yield` のジェネレータ、ジェネレータでない呼び先)と `testdata/dart/cases/seqorder`(`cmd/rivus/dart_seqorder_test.go`。外れる形 `yieldStarN`、残る形 `yieldAndStarU`・`yieldStarLoopU`・`yieldStarRecursiveU`・`yieldStarUnknownU`)。

#### 直したこと: O(G18、00225)

- `extractor/dart/lib/exprs.dart`: `ImplicitCallReference`(`final String Function(String) f = o;`)を、`o` を式にしたうえで `o.call` の tear-off と同じ束縛したメソッドの関数(`Box.call$bound`)として書く。`f(a)` の呼び先は分かるようになり、`unresolved_callee` は付かない。フィクスチャの `unsupported_construct`(`ImplicitCallReferenceImpl`)は 5 か所(79・125・166・207・248 行)とも消えた(上の表の「5 か所も」は、このフィクスチャで数えて 5 か所)。
- 束縛したメソッドの関数の位置を、Go の `F$bound` と同じに、束ねるメソッドの宣言の位置にした(そのメソッドのファイルを読んでいないとき(SDK)は、今までどおり tear-off の位置)。中のメソッドの呼び出しは、ソースに書かれていないので位置を持たない。tear-off の位置のままだと、rivus-bench の呼び出しの行(`f(1)` → `Box.call`)に合わず、`implicit_no_edge` と `extra` が 2 つずつ増えた。この変更は Dart の tear-off の全部に効く。
- 測った数(rivus-bench v0.8.0): 既定のフラグで `match` 248 → 249、`match_caveat` 21 → 20。`-numeric-taint` 付きで `match` 544 → 546、`match_caveat` 42 → 40(動いたのは `call-through-ref` と `call-through-ref-string`)。呼び出しは `implicit_edge` 82 → 84(`fixture.dart:80:14` と `82:9` の `Box.call`)で、`extra` は 15 のまま。combos は各文脈で `match` 185 → 186、`match_caveat` 14 → 13、`implicit_edge` 86 → 88。テストは `testdata/dart/cases/implicitcallref`(`cmd/rivus/dart_implicit_call_ref_test.go`)。

#### R. 組み合わせの `ret` の向きだけに出る注(00248。**直した**: G18 PR 4/4、00250、#1016)

元の行(`fixtures/dart`)には出ず、組み合わせ(`combos/dart/return`)の `assertstatement` の `assert-message` が、8 つの文脈の全部で `match_caveat`(`access_path_truncated`、1 行ずつ。`-numeric-taint` の int の行)になる。`arg` の向きの組み合わせにも、元の行にも無い。**注は、経路の伸びを切った印で、流れは本物**(`assert(…, ctxSrc)` が失敗して `catch` した `e.message` を返す流れは、本当にある)。

- 注の位置: `x = e.message as int;`(`ctxCallE` の 21:11。文脈ごとに同じ文)の「read field」の 1 か所。`internal/taint/state.go` の `collect` が、関数の引数の記号の要素(`Param`)の経路に、読む経路の続きを足して `pathTrunc` で切るところ。具体の source の要素は切らない作りなので、関数の要約に引数の記号が入る戻り値の向きの行にだけ出る。
- **K を上げても消えない**: `-k 4`・`-k 5`・`-k 6` で同じ注が `e/*/*/*/*`・`e/*/*/*/*/*`・… と毎回切れる。K=3 の深さが足りないのではなく、経路が回ごとに伸びる。
- 切り分け(`assertstatement` の `ctxCallE` の本体だけを変えて、同じ規則で走らせた): 型つきの `on AssertionError catch (e)` と `e.message` の読みの両方があるときだけ出る。`throw ctxSrc` を `catch (e)` で `e as int` と受ける形、`(e as dynamic).message`、`on int catch (e)` では出ない。`assert(false, ctxSrc)` でも出る(`d()` や `&&` は関係ない)。
- 原因の見立て: `internal/taint/transfer.go` の `OpExceptionValue` が、ハンドラの値に、投げた値を 2 通りの形で入れる(`excRoot` の本体と、箱の中の `excRoot/*`。「`e as T` でも `e.field` でも読める」ため)。**この 2 つ目のコピーを外して作った rivus では、8 文脈の注が全部消え、8 つの流れは残った**(測った。ただし、外すと見逃しになる形がありうるので、これは直しではなく原因の確認)。どこで経路が回ごとに伸びるか(`/*` を足す命令の連なり)までは追っていない。
- **直したこと(#1016)**: `transfer.go` の `OpExceptionValue` の 2 つ目のコピー(`excRoot/*` を `e` へ)が、箱の外(`excRoot` の `""` のセル)にある引数の記号の要素(`Param`)を `/*` で延ばして持ち込んでいた。投げた値が箱に入るのは `pointerLike` のとき(`OpThrow`)だけなので、箱の外の記号の要素の `/*` は、箱の中の物ではない。`state.inBox` を立てて `copyLoc` が、その要素を持ち込まないようにした(箱の中の要素と、1 つ目のコピーは今までどおり)。測った結果(rivus-bench v0.13.0、Dart、`-numeric-taint` あり): 組み合わせの `ret` の `assertstatement` `assert-message` の 8 文脈の `match_caveat` が `match` になり(8 行)、元の行・`arg`・既定のフラグ・呼び出しは同じ。例外のテスト `TestThrownObjectFieldsReachTheHandler`(`on T catch (e)` の `e.field`、動的、呼び先の `throw`)は通り、`assert` の `e.message` のテスト(`TestAssertMessageFlowHasNoPathCut`)を足した。
- 直す案だった(未検証。上の「直したこと」で直した): 2 つ目のコピーを、投げた値が箱に入るとき(`OpThrow` の `pointerLike`)だけに限る、または記号の要素が `/*` を足し続けないようにする。`on T catch (e)` の `e.field` が見逃しにならないことを、例外のテスト(`cmd/rivus` の `catch` の形)で確かめてから決める。
- 動く行: 組み合わせの Dart の `ret` の 8 文脈で 1 行ずつ = 8 行(`match_caveat` → `match` の見込み)。元の行は動かない。`scripts/benchcmp/README.md` の「注意つきの行の原因ごとの照合」の 5 に、Go の E6・E7・Q と一緒に書いた。
- 測り方: rivus 6c495e8c、rivus-bench v0.13.0(`b5b2007b`)、Dart の extractor はこのソースから作ったもの。`rules.dart.yaml` と `-numeric-taint` 付き(`gmake bench-flow` と同じフラグ)の `rivus analyze -detail summary` を、`combos/dart/return/fixtures/assertstatement`(rivus-bench の `fixtures/dart/pubspec.yaml` の `rivus_bench_rt` の path を直したワークスペースに置いたもの)に直接かけた。既定のフラグ(`-numeric-taint` なし)の組み合わせは、`ret` に文字列の行が無いので無い。

### 前の 38 行(v0.2.0)から動いた行

前の記録(下の「前の数」、`-numeric-taint` 付きの int の行だけで 38 行)と比べた。

- `match` になった 11 行: A の 6 行(`yield-value`、`async-star-yield`、`sync-star-yield`、foreachpartswithdeclaration `await-for-elem`、`foreachpat-second`、`declared-element`。`internal/taint/seqdart.go` の 1 要素のコレクション)、C の 4 行(`listpat-second`、`list-first`、`list-second`、`assignvar-swap`。G15 の Dart の `[k]`)、`dynamic_dispatch` の `factory-arg-field`(G17 の呼び先の候補の絞り込みのあと。どの PR で外れたかは確かめていない)。
- 増えた 3 行(rivus-bench v0.2.0 のあとの版で足された行): ifelement--case `case-bind`(K1)、forelement--for-pattern `for-pattern-bind`(K2)、prefixedidentifier `prefixed-static`(P)。
- 38 − 11 + 3 = 30(int の行。string の行も同じ 30 行)。
- 前の分け方との対応: 前の A の残り(`yield-star-value`)→ F2、B → F1、D → K1〜K4(と増えた 2 行)、E → E1(定数のキー 2 行)と L(動的なキー 2 行)、F → L、G → M。`unresolved_callee` → O、`global_var` → P、`dynamic_dispatch` の `invoke-arg` → I。

### 数が動いたら

上の測り方で `rows.tsv` の `lang = dart` の `class` が `match_caveat` / `uncertain_miss` / `uncertain_false_positive` の行を取り出し、`BENCH_ANALYSIS_DIR` の `<fixture>.analysis.json` で、その行の関数を sink に持つ finding の `uncertainties` を見る。

## 前の数: rivus-bench v0.2.0 の 38 行(rivus 7dbd460c)

以下は、G5・v0.2.0 のころの記録のまま(数と分け方は、そのときのもの)。今の数は上の節。

> **更新(手順 3: A の注を外した)**: A の 7 行のうち 6 行(yield-value、async-star-yield、sync-star-yield、await-for-elem、foreachpat-second、declared-element)は、`internal/taint/seqdart.go` が注を外して `match` になった。今の Dart は `match` 281、`match_caveat` 34(`baseline.json`)。yield-star-value(#4)だけが、`yield*` を追わない(外せない)ので `match_caveat` のまま。以下の 38 行の表と位置は、外す前に測ったもの。`0:0` だった注には、実際の位置(ループの `for` の位置、ジェネレータの本体の位置)が付くようになった(PR 1/2。注の数は同じ。これまで 0:0 でまとまっていた注が、別の位置の注になる)。

- 測った rivus: 7dbd460c(作業ツリーは clean)
- rivus-bench: v0.2.0(`5c4aa164`、`scripts/bench/rivus-bench.version`)
- 数: `BENCH_LANGS=dart bash scripts/bench/flow.sh` の `rows.tsv` で、Dart の `class = match_caveat` は 38 行(match 271、silent_miss 2、false_positive 0。`scripts/bench/baseline.json` と同じ)。ほかは control_ok 213、implicit_not_reported 71、implicit_reported 3、uncertain_miss 4(`uncertain-miss.md`)。

この文書は、38 行それぞれの uncertainty の種類と原因を、行ごとに書く。解析は直さない。直し方は案として書く。

### 確かめ方

- `scripts/bench/flow.sh` が通す `-numeric-taint` つきで測った(benchcmp は常に `-numeric-taint` を渡す)。**既定のフラグ(`-numeric-taint` なし)では測っていない**(フィクスチャの値が `int` なので、既定では数値で止まって流れが出ない)。
- Dart の extractor は、この rivus のソースから `dart compile exe` したものを `RIVUS_DART_EXTRACTOR` で渡した(PATH にある古い `rivus-dart` は IR の schema が違い、動かない)。
- 行は `rows.tsv` の `lang = dart`、`class = match_caveat`。付いた注と位置は、同じフラグ・同じ規則(`scripts/benchcmp/rules.dart.yaml`)でフィクスチャごとに `rivus analyze -detail summary` を走らせ、その行の関数の finding の `uncertainties` を読んだ(行:桁)。`0:0` は注に位置が入っていないこと。1 つのフィクスチャに複数の関数があるので、位置の一覧には隣の関数のものも混じる。表には、その行の関数のものだけを書いた。
- 前の記録(rivus-bench `0b5b654`、13 行)にあった 13 行は、v0.2.0 でも同じ行・同じ注・同じ位置で付いている(下の「前からある 13 行」)。

### 結論

- 38 行 = 要素の注(`container_element_imprecision`)34 行 + `dynamic_dispatch` 2 行 + `unresolved_callee` 1 行 + `global_var` 1 行。
- v0.2.0 で増えた 25 行(13 → 38)は、要素の注 22 行と、`dynamic_dispatch` 1 行(`invoke-arg`)、`unresolved_callee` 1 行(`call-through-ref`)、`global_var` 1 行(`top-level-write-read`)。
- 要素の注 34 行は、同じ理由ではなく、原因が 7 つに分かれる(A〜G。下の表)。注が正しいもの 23 行(B・D・E・F・G)、要らないもの 7 行(A)、`[k]` を IR に足せば外れるもの 4 行(C)。
- 呼び先の解決が原因の行は 3 行(`factory-arg-field` と `invoke-arg` は候補が 2 つあって 1 つに絞れない `dynamic_dispatch`、`call-through-ref` は呼び先が分からない `unresolved_callee`)。`unmodeled_library_call` の行は無い。

### 38 行の一覧

| 種類 | 行数 |
| --- | ---: |
| `container_element_imprecision`(要素の注) | 34 |
| `dynamic_dispatch`(候補が 2 つ) | 2 |
| `unresolved_callee`(呼び先が分からない) | 1 |
| `global_var`(パッケージ変数の読み) | 1 |

#### 要素の注 34 行: 7 つの原因

コレクションの要素を通る流れで、どの要素かを区別できない(Dart の IR に定数インデックス `[k]` が無く、`index_load` / `index_store` が要素を `[]` にまとめる。`elemidx.go` は Go のみ)ために付く。注の文言は「the elements of the container are not told apart, and writes through other references to it are not followed」。

| # | 原因 | 注は | 行(fixture と id) | 行数 |
| --- | --- | --- | --- | ---: |
| A | N の形: 1 回しか `yield` / 書き込みをせず、`for` は全部の要素を見るだけ(順番が結果に効かない) | 要らない(yield-star-value 以外の 6 行は外した) | blockfunctionbody--async-star(async-star-yield)、blockfunctionbody--sync-star(sync-star-yield)、yieldstatement--yield(yield-value)、yieldstatement--yield-star(yield-star-value)、foreachpartswithdeclaration(await-for-elem)、foreachpartswithpattern(foreachpat-second)、declaredidentifier(declared-element) | 7 |
| B | U の形: ループが `x = e` と上書きし、`break` で止まりうる。どの要素が `x` に残るかが順番で決まる | 正しい | foreachpartswithidentifier(foreachid-first、foreachid-second)、forstatement--for-in(forin-first、forin-second)、forstatement--await-for(awaitfor-first、awaitfor-second) | 6 |
| C | 定数の位置(`l[0]`、`l[1]`、パターンの位置)で、リテラルとの対応が取れる | 外せる(`[k]` を IR に足せば) | listpattern(listpat-second)、listliteral(list-first、list-second)、assignedvariablepattern(assignvar-swap) | 4 |
| D | 要素の位置が、条件・個数・長さで動く(コレクションの `if` / `for` / `...` / `?x`、リストパターンの `...rest`)。`l.last` や `rest[0]` で読む | 正しい(`[k]` だけでは直らない) | ifelement--if(ifel-skip、ifel-then)、spreadelement(spread-all、spread-aware)、forelement--for-3(for-3-body、for-3-body-second)、forelement--for-in(for-in-elem)、forelement--await-for(await-for-elem)、nullawareelement(null-aware-elem)、restpatternelement(rest-take) | 10 |
| E | map の定数キー、または動的なキー(`m[k & 1]`、`{k & 1: a}`)。map はキーごとのセルを持たない | 正しい | mappattern(mappat-key)、mappatternentry(mapentry-value)、mapliteralentry(entry-value)、setormapliteral--map(map-value) | 4 |
| F | 動的なインデックス `l[k & 1] = a` | 正しい | assignmentexpression--index(index-store) | 1 |
| G | `Set` の `first` / `last`(`{a, b}` の要素に位置のセルが無い) | 正しい | setormapliteral--set(set-first、set-last) | 2 |

(A 7 + B 6 + C 4 + D 10 + E 4 + F 1 + G 2 = 34。)

##### 行ごとの注の位置

「注の位置」は、`rivus analyze` の finding の `uncertainties`(行:桁)。ソースは `fixture.dart`。

| 原因 | fixture / id | 注の位置と、その命令 |
| --- | --- | --- |
| A | blockfunctionbody--async-star / async-star-yield | 30:3 `yield v`、0:0(`await for` の読み) |
| A | blockfunctionbody--sync-star / sync-star-yield | 32:3 `yield v`、0:0(`for` の読み) |
| A | yieldstatement--yield / yield-value | 43:5 `yield v`、0:0 |
| A | yieldstatement--yield-star / yield-star-value | 53:5 `yield v`、57:5 `yield* inner(v)`、0:0 |
| A | foreachpartswithdeclaration / await-for-elem | 22:3 `yield v`、0:0 |
| A | foreachpartswithpattern / foreachpat-second | 19:14 `final l = [(10, source())]`、0:0 |
| A | declaredidentifier / declared-element | 30:20 `for (final x in [a])`、0:0(1 要素のリストを回して `r = x`) |
| B | foreachpartswithidentifier / foreachid-first | 23:14 `for (e in [source(), 20])`、0:0 |
| B | foreachpartswithidentifier / foreachid-second | 35:18 `for (e in [10, source()])`、0:0 |
| B | forstatement--for-in / forin-first | 22:20 `for (final e in [source(), 20])`、0:0 |
| B | forstatement--for-in / forin-second | 36:24 `for (final e in [10, source()])`、0:0 |
| B | forstatement--await-for / awaitfor-first | 24:3 `yield a`、0:0(`yield a; yield b` の 2 回) |
| B | forstatement--await-for / awaitfor-second | 46:3 `yield b`、0:0 |
| C | listpattern / listpat-second | 22:18 `[10, source()]`、24:18 `[_, var x]` |
| C | listliteral / list-first | 43:14 `[a, b]`、44:8 `l[0] * 2 + l[1]` |
| C | listliteral / list-second | 52:17 `[a, b]`、53:8 |
| C | assignedvariablepattern / assignvar-swap | 25:13 `[b, a]`、25:4 `[a, b] = ...` |
| D | ifelement--if / ifel-skip | 66:14 `[source(), if (c >= 0 && d()) 20]`(`l.last`) |
| D | ifelement--if / ifel-then | 58:37 `[10, if (c >= 0 && d()) source()]`(`l.last`) |
| D | spreadelement / spread-all | 47:14 `[source()]`、50:14 `[...a, ...?b]`、51:8・51:13 `l[0] + l[1]` |
| D | spreadelement / spread-aware | 57:14、59:20、60:8、60:13(同じ形) |
| D | forelement--for-3 / for-3-body | 35:45 `[0, for (var i = 0; i < 1; i++) a + b]`(`l.last`) |
| D | forelement--for-3 / for-3-body-second | 44:45(同じ形) |
| D | forelement--for-in / for-in-elem | 37:32 `c >= 0 && d() ? [a] : <int>[]`、0:0、38:38 `[0, for (final x in src) x]`(`l.last`) |
| D | forelement--await-for / await-for-elem | 33:3 `yield v`、0:0、40:64 `[await for (...) x]`、41:8 `l[0]` |
| D | nullawareelement / null-aware-elem | 44:17 `[0, ?n]`(`l.last`) |
| D | restpatternelement / rest-take | 22:18 `[10, source()]`、25:10 `rest[0]`(`[_, ...var rest]`) |
| E | mappattern / mappat-key | 22:21 `{1: 10, 2: source()}`、24:15 `{2: var v}` |
| E | mappatternentry / mapentry-value | 22:21、24:15(同じ形) |
| E | mapliteralentry / entry-value | 50:14 `{0: a, 1: 1}`、51:8 `m[k & 1]` |
| E | setormapliteral--map / map-value | 52:14 `{k & 1: a, 2: 5}`、53:8 `m[0]` |
| F | assignmentexpression--index / index-store | 29:3 `l[k & 1] = a`、30:13 `l[0]` |
| G | setormapliteral--set / set-first | 43:19 `<int>{a, b}`(`s.first * 2 + s.last`) |
| G | setormapliteral--set / set-last | 52:22(同じ形) |

##### 原因ごとの説明

- **A(7 行、注は要らない)**: `yield` は 1 回で、`for` / `await for` の本体は `r = x` とスカラーを上書きするか、読んだ値をシンクに渡すだけで、コンテナに書かない。全部の要素を和集合で見るだけなので、順番にも位置にも結果が依らない。declared-element は 1 要素のリスト(`[a]`)を回す。不確かに見せているだけで、Go の N の形(`element-notes.md` の「順の注」)と同じ。
- **B(6 行、注は正しい)**: ループの本体が毎回 `x = e` と(または `e` に直接)上書きし、`d()` で `break` する。何周目で止まるかで、`x`(または `e`)に残る要素が変わる。first は 1 番目の要素が、second は 2 番目の要素が、止まらなければ残る。順番が結果に効く U の形で、注は言っていることのとおり。
- **C(4 行、`[k]` で外せる)**: `[a, b]` の位置 0 と 1、`[_, var x]`、`[a, b] = [b, a]` は、どれも定数の位置で、書いた要素と読む要素が同じセル。Dart のフロントエンド(`extractor/dart`)が定数の位置を IR に出し、`elemidx.go` が Dart も扱えるようにすれば外せる(案。この文書では直さない)。
- **D(10 行、注は正しい)**: 要素が何番目になるかが、実行時の条件(`if`、`?n` が null か)・個数(`for`)・元のリストの長さ(`...a`、`...rest`)で決まる。`l.last` と `rest[0]` は位置を言うが、`[k]` だけでは決まらない。直すには、位置を条件ごとに持つか、`last` や spread 後の位置のずれを別に扱う必要がある。forelement の 4 行(`for-3-body`、`for-3-body-second`、`for-in-elem`、`await-for-elem`)は、`for` が何回回るかで位置が決まる。
- **E(4 行、注は正しい)**: map のキーごとのセルは、Go でも持たない(`element-notes.md` の B)。mappat-key、mapentry-value は定数キー(`{2: var v}`)、entry-value と map-value は動的なキー(`k & 1`)。
- **F(1 行、注は正しい)**: `l[k & 1] = a` の `k & 1` は、定数ではない。書く要素が 0 か 1 かが分からないので、`l[0]` を読んでも同じ要素とは言えない。
- **G(2 行、注は正しい)**: `Set` は要素にインデックスのセルを持たない。`s.first` / `s.last` は挿入順で、どの要素かは位置の言葉でしか言えない。

#### `dynamic_dispatch` 2 行

| 行 | 注の位置 | 候補 | 原因 |
| --- | --- | --- | --- |
| constructordeclaration--factory / factory-arg-field(`flow_factory_arg_field`) | 48:22 `Shape(a).n` | `Circle.n`、`Square.n`(2) | `abstract class Shape { int get n; }` を `Circle` と `Square` が `final int n;`(暗黙のゲッター)で実装する。`Shape(a).n` は 2 つのどちらかを呼ぶので static にならず、`dynamic_dispatch` が付く。2 つの候補が値を運ぶことは流れとして見えている。呼び先の解決の失敗ではなく、2 つのサブクラスがあるという事実。 |
| functionexpressioninvocation / invoke-arg(`flow_invoke_arg`) | 36:16 `(g)(a)` | `flow_invoke_arg$1`、`flow_invoke_arg$2`(2) | `g = c >= 0 && d() ? f1 : f2` で、`(g)(a)` の呼び先が 2 つの関数リテラルのどちらかになる。同じく、候補が 2 つで static にならない。2 つとも値を運ぶ(`x + 1`、`x + 2`)ので、流れは見えている(match)。 |

どちらも、注が消えるのは、候補を 1 つに絞れたとき、または Dart でも複数の候補の注を別に扱うと決めたとき。

#### `unresolved_callee` 1 行

- implicitcallreference / call-through-ref(`flow_call_through_ref`): 126:14 `f(a)` に `unresolved_callee`(「the called function is not known」)。`final int Function(int) f = o;`(`o` は `call` を持つ `Fx`)は、`o` から関数の型への暗黙のコール参照で、extractor がこの構文(`ImplicitCallReferenceImpl`、125:31)を式にできず `unsupported_construct` を出す。そのために `f` の呼び先が分からない。同じ関数の finding の `uncertainties` には `unresolved_callee` が付き、全体の `uncertainties` には `unsupported_construct` も付く。流れは `a` が `r` に渡る形で出ている(match)ので、注は流れを隠さないが、呼び先は解けていない。直すのは extractor 側(暗黙のコール参照を、`Fx.call` の呼び出しに展開する)で、この文書の範囲の外。

#### `global_var` 1 行

- toplevelvariabledeclaration / top-level-write-read(`flow_top_level_write_read`): 30:13 `final r = topflow_top_level_write_read;` に `global_var`(「the value is read from the package variable ...」)。パッケージ変数 `topflow_top_level_write_read` に `a` を書いて読み戻す。候補は書き手の 2 つ(`flow_top_level_write_read`、初期化子 `topflow_top_level_write_read$init`)。ほかの関数が書くかは、閉じた世界のこの範囲で見ているだけで、パッケージ変数は共有の状態なので、注が付く。流れそのものは出ている(match)。

### 前からある 13 行(0b5b654 の記録との照合)

前の記録の 13 行は、v0.2.0 で、同じ行・同じ uncertainty の種類・同じ注の位置で付いている。照合した位置:

| 行 | 前の記録 | いま |
| --- | --- | --- |
| async-star-yield / sync-star-yield | 30:3 / 32:3 | 同じ |
| yield-value / yield-star-value | 43:5 / 53:5、57:5 | 同じ |
| await-for-elem(foreachpartswithdeclaration) | 22:3 | 同じ |
| foreachpat-second | 19:14 | 同じ |
| listpat-second | 22:18、24:18 | 同じ |
| mappat-key | 22:21、24:15 | 同じ |
| spread-all / spread-aware | 47:14、50:14、51:8、51:13 / 57:14、59:20、60:8、60:13 | 同じ |
| ifel-then / ifel-skip | 58:37 / 66:14 | 同じ |
| factory-arg-field | `dynamic_dispatch` 候補 2 | 同じ(48:22、`Circle.n` と `Square.n`) |

分類は前の記録(N の形 6 + `[k]` で直る 1 + `[k]` だけでは直らない 5 + `dynamic_dispatch` 1)と同じで、いまの A の 6 行(declared-element を除く)、C の 1 行(listpat-second)、D の 4 行(ifel 2、spread 2)と E の 1 行(mappat-key)、`dynamic_dispatch` 1 行に当たる。

### 履歴: 最初の版から 13 行までの 6 行

最初の版(rivus f994a661)は 19 行だった。6 行が消えたのは、G1(候補が 1 つのインスタンスメンバの呼び出しを static にする)、G3(本体の無いコンストラクタ)、G4(primary constructor)による。`unmodeled_library_call` と `unresolved_callee` の行は、そのとき 0 になった。`unresolved_callee` の行は、v0.2.0 で `call-through-ref` が入って 1 行になった(上の節)。G2(抽象ゲッターの実装が、サブクラスのフィールドの暗黙のゲッターで、メソッドの実装に数えられない)は、factory-arg-field を `no implementation is known`(候補 0)から、`call through an interface or function value`(候補 2)に変えた。

### ほかの文書との関係

- 要素の注 34 行の分け方(A〜G)は、`element-notes.md` の「Dart(34 行)」の表と同じで、そこに Go の原因表(A〜J)との対応(C は Go の A、E は Go の B など)が書いてある。
- `uncertain_miss`(Dart 4 行)は `uncertain-miss.md`。この 38 行には入らない。
