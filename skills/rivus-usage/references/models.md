# models: モデルのない関数を調べる

モデルは、rivus が本体を読まない(または読めない)関数を、汚染がどう通るかで言うもの(`propagators` の行)。ない関数を呼ぶと `unmodeled_library_call` が出て、その先の流れが途切れる(見逃しになりうる。`references/output.md`)。

## models coverage

どの関数にモデルを書くと、uncertainty が一番減るか:

```sh example
rivus models coverage -rules rules.yaml -top 5 ./cases/uncertain
```

- 出力は JSON(`rivus.coverage/0`)。`symbols[]` は、効く順。各行に `symbol`、`kind`(`unmodeled_library_call`、`reflection`、モデルの要る `dynamic_dispatch`)、`attributable_to`、`calls`(呼び出しの数)、`functions`(呼ぶ関数の数)、`findings`(その呼び出しを通る finding の数)、`stub`(書き始めのモデルの行)。
- `no_symbol`: シンボルのない呼び出し(関数値の呼び出しなど)。モデルは書けない。`total`: モデルで解決できる uncertainty の数。
- `incomplete` が `true`(`incomplete_reasons`)なら、止まるまでに届いた分だけ。
- `-top N`: 上位 N 個。`-index <index.json>`: 保存した解析から。ほかのフラグは `analyze` と同じ(`references/analyze.md`)。

```sh example
rivus models coverage -rules rules.yaml -yaml -top 2 ./cases/uncertain
```

- `-yaml`: 埋めるためのルールファイルとして出す。`flows` の行は**仮のもの**で、`TODO` が付く。値がどう動くかを決めて `TODO` を外し、確かめたら `origin: human` を足す。`recv` と引数の型から、書き込みうる所(ポインタ、スライス、map、interface)だけが候補に入る。
- 書いたら、`-rules` で渡して(`references/rules.md`)、もう一度 `models coverage` を走らせ、行が減ったかを見る。

## models versions

```sh example
rivus models versions
```

モデルを確かめたパッケージの版の範囲(`verified_versions`: `package`、`versions`、`checked_with`、`checked`、`source`)。対象のプロジェクトが使っている版が範囲の外なら、そのモデルは確かめた版と違う。`-rules` でプロジェクトのルールの分も出る。
