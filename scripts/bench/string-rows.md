# 文字列の行の数と、値の型ごとの分類(版をまたぐ記録。rivus-bench v0.3.0 から。v0.4.0 の節は下)

(旧名 `string-rows-v030.md`。v0.4.0 の節が入ったので、版をまたぐ記録として `string-rows.md` にした。)

- rivus: `1767ba86`(この PR の作業ツリー。rivus の解析は変えていない)
- rivus-bench: v0.3.0(`a9301d17`、`scripts/bench/rivus-bench.version`)。前は v0.2.0(`5c4aa164`)
- フラグ: `make bench-flow`(`scripts/benchcmp/run.go` の `rivusFlags` = `-no-builtin-sources-sinks -no-project-rules -numeric-taint`)。**既定のフラグ(`-numeric-taint` なし)では測っていない**(別のタスクで足す)。
- 文字列の行の source と sink は、`sourceString` / `sinkString` をルールに足して指した(`scripts/benchcmp/README.md` の「値の型」)。

## 数

v0.3.0 の正解の流れの行は、Go 834(`int` 469、`string` 365)、Dart 1133(`int` 675、`string` 458)。`sink_type` は Go 48、Dart 67 の行に付く。

| 言語 | 型 | 行 | 正しく検出 | 注意つき | サイレントな見逃し | uncertainty つきの見逃し | 誤検出 | uncertainty つきの誤検出 | 検出なし(正常) | 暗黙: 検出された | 暗黙: 検出されない |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | int | 469 | 191 | 38 | 0 | 7 | 0 | 6 | 158 | 0 | 69 |
| go | string | 365 | 164 | 37 | 0 | 7 | 0 | 6 | 137 | 0 | 14 |
| dart | int | 675 | 277 | 40 | 0 | 0 | 0 | 0 | 215 | 4 | 139 |
| dart | string | 458 | 229 | 40 | 0 | 0 | 0 | 0 | 181 | 4 | 4 |

`baseline.json`(型を分けず、全部の行): go `match` 355、`match_caveat` 75、dart `match` 506、`match_caveat` 80。`silent_miss` と `false_positive` は、どちらの言語も 0 のまま。

## 悪い行(サイレントな見逃し、構造的な誤検出)は増えていない

文字列の行にも、`silent_miss` と `false_positive` は 0。ルールに `sourceString` / `sinkString` を足す前は、文字列の行の Go 192、Dart 256 がサイレントな見逃しになっていた。原因は計測の側(source を指していなかった)で、rivus の見逃しではないので、ルールで直した。

文字列の行で `uncertainty` つきの悪い行は、Go だけにある。どれも `int` の行にある形と同じ原因である。

- `uncertain_false_positive` 6(`deferstmt--loop`、`exprstmt--builtin`、`exprstmt--receive`、`rangestmt--array-pointer`、`rangestmt--slice`、`sendstmt--buffered` の `ctrl-2`): `container_element_imprecision`(要素を区別しない)が 4、`concurrency` との組が 2。`int` の `ctrl-1` の 6 行と同じ形。
- `uncertain_miss` 7(`deferstmt--panic`、`deferstmt--recover-indirect`、`forstmt--loopvar-closure`、`funclit--returned`、`rangestmt--func-iterator`、`rangestmt--loopvar-closure`、`sendstmt--func-value` の文字列の変種): クロージャ、`defer`、`recover`、イテレータを通る流れで、uncertainty が呼び元の関数に付く。`int` の `uncertain_miss` 7 行と同じ形。

これらは G10 以降で扱う。

## `int` の行は v0.2.0 と同じか

`int` の行の数と分類は、v0.2.0 のときと完全には同じではない。違いは次のとおり(`rows.tsv` の前後を `lang`、`fixture`、`id` で突き合わせた)。

