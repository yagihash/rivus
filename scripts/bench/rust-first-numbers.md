# Rust の最初の測定(値の流れと呼び出し、1 回だけ)

G8 のやること 5。G11(Rust を測り始める)の大きさを見積もるために、Rust を 1 回だけ測った記録。**直していない。** `baseline.json` に Rust は入れていない(G11 で決める)。数は変わりうる(rivus も rivus-bench も動く)ので、見積もりの目安として読む。

## 測った条件

| 項目 | 値 |
| --- | --- |
| rivus | `fdced9d6049262e48975e9011821fa8bed698f98`(+ この PR の `scripts/benchcmp/lang_rust.go` と `rules.rust.yaml.tmpl`) |
| rivus-bench | v0.2.0 = `5c4aa16415143d8b86670856f8e8271852342717`(`scripts/bench/rivus-bench.version` のまま。正解は読むだけで、作り直していない) |
| 値の流れ | `BENCH_LANGS=rust bash scripts/bench/flow.sh`(`gmake bench-flow` と同じ中身)。benchcmp が渡すフラグ: `-no-builtin-sources-sinks -no-project-rules -numeric-taint`、続いて `-detail summary -rules <rules> -lang rust -C fixtures/rust/<fixture>`。ワーカー 4(benchcmp の既定) |
| 呼び出し | `BENCH_LANGS=rust BENCH_ANALYSIS_DIR=<値の流れの出力> bash scripts/bench/calls.sh`(`make bench-calls` と同じ中身)。`rivus index`(同じフラグ)と `rivus graph calls` |
| Rust の抽出器 | `extractor/rust` を `cargo build`(debug)で作ったもの(nightly-2026-11-15)。release ではない |
| 追加の環境 | `RIVUS_UNSAFE_HOST_EXEC=1`(sandbox の中では、抽出器のサンドボックスが入れ子にできない。正解のフィクスチャは信頼できるコードなので使った)、`RIVUS_RUST_DIRECT=1`(rustup の `+toolchain` を使わず、PATH 上の nightly を直接使う) |
| 範囲 | Rust のフィクスチャ 333 個。値の流れの行 677(正解の変種)、呼び出しの正解の行 443 |

`-numeric-taint` 付きの数である(`-numeric-taint` 無しの既定のフラグでは測っていない)。

## 値の流れ(9 欄)

| 欄 | 行数 |
| --- | ---: |
| 正しく検出 | 279 |
| 正しく検出(注意つき) | 47 |
| サイレントな見逃し | **63** |
| uncertainty つきの見逃し | 0 |
| 誤検出(構造的) | **10** |
| uncertainty つきの誤検出 | 3 |
| 検出なし(正常) | 215 |
| 暗黙の流れ: 検出された | 6 |
| 暗黙の流れ: 検出されない | 54 |
| 合計 | 677 |

Rust は benchcmp に列の情報(`Source`)が無いので、行だけで比べている(Dart と同じ)。`LineOnly` と「呼び先の近似」の欄は出ない。

## 呼び出し(7 欄)

| 欄 | 行数 |
| --- | ---: |
| 正解の行 | 443 |
| edge | 259 |
| uncertain | 3 |
| silent_miss | **4** |
| 暗黙: edge | 88 |
| 暗黙: edge なし | 89 |
| extra(正解に無い辺) | 20 |

## かかった時間(sandbox の中、1 回)

| 作業 | 時間 |
| --- | ---: |
| 抽出器のビルド(`cargo build`、debug。クレートの取得を含む) | 約 5 秒 |
| 値の流れ(333 個の抽出と解析、ワーカー 4) | 1 分 21 秒(user 150 秒) |
| 呼び出し(`rivus index` 333 個 + `graph calls`。解析は値の流れの出力を読む) | 1 分 30 秒(user 243 秒) |

フィクスチャ 1 個の中身(`-v`、4 個を見た): 抽出(`load`、cargo のビルドと IR)が 0.8 〜 1.6 秒、`sites` と `graph` が合わせて 30 〜 50 ミリ秒、`taint`(解析)が 0.09 〜 0.15 秒。**時間の大半は抽出**(解析の 8 倍ほど)で、解析は軽い。

## 悪い行を原因ごとに(数だけ。原因は名前から見た目安で、中身までは確かめていない)

### サイレントな見逃し(値の流れ、63)

