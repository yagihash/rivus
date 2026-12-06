# Dart の「正しく検出(注意つき)」38 行: 原因ごとの一覧

> **更新(手順 3: A の注を外した)**: A の 7 行のうち 6 行(yield-value、async-star-yield、sync-star-yield、await-for-elem、foreachpat-second、declared-element)は、`internal/taint/seqdart.go` が注を外して `match` になった。今の Dart は `match` 281、`match_caveat` 34(`baseline.json`)。yield-star-value(#4)だけが、`yield*` を追わない(外せない)ので `match_caveat` のまま。以下の 38 行の表と位置は、外す前に測ったもの。`0:0` だった注には、実際の位置(ループの `for` の位置、ジェネレータの本体の位置)が付くようになった(PR 1/2。注の数は同じ。これまで 0:0 でまとまっていた注が、別の位置の注になる)。

- 測った rivus: 7dbd460c(作業ツリーは clean)
- rivus-bench: v0.2.0(`5c4aa164`、`scripts/bench/rivus-bench.version`)
- 数: `BENCH_LANGS=dart bash scripts/bench/flow.sh` の `rows.tsv` で、Dart の `class = match_caveat` は 38 行(match 271、silent_miss 2、false_positive 0。`scripts/bench/baseline.json` と同じ)。ほかは control_ok 213、implicit_not_reported 71、implicit_reported 3、uncertain_miss 4(`uncertain-miss.md`)。

この文書は、38 行それぞれの uncertainty の種類と原因を、行ごとに書く。解析は直さない。直し方は案として書く。

## 確かめ方

- `scripts/bench/flow.sh` が通す `-numeric-taint` つきで測った(benchcmp は常に `-numeric-taint` を渡す)。**既定のフラグ(`-numeric-taint` なし)では測っていない**(フィクスチャの値が `int` なので、既定では数値で止まって流れが出ない)。
- Dart の extractor は、この rivus のソースから `dart compile exe` したものを `RIVUS_DART_EXTRACTOR` で渡した(PATH にある古い `rivus-dart` は IR の schema が違い、動かない)。
- 行は `rows.tsv` の `lang = dart`、`class = match_caveat`。付いた注と位置は、同じフラグ・同じ規則(`scripts/benchcmp/rules.dart.yaml`)でフィクスチャごとに `rivus analyze -detail summary` を走らせ、その行の関数の finding の `uncertainties` を読んだ(行:桁)。`0:0` は注に位置が入っていないこと。1 つのフィクスチャに複数の関数があるので、位置の一覧には隣の関数のものも混じる。表には、その行の関数のものだけを書いた。
- 前の記録(rivus-bench `0b5b654`、13 行)にあった 13 行は、v0.2.0 でも同じ行・同じ注・同じ位置で付いている(下の「前からある 13 行」)。

## 結論

- 38 行 = 要素の注(`container_element_imprecision`)34 行 + `dynamic_dispatch` 2 行 + `unresolved_callee` 1 行 + `global_var` 1 行。
- v0.2.0 で増えた 25 行(13 → 38)は、要素の注 22 行と、`dynamic_dispatch` 1 行(`invoke-arg`)、`unresolved_callee` 1 行(`call-through-ref`)、`global_var` 1 行(`top-level-write-read`)。
- 要素の注 34 行は、同じ理由ではなく、原因が 7 つに分かれる(A〜G。下の表)。注が正しいもの 23 行(B・D・E・F・G)、要らないもの 7 行(A)、`[k]` を IR に足せば外れるもの 4 行(C)。
- 呼び先の解決が原因の行は 3 行(`factory-arg-field` と `invoke-arg` は候補が 2 つあって 1 つに絞れない `dynamic_dispatch`、`call-through-ref` は呼び先が分からない `unresolved_callee`)。`unmodeled_library_call` の行は無い。

## 38 行の一覧

| 種類 | 行数 |
| --- | ---: |
| `container_element_imprecision`(要素の注) | 34 |
| `dynamic_dispatch`(候補が 2 つ) | 2 |
| `unresolved_callee`(呼び先が分からない) | 1 |
| `global_var`(パッケージ変数の読み) | 1 |

### 要素の注 34 行: 7 つの原因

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

#### 行ごとの注の位置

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

#### 原因ごとの説明

- **A(7 行、注は要らない)**: `yield` は 1 回で、`for` / `await for` の本体は `r = x` とスカラーを上書きするか、読んだ値をシンクに渡すだけで、コンテナに書かない。全部の要素を和集合で見るだけなので、順番にも位置にも結果が依らない。declared-element は 1 要素のリスト(`[a]`)を回す。不確かに見せているだけで、Go の N の形(`element-notes.md` の「順の注」)と同じ。
- **B(6 行、注は正しい)**: ループの本体が毎回 `x = e` と(または `e` に直接)上書きし、`d()` で `break` する。何周目で止まるかで、`x`(または `e`)に残る要素が変わる。first は 1 番目の要素が、second は 2 番目の要素が、止まらなければ残る。順番が結果に効く U の形で、注は言っていることのとおり。
- **C(4 行、`[k]` で外せる)**: `[a, b]` の位置 0 と 1、`[_, var x]`、`[a, b] = [b, a]` は、どれも定数の位置で、書いた要素と読む要素が同じセル。Dart のフロントエンド(`extractor/dart`)が定数の位置を IR に出し、`elemidx.go` が Dart も扱えるようにすれば外せる(案。この文書では直さない)。
- **D(10 行、注は正しい)**: 要素が何番目になるかが、実行時の条件(`if`、`?n` が null か)・個数(`for`)・元のリストの長さ(`...a`、`...rest`)で決まる。`l.last` と `rest[0]` は位置を言うが、`[k]` だけでは決まらない。直すには、位置を条件ごとに持つか、`last` や spread 後の位置のずれを別に扱う必要がある。forelement の 4 行(`for-3-body`、`for-3-body-second`、`for-in-elem`、`await-for-elem`)は、`for` が何回回るかで位置が決まる。
- **E(4 行、注は正しい)**: map のキーごとのセルは、Go でも持たない(`element-notes.md` の B)。mappat-key、mapentry-value は定数キー(`{2: var v}`)、entry-value と map-value は動的なキー(`k & 1`)。
- **F(1 行、注は正しい)**: `l[k & 1] = a` の `k & 1` は、定数ではない。書く要素が 0 か 1 かが分からないので、`l[0]` を読んでも同じ要素とは言えない。
- **G(2 行、注は正しい)**: `Set` は要素にインデックスのセルを持たない。`s.first` / `s.last` は挿入順で、どの要素かは位置の言葉でしか言えない。

### `dynamic_dispatch` 2 行

| 行 | 注の位置 | 候補 | 原因 |
| --- | --- | --- | --- |
| constructordeclaration--factory / factory-arg-field(`flow_factory_arg_field`) | 48:22 `Shape(a).n` | `Circle.n`、`Square.n`(2) | `abstract class Shape { int get n; }` を `Circle` と `Square` が `final int n;`(暗黙のゲッター)で実装する。`Shape(a).n` は 2 つのどちらかを呼ぶので static にならず、`dynamic_dispatch` が付く。2 つの候補が値を運ぶことは流れとして見えている。呼び先の解決の失敗ではなく、2 つのサブクラスがあるという事実。 |
| functionexpressioninvocation / invoke-arg(`flow_invoke_arg`) | 36:16 `(g)(a)` | `flow_invoke_arg$1`、`flow_invoke_arg$2`(2) | `g = c >= 0 && d() ? f1 : f2` で、`(g)(a)` の呼び先が 2 つの関数リテラルのどちらかになる。同じく、候補が 2 つで static にならない。2 つとも値を運ぶ(`x + 1`、`x + 2`)ので、流れは見えている(match)。 |

どちらも、注が消えるのは、候補を 1 つに絞れたとき、または Dart でも複数の候補の注を別に扱うと決めたとき。

### `unresolved_callee` 1 行

- implicitcallreference / call-through-ref(`flow_call_through_ref`): 126:14 `f(a)` に `unresolved_callee`(「the called function is not known」)。`final int Function(int) f = o;`(`o` は `call` を持つ `Fx`)は、`o` から関数の型への暗黙のコール参照で、extractor がこの構文(`ImplicitCallReferenceImpl`、125:31)を式にできず `unsupported_construct` を出す。そのために `f` の呼び先が分からない。同じ関数の finding の `uncertainties` には `unresolved_callee` が付き、全体の `uncertainties` には `unsupported_construct` も付く。流れは `a` が `r` に渡る形で出ている(match)ので、注は流れを隠さないが、呼び先は解けていない。直すのは extractor 側(暗黙のコール参照を、`Fx.call` の呼び出しに展開する)で、この文書の範囲の外。

### `global_var` 1 行

- toplevelvariabledeclaration / top-level-write-read(`flow_top_level_write_read`): 30:13 `final r = topflow_top_level_write_read;` に `global_var`(「the value is read from the package variable ...」)。パッケージ変数 `topflow_top_level_write_read` に `a` を書いて読み戻す。候補は書き手の 2 つ(`flow_top_level_write_read`、初期化子 `topflow_top_level_write_read$init`)。ほかの関数が書くかは、閉じた世界のこの範囲で見ているだけで、パッケージ変数は共有の状態なので、注が付く。流れそのものは出ている(match)。

## 前からある 13 行(0b5b654 の記録との照合)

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

## 履歴: 最初の版から 13 行までの 6 行

最初の版(rivus f994a661)は 19 行だった。6 行が消えたのは、G1(候補が 1 つのインスタンスメンバの呼び出しを static にする)、G3(本体の無いコンストラクタ)、G4(primary constructor)による。`unmodeled_library_call` と `unresolved_callee` の行は、そのとき 0 になった。`unresolved_callee` の行は、v0.2.0 で `call-through-ref` が入って 1 行になった(上の節)。G2(抽象ゲッターの実装が、サブクラスのフィールドの暗黙のゲッターで、メソッドの実装に数えられない)は、factory-arg-field を `no implementation is known`(候補 0)から、`call through an interface or function value`(候補 2)に変えた。

## ほかの文書との関係

- 要素の注 34 行の分け方(A〜G)は、`element-notes.md` の「Dart(34 行)」の表と同じで、そこに Go の原因表(A〜J)との対応(C は Go の A、E は Go の B など)が書いてある。
- `uncertain_miss`(Dart 4 行)は `uncertain-miss.md`。この 38 行には入らない。