- v0.2.0 の行は全部あり、全部 `int`(消えた行も、型が変わった行も無い)。
- 増えた `int` の行: Go 27(`implicit_not_reported` 26、`match` 1)、Dart 73(`implicit_not_reported` 68、`control_ok` 2、`match` 2、`match_caveat` 1)。文字列の条件や選択子を持つ、`int` の値の暗黙の流れの変種(`*-cond-string` など)が、ほとんどである。
- 共通の行で分類が動いたのは 4 行。`adjacentstrings` `joined`(Dart): 正解が `implicit: false` から `true` に変わり、`match` → `implicit_reported`(rivus-bench の v0.3.0 の「Dart 意味の一貫性の直し」)。`functype--param` `param-call`(Go)、`strings-map` `map-callback`(Go)、`constructordeclaration--factory` `factory-arg-field`(Dart): `match_caveat` → `match`。この 3 行は、フィクスチャのコードが変わった(補助の関数が変種ごとに分かれた(`functype--param` の diff で確認)。注が消えたのは、これで呼び先の候補が変わったためと見ているが、行ごとには確かめていない。rivus は変えていない)。

### 増えた `int` の行の理由(rivus-bench の operator の説明、2026-12-07)

v0.2.0 の `int` の行は消えておらず、id と判定も変わっていない(例外は adjacentstrings の `joined` だけで、#328 で `implicit: true` になった)。増えた行は、わざと足したもの。

- Go の +27: 26 は、文字列の変種の暗黙の `int` の流れ(id が `-string` で終わる。条件や selector は `int` のまま)。1 は builtin-max(#348)。
- Dart の +73: 61 は同じ `-string` の暗黙の流れ。12 は G9 のレビューの直し(#328、#332、#390): ループの条件 5、type-test-index、not-bool、default-passed、prefixed-static、catch-param-value、ctrl-1 の対照。
- `match_caveat` → `match` の 3 行(`functype--param` `param-call`、`strings-map` `map-callback`、`constructordeclaration--factory` `factory-arg-field`)は、フィクスチャの書き換えで位置が動いただけ。

## `extra_unprobed` の見分け

推測(`<Type>.new` で宣言の行にプローブが無い)から、`truth/dart/_bodiless_ctors.json` の一覧(`dartBodiless`)に替えた。前後で `calls.tsv` は 722 行とも同じ: Dart の `extra_unprobed` 40、`extra` 21、Go は 3 と 0。動いた行は無い。`calls-baseline.json` の数も同じ。

## rivus-bench v0.4.0 の分(v0.3.0 からの変化)

- rivus: `32e6ac0c`(この PR の作業ツリー。rivus の解析は変えていない)
- rivus-bench: v0.4.0(`6d09af63`)。前は v0.3.0(`a9301d17`)。v0.3.0 と v0.4.0 を、同じ rivus、同じ Dart の抽出器(このコミットから作ったもの)で測って比べた。
- フラグ: 2 通りで測った。`-numeric-taint` 付き(`BENCH_FLOW_FLAGS=numeric`、全部の行)と、既定のフラグ(`BENCH_FLOW_FLAGS=default`、文字列の行だけ)。呼び出しの計測(`calls.sh`)も v0.3.0 と v0.4.0 で測った。

### 前からある行は動いていない

`-numeric-taint` 付き(v0.3.0 は 1967 行 → v0.4.0 は 1981 行)も、既定のフラグ(823 行 → 830 行)も、v0.3.0 の行は全部残り、`lang`・`fixture`・`id` で突き合わせた分類の変わった行は 0。呼び出しの計測は、723 行の分類も、`calls.json` の数も同じ(`calls-baseline.json` は変えない)。

### 足された行(#401: 遅延の初期化とパッケージの初期化)

`-numeric-taint` 付きで 14 行(Go 10、Dart 4)、既定のフラグでは文字列の 7 行(Go 5、Dart 2)。

| 言語 | fixture | 行 | 分類 |
| --- | --- | --- | --- |
| go | `valuespec--package-call` | `package-call-init`(int、string) | `implicit_reported` |
| go | `valuespec--package-call` | `ctrl-1`(int)、`ctrl-2`(string) | `control_ok` |
| go | `valuespec--package-order` | `package-order-first`、`package-order-second`(それぞれ int、string) | `implicit_reported` |
| go | `valuespec--package-order` | `ctrl-1`、`ctrl-2` | `control_ok` |
| dart | `fielddeclaration` | `static-lazy-init`(int、string) | `implicit_reported` |
| dart | `toplevelvariabledeclaration` | `top-level-lazy-init`(int、string) | `implicit_reported` |

値の流れの行(Go 3 + 3、Dart 2 + 2、どれも `implicit: true`、uncertainty は `global_var`)は、rivus が暗黙の流れとして検出している(`implicit_reported`)。サイレントな見逃し、構造的な誤検出、`uncertain_*` の行は足されていない。

### 数

`-numeric-taint` 付き(型ごと、v0.4.0):

| 言語 | 型 | 正しく検出 | 注意つき | サイレントな見逃し | uncertainty つきの見逃し | 誤検出 | uncertainty つきの誤検出 | 検出なし(正常) | 暗黙: 検出された | 暗黙: 検出されない |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | int | 191 | 38 | 0 | 7 | 0 | 6 | 160 | 3 | 69 |
| go | string | 164 | 37 | 0 | 7 | 0 | 6 | 139 | 3 | 14 |
| dart | int | 283 | 34 | 0 | 0 | 0 | 0 | 215 | 6 | 139 |
| dart | string | 235 | 34 | 0 | 0 | 0 | 0 | 181 | 6 | 4 |

(`match` と `match_caveat` は v0.3.0 のときと同じ。)

既定のフラグ(文字列の行だけ): go `match` 162、`match_caveat` 35、`silent_miss` 1(`strings-map` の `map-callback-string`、前からある)、`uncertain_miss` 10、`uncertain_false_positive` 6、`control_ok` 139、`implicit_reported` 3。dart `match` 235、`match_caveat` 34、`control_ok` 181、`implicit_reported` 6。

`baseline.json`、`baseline-default.json`、`calls-baseline.json` は、数が動かないので変えていない(`benchcmp ratchet` が「基準と同じ」と言うのを確かめた)。

### rivus-bench の他の変更(#400、#405)

#400(値の流れの確かめを新しいプロセスで行うモード)は rivus-bench の中の確かめ。正解の形(列、`type`、`sink_type`)は変わらず、benchcmp の読み方に影響しない。#405 は、v0.3.0 の `int` の行が増えた理由の記録(上の節と同じ内容)。

### 測った環境の注

サンドボックスでは Dart の抽出器を、`extractor/dart` のこのコミットから `dart compile exe` で作って使った(`RIVUS_DART_EXTRACTOR`)。CI の数と食い違えば CI の数を基準にする。

## rivus-bench v0.5.0 の分(v0.4.0 からの変化。G12)

- rivus: main の `b39ba163`(この PR の作業ツリー。rivus の解析は変えていない)。rivus-bench: v0.5.0(`df1134f7`)。前は v0.4.0(`6d09af63`)。
- v0.5.0 が変えたのは Dart の呼び出しの正解(本体の無いコンストラクタへの呼び出しの 116 行。`derived: static`)で、値の流れの正解(`flow.jsonl`)は変えない。
- 値の流れの行の数は v0.4.0 のときと同じ: `-numeric-taint` 付き(`gmake bench-flow`。`int` と `string` の全部の行)は `rows.tsv` が 1981 行、既定のフラグ(`BENCH_FLOW_FLAGS=default`。文字列の行だけ)は 830 行。どちらも `benchcmp ratchet` が `baseline.json`、`baseline-default.json` と「同じ」と言う(分類ごとの数が全部同じ)ので、`baseline.json` と `baseline-default.json` は変えない。
- 呼び出しの計測(`gmake bench-calls`)は、実行で取った行の数が `calls-baseline.json` と同じ(Dart: edge 303、silent_miss 0、暗黙の edge 69、暗黙の edge なし 22。Go も同じ)で、基準は変えない。静的な行 116 行は別の欄に数える(`calls-notes.md` の「v0.5.0」の節)。
