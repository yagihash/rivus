# Dart の「正しく検出(注意つき)」13 行: 原因ごとの一覧

`make bench-flow`(`BENCH_LANGS=dart`)で、rivus-bench 0b5b654(`scripts/bench/rivus-bench.version`)の Dart の行のうち `class = match_caveat` は 13 行ある(ほかは match 120、control_ok 100、implicit_not_reported 25、implicit_reported 2。`scripts/bench/baseline.json` と同じ)。最初の版(rivus f994a661)では 19 行だった。この文書は、いまの 13 行それぞれの uncertainty の種類と原因を、行ごとに書く。

## 結論

- 呼び先の解決が原因の行: **0 行**。残る 13 行は、(1) 要素の注(`container_element_imprecision`)が 12 行、(2) 実装が 2 つある抽象ゲッターの呼び出し(`dynamic_dispatch`)が 1 行である。
- 19 行 → 13 行で消えた 6 行は、G1(候補が 1 つのインスタンスメンバの呼び出しを static にする)、G3(本体の無いコンストラクタ)、G4(primary constructor)で直した。`unmodeled_library_call` と `unresolved_callee` の行は 0 になった。以前の版にあった「`unmodeled_library_call` の 9 行のうちの、分からない 1 行」の件は、この 0 行で解消した(9 行の原因だった G3 と G4 が直り、その種類の uncertainty を持つ行が無くなったため、どの 1 行かを探す必要が無くなった)。
- G2(抽象ゲッターの実装が、サブクラスのフィールドの暗黙のゲッターで、メソッドの実装に数えられない)は、この変更で直した。`constructordeclaration--factory` の行は、`no implementation is known`(候補 0)から、`call through an interface or function value`(候補 2: `Circle.n`、`Square.n`)に変わった。候補が見つかったので、注の理由は「実装が分からない」ではなく「実装が 2 つあり、どちらかは静的に決まらない」になった。この行は `match_caveat` のまま残る。これは呼び先の解決の失敗ではなく、2 つのサブクラスがあるという事実である(`Shape(a)` は `d()` で `Circle` か `Square` を返す)。

## 確かめ方

- `scripts/bench/flow.sh` が通す `-numeric-taint` つきで測った(benchcmp は常に `-numeric-taint` を渡す)。Dart の extractor は、この変更のソースからコンパイルしたものを `RIVUS_DART_EXTRACTOR` で渡した(PATH にある古い `rivus-dart` を使うと、数が 120/13 ではなく 102/31 になる)。
- 行は `rows.tsv` の `class = match_caveat`(dart)の行で、`uncertainty_kinds` の列を読んだ。
- 変更の前後で `rows.tsv` を比べると、変わった行は無い。数は 120/13(match/match_caveat)のままで、Go と Dart のサイレントな見逃し 0、構造的な誤検出 0 も保たれる。

## 13 行の一覧

| 原因 | 行(fixture と関数) | 行数 |
| --- | --- | ---: |
| 抽象ゲッターの実装が 2 つ(`dynamic_dispatch`、候補 2) | constructordeclaration--factory(`flow_factory_arg_field`) | 1 |
| 要素の注 `container_element_imprecision` | blockfunctionbody--async-star(`flow_async_star_yield`)、blockfunctionbody--sync-star(`flow_sync_star_yield`)、foreachpartswithdeclaration(`flow_await_for_elem`)、foreachpartswithpattern(`flow_foreachpat_second`)、ifelement--if(`flow_ifel_skip`、`flow_ifel_then`)、listpattern(`flow_listpat_second`)、mappattern(`flow_mappat_key`)、spreadelement(`flow_spread_all`、`flow_spread_aware`)、yieldstatement--yield(`flow_yield_value`)、yieldstatement--yield-star(`flow_yield_star_value`) | 12 |

### 要素の注の 12 行

コレクションの要素(リスト・マップの要素、ストリームや `yield` の要素、パターンの要素)を通る流れで、どの要素かを区別できない(Dart の IR に定数のインデックスが無く、`index_load` / `index_store` が要素をまとめて扱う)ために付く。呼び先の解決とは関係が無い。12 行は同じ理由ではなく、3 つに分かれる(行ごとの理由は `element-notes.md` の「Dart」と「1'. Dart」):

- N の形(順番が結果に効かない)6 行: `yield` / `yield*` / `async*`(4 行)、`await for`、`foreachpat-second`。定数インデックスが無いためではなく、全部の要素を見るだけなので、注は要らない。
- `[k]` で直るもの 1 行: `listpat-second`(定数の位置)。Dart の IR に定数インデックスを足せば直る。
- `[k]` だけでは直らないもの 5 行: コレクションの `if` / `...`(`ifel-skip`、`ifel-then`、`spread-all`、`spread-aware`)と `mappat-key`(map のキー)。

定数インデックスを足す変更は次のタスクで扱う(この変更ではやらない)。

### 実装が 2 つの 1 行

`abstract class Shape { int get n; }` を `Circle` と `Square` が `final int n;` で実装する。どちらも暗黙のゲッターで、この変更でメソッドの実装として数えられ、`candidates` に出る。`Shape(a).n` は 2 つの候補のどちらかを呼ぶので、static にはならず、`dynamic_dispatch` が付く。閉じた世界の前提(候補が 1 つなら static)は、ここでは満たされない。2 つの候補が値を運ぶことは、流れとして見えている(match)。注が消えるのは、候補を 1 つに絞れたとき、または Dart でも複数の候補の注を別に扱うと決めたときで、後者はこのタスクの範囲を越える。

## この変更の中身

フィールドが作る暗黙のゲッター(`final` でなければセッターも)を、上位の型が「フィールドでないもの」として宣言している名前に限り(`int get n;`、本体のあるゲッター、セッター)、メソッドの実装(`prog.methods` と `prog.bodies`)に入れ、`this` のフィールドを読む(書く)関数として出力する。フィールドを別のフィールドで隠すだけの場合は、これまでどおり名前でフィールドを読むので、関数は作らない。候補が 1 つで、そのクラスがプロジェクトのものなら、G1 の規則で static の呼び出しになる。テストは `extractor/dart/test/implicit_accessor_test.dart`。