| 原因(フィクスチャの種類) | 行 |
| --- | ---: |
| 比較演算(`comparisonexpression`) | 24 |
| 書式化・出力のマクロ(`format`、`println`、`write`、`dbg`、`assert`、`assert-eq`、`panic`) | 10 |
| インラインアセンブリ(`inline-assembly-*`) | 8 |
| 遅延評価の論理演算(`lazybooleanexpression`) | 4 |
| async / await(`asyncblockexpression`、`awaitexpression`) | 4 |
| `?` 演算(`trypropagationexpression`) | 3 |
| スレッド・同期(`thread-spawn`、`mutex-arc`、`mpsc`) | 3 |
| 項目と型(`traitimpl` 3、`slicetype` 2、`union` 1、`function` 1) | 7 |

### 構造的な誤検出(値の流れ、10)

`ctrl-1`(流れが無いはずの変種)で見つけてしまったもの。フィールド・タプル添字 3、参照とデリファレンス 2、`return` 1、メソッド呼び出し 1、識別子パターン 1、属性と `cfg_attr` 2。ほかに uncertainty つきの誤検出が 3(`restpattern`、`constparam`、配列の添字)。

### サイレントな辺の抜け(呼び出し、4)

`blockexpression--statement-temporary`(一時値のメソッド)、`function--extern`、`function--unsafe-extern`、`barefunctiontype--qualified`(関数ポインタ)。uncertain の 3 は `externblock--safe` / `--unsafe`(`ffi_boundary`)と `typelist--fn-sugar`(`dynamic_dispatch`)。

extra の 20 は、`Future::poll` 4、クロージャ本体 5、マクロの展開先と `async` の `step` 7、そのほか(`D::get`、`Speak::name`、`Default::default`、`Drop::drop`)4 の辺。暗黙の呼び出しで edge の無い 89 は、`drop` と `macro-expansion` の種類が大半(マクロ 30、`expressions-operator` 6、`closure` 5 など)。

## 動かすために足したもの

- `scripts/benchcmp/lang_rust.go` と `rules.rust.yaml.tmpl`: Rust の言語(規則はフィクスチャの `rt::source` と `rt::sink`。クレート名はフィクスチャ名の `-` を `_` にしたもの)。`BENCH_LANGS=rust` の通り道はこれだけで、`flow.sh` と `calls.sh` は変えていない。
- 足りなかったもの(sandbox の制限): ① `cc` の `xcode-select` が使えないので `DEVELOPER_DIR` と `SDKROOT` を Command Line Tools に向けた。② 抽出器の入れ子のサンドボックスが使えないので `RIVUS_UNSAFE_HOST_EXEC=1`。③ `rustup` の `+toolchain` の代わりに `RIVUS_RUST_DIRECT=1`。④ `cargo` のレジストリは、プロキシの CA(`CARGO_HTTP_CAINFO`)を渡して取れた。
- 呼び出しの測定で 1 回だけ `Cargo.lock changed while it was being read`(`rivus index`)が出た。もう一度流すと出なかった(フィクスチャの `Cargo.lock` は git の対象外で、初回の cargo が作る)。起きる条件は調べていない。G11 で CI に入れるとき、`Cargo.lock` を先に作っておく手がある。

## G11 で CI に入れたときの時間の見込み

今の bench-flow ジョブは G8 の 00105 で 6 分以内に戻す予定。Rust を足すと、**この sandbox の測り方で、値の流れに約 1.5 分、呼び出しに約 1.5 分、合わせて約 3 分**が増える(ワーカー 4、debug の抽出器)。これに足りないものがある:

- nightly-2026-11-15 と `rustc-dev`、`llvm-tools`、`rust-src` の取得(CI の rustup のキャッシュ次第で、数十秒から数分)。
- 抽出器のビルド(ここは取得を含めて 5 秒だが、CI ではクレートを取り直すので、キャッシュ次第)。
- CI のコア数: ここのコア数は sandbox が見せなかった(`sysctl` が使えない)。2 コアの runner なら、ワーカー 4 は 4 個分の速さにならず、上の数は 2 倍近くになりうる。

時間の大半は抽出(1 個 1 秒前後 × 333)なので、`-workers` を増やす・抽出を共有する・フィクスチャを絞るのが効く。解析そのものは軽い。6 分の枠に収めるなら、Rust は別のジョブにして Go・Dart と並べて走らせるのが無難。

新しい測り直し(rivus-bench v0.5.0、今の main、CI の時間の見積もりと対策): [`rust-ci-estimate.md`](rust-ci-estimate.md)
