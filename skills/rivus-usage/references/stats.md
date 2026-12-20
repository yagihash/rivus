# stats: 実行の中身

出力の `stats` は、解析がどう動いたか(finding の中身ではなく、コストと収束)を言う。finding を読むのに要らないので、重い・終わらない・止まったときに読む。

```sh example
rivus analyze -rules rules.yaml -pass-stats -detail summary ./cases/hello
```

`-pass-stats`(開発用)で、`pass_changes`(1 回ごとに変わった要約)、`unmodeled_top`(汚染が届いたモデルのない関数の上位)、`packages_top`、`slowest_funcs`、`largest_scc_packages`、`summary_sizes` が足される。finding は同じ。

| 欄 | 言うこと |
|---|---|
| `functions`、`passes`、`reanalyses` | 解析した関数の数、全体を繰り返した回数、関数を解き直した回数 |
| `converged` | 収束したか。`false` なら、`unstable`(最後の回でまだ変わった関数。10 まで)と `unstable_count`、`not_converged` を見る |
| `duration_ms`、`own_spent_ms`、`dep_spent_ms` | 時間(全体、自分のコード、依存。後ろの 2 つは全 worker の合計) |
| `levels`、`largest_scc`、`largest_scc_deps`、`widest_level` | call graph の形。最大の再帰の塊の大きさが、時間の主な要因になる |
| `budget_exhausted`、`func_timeouts`、`run_timeouts` | 仕事の上限、関数ごとの時間、全体の時間で止められた関数の数 |
| `func_timeout_overshoot_ms`、`timeout_overshoot_ms` | 止まるまでに `-func-timeout`(1 回の解析)と `-timeout`(全体)を超えた時間。上限が守られたときは出ない。時計は仕事の途中で見るので、止まりは正確ではない |
| `load_dependent` | `true` なら、時計で止まった関数があり、結果がマシンの負荷に依る |
| `timed_out` | `-timeout` で止まった |
| `summary_elems`、`summary_steps`、`largest_summary`、`largest_summary_elems` | 関数の要約の大きさ(時間とメモリがどこに行くか) |
| `spec_value_applies` | 関数値を渡して解き直した解析の中で、関数値の呼びが要約を適用した回数(呼び元の数に線形。仕事の量) |
| `adds_total`、`adds_max_single_run`、`adds_max_function_total`、`adds_per_function` | 集合に入れた要素の数(仕事の量。マシンによらない) |
| `findings_built`、`path_steps_total` | 組み立てた finding の数(`-categories` で絞る前)と、finding が保持した path の step の合計(マシンによらない) |
| `ir_bytes`、`extractor_ms`、`read_ms` | Dart と Rust だけ。抽出器が書いた IR のバイト数、抽出器の時間、rivus が IR を decode した時間(抽出器の書き終わりを待った時間は含まない。時計。IR をディスクに置くと両者は重なり得る) |
| `scc_coarsened`、`out_widened_funcs`、`out_widened_outputs` | 大きな塊を粗く解いた数、出力を広げた数(`depth_limit` の記録と対) |
| `dropped_globals` | `holds: nothing` のルールで追わなかった変数と、書いた関数の数 |
| `tests_skipped` | `-tests` なしで読まなかったもの |
| `dispatch_candidates`、`dispatch_not_narrowed` | 動的な呼び出しの候補の分布、候補を絞らなかった呼び出し(Rust) |

`converged` が `false`、`budget_exhausted` や `func_timeouts` が 0 でない、`load_dependent` が `true` のとき、finding の一覧は完全ではない。`summary.incomplete` と合わせて伝える。
