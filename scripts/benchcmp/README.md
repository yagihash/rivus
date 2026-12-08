# benchcmp

rivus-bench の正解(`truth/go/<fixture>.flow.jsonl`)の 1 行ごとに、`rivus analyze` の出力との一致を 7 つに分類する。正解は rivus の出力から作ったものではない。

```
benchcmp -bench $RIVUS_BENCH [-rivus rivus] [-lang go,dart,rust] [-tsv rows.tsv] [-summary summary.md]
benchcmp -truth $RIVUS_BENCH/truth/go -results <dir> -bench $RIVUS_BENCH [-tsv ...]
```

時計の上限(`-func-timeout` など)が効いた計測は失敗にする。rivus の出力の `stats` の `load_dependent` が true、または `func_timeouts` / `run_timeouts` が 1 以上、または `timed_out` が true のとき(`load_dependent` が無い古い rivus は数で判定する)、その言語の計測は 0 以外の終了コードで終わり、分類の数を出さず、`ratchet -update`(`make bench-baseline`)も基準を書かない。結果が計算機の負荷に依り、決定的でないため。メッセージには、効いたフィクスチャと `stats` の数が出る。

`-results` は `-bench`(または `$RIVUS_BENCH`)が必須: 位置の直し(下)にフィクスチャのソースが要る。

`-tsv` は 1 行ごとの表(列: lang, fixture, kind, id, func, source, sink, flow, implicit, class, line_only, approx, uncertainty_kinds, type, sink_type。並びは lang, fixture, id の順。`type` と `sink_type` は後ろに足した列で、`scripts/ci/pages-build.sh` は前の列を位置で読む)、`-summary` は言語・kind・分類ごとの数の Markdown 表(既定は標準出力、`-` も標準出力、空は出さない)。

### 値の型(`type`、`sink_type`)

rivus-bench v0.3.0 の正解の行は、全部 `"type": "int"` か `"string"` を持つ(値の型)。`"sink_type"` は、sink の型が source の型と違う行(比較の行の `int` など)にだけ付く。benchcmp は両方を読み、行ごとに持つ(`Truth.Type`、`Truth.SinkType`)。**`type` の無い行(v0.3.0 より前の正解)は失敗にする**(黙って `int` と見なすと、文字列の行が `int` に混ざる)。要約(`summary.md`)は型ごとの節(`## 型: int`、`## 型: string`)に分ける。節の中は、言語・kind ごとの表と、LineOnly・呼び先の近似の表。ラチェット(`baseline.json`)は型を分けず、言語ごとの全部の行を数える。

計測は `-numeric-taint` 付き(全部の行)と、付けない既定のフラグ(文字列の行だけ。下の「既定のフラグ」)の 2 つ。文字列の行の source と sink は、`sourceString()` と `sinkString(v)`(Go はフィクスチャのパッケージの関数、Dart は `package:rivus_bench_rt/rt.dart#sourceString` / `#sinkString`)で、ルール(`rules.go.yaml.tmpl`、`rules.dart.yaml`)に足してある。足さないと、rivus は文字列の source を知らず、文字列の行が全部サイレントな見逃しになる(計測の穴で、rivus の見逃しではない)。

## 分類

「uncertainty あり」は、行が検出されたかどうかで数え方が違う。

- **検出した行**(流れる・流れないとも): 正解の source と sink に一致した finding の `uncertainties`(経路の注、`container_element_imprecision` など、を含む)が空でなければ、uncertainty あり。一致した finding が複数あれば、どれか 1 つに uncertainty があればあり。全体の `uncertainties`(結果の一覧)は見ない。finding の confidence はその uncertainty で `requires_review` になっていて、経路の注は結果に影響した所でだけ意味があるので、全体の一覧には出ない(rivus の作りで、benchcmp が読むのは finding 自身のもの)。
- **検出しなかった行**: 全体の `uncertainties` のうち、**正解の `func`、またはそこから(直接・間接に)呼ぶフィクスチャの関数の中に、フィクスチャのファイルの位置を持つもの**があれば、uncertainty あり。フィクスチャの外(`harness/rt` など)の位置、ハーネス(rt の `source` / `sink` / `t` / `d` / `p` など)の関数を呼んだことに付いた uncertainty(`symbol` が `package:rivus_bench_rt/` か `<module>/harness/` で始まる。呼ぶ位置はフィクスチャの中でも、行の関数のことではない)、位置を持たない uncertainty(全体の、ライブラリの `init` など)は数えない。

流れる行にも流れない行にも同じ定義を使う。検出した行の uncertainty の種類は、行ごとの TSV の `uncertainty_kinds` 列(カンマ区切り)に出る。

| class(TSV) | 行 | rivus の出力 | uncertainty |
| --- | --- | --- | --- |
| `match` 正しく検出 | 流れる | 検出された | なし |
| `match_caveat` 正しく検出(注意つき) | 流れる | 検出された | あり |
| `silent_miss` サイレントな見逃し | 流れる | 検出されない | なし |
| `uncertain_miss` uncertainty つきの見逃し | 流れる | 検出されない | あり |
| `false_positive` 誤検出 | 流れない | 検出された | なし |
| `uncertain_false_positive` uncertainty つきの誤検出 | 流れない | 検出された | あり |
| `control_ok` 検出なし | 流れない | 検出されない | (問わない) |
| `implicit_reported` 暗黙の流れ: 検出された | 流れる(`implicit: true`) | 検出された | (問わない) |
| `implicit_not_reported` 暗黙の流れ: 検出されない | 流れる(`implicit: true`) | 検出されない | (問わない) |

流れない行も、finding の `confidence` でなく上の定義で分ける(検出した行は finding 自身の uncertainty、検出しなかった行は関数の uncertainty)。暗黙の流れ(`implicit: true`、rivus は暗黙のフローを扱わない設計)は上の 7 分類に入れず、最後の 2 分類に数える(サイレントな見逃しに混ぜない)。流れない行は暗黙でも通常の分類。

### 呼び先の求め方

`rivus analyze` の JSON に呼び出しグラフはない。フィクスチャのソース(`fixtures/go/<fixture>/*.go`)を `go/parser` で読み、関数の本体が名前で挙げる関数(呼び出し、値として渡す関数)と、`x.m` の `m` という名前のメソッド(`x` の型は解かず、その名前の全メソッド)を集めて、推移的に閉じる。ファイルの順に依らず決定的。型は解かないので、同名のローカル変数が関数名を隠す場合は呼び先に数える(多めに数える側)。インターフェースを通した呼びと、フィクスチャ外の関数を通した呼び(コールバック)は辿らない。

この求め方は、検出しなかった行にだけ使う。この近似の向き: 関係のないメソッドの uncertainty も、その行の uncertainty に数えるので、サイレントな見逃しは少なめに出て、`uncertainty つきの見逃し` に寄る。`x.m` の推測を外した呼び先(識別子で名前が挙がる関数だけ)で uncertainty がなくなる行は、行ごとの TSV の `approx` 列が `true`(「正確に解いても、なくなるかもしれない行」。分類は変えない)。summary.md の「呼び先の近似」に分類ごとの数を出す。Dart は呼び先を解かないので、常に `false`。検出した行は finding 自身の uncertainty なので推測が入らず、`approx` は常に `false`。

`line_only` 列は、列が合わず行だけ合う行(上の LineOnly)。分類には含めて数えたまま、summary.md の「LineOnly」に内数を別に出す。

## 位置

finding の一致は、source と sink の**ファイル(名前)・行・列**が正解の `source` / `sink` と同じこと。

- 正解: 式の始まり(`source()` なら `s` の列、`a.b()` なら `a` の列)。列は 1 始まり、バイト単位。
- rivus: 呼び出しは開き括弧 `(` の位置(行と列)を指す。
- そのため、フィクスチャのソースから `(` の位置 → 呼び出し式の始まりの表を作り(`Source.startOf`)、rivus の位置をそれで正解の位置に直してから比べる。これで同じ行に source や sink が複数ある行(`sink(source() + source())`)を取り違えない。呼び出しでない位置はそのまま比べる。正解の列が無い(`file:line` だけ)行は行だけで比べる。
- 行では見つかるが列では見つからない行(位置の読み方の食い違いの疑い)は、標準エラーに数を出す。
- Dart はこの位置の直しと呼び先の求め方(Go のソースを読む)を持たない。行だけで比べ、呼び先は辿らない(行の `func` の中の、フィクスチャのファイルに位置を持つ uncertainty だけ)。

### 既定のフラグ(`-default-flags`、`-numeric-taint` なし)

`benchcmp -default-flags` は、`rivusFlags` から `-numeric-taint` を除いた組(`-no-builtin-sources-sinks -no-project-rules`)で `rivus analyze` を動かし、**`type: string` の行だけ**を出す。`make bench-flow` は `BENCH_FLOW_FLAGS=default` を付けると、この組で測る(`scripts/bench/flow.sh`)。CI では、`bench-flow` とは別のジョブ `bench-flow-default`(`scripts/ci/bench-flow-default.sh`)が測り、`bench-out/default/`(`rows.tsv`、`summary.md`)に出す(`bench-flow` に入れると 9 分 21 秒になったので分けた)。`pages.yml` は、`bench-flow.sh` のあとに同じスクリプトを動かし、`pages-build.sh` が両方を読む。`ci-ok` は両方のジョブを待つ。

- **int の行は「対象外」にした**(測らない)。既定のフラグでは、rivus は int の値を追わない(`-numeric-taint` がその切り替え)ので、int の行で出る見逃しは、解析の見逃しではなく、フラグの選び方の結果になる。表に入れると、サイレントな見逃しの数が意味を失う。何行を対象外にしたかは、`benchcmp` の標準エラー(`-default-flags: N rows of type string measured, M rows of the other types are out of scope`)に出る。
- 文字列の行がひとつも無い(rivus-bench が v0.3.0 より前)ときは、失敗にする。
- 要約は `bench-out/default/summary.md`(先頭の `- flags:` の行に、使ったフラグを書く)。Pages は、`-numeric-taint` 付きの表の下に「既定のフラグ(文字列の行)」の表を並べる(`coverage.json` の `default_flags`、`latest/default/rows.tsv`)。履歴(`history.jsonl`)には入れていない。
- **ラチェットでも守る**: `scripts/bench/baseline-default.json`(形は `baseline.json` と同じ。文字列の行だけを数える)。悪くなる、良くなって基準を更新していない、のどちらも落ちる。更新は `BENCH_FLOW_FLAGS=default gmake bench-flow BENCH_OUT=bench-out/default` のあと `gmake bench-baseline-default`。PR では、`bench-flow-default.sh` が、基準そのものが base より悪くなっていないかも検査する(`-base`。base に `baseline-default.json` が無い PR は、検査を飛ばす)。判定の仕方(`warn` と `fail`)は `baseline.json` と同じ。
- 数字は、`-numeric-taint` 付きの文字列の行と少し違う(2026-12-07、rivus-bench v0.4.0、ローカル): Go は `match` 162(付き: 164)、`match_caveat` 35(37)、`silent_miss` 1(0)、`uncertain_miss` 10(7)。Dart は `silent_miss` 0。`match` は、CI(main を取り込んだあとの run)で 235 だった(ローカルでは、main を取り込む前のビルドで 229。基準は CI の 235)。Go の `silent_miss` 1 行(`strings-map` の `map-callback-string`: `-numeric-taint` なしでは、rune を受けて rune を返すコールバックを通る文字列の流れが止まるのに、何も言わなかった)は、`strings.Map` の呼びに `numeric_stop`(`char_read_in_callee`)の uncertainty を出すようにして `uncertain_miss` にした(2026-12-07)。基準の Go の `silent_miss` は 0。

## ラチェット

`scripts/bench/baseline.json` は基準のファイル。言語(`go`、`dart`、`rust`)ごとに、`rows.tsv` の次の行数を持つ(Rust は G15 で入れた。既定のフラグの `baseline-default.json` の Rust は、G15 では `match` 0・`silent_miss` 299 だったが、文字列の規則を足して書き直した(節「Rust の本体の文字列の行を、文字列の規則で測る」))。

| 数 | 役割 |
| --- | --- |
| `silent_miss` | 主な指標(明示の流れのサイレントな見逃し。暗黙の流れは別の分類なので入らない)。増えたら失敗 |
| `false_positive` | 守る指標(構造的な誤検出)。増えたら失敗 |
| `match` | 守る指標(正しく検出、uncertainty なし)。減ったら失敗 |
| `match_caveat` | 基準と同じ値を守る数(正しく検出、注意つき)。良くなる向きが 2 つ(`uncertain_miss` から移って増える、`match` へ移って減る)あるので大小では決めず、測った数が基準と違えば失敗 |

```
benchcmp ratchet -rows rows.tsv [-baseline scripts/bench/baseline.json]                                    判定(CI の bench-flow が呼ぶ)
benchcmp ratchet -rows rows.tsv -langs go,dart                                                             測った言語の部分集合だけを基準と比べる(言語ごとのジョブ用)
benchcmp ratchet -rows rows.tsv -update                                                                    基準を今の結果で書き直す
benchcmp ratchet -base <base の baseline.json> [-baseline <PR の baseline.json>] [-warn [-rows rows.tsv]]    PR の基準が base の基準より悪くなっていないか(PR の CI で呼ぶ)
```

`-langs`(`calls-ratchet` にもある): 言語ごとに分けたジョブ用。`-langs` に書いた言語が測られていない・基準に無い・行が 0 のときは失敗にし、書いていない言語を測っていてもやはり失敗にする。`-update` と `-base` とは使えない。CI のスクリプトは `BENCH_LANGS` をそのまま渡す

- 悪くなった(`silent_miss` か `false_positive` が増えた、`match` が減った)ら、どの言語のどの指標がいくつからいくつになったかを出して失敗する。
- 良くなった(`silent_miss` か `false_positive` が減った、`match` が増えた)のに基準が今の値と違うときも失敗する。良くなった分を基準に取り込んで、次から守るため。
- `match_caveat` が基準と違う(増えても減っても)ときも失敗し、どの言語がいくつからいくつになったかを出す(`(changed)`)。良くなったときと同じく、同じ PR で基準を書き直す(`-update`)。基準が古いまま残り、前後の比べを誤らないようにするため。
- 基準にない言語を測った、基準にある言語を測らなかったときも失敗する(`-update` は測った言語だけ書き、ほかは残す)。
- 同じ入力は同じ判定になる(乱数や時刻を使わない)。

### 基準のファイルの決まり

基準のファイル(`scripts/bench/baseline.json`、`baseline-default.json`、`calls-baseline.json`、`combos-baseline.json`)に共通の決まり。

- **欄は全部、ラチェットが判定する欄にする。** 判定しない数は置かない。判定しない数は、測った数と比べられないので、基準を更新しても誰も気づかないまま古くなる(#948)。読むだけの数(`calls.json` の `uncertain`、`extra_unprobed`、`lines` など)は、`scripts/bench/calls-notes.md` などの文書に、測った run(CI の run、rivus と rivus-bench のコミット)と一緒に書く。`real_baselines_test.go` の `TestRealBaselinesHoldOnlyJudgedFields` が、3 つのファイルの欄とラチェットが判定する欄(値の流れは `silent_miss`、`false_positive`、`match`、`match_caveat`。呼び出しは下の「呼び出しのラチェット」の「守る」の欄)を突き合わせ、どの欄も 1 動かせばラチェットが落ちることを確かめる。組み合わせの `combos-baseline.json` は `TestRealCombosBaseline` が、`-update` の書く形と同じバイト列であること(判定する欄だけがあること)と、どの数も 1 動かせばラチェットが落ちることを確かめる。
- **基準を更新するときは、全部の欄を書き直す。** `-update`(`make bench-baseline`、`make bench-baseline-default`、`benchcmp calls-ratchet -counts calls.json -update`、`benchcmp combos-ratchet -counts combos.json -update`)で、測った数から書く。手で一部の欄だけを足し引きしない(#946 は、古い数に増え分を足して、測った数と合わない基準になった)。
- **数は CI の実測を正とする。** 手元で測れない言語やフラグ(Rust、既定のフラグなど)は、CI のログ(`bench-flow` などのジョブ)に出た数で書く。手元の数が CI と違うときも、CI の数にする。

### 基準そのものの検査(`-base`)

PR の中で `baseline.json` を悪い向きに書き換えれば、測った結果との比較(上)は通ってしまう。そこで PR の CI(`scripts/ci/bench-flow.sh`)は、base のコミットの `baseline.json` と PR のものを比べる。

- どれか 1 つの言語で `silent_miss` か `false_positive` が増えた、`match` が減った、base にあった言語が消えた、のどれかなら失敗し、言語・項目・前後の値を出す。良くなる向き・同じ値は通る。`match_caveat` は悪い向きが無いので、ここでは失敗にせず、base の基準から動いた言語と前後の値をログに出すだけにする(PR の基準が測った数と同じことは、上の測った結果との比較が `-langs` でも確かめる)。
- base の sha は ci.yml が env `BASE_SHA` で渡す。取れなかったら失敗にする(黙って通さない)。push(main)では比べるものがないので飛ばし、ログに出す。

#### 定義や正解の変更だけの PR は警告にする

PR が `scripts/benchcmp/**` か `scripts/bench/rivus-bench.version` を変えていて、**かつ**解析のコード(`cmd/**`、`internal/**`、`extractor/**`)も、結果を変えうる `go.mod` `go.sum` `Makefile` `scripts/ci/bench-*.sh` なども変えていないときだけ、この検査は失敗ではなく警告になる(`scripts/ci/bench-base-mode.sh` が決め、`bench-flow.sh` が `-warn -rows` を付ける)。警告は、悪くなった指標と、その指標の分類に入っている行(言語・フィクスチャ・id・source -> sink・分類。`match` が減ったときは `match_caveat` `silent_miss` `false_positive` の行)を summary.md とログに出す。基準(`baseline.json`)は行の数しか持たないので、行の一覧は今の測定の `rows.tsv` から出す。移った行そのものは、前後の分類の比較で PR の本文に書く。

- 理由: 定義や正解の変更と、解析の変更を同じ PR に入れさせないため。解析の悪化が紛れても、承認のときに見落とさないように。`rivus-bench.version` を入れるのは、rivus-bench を上げて正解の行が増えたときにも、基準が悪くなることがあるため。この 2 つのパスは gate の人の承認が要るパスにある前提(ユーザーが設定する)。
- それ以外で基準が悪くなる PR は、今までどおり失敗にする。
- 変えたファイルは `git diff --name-only $BASE_SHA...HEAD` で求める(浅い checkout なら fetch する)。求められない、変えたファイルがない、のときは失敗の側に倒す。
- 基準が読めない場合と、base にあった言語が PR の基準から消えた場合は、警告でも失敗にする。

### 基準を緩める必要があるとき

rivus-bench の版を上げて正解の行が増えた、などで基準を悪い向きに動かす必要が本当にあるときも、developer は自分では緩めない。PR を止めて質問にし、理由(どの言語のどの項目が、なぜ動くか)を書く。**基準を緩めるのはユーザーが自分で行う**(この検査はそのための歯止めで、通すために検査を弱めることもしない)。

### 基準の更新の手順

1. `make bench-flow`(rivus-bench は `scripts/bench/rivus-bench.version` の commit)で `bench-out/rows.tsv` を作る。
2. `make bench-baseline` で `scripts/bench/baseline.json` を書き直す。
3. 良くなった理由(どの変更か)を PR の本文に書き、`baseline.json` を同じ PR でコミットする。悪くなったものを基準に取り込むのは、その理由を本文に書いてレビューを受けたときだけ。rivus-bench の commit を上げて数字が動くときも同じ手順で、同じ PR で上げる。

## 呼び出し(`benchcmp calls`)

コールグラフのものさし。rivus-bench の正解 `truth/<lang>/<fixture>.calls.jsonl` の 1 行(呼ぶ位置 `site` → 呼ばれる関数 `callee`。実行して観測した呼び出し)ごとに、rivus の呼び出しの辺(`rivus graph calls`)と突き合わせて分類する。値の流れの表(上)とは別で、その分類のコードには触れない。値の流れは、呼び出しが 1 本抜けても別の経路で届けば見逃しに見えない。これは辺の抜けを直接数える。

### 分類

| class(TSV) | 行 | rivus |
| --- | --- | --- |
| `edge` | 明示の呼び出し | 呼ぶ位置 → 呼び先の辺がある |
| `uncertain` | 明示の呼び出し | 辺は無いが、その呼ぶ位置に uncertainty がある |
| `silent_miss` | 明示の呼び出し | 辺も uncertainty も無い(サイレントな辺の抜け) |
| `implicit_edge` | `implicit: true` | 辺がある |
| `implicit_uncertain` | `implicit: true` | 辺は無いが、その呼ぶ位置に uncertainty がある(`uncertain` の暗黙の行。`detail` に出る) |
| `implicit_no_edge` | `implicit: true` | 辺も uncertainty も無い(暗黙の行の `silent_miss`。ただし `silent_miss` には混ぜない) |
| `extra` | (正解の行ではない) | 正解に無い辺 |

- 暗黙の呼び出し(`implicit: true`。defer、getter、補間の `toString` など、ソースに書かれていない呼び出し)は、値の流れの暗黙の行と同じく別の欄に数え、`silent_miss` に混ぜない。
- 同じ位置に callee が複数ある(インターフェースや関数値の呼び出し)と、正解は callee ごとの行になる。行ごとに、その callee への辺があるかを見る。辺が無い行で、その位置の uncertainty は callee を問わず同じものを見る。
- 正解は `(site, callee, implicit, stmt)` ごとの行。同じ位置・同じ callee で `implicit` だけが違う行(defer と明示の呼び出し)は、辺が 1 本あれば両方が `edge`/`implicit_edge` になる(辺は暗黙かどうかを持たない)。
- 「その呼ぶ位置の uncertainty」は、`rivus analyze` の `uncertainties` のうち、位置(ファイル・行・列)が呼ぶ位置と同じもの。位置の無いもの、ハーネスの関数を呼んだことに付いたもの(`isHarnessSymbol`)は数えない。`rivus graph calls` の `unresolved`(呼び先が無い呼び出し。`no_candidates`)の印も、その呼ぶ位置の uncertainty に数える。分析は、値が流れた関数にしか uncertainty を付けないので、値の流れない関数の中の、候補が 0 の呼び出し(`errors.Unwrap(w).Error()` など)は、グラフの印だけが位置の記録になる。

### 位置の比べ方

- Go: 正解の `site` は呼び出し式の始まり、rivus の `site` は開き括弧。値の流れと同じく `Source.startOf` で括弧の位置を始まりに直し、ファイル・行・列を比べる。callee は宣言の名前の位置(`fixture.go:5:6`)で、両側が同じ。
- Dart: ソースを読まないので、行だけで比べる(site も callee も。rivus の site は括弧、callee は宣言の始まりで、正解の列と違う)。
- ファイルは名前だけで比べる(`dep/dep.go` は `dep.go`)。
- 位置の取り方の違いを、比べる前に直す(G8。どれも、rivus に辺はあるのに位置の取り方のせいで合わなかった行):
  - Go の `defer`: 正解の `site` は実行した位置(関数が終わる `return` や閉じ括弧)で、`stmt` が `defer` 文の位置。rivus は辺を `defer` 文の位置に置く。`kind` が `defer` の行は、`site` に加えて `stmt` の位置の辺も、その行の辺とみなす(`CallTruth.matches`)。
  - `lazy-init` と `std-callback` の暗黙の行(Dart): 正解は呼びが実際に走った位置に行を持ち、rivus は別の位置に辺を置く(`late int l = init();` は、正解が読みの位置、rivus が宣言の位置。`[5].map(Box.new).toList()` は、正解が回す側の `toList`、rivus が `map`)。辺が無いこの 2 つの `kind` の行に限り、その辺が `extra` になるはずのもの(どの行にも合わず、走った関数の中にある)で、呼び先が同じで、同じ文の中にあれば、その行の辺とみなして `implicit_edge` に数え、`extra` から外す(`CallTruth.sameStmtConvention`)。同じ文とは、`lazy-init` は辺の行が行の `stmt` の行と同じこと。`std-callback` は `stmt` が無いので、辺の行が `site` の行か、その 1 つ前の行であること(呼びの連鎖が次の行に続く)。呼び先が違う辺、別の文の辺、ほかの `kind` の行には合わせない。
  - Go の range-over-func の本体: 正解の callee は `for` の位置(`range-body`)、rivus の宣言は `range` キーワードの位置。callee の宣言の位置を、`Lang.Decl`(Go は `Source.normalizeDecl`)で `for` の位置に直す。
  - Go の位置の無い辺: range-over-func がイテレータを呼ぶ辺、パッケージが `init` を呼ぶ辺は、rivus の `rivus graph calls` では `site` が無い。`kind` が `range-func`、`init-func`、`import-init` の暗黙の行にだけ、位置の無い辺を合わせる(`noSiteKinds`)。コンパイラが足すポインタのラッパーやサンクの辺(位置が無い)を、標準ライブラリの呼び出し(`fmt`、`sort`、`errors`)の行に合わせない。
  - Dart の注釈付きのメソッド: rivus はメソッドの宣言を最初の注釈(`@override`)の行に置き、正解はメソッドの名前の行に置く。callee の宣言の位置が `@` で始まる行なら、注釈でない最初の行に直す(`dartDeclPlace`。1 行の注釈だけ)。

### `extra`(余計な辺)の範囲

正解は、フィクスチャの中で定義され、プローブを入れた関数だけを、フィクスチャから呼んだものだけを記録している。そのため rivus の辺のすべてを `extra` にはできない。次の全部を満たす、正解のどの行にも合わない辺だけを `extra` に数える(同じ site と callee の辺は 1 つ)。

1. 呼ぶ位置と呼び先の宣言が、そのフィクスチャの正解が名前を挙げているファイル(行の site か callee のファイル)の中にある。標準ライブラリ、ハーネス、ドライバ(`main.go`、`main.dart`)への辺と、そこからの辺は比べない。
2. 呼ぶ位置が、動いた関数の中にある。動いた関数は、正解の行に合った辺の、呼び元と呼び先。値の流れの変種(`flow_*`、`ctrl_*`)は呼び出しの観測では実行されないので、その中の呼び出しは正解に無く、`extra` にしない。

この範囲の限り: 動いたのに、正解の行に合った辺を 1 本も持たない関数は、動いたと見ない(その中の余計な辺は数えない)。実行しなかった分岐の辺と、インターフェースや関数値の呼び出しで実際には呼ばれなかった候補の辺は、`extra` に数える(正解は実行したものだから)。`extra` は rivus が持つ事実で、誤りと決めるものではない。

### `extra_unprobed`(正解が持てない辺)

**v0.5.0 から**: v0.5.0 で、本体の無いコンストラクタへの呼び出しは静的な行になったので、次の節の比べ方で行に合う辺は `extra_unprobed` にならない。v0.5.0 の Dart の `extra_unprobed` は **0**(v0.4.0 では 40 行)。見分ける仕組み(`CallResult.unprobed`、`dartBodiless`、`_bodiless_ctors.json` の読み込み)は**残す**: 静的な行にも無い呼び出し(tear-off を通る呼び出し。行が無い)の辺が、`extra` ではなく `extra_unprobed` に出るため。無くすと、その辺は rivus の間違いに見える。いまのフィクスチャには、そういう辺は無い。

以下は v0.3.0〜v0.4.0 のときの説明(いまも、残した仕組みの説明として正しい)。

`extra` のうち、呼び先が **プローブの無いコンストラクタ** の辺は、`extra` に数えず、`extra_unprobed` に数える(G8 の (b))。rivus-bench は、本体のある関数にだけプローブ(`p('fixture.dart:L:C name')`)を入れ、プローブのある関数への呼び出しだけを正解に記録する。本体の無いコンストラクタは、呼ばれても正解に行が出ない。rivus の辺は事実であって、誤りでも正しいとも決めない。

決まり(`CallResult.unprobed`。型の名前や数には頼らない): rivus-bench v0.3.0 の `truth/dart/_bodiless_ctors.json`(本体の無い Dart のコンストラクタの一覧。範囲は rivus-bench の DESIGN.md §3。要素は `fixture`、`line`、`col`、`type`、`name`、`kind`)に、呼び先があること(`Lang.Bodiless`。いまは Dart だけ。`dartBodiless`)。

1. 呼び先の名前が、一覧の `name` と同じ(`T`、`T.named`、`T.new`。名前の無いものは `.new` を落として比べる)。呼び先の id は、rivus の `#` の後ろ。
2. その fixture の要素で、宣言の行が同じ。rivus が宣言の位置を持たないもの(コンパイラが作る既定のコンストラクタ。`1:1`)は、行を比べない。列は比べない(rivus は `extension type` などで、宣言の頭を指す)。

一覧が無い checkout(v0.3.0 より前)は、`benchcmp calls` が失敗する(何も分けずに `extra` に数えない)。以前は、フィクスチャのソースにプローブのラベルが無いことと、id が `<Type>.new` であることからの推測だった。一覧に切り替えても、v0.3.0 の `extra_unprobed`(40)と `extra`(21、Dart)の行は動かなかった。

どちらかを満たさない辺は `extra` のまま。`extra_unprobed` は正解の行ではない(`lines` に入れない)。`calls.tsv` の class、`calls.json` の欄、`calls-summary.md`、Pages に出る。

**rivus-bench に返すこと**: 本体の無いコンストラクタ(既定のもの、`C();`、`C(this.x);`、初期化子リストだけのもの、`extension type` の表現のコンストラクタ)への呼び出しは、正解に入らない。入れるなら行を出す。入れないなら、「コンストラクタの呼び出しは、本体を持つものだけを記録する」とドキュメントに書く。

### `derived: static` の行(静的な行。rivus-bench v0.5.0)

v0.5.0 の `truth/dart/*.calls.jsonl` には、本体の無いコンストラクタへの呼び出しの行(116 行。rivus-bench #407)が入る。どの行にも `"derived": "static"` が付く。実行で取った行ではなく、源から読んだ行で、実行が届かないコードの呼び出しの行もありうる(rivus-bench の DESIGN.md §3「Constructors without a body」)。tear-off を通る呼び出しには行が無い。

`benchcmp calls` は `derived` を読み(`static` 以外の値は失敗)、この行を実行で取った行と**分けて**数える。class は `static_edge`(辺がある)、`static_uncertain`(辺は無いが、その位置に uncertainty がある)、`static_silent_miss`(辺も uncertainty も無い)。`calls.tsv` の class の列、`calls.json` の欄(`static_edge`、`static_uncertain`、`static_silent_miss`)、`calls-summary.md` の「静的」の 3 列に出る。実行で取った行の数(`lines`、`edge`、`silent_miss`、暗黙の欄)には入れない。基準(`calls-baseline.json`)も、いまは静的な行を守らない(読むだけ)。

比べ方は実行で取った行と同じ(呼ぶ位置の行、呼び先の位置)で、次の 2 つだけ、静的な行に限って広げる。どちらも、コンパイラが作るコンストラクタ(`class Box {}` の `Box()`)には位置が無く、rivus がそれを `1:1` に置くため。

1. 呼び先: rivus の呼び先が `1:1` で、名前(`T`、`T.new`)が行の名前と同じなら、行の呼び先(クラスの宣言の位置)に合う。
2. 呼ぶ位置: 行の kind が `super-ctor`(クラスの暗黙のコンストラクタが、親クラスのコンストラクタを呼ぶ行)なら、rivus の辺の呼ぶ位置が `1:1` でも合う(呼び先は比べる)。行には呼び元が無いので、`1:1` の辺で合うのは 1 行に 1 本、辺は 1 行にだけ(同じ親を持つ子クラスが 2 つあって、辺が片方にしか無ければ、`static_edge` 1 行と `static_silent_miss` 1 行)。

### 出力

`rivus` 側の事実は `detail` 列に出る: `edge` / `implicit_edge` / `extra` は辺の種類(`static`、`interface`、`value`。複数ならカンマ区切り)、それ以外は、その位置の uncertainty の種類(カンマ区切り)。出どころを前に付ける: 分析の uncertainty は `analysis:<kind>`(`analysis:unresolved_callee` など)、グラフの印は `graph:<reason>`(`graph:no_candidates`)。

```
benchcmp calls -bench $RIVUS_BENCH [-rivus rivus] [-lang go,dart,rust] [-tsv calls.tsv] [-summary calls-summary.md] [-json calls.json]
make bench-calls        # scripts/bench/calls.sh: rivus-bench at the commit of rivus-bench.version, the output in bench-out/
```

- `-tsv` の列: lang, fixture, site, callee, implicit, class, detail。並びは lang, fixture, site, callee の順。`extra` / `extra_unprobed` の行の `callee` は、辺の呼び先の宣言の位置と名前、`implicit` は false。
- `-summary`(既定は標準出力)は言語ごとの表、`-json` は言語ごとの数(`lines`、`edge`、`uncertain`、`silent_miss`、`implicit_edge`、`implicit_no_edge`、`extra`、`extra_unprobed`、`static_edge`、`static_uncertain`、`static_silent_miss`)。
- フィクスチャごとに `rivus analyze -detail summary -graph`(uncertainty と、辺を持つグラフ)と `rivus graph calls`(辺)を、値の流れの計測と同じフラグ(`-numeric-taint` など。`rivusFlags`)と同じルールで動かす。解析が不完全、または時計の上限が効いたときは失敗にする。
- 正解の行の数と、分類した行の数が合わなければ失敗にする(分類できない行を黙って落とさない)。フィクスチャが無い言語、解析できない言語も失敗で、飛ばさない。
- 同じ入力は同じ出力になる(行は決まった順、乱数と時刻を使わない)。

### 呼び出しのラチェット(G8)

`scripts/bench/calls-baseline.json` は呼び出しの基準のファイル。言語(`go`、`dart`、`rust`)ごとに、`calls.json` の次の数を持つ(Rust は G15 で入れた)。値の流れのラチェット(上の「ラチェット」)と同じ作りで、`benchcmp calls-ratchet` が判定する。

| 数 | 向き | 扱い |
| --- | --- | --- |
| `silent_miss` | 低いほど良い | 守る(主な指標。辺も uncertainty も無い抜け) |
| `implicit_no_edge` | 低いほど良い | 守る(暗黙の呼び出しの、辺も uncertainty も無い抜け。`silent_miss` には混ぜない) |
| `edge` | 高いほど良い | 守る |
| `implicit_edge` | 高いほど良い | 守る |
| `static_silent_miss`、`static_edge` | 低い / 高いほど良い | 守る(静的な行。基準にこの 2 つがあるときだけ) |
| `extra` | 低いほど良い | 守る(rivus の余計な辺。基準に `extra` があるときだけ。G17) |
| `uncertain`、`implicit_uncertain`、`extra_unprobed`、`static_uncertain`、`lines` | | 読むだけ(判定しない)。`calls-summary.md` と Pages で見る |

- `uncertain` を守らないのは、`silent_miss` が `uncertain` へ動くのは「静かな抜けが減った」で、`edge` が増えれば `uncertain` は減るため。`extra` は、正解の側の抜け(#922 で Dart の行を 1 本ずつ調べて 0)と位置の約束の違いだけの辺(#943)を外したので、rivus の側の余計な辺の数として守る(G17)。`extra_unprobed` は、正解が持てない辺(プローブの無いコンストラクタへの辺。rivus-bench は本体のある関数にだけプローブを入れる)で、rivus の良し悪しを表さないので、読むだけにする。`lines` は正解(rivus-bench)で決まり、rivus の良し悪しではない。正解の側の抜けの欄(今は `extra_unprobed`)が増えたときは、その欄が rivus の良し悪しを表すかで、守るか読むだけかを決める。
- `extra` が基準より増えると失敗し、減ると基準の更新を促す(ほかの数と同じ)。基準に `extra` が無い言語は守らない(`static_*` と同じ。足す PR は base に対して悪くならない)が、一度入れた `extra` を消す PR は失敗にする。正解の版が上がって `extra` が動くとき(正解が辺を足したなど)は、`scripts/bench/rivus-bench.version` や `scripts/benchcmp/**` だけを変える PR の `-base` の比べが、ほかの数と同じく警告になる(`bench-base-mode.sh`)。ただし CI のラチェット本体(基準と測った数の一致)は警告にならないので、その PR で `-update` して動いた数と理由を PR の本文に書く。
- 悪くなった数があると失敗する。良くなった数があっても、基準を書き換えるまで失敗する(`benchcmp calls-ratchet -counts bench-out/calls.json -update` で書き換え、同じ PR でコミットする)。言語が片方にしか無いとき、`calls.json` の言語に正解の行が 0 のときも失敗する。成功したときは、比べた言語と行の数(`go: 264 lines, ...`)を出す。
- PR の CI では、`calls-baseline.json` が base のものより悪くなっていないかも見る(`benchcmp calls-ratchet -base BASE_FILE -baseline PR_FILE`)。base にまだ基準のファイルが無いときは見送る。定義や正解だけを変える PR(`scripts/ci/bench-base-mode.sh` が `warn` と言う)では、失敗ではなく警告になる。基準を緩めるのはユーザーだけで、手順は値の流れと同じ(上の「基準を緩める必要があるとき」)。
- `scripts/ci/bench-calls.sh` が呼ぶ。失敗の理由と、比べた言語・行の数は `calls-summary.md` の「ラチェット」の節に出る。ラチェットの失敗は、2 回走らせる検査(`BENCH_CALLS_REPEAT=1`)のあとで報告する。
- 呼び出しの数を変える PR(辺を直す、正解を上げる、rivus-bench の commit を上げるなど)は、同じ PR で基準も書き換える(上の「基準の更新の手順」と同じ。`-update` のあと、動いた数と理由を PR の本文に書く)。基準の数は `make bench-calls` で測った数(呼び出しの計測は `-numeric-taint` を付けない。`bench-flow` が保存した抽出を読む CI でも同じ数になる想定で、違えば CI が落ちるので `-update` で合わせる)。

### CI と Pages(G6)

CI の `bench-flow` ジョブ(と `pages.yml`)は、値の流れの計測のあとに `scripts/ci/bench-calls.sh` を走らせる(`scripts/ci/bench-flow.sh` から。ワークフローは変えていない)。`bench-out/` に `calls.tsv`、`calls.json`、`calls-summary.md` を出し、分類した行が 0、言語に行が無い、知らない class の行がある、`calls.json` と `calls.tsv` の数が合わない、のどれでも失敗にする。ラチェット(下の「呼び出しのラチェット」)で悪化も落とす。数字は Pages(`calls` の節、`coverage.json` の `calls`、`history.jsonl` の行ごとの `calls`)に出るだけで、`calls` には測った rivus のコミットと rivus-bench のコミットが付く。`BENCH_CALLS_REPEAT=1` は、2 回走らせて `calls.tsv` と `calls.json` が同じバイト列かを確かめる。

最初の数字(2026-12-06、CI の `bench-flow` のログ。rivus-bench 5c4aa164。rivus は PR の検証用のマージコミット):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | 暗黙: edge | 暗黙: edge なし |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 285 | 3 | 15 | 63 | 69 | 22 |
| go | 264 | 168 | 3 | 4 | 5 | 20 | 69 |

G8 のあとの数字(2026-12-06、`make bench-calls` をローカルで。rivus-bench 5c4aa164、`-numeric-taint` などの `rivusFlags` つき。(a) の直しと (b) の別数え。行ごとの原因は `scripts/bench/calls-notes.md`):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: edge なし |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 288 | 2 | 13 | 20 | 40 | 69 | 22 |
| go | 264 | 172 | 2 | 1 | 3 | 0 | 59 | 30 |

- 2 回の一致: CI の 1 ジョブの中で `BENCH_CALLS_REPEAT=1` で 2 回走らせ(Go・Dart の 658 行)、`calls.tsv` と `calls.json` はバイト列まで同じだった。
- 時間: `bench-flow` ジョブは約 3.5〜4.7 分から約 10.8 分に増えた(Measure の 1.5〜2 分が 8.5 分に。呼び出しの計測は 1 回 約 6〜7 分で、ほとんどが Dart)。`pages.yml` の計測も同じだけ延びる。

#### bench-flow ジョブの時間を戻す(G8)

G6 で延びた `bench-flow` ジョブ(main: Measure 2.5 分 → 9.6 分、ジョブ全体 4.6 分 → 11.9 分)を戻すため、`rivus analyze -detail summary` の重複をなくした。値の流れの計測と呼び出しの計測は、同じフラグ(`rivusFlags`)・同じルール・同じ `-detail summary` で `analyze` を走らせていた。

- `benchcmp -analysis-dir DIR` は、フィクスチャごとの `analyze` の出力を `DIR/<lang>/<fixture>.analysis.json` に残す。`benchcmp calls -analysis-dir DIR` は、そのファイルがあればそれを読み、無ければ今までどおり `analyze` を走らせる。
- `scripts/ci/bench-flow.sh` だけが `BENCH_ANALYSIS_DIR` を決めて(`flow.sh` と `calls.sh` が `-analysis-dir` に渡す)、抽出を 3 回から 2 回(値の流れの `analyze`、呼び出しの `index`)に減らす(下の「手順 2」で 1 回になる)。`make bench-flow` と `make bench-calls` を単独で動かすときは `BENCH_ANALYSIS_DIR` が空なので、今までと同じ(それぞれ自分で `analyze` を走らせる)。
- `BENCH_CALLS_REPEAT=1` の 2 回目は `BENCH_ANALYSIS_DIR` を外して走らせる(2 回目は全部やり直す)。
- (手順 1: 上の記録。`index` と `analyze` を 1 回にする案は、`rivus index -taint` のグラフが解析のあとに書かれ、関数の値のセルから見つかった候補の辺が入るので、辺が変わりうるとして見送った。下の手順 2 で調べて採った。)
- 手順 1 の出力の一致(Go のみ、rivus-bench 5c4aa164): 別々に走らせたものと、`BENCH_ANALYSIS_DIR` で走らせたものの `rows.tsv`、`calls.tsv`、`calls.json` はバイト列まで同じ。CI(PR #845、Go・Dart): `bench-flow` ジョブ全体 11.9 分 → 8.1 分、Measure 9.6 分 → 6.2 分(ジョブの残りは「Test the scripts」1.7 分と準備)。

#### 抽出を 1 回にする(手順 2)

`rivus analyze` に `-graph FILE` を足した。`rivus index -taint -graph` と同じ形式のグラフを、解析のあとに(関数の値のセルの候補を入れて)書く。値の流れの計測が `-analysis-dir` のもとに `<fixture>.graph.db` も残し、呼び出しの計測は、それと `analysis.json` を読むだけで `rivus` の抽出を走らせない(単独で動かすときは `analyze -graph` を 1 回走らせる)。フィクスチャごとの抽出は 1 回。

- 辺の一致: `cmd/rivus/analyze_graph_test.go` が、`analyze -graph` と `index -taint -graph` の `graph calls` が同じ行であること、`index`(構造だけ)の解決済みの行はすべて `analyze -graph` にもあることを確かめる(Go と Dart。Dart は `RIVUS_DART` が要る)。
- **出力は Go では同じ、Dart では違う。** Go: `rows.tsv`、`calls.tsv`、`calls.json` は手順 1 とバイト列まで同じ。Dart: `rows.tsv` は同じで、`calls.tsv` の 2 行が `uncertain unresolved_callee` から `edge value` に変わった(`declaredidentifier` の `fixture.dart:18:6` → `fixture.dart:9:12 func-lit`、`functionexpression` の `fixture.dart:29:6` → `fixture.dart:19:12 func-lit`)。`calls.json` の Dart は `edge` 288 → 290、`uncertain` 2 → 0。
- どちらが正しいか: 新しいほう(`analyze -graph`)。この 2 行は関数値(`func-lit`)の呼び出しで、構造だけの `index` は呼び先を解けず `unresolved_callee` にする。解析は関数の値のセルから呼び先を見つけるので、辺になる。正解(実行して観測した呼び出し)にもその辺があるので、`edge` が事実に合う。以前の計測は、構造だけのグラフで、解析が見つけた辺を `uncertain` に数えていた。
- CI(PR #852、Go・Dart): `bench-flow` ジョブ全体 8.1 分 → 7.5 分(7 分 30 秒)。内訳: Measure 6.2 分 → 4 分 54 秒、「Test the scripts」2 分 19 秒、準備 約 20 秒。6 分以内の目安には届いていない。Measure は 6 分を切ったが、ジョブの残りを使っているのは `scripts/ci` のスクリプトのテスト(Measure とは別の手順)で、これを縮めるのはこの PR の範囲の外。
- 時間(手元、Go・Dart、同じ負荷での 1 回ずつ、`-analysis-dir` あり。フィクスチャは 4 並列): 値の流れ 57 秒 → 95 秒(グラフを書く分と、同時に走らせた順の揺れを含む)、呼び出し 158 秒 → 32 秒。合わせて 215 秒 → 127 秒。


#### G8 のあとの main の時間と呼び出しの数字(G8 の確認)

main の push の CI(`ci.yml`、`bench-flow` と `script-tests` は別のジョブで並んで走る。#855 のあと)を 4 回見た。時刻は GitHub のジョブとステップの開始・終了(`gh run view <id> --json jobs`)。CI 全体は、run の作成から `ci-ok` の終了まで(いちばん遅い `test` のジョブで決まる)。

| main の push(run) | `bench-flow` 全体 | Measure | `script-tests` | CI 全体(`ci-ok` まで) |
| --- | ---: | ---: | ---: | ---: |
| #857(47670235169) | 5 分 6 秒 | 4 分 43 秒 | 2 分 5 秒 | 約 5 分 36 秒 |
| #856(47670148831) | 4 分 2 秒 | 3 分 44 秒 | 1 分 58 秒 | 約 6 分 9 秒 |
| #858(47669352362) | 4 分 54 秒 | 4 分 35 秒 | 2 分 16 秒 | 約 6 分 19 秒 |
| #854(47668191333) | 4 分 31 秒 | 4 分 15 秒 | 2 分 25 秒 | 約 5 分 46 秒 |

- `bench-flow` は 4 回とも 6 分以内(4 分 2 秒〜5 分 6 秒)。#852 の 7.5 分から、スクリプトのテストを `script-tests` に移した(#855)分と、Measure のゆれの分が減った。ジョブの残り(準備)は約 15〜20 秒。
- Measure の中の時間(#857 のログ): 呼び出しの計測は 50 秒(721 行)、残りが値の流れの計測。#858 の run は 4 分 35 秒、#856 は 3 分 44 秒で、run ごとに最大 1 分ほどゆれる。6 分に対する余裕は約 1 分。
- `script-tests` は `bench-flow` と並んで走るので、CI 全体を延ばさない(約 2 分)。CI 全体を決めているのは `test` のジョブ。

main の CI が実際に比べたもの(#857 と #856 のログ。`calls-summary.md` の内容もログに出る):

- 呼び出しのラチェット: `benchcmp calls-ratchet: ok (the same as the baseline; dart: 394 lines, go: 264 lines)`。Go 264 行・Dart 394 行(計 658 行)を `calls-baseline.json` と比べ、一致した。PR の base との比較(`-base`)は、push では `no BASE_SHA` で飛ばす(PR の CI で効く)。
- 値の流れのラチェット: `benchcmp ratchet: ok (the same as the baseline)`。分類した行 1044(Go 442、Dart 602)。
- 2 回の run で、分類した行の数(値の流れ 1044 行、呼び出し 658 行)と `calls-summary.md` の表は同じ。`calls.json` / `rows.tsv` そのものは artifact に上げていない(CI の artifact は `cicd-sensor-*` だけ)ので読めず、ログと `calls-summary.md` の数で確かめた。バイト列の一致は `BENCH_CALLS_REPEAT=1` の確認(上)で見ている。

G8 のあとの呼び出しの数字(main の CI、#857 の run。rivus 066ae5f9、rivus-bench 5c4aa164、`-numeric-taint` などの `rivusFlags` つき。#856 の run も同じ表):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: edge なし |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 290 | 0 | 13 | 20 | 40 | 69 | 22 |
| go | 264 | 172 | 2 | 1 | 3 | 0 | 59 | 30 |

(上の「G8 のあとの数字」はローカルの測定で Dart の edge 288・uncertain 2。#852 で 2 行が `edge` になり、CI と `calls-baseline.json` はこの表。)

G9 の起点(原因は `scripts/bench/calls-notes.md` の (c)):

| 言語 | 区分 | 行 | 原因 |
| --- | --- | ---: | --- |
| go | 明示の silent_miss | 1 | 標準ライブラリの関数が返したインターフェースの値の呼び出し(`errors.Unwrap` の結果の `u.Error()`)。uncertainty も無い |
| dart | 明示の silent_miss | 13 | mixin の `super.who()` の呼び先 12(mixin を適用した順で決まる)、パターンの `for` の要素の中の呼び出し 1 |
| go | 暗黙の edge なし | 30 | `errors.As/Is/Unwrap` が呼ぶメソッド 5、`fmt` が呼ぶ `Error/String/Format/GoString` 11、`sort.Sort` が呼ぶ `Len/Less/Swap` 6、標準ライブラリが呼ぶコールバック(関数リテラル)7、標準ライブラリのイテレータが呼ぶ range-over-func の本体 1 |
| dart | 暗黙の edge なし | 22 | ジェネレータの本体・`yield*` 5、`init`(トップレベル変数・フィールドの初期化)4、パターンの `==` / `<` 2、リダイレクトのコンストラクタ 2、コンストラクタの参照 1、補間と `toString` 4、`Box.call` 2、`forEach` などのコールバック 1、関数の参照 1 |

(uncertain は Go 2 行(チャネルを通った関数値)。`extra` は Go 3、Dart 20 で、`extra_unprobed` 40 行(Dart)は計測の側の数え方で、rivus-bench に返すもの。)


#### G9 のあとの main の呼び出しの数字(G9 の確認)

G9 の終わりの条件は、明示の呼び出しのサイレントな抜け(`silent_miss`)が Go と Dart で 0 であること、値の流れの数字が G8 の終わり(サイレントな見逃し 0、構造的な誤検出 0)から悪くならないこと。G9 の 3 つの PR(#865 mixin の `super`、#867 パターンの `for`、#866 候補が 0 の呼び出し)と、`graph calls` の kind の PR(#868)が main に入ったあとの、main の push の CI で照合した。

CI の実行(`bench-flow` ジョブ。`-numeric-taint` などの `rivusFlags` つき。既定のフラグでは測っていない):

| main の push(rivus の SHA) | CI の実行 | `bench-flow` | Go: silent_miss / uncertain | Dart: silent_miss / edge | 呼び出し・値の流れのラチェット |
| --- | --- | ---: | ---: | ---: | --- |
| a562b7e3(#866 のあと。G9 の 3 つと #868 が全部入った) | https://github.com/yagihash/rivus/actions/runs/47681647119 | 6 分 31 秒 | 0 / 3 | 0 / 303 | 両方 ok(`pages` の run も success: https://github.com/yagihash/rivus/actions/runs/47681647155) |
| 3b5668e4(#868 のあと。#866 の前) | https://github.com/yagihash/rivus/actions/runs/47680737328 | 4 分 52 秒 | 1 / 2 | 0 / 303 | 両方 ok |
| 19501d7d(#867 のあと。#868・#866 の前) | https://github.com/yagihash/rivus/actions/runs/47677896308 | 4 分 24 秒 | 1 / 2 | 0 / 303 | 両方 ok |

- 3 回とも、`calls.json` の元になる `calls.tsv` の行は 658(Go 264、Dart 394)、rivus-bench は 5c4aa164(v0.2.0)。Dart の数字(`edge` 303、`silent_miss` 0、`extra` 21、暗黙 69 / 22)は 3 回で一致した。Go は #866 のあとだけ、`silent_miss` 1 が `uncertain` に動いた(2 → 3)。一番上の 1 回だけが、G9 の 3 つの PR が全部入った main で、同じ SHA の run が 2 回あるわけではない(`calls.json` / `rows.tsv` は artifact に上げていないので、`calls-summary.md` の表とラチェットのログで比べた)。同じ main の別の push が増えたら、同じ数字になるはずで、`calls-baseline.json` との一致(ラチェット)が毎回それを見る。

G9 のあとの呼び出しの数字(a562b7e3 の run。rivus a562b7e3、rivus-bench 5c4aa164(v0.2.0)):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: edge なし |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 303 | 0 | 0 | 21 | 40 | 69 | 22 |
| go | 264 | 172 | 3 | 0 | 3 | 0 | 59 | 30 |

G8 の終わり(上の表)からの差と理由:

| 言語 | 欄 | G8 → G9 | 理由 |
| --- | --- | --- | --- |
| dart | edge / silent_miss | 290 → 303 / 13 → 0 | mixin の中の `super.who()` の 12 行(#865)、パターンを宣言する古典的な `for` の中の呼び出し 1 行(#867)が、`silent_miss` から `edge` になった |
| dart | extra | 20 → 21 | #865 で、`x.who()` の候補に出る `Base.who` などが 1 本増えた(CHA の候補。`scripts/bench/calls-notes.md` の (c)) |
| go | silent_miss / uncertain | 1 → 0 / 2 → 3 | `errors.Unwrap` の結果の `u.Error()`(候補が 0 のインターフェース呼び出し)が、呼び出しの記録の `no_candidates` として `uncertain` に数えられた(#866)。辺は張っていないので、`edge` は動かない |
| 両方 | `graph calls` の kind | 数は動かない | #868 は kind の書き方を揃えただけで、分類の数は変えない(CI の `calls-ratchet` が `calls-baseline.json` と一致) |

値の流れ(`baseline.json`): `benchcmp ratchet: ok (the same as the baseline)`。`baseline.json` は G8 の終わりのまま(Go・Dart とも `silent_miss` 0、`false_positive` 0。Go は `match` 188 / `match_caveat` 40、Dart は 275 / 40)で、ラチェットが一致を確かめている。呼び出しのラチェットも `benchcmp calls-ratchet: ok (the same as the baseline; dart: 394 lines, go: 264 lines)`。

G12 の起点: 暗黙の辺なしの行(Go 30、Dart 22)の原因ごとの数。呼ぶ位置に uncertainty がある行(`implicit_uncertain`。Go 4、Dart 9)と、辺も uncertainty も無い行(`implicit_no_edge`。Go 26、Dart 13)に分けた。分類の付け替えだけで、`edge`、`implicit_edge`、明示の行は動かない。`calls-ratchet` の基準は `implicit_no_edge` が Go 30 → 26、Dart 22 → 13 に下がっただけで、検査の対象は狭めていない(`implicit_uncertain` は読むだけの数)。

| 言語 | 行 | class | 原因 | 内訳 |
| --- | ---: | --- | --- | --- |
| go | 4 | `implicit_no_edge` | `errors.As` / `errors.Is` が呼ぶメソッド | errors-as 2、errors-is 2 |
| go | 11 | `implicit_no_edge` | `fmt` が呼ぶ `Error` / `String` / `Format` / `GoString` | fmt-error 5、fmt-format 2、fmt-gostring 1、fmt-string 3 |
| go | 3 | `implicit_no_edge` | `sort.Sort` が呼ぶ `Len` / `Less` / `Swap` | sort-sort 3 |
| go | 7 | `implicit_no_edge` | 標準ライブラリが呼ぶコールバック(関数リテラル) | slices-indexfunc 1、slices-sortfunc 2、sort-search 1、sort-slice 2、strings-map 1 |
| go | 1 | `implicit_no_edge` | 標準ライブラリのイテレータが呼ぶ range-over-func の本体 | rangestmt--func-std 1 |
| go | 4 | `implicit_uncertain` | `errors.Unwrap` が呼ぶ `Unwrap`(1)、`sort.Sort` が呼ぶ `Len` / `Less` / `Swap`(3)。`unmodeled_library_call` | errors-unwrap 1、sort-sort 3 |
| dart | 1 | `implicit_no_edge` | `sync*` の本体 | |
| dart | 4 | `implicit_no_edge` | `init`(トップレベル変数・フィールドの初期化) | |
| dart | 4 | `implicit_no_edge` | 補間と `toString` | `Tag.toString` 3、`Box.toString` 1 |
| dart | 2 | `implicit_no_edge` | パターンの `==` / `<` | |
| dart | 2 | `implicit_no_edge` | リダイレクトのコンストラクタ | `Dot._`、`Dot.named` |
| dart | 4 | `implicit_uncertain` | `async*` の本体 1、`yield*` 3。`graph:no_candidates` | |
| dart | 2 | `implicit_uncertain` | `Box.call`。`analysis:unresolved_callee` と `graph:no_candidates` | |
| dart | 1 | `implicit_uncertain` | コンストラクタの参照。`graph:no_candidates` | |
| dart | 1 | `implicit_uncertain` | `forEach` などのコールバック。`graph:no_candidates` | |
| dart | 1 | `implicit_uncertain` | 関数の参照。`graph:no_candidates` | |

合計は Go 30(`implicit_no_edge` 26 + `implicit_uncertain` 4)、Dart 22(13 + 9)。行ごとの位置は `bench-out/calls.tsv`(`gmake bench-calls`)で見られる。原因の詳細は `scripts/bench/calls-notes.md` の (c)。

G12 で Go の暗黙の辺なしの行(`implicit_no_edge` 26)は 0 になった(`implicit_edge` 59 → 89、`implicit_uncertain` は 4 → 0(辺が付いたので `implicit_edge` に動いた)、`edge` 172、`extra` 3 のまま。`gmake bench-calls` を 2 回走らせて `calls.tsv` は同じバイト列)。直しは呼び出しのグラフの側: `internal/frontend/goir/stdcalls.go` の表(標準ライブラリの関数が、渡された値のどのメソッド、どの関数値を呼ぶか)から、`rivus graph calls` が `implicit: true` の辺を出す。型や関数値が決められない呼び出しには `unresolved: implicit_callee_unknown`(`graph:implicit_callee_unknown`)の行を出す。表に無い本体の無い Go の関数に関数値を渡す呼び出しも、同じ印が付く。値の流れ(`analyze` の uncertainty)は変えていない。Dart は動かない。

条件を満たさないものは見つからなかった。明示の呼び出しの `silent_miss` は Go 0、Dart 0。値の流れの数字は G8 の終わりから動いていない。注意として、Go の `uncertain` 3 行のうち 1 行(`errors.Unwrap` の結果の `u.Error()`)は、辺が無く、呼び出しの記録の `no_candidates` だけが印になっている。値が流れる場合(`testdata/go-unwrap`)の分析の uncertainty は G10 のタスク(`scripts/bench/calls-notes.md` の (c))。


### G10 のあとの main の文字列の行の数字(G10 の確認)

G10(文字列の流れを測れるようにする)の終わりの条件を、main の push の CI(`bench-flow` と、既定のフラグの `bench-flow-default`)と Pages で照合した。#873(既定のフラグの計測と `bench-flow-default`)と #875(Go の `strings-map` の `map-callback-string` の `silent_miss` の直し)が main に入ったあとの数字。rivus-bench は v0.4.0(`6d09af63`)。一番下の 32e6ac0c の回だけ v0.3.0(`a9301d17`)で測っている(#874 で v0.4.0 に上げる前)。

CI の実行(`bench-flow` は `-numeric-taint` などの `rivusFlags` つき、`bench-flow-default` は `-numeric-taint` なしで文字列の行だけ。どの回も `main` の push で、2 つのジョブと両方のラチェットが success):

| main の push(rivus の SHA) | CI の実行 | `bench-flow` | `bench-flow-default` | 文字列の行(Go / Dart) | ラチェット(値の流れ / 既定のフラグ / 呼び出し) |
| --- | --- | ---: | ---: | ---: | --- |
| 48804c06(#875 のあと) | https://github.com/yagihash/rivus/actions/runs/47698911154 | 4 分 40 秒 | 3 分 44 秒 | 830(370 / 460) | 3 つとも ok(`pages` の run も success: https://github.com/yagihash/rivus/actions/runs/47698911134) |
| 03d2b104(#874 のあと。#875 の前) | https://github.com/yagihash/rivus/actions/runs/47695242583 | 4 分 41 秒 | 3 分 40 秒 | 830(370 / 460) | 3 つとも ok(`pages` の run も success: https://github.com/yagihash/rivus/actions/runs/47695242584) |
| 32e6ac0c(#873 のあと。rivus-bench v0.3.0) | https://github.com/yagihash/rivus/actions/runs/47692683152 | 4 分 29 秒 | 2 分 55 秒 | 823(365 / 458) | 3 つとも ok |

- ジョブの時間は、3 回とも目安の 6 分の中。超え続けてはいない。
- ラチェットが効いている: 3 回とも `benchcmp ratchet: ok (the same as the baseline)` が、`bench-flow`(`baseline.json`)と `bench-flow-default`(`baseline-default.json`)の両方に出ている。基準と一致を見る形なので、数字が動けば失敗になる。push(main)では `-base` は「not a pull request」で飛ばす。
- 「マージ後の 2 回」は、48804c06 と 03d2b104 の 2 回で、既定のフラグの Dart(`match` 235、`match_caveat` 34、`silent_miss` 0、`false_positive` 0)と、Go の `strings-map` の 1 行以外は一致した。その 1 行(Go の `strings-map` の `map-callback-string`、`silent_miss` → `uncertain_miss`)だけは、#875 が動かしたもので、48804c06 の 1 回で確かめ、#876 のあとの main の CI(2ec903c6、run 47705170245)でも、ラチェットが基準と一致したので閉じた。32e6ac0c は rivus-bench の版が違うので(v0.4.0 で文字列の行が 823 → 830 に増えた。前からある行の分類は動いていない: `scripts/bench/string-rows.md`)、数の一致には使っていない。

#### 1. 文字列の行の数字が CI と Pages に出ている

- CI: `bench-flow-default` の `default/summary.md` と、ジョブのログ(`rows classified (default flags): 830`、Go 370、Dart 460)。
- Pages(48804c06 の `coverage.json`、`rivus_bench` は `6d09af63`): `default_flags`(`rivus_flags` は `-no-builtin-sources-sinks -no-project-rules`。`-numeric-taint` なし)に言語ごとの数があり、サイトの「既定のフラグ(文字列の行)」の表と同じ元データ。

48804c06 の既定のフラグの数字(文字列の行。`coverage.json` の `default_flags`):

| 言語 | 正しく検出 | 注意つき | サイレントな見逃し | uncertainty つきの見逃し | 誤検出 | uncertainty つきの誤検出 | 検出なし(正常) | 暗黙: 検出された | 暗黙: 検出されない |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | 162 | 35 | 0 | 11 | 0 | 6 | 139 | 3 | 14 |
| dart | 235 | 34 | 0 | 0 | 0 | 0 | 181 | 6 | 4 |

#875 の前の 03d2b104 では Go の `silent_miss` が 1、`uncertain_miss` が 10 で、#875 のあとは 0 と 11。動いたのはこの 1 行だけで、Dart と、Go のほかの欄は同じ。

#### 2. 文字列の行のサイレントな見逃しと構造的な誤検出は Go と Dart で 0

48804c06 で、Go も Dart も `silent_miss` 0、`false_positive` 0(上の表)。`baseline-default.json`(Go は `match` 162 / `match_caveat` 35、Dart は 235 / 34)の `silent_miss`、`false_positive`、`match` を、ラチェットが毎回一致で確かめている(Dart の `match_caveat` は、基準も測った数も 34 に揃えた。以前の基準 40 は、#872 が Dart の A の 6 行(yield-value、async-star-yield、sync-star-yield、await-for-elem、foreachpat-second、declared-element)の注を外す前の数で、#872 は `baseline.json` の Dart(`match_caveat` 80 → 68、`match` 506 → 518)だけを直して `baseline-default.json` を直さなかった。移った 6 行の分類は `match_caveat` → `match` で、`implicit_*` には動いていない。このため `match` 229 → 235 と `match_caveat` 40 → 34 は同じ 6 行の動き。Go は `match` 162 / `match_caveat` 35 で、測った数と同じ。`match_caveat` は `baseline.json` と同じく参考で、ラチェットは見ない。意図どおりで、変えていない)。

0 でない行は、`uncertainty` つきの悪い行(`uncertain_miss`、`uncertain_false_positive`)で、Go だけにある。これは `silent_miss` でも `false_positive` でもない(印が付いている)。数は Go の `uncertain_miss` 11(#875 で 1 増えた)と `uncertain_false_positive` 6。原因は `scripts/bench/string-rows.md` の「悪い行は増えていない」と同じ形(クロージャ・`defer`・`recover`・イテレータを通る流れ、要素を区別しない `ctrl-2`)で、増えた 1 行は `strings-map` のコールバックを通る流れ(#875。呼びに uncertainty が付くようになった)。Dart は 0。

#### 3. 整数の行(`-numeric-taint` 付き)は G8 の終わりより悪くない

48804c06 の `bench-flow` の数字(`coverage.json` の `total`、全部の行。rivus-bench v0.4.0):

| 言語 | 正しく検出 | 注意つき | サイレントな見逃し | 誤検出 |
| --- | ---: | ---: | ---: | ---: |
| go | 355 | 75 | 0 | 0 |
| dart | 518 | 68 | 0 | 0 |

G8 の終わり(rivus-bench v0.2.0)は、Go が `match` 188 / `match_caveat` 40、Dart が 275 / 40 で、`silent_miss` と `false_positive` は両方 0(上の G9 の節)。`silent_miss` と `false_positive` は 0 のままで、`match` は減っていない(行が増えたため、数は大きい)。`scripts/bench/string-rows.md` が説明するとおり、v0.2.0 の `int` の行は消えておらず、分類の動きは `match_caveat` → `match` の 3 行と、`adjacentstrings` `joined`(Dart)の `match` → `implicit_reported` だけ。呼び出しの数字(`calls.json`)も G9 の終わりと同じ(Go: `edge` 172、`uncertain` 3、`silent_miss` 0。Dart: `edge` 303、`silent_miss` 0)。

#### 結論

3 つの条件は満たされた。満たさない行はない。注意は 2 つ。(1) Go の `strings-map` の 1 行は、#876 のあとの main の CI(2ec903c6 の run 47705170245)でも、`bench-flow-default` のラチェットが基準と一致し(Go の `silent_miss` 0)、確かめた(閉じた)。(2) 既定のフラグの Go に、`uncertainty` つきの悪い行(`uncertain_miss` 11、`uncertain_false_positive` 6)が残る。サイレントではない(rivus が印を付けている)ので終わりの条件には入らないが、G10 以降の課題。

### 既定のフラグの Go の uncertainty つきの行と `match_caveat`(G18 1、`capture_unbound` のあと)

既定のフラグ(`bench-flow-default`、`-numeric-taint` なし)の Go の文字列の行のうち、`uncertain_miss`、`uncertain_false_positive`、`match_caveat` の行を、原因の uncertainty の種類と、その原因のステップ(どの操作で付いたか)で分けた一覧。G12 の始めの一覧(`uncertain_miss` 11 と `uncertain_false_positive` 6 の 17 行)を、`capture_unbound` の直し(#946、#947、#955)のあとの数で書き直し、`match_caveat` も足した。

- 測り方: `BENCH_LANGS=go BENCH_FLOW_FLAGS=default BENCH_ANALYSIS_DIR=<dir> scripts/bench/flow.sh <out>`(`-no-builtin-sources-sinks -no-project-rules`。`-numeric-taint` なし)。rivus は a6a74808(main)、rivus-bench は v0.7.0(`63a3c462`)。Go の文字列の行は 370 行。手元の Darwin/arm64。
- 原因は、行ごとの `analyze` の結果(`BENCH_ANALYSIS_DIR`)の finding 自身の `uncertainties`(種類と位置)と、フィクスチャのソースで決めた。`uncertain_miss` の行は finding が無く、関数の uncertainty が印になっている。
- 数(main): `match` 164、`match_caveat` 38、`uncertain_miss` 6、`uncertain_false_positive` 8、`control_ok` 137、暗黙 3 + 14。悪い向きの行と注意つきの行は 52 行。
- G12 の始めの 17 行との違い: B(閉包が離れた所で呼ばれる)の 5 行は `capture_unbound` の直しで見逃しでなくなった(B2 `returned-capture-string` は `match`、B1 `loopvar-first-string`・B3 `loopvar-capture-string`・B4 `func-captured-string` は関数値の呼び出しの `dynamic_dispatch` が付く `match_caveat`、B5 `iterator-yield-string` は `pointer_alias` が付く `match_caveat`)。代わりに、B1・B3 の流れない対照 `ctrl-2` の 2 行が `control_ok` から `uncertain_false_positive` に動いた(#947 で見込んだ向き。閉包を積んだスライスの要素を区別しない)。A(4 行)と C(2 行)は同じ。

| 原因(uncertainty の種類) | ステップ | 行数(main → この変更) | 行(fixture / 行の id。`ctrl-2` は `uncertain_false_positive`、`*-string` の `uncertain_miss` は † 、ほかは `match_caveat`) |
| --- | --- | ---: | --- |
| `container_element_imprecision` | E1. map の定数の整数のキーの値(リテラル `map[int]string{0: …}`、`m[0]`、comma-ok `v, ok := m[k]`) | **6 → 0** | assignstmt--comma-ok `comma-ok-value-string`、compositelit--map `map-first-string`・`map-second-string`・`map-shared-string`、keyvalueexpr--map `map-value-string`、indexexpr--map `map-elem-string` |
| `container_element_imprecision` | E2. map の `delete` | **2 → 0**(G18 E2) | exprstmt--builtin `delete-rest-string`(`match_caveat` → `match`)、`ctrl-2`(`uncertain_false_positive` → `control_ok`) |
| `container_element_imprecision` | E3. map の `range` | 2 | rangestmt--map `map-key-string`、`map-value-string` |
| `container_element_imprecision` | E4. スライス・配列の `range` の途中で要素を書く | 6 | rangestmt--slice `slice-first-string`・`slice-written-string`・`ctrl-2`、rangestmt--array-pointer `pointer-first-string`・`pointer-written-string`・`ctrl-2` |
| `container_element_imprecision` | E5. 要素を動かす並べ替え(`sort.Slice`、`slices.SortFunc`、`sort.Sort`) | 3 | sort-slice `slice-moved-string`、slices-sortfunc `sortfunc-moved-string`、sort-sort `sort-moved-string` |
| `container_element_imprecision` | E6. ほかのスライス・配列の要素(`append` と `copy`、構造体の要素のフィールド、2 番目から始まるスライスへの書き込み、引数の配列を定数でない添字で読む `defer` のループ) | 5 | callexpr--builtin `builtin-append-string`、compositelit--elided `elided-field-string`、sliceexpr--two-index `two-shared-string`、deferstmt--loop `defer-lifo-string`・`ctrl-2` |
| `concurrency` + `container_element_imprecision` | F. チャネルの送受信(`select` を含む) | 8 | commclause--send `send-full-string`・`send-ready-string`、exprstmt--receive `receive-next-string`・`ctrl-2`、sendstmt--buffered `buffered-first-string`・`ctrl-2`、unaryexpr--lt-minus `recv-first-string`・`recv-second-string` |
| `dynamic_dispatch`(+ `container_element_imprecision`) | G. 閉包をスライス・チャネルに積んで呼ぶ関数値の呼び出し | 5 | forstmt--loopvar-closure `loopvar-first-string`・`ctrl-2`、rangestmt--loopvar-closure `loopvar-capture-string`・`ctrl-2`、sendstmt--func-value `func-captured-string` |
| `dynamic_dispatch` | H. インターフェースのメソッドの呼び出し | **7 → 4**(G18 1 H) | callexpr--interface-method `iface-arg-string`・`iface-receiver-string`(G18 1 H で `match`)、interfacetype--dynamic `dynamic-first-string`・`dynamic-second-string`、structtype--embedded-interface `embedded-receiver-string`、structtype--interface `holder-receiver-string`、typeassertexpr--interface `assert-interface-string`(G18 1 H で `match`) |
| `dynamic_dispatch` | I. 引数で渡った関数値の呼び出し(ジェネリックな関数の中) | 1 | indexlistexpr--func `generic-call-string` |
| `pointer_alias` | J. range-over-func の本体が捕まえた変数への書き込み | 1 | rangestmt--func-iterator `iterator-yield-string` |
| `numeric_stop` | A. 文字列を `byte` / `rune` にして戻す(下の A の節) | 4 | indexexpr--string `string-byte-string` †、sliceexpr--string `string-substring-string` †、rangestmt--string `string-rune-string` †、strings-map `map-callback-string` † |
| `unsupported_construct` | C. `recover()` が panic の値を受ける(下の C の節) | **2 → 0**(G18 C) | deferstmt--panic `panic-value-string`、deferstmt--recover-indirect `indirect-recover-string`(どちらも G18 C で `uncertain_miss` → `match`) |

合計は main で 52 行(`match_caveat` 38 + `uncertain_false_positive` 8 + `uncertain_miss` 6)、この変更のあとで 46 行(`match_caveat` 32)。種類で数えると `container_element_imprecision` が 24(E1〜E6)+ チャネルの 8 + G の 2、`dynamic_dispatch` が 13(G〜I)。ステップで数えると、いちばん大きいまとまりは F(チャネル、8)、H(インターフェース、7)、E1(map の定数のキー、6)、E4(6)だが、**直したときに消える行**は E1 がいちばん多い(6 行)。F の `concurrency` は goroutine の順を扱わない設計の注で、消すには並行のモデルが要る。H のうち、局所で型が 1 つに決まる呼び出し(`iface-arg`、`iface-receiver`、`assert-interface`)は 3 行。G18 1 H(下の節)のあとは 43 行(`match_caveat` 29)。

#### E1 を直した(この変更)

- 流れ: map のリテラルや `m[0] = …` で定数のキーに入れた値を、定数のキーで読む。rivus は map の値を全部 1 つのセル(`[]`)に入れていたので、別のキーの値も読めることになり、`container_element_imprecision` を付けていた。
- 直し: 配列・スライスの定数の添字(`internal/taint/elemidx.go` の `[k]`)と同じセルを、map の定数の整数のキーにも使う。どのキーにセルを分けるかは、`internal/frontend/goir/mapelem.go` が関数だけを見て、解析の前に決める(`ir.Instr.Index` を keyed の index_load / index_store にも付ける)。セルは書き足すだけで取り去らないので、セルを分けて注を外すのは、セルの中身がそのまま読める値になる所だけにする:
  - map がその関数で作られ(`make` かリテラル)、読み・書き・`range`・`len`・定数のキーの `delete` にしか使われない(ほかの呼び出しに渡す、別の場所に入れる、返す、閉包が捕まえる、のどれかがあれば、その map のキーはどれも分けない)。
  - 書き込みのキーがどれも定数(定数でないキーの書き込みは、どのキーの値も上書きしうる)。
  - そのキーを `delete` しない。そのキーへの書き込みのどれもが、ほかの書き込みと map の作り直しを通らない道で、そのキーの読みに届く(いつも上書きされる値、読みのあとにしか書かれない値は、セルに入っていても読まれないので、分けない)。
  - 当てはまらないキーと map は前のまま `[]` で、読みは `container_element_imprecision` を付ける。`range` と定数でないキーの読みは、どのキーの値も読む(注つき)。
- 確かめた形は `testdata/go/cases/mapkey`(`internal/taint/cases_mapkey_test.go`)。注が外れるのは、定数のキー、`make` のあとの書き込みと変数のコピー、comma-ok、ほかのキーの `delete`、片方の枝だけの書き込み・上書き、定数を 1 つだけ持つ変数のキー。注が残るのは、定数でないキーの読み・書き、`range`、上書き、そのキーの `delete`、書く前の読み、両方の枝での上書き、ほかの関数に渡す map、ループの回ごとに作り直す map。
- 数: 既定のフラグの Go で `match_caveat` → `match` が 6 行(E1 の全部)。ほかの行の分類は動かない(`rows.tsv` を行ごとに比べた)。`-numeric-taint` 付き(`gmake bench-flow` と同じ `rivusFlags`)では、同じ 6 つのフィクスチャの int と文字列の 12 行が `match_caveat` → `match`(Go: `match` 359 → 371、`match_caveat` 81 → 69)。組み合わせ(`combos`)の Go の行は 32 行が `match_caveat` → `match`(8 の文脈で 4 行ずつ。`match` 959 → 991、`match_caveat` 400 → 368)、呼び出し(`combo-calls.tsv`)は同じ。`silent_miss` と構造的な `false_positive` は動かない。

#### E2 を直した(G18 E2)

- 流れ: `delete(m, 0)` で消したキーの値は、セルから取り去れず `[]` に入っていた。ほかのキーの読み(`m[1]`)にも、消したキーの読み(対照)にも、注つきで見えていた。
- 直し: map がその関数の中だけで使われ(E1 と同じ条件)、`delete` のキーが定数のとき、`delete(m, k)` を「キー k のセルを空にする強い書き込み」にする。
  - `internal/frontend/goir/mapelem.go`: 消すキーにも、E1 のセルを分ける条件を適用する(`mapKeyCell`)。書き込み w と読み l の組ごとに、(a) w が、ほかの書き込み・`delete`・map の作り直しを通らない道で l に届く(このとき、w から l への道の上に `delete` が来うるなら、セルは「消した」とも「消していない」とも言えないので分けない)か、(b) w から l へのどの道も `delete` を通る、のどちらか。片方の枝だけの `delete`、ループの中の `delete`、定数でないキーの `delete`、消すキーの 1 つでもセルを分けられない map は、前のまま(`delete` は呼び出しで、そのキーは `[]` と注)。分けるときは、`delete(m, k)` を「キー k に値のゼロ値を書く」`index_store` にして(`Index` は k+1)、map の alloc に `Index` 1 を付ける(map がこの関数の命令だけで触られることを taint に伝える。`ir.Instr.Index` の説明にも書いた)。
  - `internal/taint/cellorder.go`: `Index` 1 の map の alloc を、アドレスが外に出ない alloc と同じく、順を見るセルにする(map は変数に入れて持つので、アドレスは store に使われ、今までは対象でなかった)。
  - `internal/taint/strong.go`: キーのセル `[k]` への `index_store`(値がポインタでないもの)を強い書き込みに数える。パスは `…/[k]` で、それより前に要素の段が無いものだけ。`internal/taint/transfer.go`: セルを持つキーの読み(`index_load`)が、強い書き込みで上書きされた書き込みを見ないようにする(`readAt`)。
- 確かめた形は `testdata/go/cases/mapkey`(`internal/taint/cases_mapkey_test.go`)。注が外れるのは、定数のキーの `delete` のあとのほかのキーの読み、`delete` のあとの書き直し、`delete` の前の読み。消したキーの読みは何も読まない(`DeleteC`、`DeleteRewriteC`)。注が残るのは、片方の枝の `delete`、ループの中の `delete`、定数でないキーの `delete`。
- 数: 既定のフラグの Go で `match_caveat` → `match` が 1 行(`delete-rest-string`)、`uncertain_false_positive` → `control_ok` が 1 行(`ctrl-2`)。`-numeric-taint` 付きでは、int の `delete-rest`(`match_caveat` → `match`)と `ctrl-1`(→ `control_ok`)も(Go: `match` 383 → 385、`match_caveat` 61 → 59)。組み合わせ(`combos`)の Go は、`exprstmt--builtin` の 4 行が 9 の文脈ごとに動く(`-numeric-taint` 付き: 文脈ごとに `match_caveat` → `match` が 2 行と、`uncertain_false_positive` → `control_ok` が 2 行)。呼び出し(`combo-calls.tsv`)は同じ。`silent_miss` と構造的な `false_positive` は動かず、ほかの行の分類も動かない(`rows.tsv`、`combo-rows.tsv` を main と行ごとに比べた)。規模の見張り(`gmake scale-watch`)は上限の中。
- 残る穴: 順を見る仕組みが止まる関数(ブロックが 4096 を超える、`delete` の書き手が 1 つのキーで 64 を超える)では、強い書き込みが効かず、消したキーの値が注なしで読まれうる。

#### H を直した(G18 1 H)

- 流れ: 同じ関数の中で `var s I = T{…}` と作ったインターフェースの値のメソッドを呼ぶ。呼び先は `T` のメソッドしかありえないのに、rivus はインターフェースの呼び出しにいつも `dynamic_dispatch` を付けていた。
- 直し: Go の extractor(`internal/frontend/goir/exactrecv.go`)が、lifted の SSA で受け手の値をたどり、関数の中で 1 つの具体的な型の値から作られた(`MakeInterface`。ほかのインターフェースへの変換 `ChangeInterface`、インターフェースへの型アサーション、同じ型だけが合わさる φ を通ってもよい)と形から言えるときだけ、呼び先をその型のメソッド 1 つにし、`ir.Callee.Exact` を付ける。解析(`internal/taint/calls.go`)は `Exact` の呼び出しに `dynamic_dispatch` を付けない。呼び出しのグラフ(VTA)の呼び先にそのメソッドが無ければ決めない。
  - 決めない形(注が残る): 受け手が引数で来る、フィールドや要素から読む、閉包が書き換える変数やポインタを渡した変数から読む(lifting がメモリに残すので、読みは `MakeInterface` でない)、呼び出しの結果、φ で別の型と合わさる、nil。
  - 「プログラム全体で実装が 1 つ」は閉じた世界の仮定なので、それだけでは決めない(#947 の「確かめていない所では残す向き」)。
  - インターフェースへの型アサーションの結果は、元の値と同じ型か nil(nil のメソッドの呼び出しはどこにも行かない)なので、呼び先は増えない。
- 確かめた形は `testdata/go/cases/exactrecv`(`internal/taint/exactrecv_test.go`)。注が外れるのは、値のリテラル、`&T{}`、具体的な型の引数の変換、同じ型の 2 つの値の φ、`any` からの型アサーション。注が残るのは、引数で来る受け手、2 つの型の φ、フィールドを通る受け手、閉包が書き換える変数、ポインタを渡した変数、引数からの型アサーション。どのインターフェースにも実装を 2 つ置き、「実装が 1 つ」で決まらないようにした。
- 数(rivus は d5f71793 と、この変更。rivus-bench v0.7.0。手元の Darwin/arm64。Go だけを測り、`rows.tsv`・`combo-rows.tsv` を行ごとに比べた):
  - 既定のフラグ(`-numeric-taint` なし、文字列の行): `match_caveat` → `match` が 3 行(`iface-arg-string`、`iface-receiver-string`、`assert-interface-string`。H の局所で型が 1 つに決まる行の全部)。Go: `match` 170 → 173、`match_caveat` 32 → 29。
  - `-numeric-taint` 付き(`rivusFlags`): 同じ 3 つの行の int と文字列の 6 行が `match_caveat` → `match`。Go: `match` 371 → 377、`match_caveat` 69 → 63。
  - 組み合わせ(`combos`、`-numeric-taint` 付き): Go の文脈 iface の 151 行のうち 126 行が `match_caveat` → `match`。残る 25 行は、文脈 call の `match_caveat` 25 行と、フィクスチャも uncertainty の種類も同じ(iface の包みの `dynamic_dispatch` は全部消えた)。ほかの 8 つの文脈も、`iface-receiver` と `assert-interface` の 2 行ずつが `match_caveat` → `match`。Go の合計: `match` 991 → 1133、`match_caveat` 368 → 226。
  - 呼び出し(`calls.tsv`、`combo-calls.tsv`)は同じ。`silent_miss` と構造的な `false_positive` は動かない(Go は 0 のまま)。ほかの行の分類も動かない。
  - 規模の見張り(`testdata/go-scale/expected`)は、`dyn` の `DynQuiet`(`var d dyn.Doer = dyn.Const{}`)の 1 つの `dynamic_dispatch` が消えた(`dyn-w1.json` 41 → 40、`all-w1.json` 104 → 103)。finding は同じ。
  - #976(関数の中だけで使うスライス・チャネルの関数値の候補)と合わせた main(5e198c3c)にマージしたあとで測り直した数(基準の数): 既定のフラグの Go `match` 174、`match_caveat` 28。`-numeric-taint` 付き `match` 379、`match_caveat` 61。組み合わせは iface を含む 8 文脈が `match` 127 / `match_caveat` 24、generic が 126 / 25(iface の `match_caveat` は、やはり文脈 call と同じ数)。2 つの変更の動いた行は重ならず、数はそれぞれの差の和になった。呼び出しの数は基準と同じ。
- 残る H の 4 行(既定のフラグ): `dynamic-first-string`・`dynamic-second-string` は φ で 2 つの型が合わさる受け手(`rt.D()` で選ぶ。呼び先は本当に 2 つで、注は正しい)。`embedded-receiver-string`・`holder-receiver-string` は構造体のフィールドを通る受け手で、上の「入れ物を通す」に当たり、決めない。フィールドを通る形を決めるには、フィールドに入れた値の型を覚えて、その間に書き換えが無いことを確かめる作りが要る。

#### 残りの原因の直し方の案と、直さない理由

- **E2(map の `delete`)**: `delete(m, 0)` のあとに読まれるのは消えた値ではないが、セルは値を取り去れない。消したキーの値は `[]` に入るので、ほかのキーの読み(`delete-rest` の `m[1]`)にも注つきで見える。案: `delete` を、キー k のセルを空にする「強い書き込み」として扱う(`internal/taint/strong.go` の、関数のセルの上書きと同じ作り。今は要素のパスを対象にしていない)。あるいは、消したキーの値を `[]` でなく、注の付く別のセルに入れて、ほかのキーから見えないようにする。**直した(G18 E2)。** 下の「E2 を直した」。
- **E3(map の `range`)**: どの要素も読むのが正しい形で、キーが 1 つの map でも、キーと値の組を区別しないと注は外せない。案: キーが定数だけの map の `range` を、キーごとの読みに分ける。大きい割に行が少ない(2 行)。
- **E4(`range` の途中の書き込み)・E5(並べ替え)**: どの回にどの要素を読むかの順が要る。E4 は `seqdrop`(順に依らない形で注を外す)の対象外の形(ループの中で別の要素を書く)。E5 は並べ替えが要素を動かす(`mixElems`)ので、注は正しい。直さない。
- **E6**: `append` と `copy` の結果の添字、構造体の要素のフィールド、2 番目から始まるスライスへの書き込み(`[~]`)、定数でない添字の `defer` のループ。それぞれ個別の形で、1 つずつ 1 行。注が正しいか、直せるかは、下の「注意つきの行の原因ごとの照合」の 5(00248)に書いた(`append`・構造体の要素のフィールド・2 番目から始まるスライスは直す案、`defer` のループは理由つきで残す)。
- **F(チャネル)**: `concurrency` は goroutine の順を扱わない設計の注。同じ goroutine の中のバッファ付きチャネルの順(`buffered-first`、`recv-first`)は案になるが、`select` の形も要る。
- **G(閉包を積んで呼ぶ)**: 閉包を積んだスライス・チャネルの要素の区別(E と同じ)と、関数値の候補の区別(`scripts/bench/capture-unbound.md` の案 2 のセル)が両方要る。
- **H(インターフェース)**: 受け手が同じ関数の中で 1 つの型から作られた値なら(`var s I = T{…}; s.add(n)`)、呼び先は 1 つに決まり、`dynamic_dispatch` を付けなくてよい(3 行。G18 1 H で直した、上の節)。構造体のフィールドを通る値(`embedded-receiver`、`holder-receiver`)と、2 つの型から選ぶ値(`dynamic-first`・`dynamic-second`。候補は 2 つでどちらも本体を読んでいる)は、別の判断が要る。
- **I・J**: 関数値の引数の候補は呼び出し側で決まる(I)。J は `pointer_alias` で、捕まえた変数のセルを別名で書く近似の注。
- **A(4 行)・C(2 行)**: 下の A と C の節のとおり。A は `-numeric-taint` の切り替えの話、C は `recover()` のモデル。

#### A. 数値の taint の切り替え(G12 の始めの一覧から引き継いだもの)

- 流れ: A1 は `s[n-1]` の `byte` を `string(b)` に、A2 は `t[0]` の `byte` を、A3 は `range s` の `rune` を `string` に戻して `sink` に渡す。文字列から 1 文字を取ると rivus は `numeric_stop`(数値か bool になった)にして止める。`-numeric-taint` はこれを追う切り替えで、既定ではそれが止まる所。A4 は `strings.Map` のコールバックが `rune` を受けて返すので、`char_read_in_callee` の `numeric_stop` を出す(#875 で `silent_miss` から変えた行)。
- 直し方: **rivus の解析**(既定で文字の読みを追うか、`string` ↔ `byte` / `rune` の往復を数値の taint から外すかの設計)か、**rivus-bench の正解**(「既定では追わない」と決めるなら、この 4 行は `-numeric-taint` が要る流れとして、正解を `flow: false` か対象外にする)。どちらにするかは別に決める。いずれも uncertainty は原因を正しく指している(誤った印ではない)。
- G12 の暗黙の呼び出しの直しで消える見込み: **無い**(呼び出しの話ではない)。

#### C. `recover()` のモデルが無い(G12 の始めの一覧から引き継いだもの)

- 流れ: `panic(a)` の値を `defer` の関数の `recover()` が受けて返す。`recover()` に panic の値が渡るモデルが無く、`unsupported_construct` を出して止める。
- 直し方: **rivus の解析**(`panic` の値を、同じ goroutine の `defer` の中の `recover()` の結果に結ぶモデル。C2 は「直接 `recover()` する関数だけが受ける」区別も要る)。
- G12 の暗黙の呼び出しの直しで消える見込み: **一部**。`panic` と関数の終わりから `defer` の関数への暗黙の辺は `implicit_no_edge`(暗黙の行)で、G12 の直しで辺が付く見込みがある。ただし辺が付いても `recover()` のモデルが無いので、この 2 行の uncertainty は消えない(辺は必要条件で、十分条件ではない)。
- 直した(G18 C): `recover()` は、それを呼ぶ関数を `defer` した関数の panic の値を返す(`internal/taint/recover.go`)。
  - Go の `panic(v)` を、例外の throw と同じく、関数の投げる値の欄(`excRoot`、要約の `OutThrow`)に入れ、呼んだ先の panic も呼び出しの所で呼び手の欄に上げる。今までは Go の panic は追わなかった(`HasExceptions` は Dart だけ)。追うのは、解析するコード(依存でない関数)に `recover()` があるプログラムだけ(読むのは `recover()` だけなので、無いプログラムの要約は変わらない)。`go` 文の呼び出しの panic は別の goroutine のもので、呼び手の欄に上げない。
  - `recover()` の結果は、引数と同じ記号の要素(`panicParam`)。要約を当てる所で、`defer` の呼び出しならその呼び手の投げる値(`excRoot`)に、go/ssa の包み(`$bound`、`$thunk`。runtime は包みを通して recover させる)ならその包みの `panicParam` に、それ以外の呼び出し(ふつうの呼び出し、`go` 文、作った所で当てる閉包)では何もない値になる。Go の決まり(`recover()` が値を返すのは defer された関数が直接呼ぶときだけ)どおり、`indirect-recover` の `tryRecover()` は nil を返す。
  - 呼び出しを飛ばす印(`callSig`)に、`defer` の呼び出しでは呼び手の投げる値の欄の版を足した(`panic` は `defer` の後に来るので、それを見て当て直す)。
  - 注が残る形: `recover()` を呼ぶ関数が、見えない所で `defer` されうる(公開された関数、値として渡す関数・閉包)ときは、前と同じ `unsupported_construct` をその `recover()` に付ける。
  - 確かめた形は `testdata/go/cases/recover`(`internal/taint/recover_test.go`)。流れる: 関数の中の直接の panic、呼んだ先の panic、名前の付いた関数の `defer`、閉包の中の sink。流れない: 間接の `recover()`、panic の無い道、別の goroutine の panic。注が残る: 公開された関数、引数で渡して `defer` される閉包。
  - 数(rivus は d913ee85 と、この変更。rivus-bench v0.8.0。手元の Darwin/arm64。Go だけを測り、行ごとに比べた): 既定のフラグ(`-numeric-taint` なし)で `uncertain_miss` → `match` が 2 行(上の C の 2 行。Go: `match` 174 → 176)。`-numeric-taint` 付き(`rivusFlags`)で 4 行(int の `panic-value`・`indirect-recover` も。`match` 379 → 383、`uncertain_miss` 4 → 0)。組み合わせ(`combos`)は 9 つの文脈で 2 行ずつ、18 行が `uncertain_miss` → `match`(`match` 1142 → 1160)。呼び出し(`calls.tsv`、`combo-calls.tsv`)は同じ。`silent_miss` と構造的な `false_positive` は動かず、対照の行は `control_ok` のまま。規模の見張り(`testdata/go-scale/expected`)は動かない。

#### 数が動いたら

数え直すには、上の測り方で `rows.tsv` の `class` が `match_caveat` / `uncertain_miss` / `uncertain_false_positive` の `lang = go` の行を取り出し、行ごとの `analyze` の結果の finding の `uncertainties` を見る。rivus-bench の版が上がると行は変わる。

### 注意つきの行の原因ごとの照合(G18 の終わりの確認、00231)

G18 の終わりの条件「原因ごとに、直したか、理由が書かれている。値の流れと呼び出しの数字が悪くならない」を、今の main の `match_caveat`・`uncertain_miss`・`uncertain_false_positive` の行で照合した。原因の一覧は Go が上の「既定のフラグの Go の uncertainty つきの行と `match_caveat`」、Dart が `scripts/bench/caveats-dart.md`。ここは、どの原因が済み、どれが理由つきで残り、どれが直す案になっているか(00248 まで理由が無かった 4 つの原因を調べた結果)を 1 か所に集めた表で、解析は直さない。

- 測った rivus は 9710ff9a(#1006 のマージ、Dart の `yield*` の直しのあとの main)、rivus-bench は v0.13.0(`b5b2007b`)、手元の Darwin/arm64、Go と Dart(Rust は G19)。
- 測り方: `BENCH_LANGS=go,dart BENCH_ANALYSIS_DIR=<dir> scripts/bench/flow.sh <out>`(`-numeric-taint` 付き。`gmake bench-flow` と同じ `rivusFlags`)と、`BENCH_FLOW_FLAGS=default` を足した同じ呼び出し(既定のフラグ、文字列の行だけ)。どちらも組み合わせ(`combos`)を含む。呼び出しは `BENCH_ANALYSIS_DIR` を渡した `scripts/bench/calls.sh`。Dart の extractor はこのソースから `scripts/bench/dart-extractor.sh` で作ったもの。
- 原因への当て方: 行の `fixture` と `id`、`rows.tsv` の `uncertainty_kinds` を、上の 2 つの文書の原因の行と照らした。**どの行も、下の表のどれかの原因に当たった**(Go 既定 38 行、Go `-numeric-taint` 73 行、Dart 既定 12 行、Dart `-numeric-taint` 24 行。合計は下の各表の行数の和と同じ)。文書に無い原因が 3 つあった(E7、Q、R。下)。
- 00248 で、理由が無かった 4 つの原因(E6、E7、Q、R)を調べて、下の 5・6 を書き直した。測った rivus は 6c495e8c(#1007 のマージ)、rivus-bench は v0.13.0(`b5b2007b`)、手元の Darwin/arm64。この変更は文書だけで、解析は直していない。

#### 1. 前の数(G18 の始め)と今

`silent_miss` と構造的な `false_positive` は、どちらも 0(Go と Dart、値の流れと組み合わせ)。

| 計測 | 前(G18 の始め) | 今(9710ff9a) |
| --- | --- | --- |
| Go 既定(文字列 370 行) | `match` 164、`match_caveat` 38、`uncertain_miss` 6、`uncertain_false_positive` 8、`control_ok` 137(上の「既定のフラグの Go の uncertainty つきの行」の数。a6a74808) | `match` 177、`match_caveat` 27、`uncertain_miss` 4、`uncertain_false_positive` 7、`control_ok` 138 |
| Go `-numeric-taint` | `match` 359、`match_caveat` 81(G16 のあとの `baseline.json`)。`uncertain_miss` は C(上の「C を直した」)の前が 4、`uncertain_false_positive` は E2 の前が 16(それぞれの節の数から) | `match` 385、`match_caveat` 59、`uncertain_miss` 0、`uncertain_false_positive` 14 |
| Dart 既定(文字列 460 行) | `match` 239、`match_caveat` 30(`caveats-dart.md` の「今の数(G18 1)」) | `match` 257、`match_caveat` 12 |
| Dart `-numeric-taint` | `match` 526、`match_caveat` 60 | `match` 562、`match_caveat` 24 |
| 呼び出し(`calls.sh`) | Go `edge` 172・`implicit_edge` 89・`extra` 0、Dart `edge` 303・`implicit_edge` 82(G16 のあと)・`extra` 17 | Go は同じ、Dart は `implicit_edge` 84・`extra` 15、`silent_miss`・`implicit_no_edge`・`static_silent_miss` は 0 |
| 組み合わせ(`combos`) | G16 のあとの数は、あとで足された文字列の行と戻り値の向き(rivus-bench v0.9.0〜v0.13.0)を含まないので、同じ土俵では比べられない(G16 の表を参照) | 基準(`combos-baseline.json`)と同じ。下の「3. 組み合わせ」 |

悪くなった欄は無い。測った数は、CI と同じコマンドで 4 つの基準と照らして全部「基準と同じ」だった: `benchcmp ratchet`(`baseline.json`、`baseline-default.json`)、`benchcmp calls-ratchet`(`calls-baseline.json`)、`benchcmp combos-ratchet`(`combos-baseline.json`、`-numeric-taint` 付きと `-default-flags` の両方)。基準のファイルは変えていない。

#### 2. 原因ごとの表

状態は 4 つ: **直した**(PR)、**理由つきで残す**(理由の場所)、**ユーザーが決める**(下の 4)、**直す案**(下の 5。直し方・触るファイル・動く行を書いた。別のタスクにできる。00248 で「理由が無い」だった原因を、調べて 2 つに分けた)。行数は「既定 / `-numeric-taint`」(`-numeric-taint` 付きは int の行と文字列の行を数え、対照の `ctrl-*` を含む)。「行」は、その原因に当たる行の fixture。

Go:

| 原因 | 行数(既定 / `-numeric-taint`) | 状態 | PR、または理由の場所 | 行(fixture) |
| --- | ---: | --- | --- | --- |
| E1 map の定数の整数のキー | 0 / 0 | 直した | #970 | (Go の `match_caveat` 6 行が `match`) |
| E2 map の `delete` | 0 / 0 | 直した | #996(G18 E2) | |
| H のうち局所で型が 1 つに決まる呼び出し | 0 / 0 | 直した | #977(G18 1 H) | |
| B 閉包が離れた所で呼ばれる(`capture_unbound`) | 0 / 0 | 直した | #946、#947、#955(G (閉包を積んで呼ぶ)の 4 行はその残り) | |
| C `recover()` | 0 / 0 | 直した | #985(G18 C) | |
| 関数値の候補(G17)と `extra` | 0 / 0 | 直した | #976 | `sendstmt--func-value` の `func-captured-string` は `match` |
| E3 map の `range` | 2 / 4 | 理由つきで残す | 上の「残りの原因の直し方の案と、直さない理由」の E3(どの要素も読むのが正しい形) | rangestmt--map `map-key`・`map-value` |
| E4 スライス・配列の `range` の途中で要素を書く | 6 / 12 | 理由つきで残す | 同 E4(回ごとの順が要る。`seqdrop` の対象外) | rangestmt--slice、rangestmt--array-pointer の `*-first`・`*-written`・`ctrl-2` |
| E5 要素を動かす並べ替え | 3 / 6 | 理由つきで残す | 同 E5(`mixElems` で要素が動くので注は正しい) | sort-slice、slices-sortfunc、sort-sort |
| F チャネルの送受信 | 8 / 16 | 理由つきで残す | 同 F(`concurrency` は goroutine の順を扱わない設計の注) | commclause--send、exprstmt--receive、sendstmt--buffered、unaryexpr--lt-minus |
| G 閉包をスライス・チャネルに積んで呼ぶ | 4 / 8 | 理由つきで残す | 同 G(要素の区別(E)と関数値の候補の区別の両方が要る) | forstmt--loopvar-closure、rangestmt--loopvar-closure(`*-first`・`*-capture`・`ctrl-2`) |
| H のうち残る 4 行 | 4 / 8 | 理由つきで残す | 上の「H を直した」の「残る H の 4 行」(2 つの型の φ は注が正しい、フィールドを通る受け手は決めない) | interfacetype--dynamic、structtype--embedded-interface、structtype--interface |
| I 引数の関数値の呼び出し(ジェネリックな関数の中) | 1 / 2 | 理由つきで残す | 同 I・J(候補は呼び出し側で決まる) | indexlistexpr--func `generic-call` |
| J range-over-func が捕まえた変数への書き込み | 1 / 2 | 理由つきで残す | 同 I・J(`pointer_alias` は別名で書く近似の注) | rangestmt--func-iterator `iterator-yield` |
| A 文字列から 1 文字を取って戻す | 4 / 4 | ユーザーが決める | 下の 4 | indexexpr--string、sliceexpr--string、rangestmt--string、strings-map(既定では `uncertain_miss` 4 行。`-numeric-taint` 付きでは `string-byte`・`string-substring` の int と文字列の 4 行が `match_caveat`、`string-rune`・`map-callback` は `match`) |
| E6 の `defer` のループ(定数でない添字) | 2 / 4 | 理由つきで残す | 下の 5(注は正しい。添字だけ直すと `ctrl-*` が構造的な誤検出になる。00248) | deferstmt--loop `defer-lifo`・`ctrl-1`・`ctrl-2` |
| E6 の構造体の要素のフィールド(`s[0].x`) | 0 / 0 | 直した | #1013(G18 PR 1/4、00250) | (compositelit--elided `elided-field` の 2 行が `match`) |
| E7 map の定数のキーの `m[0]++` | 0 / 0 | 直した | #1013(G18 PR 1/4、00250) | (incdecstmt--map `step-elem` が `match`) |
| E6 の `append`、2 番目から始まるスライスへの書き込み | 0 / 0 | 直した | #1015(G18 PR 3/4、00250) | (callexpr--builtin `builtin-append`・`builtin-append-string`、sliceexpr--two-index `two-shared`・`two-shared-string` が `match`) |

Go の合計は既定 35 行(= 理由つきで残す 31 + ユーザーが決める 4 + 直す案 0)、`-numeric-taint` 66 行(= 62 + 4 + 0)。

Dart:

| 原因 | 行数(既定 / `-numeric-taint`) | 状態 | PR、または理由の場所 | 行(fixture) |
| --- | ---: | --- | --- | --- |
| K1・K2 リストのリテラルの条件つきの要素と `for` の要素 | 0 / 0 | 直した | #984(G18 K1・K2) | |
| K3・K4・M spread、`...rest`、`Set` のリテラル | 0 / 0 | 直した | #993(G18 K3・K4・M) | |
| E1 map の定数の整数のキー | 0 / 0 | 直した | #1005(G18 E1) | |
| F2 `yield*` を通るジェネレータ | 0 / 0 | 直した | #1006(G18 F2) | |
| O 暗黙のコール参照 | 0 / 0 | 直した | #986(G18 O。Dart の `implicitcallreference` の行、組み合わせの `暗黙: uncertain` 16 も 0) | |
| F1 ループが要素を順に取り出して上書きし、`break` で止まりうる | 6 / 12 | 理由つきで残す | `caveats-dart.md` の「直さない理由」F1(回数を数えないので注は正しい) | forstatement--for-in、foreachpartswithidentifier、forstatement--await-for の `*-first`・`*-second` |
| L 定数でないインデックス・キー | 3 / 6 | 理由つきで残す | 同 L(書く・読む要素が決まらない。注は正しい) | assignmentexpression--index、mapliteralentry、setormapliteral--map |
| I 条件で 2 つの関数リテラルから選んだ関数値の呼び出し | 1 / 2 | 理由つきで残す | 同 I(候補が 2 つで、どちらが呼ばれるかは条件で決まる) | functionexpressioninvocation `invoke-arg` |
| P パッケージ変数・static フィールドの読み | 2 / 4 | 理由つきで残す | 下の 4(ユーザーの決め、2026-12-08。00250)と `caveats-dart.md` の P(暗黙の呼び出しまで数えないと注を誤って外す。得るのは 1〜2 行。Go は goroutine で前提が成り立たない) | toplevelvariabledeclaration `top-level-write-read`、prefixedidentifier `prefixed-static` |

Dart の合計は既定 12 行(= 理由つきで残す 12 + ユーザーが決める 0 + 直す案 0)、`-numeric-taint` 24 行(= 24 + 0 + 0)。Dart の `uncertain_miss`・`uncertain_false_positive` は 0。

#### 3. 組み合わせ(`combos`、文脈ごと)

組み合わせの注意つきの行は、文脈ごとに、同じ原因の数になる(`combo-rows.tsv` の `fixture` を原因に当てて数えた)。数えたのは `match_caveat`、`uncertain_miss`、`uncertain_false_positive` の和。向きは `arg`(引数の向き)と `ret`(戻り値の向き)。文字列の行は既定のフラグで測る(Go・Dart とも `arg` だけ。`ret` は文字列の行が無い)。数は文脈ごと(Go は 9 文脈、Dart は 8 文脈)、`generic` だけ違う所は括弧に書く。

| 言語・向き・フラグ | 文脈ごとの注意つきの行 | 理由つきで残す | A(ユーザーが決める) | 直す案 | 全文脈の合計 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Go `arg` `-numeric-taint` | 54 | 50 | 4 | 0 | 486 |
| Go `ret` `-numeric-taint` | 27 | 25 | 2 | 0 | 243 |
| Go `arg` 既定 | 29 | 25 | 4 | 0 | 261 |
| Dart `arg` `-numeric-taint` | 14 | 14 | 0 | 0 | 112 |
| Dart `ret` `-numeric-taint` | 7 | 7 | 0 | 0 | 56 |
| Dart `arg` 既定 | 7 | 7 | 0 | 0 | 56 |

- 原因の数は、Go の `arg` `-numeric-taint` の 1 文脈で A 4、E3 2、E4 8、E5 6、E6 6、F 12、G 8、H 6、I 2、J 2(= 54。E6 は `defer` のループの 4 行だけが残る。#1013 で構造体の要素のフィールドと E7 が、#1015 で `append` が `match` になった。2 番目から始まるスライス `two-shared` は組み合わせの fixture に無い)。`ret` は A 2、E3 1、E4 4、E5 3、E6 2、F 6、G 4、H 3、I 1、J 1(= 27)。既定の `arg` は A 4、E3 1、E4 4、E5 3、E6 2、F 6、G 4、H 3、I 1、J 1(= 29)。Dart の `arg` は F1 6、I 2、L 6(既定は 3、1、3)。`ret` は F1 3、I 1、L 3、R 1。
- 全文脈の合計の内訳(Go `arg` `-numeric-taint` 486 = 理由つき 450 + A 36 + 直す案 0、`ret` 243 = 225 + 18 + 0、既定 261 = 225 + 36 + 0。Dart `ret` 56 = 56 + 直す案 0)。Go の `arg` `-numeric-taint` の 486 は `match_caveat` 360 と `uncertain_false_positive` 126、既定の 261 は `match_caveat` 198 と `uncertain_false_positive` 63(A の 4 行 × 9 文脈は、`-char-taint` が既定で on になって `uncertain_miss` から `match_caveat` に移った)。
- **組み合わせだけに出る原因は 2 つあった**(Go の Q は #1014 で、Dart の R は #1016 で直した。下の 5)。ほかは、文脈によらず、元の行と同じ原因。Dart の P(`toplevelvariabledeclaration`、`prefixedidentifier`)は、組み合わせに fixture があるが、`global_var` の注は付かず、`match`(`prefixedidentifier` は 24 行)になる。
- 文脈 iface の `match_caveat` は、文脈 call と同じ数になっている(H の直しのあと。下の「G16 の終わりに挙げた残りと、そのあとの状態」の iface の項)。文脈 generic も、call と同じ数になった(Q の直しのあと)。

#### 4. ユーザーが決めるもの

**A. 文字列から 1 文字を取って文字列に戻す形**(Go の 4 行。`string-byte`、`string-substring`、`string-rune`、`map-callback`)。今の rivus は、既定のフラグでは 1 文字を数値として扱い(`numeric_stop`)、流れを止めて `uncertain_miss` にする。uncertainty は原因を正しく指している(誤った印ではない)。選択肢と、動く行の数:

| 選択肢 | 既定の Go の 4 行 | 組み合わせ(既定、Go) | 測ったか |
| --- | --- | --- | --- |
| (1) 既定で `-numeric-taint` と同じに追う | 4 行の `uncertain_miss` → `match` 2 行(`string-rune-string`、`map-callback-string`)と `match_caveat` 2 行(`string-byte-string`、`string-substring-string`。`container_element_imprecision`) | 文脈ごとに 4 行(36 行)が同じように動く | 4 行は `-numeric-taint` 付きの文字列の行の結果(上の表)。ただし、既定が `-numeric-taint` になると、文字列の行だけでなく int の流れも出るので、ほかのプロジェクトで finding が増える。その量は測っていない |
| (2) 既定で `-char-taint`(Go にある、既定 off のフラグ)を付ける | 4 行とも finding が出る。uncertainty は `char_transform`(`string-byte`・`string-substring` は `container_element_imprecision` も)で、`match_caveat` になる見込み | 文脈ごとに 4 行(36 行)が `uncertain_miss` → `match_caveat` の見込み | 4 つのフィクスチャを `rivus analyze -char-taint` で直接走らせて、finding が出ることと、その uncertainty を見た(benchcmp の分類は通していない)。組み合わせは測っていない。このフラグは Go だけ(Dart の同じ形は表に無い) |
| (3) rivus-bench の正解を「既定では追わない」に変える | 4 行が `uncertain_miss` でなくなる(どの欄に動くかは rivus-bench の定義による。対象外にするなら数えず、`flow: false` にするなら finding の無い行) | 36 行が同じように動く | rivus-bench 側の変更なので、測っていない |

(1) と (2) は rivus の既定を変える。(3) は rivus を変えない。決まったら、(1)(2) は G18 の続きの task、(3) は rivus-bench への依頼になる。

**決めと結果(G18、2026-12-08)**: ユーザーは (2) を選んだ。Go の `rivus analyze`(と同じフラグを持つ `graph` など)は、既定で `-char-taint` が on(`-char-taint=false` で切る。Go だけ。`-numeric-taint` と一緒のときは今までどおり何もしない)。測った結果(rivus-bench v0.13.0、Go、既定のフラグ `-no-builtin-sources-sinks -no-project-rules`、`-numeric-taint` なし):

- 既定の Go の 4 行(`string-byte-string`、`string-substring-string`、`string-rune-string`、`map-callback-string`)は、`uncertain_miss` → `match_caveat`(`baseline-default.json` の Go は `match_caveat` 27 → 31、`match` と `silent_miss` と `false_positive` は同じ)。
- 組み合わせの既定(`flow_default`)は、Go の 9 文脈すべてで `match_caveat` が 4 行ずつ増えた(20 → 24、`generic` は 21 → 25。計 36 行)。`combos-baseline.json` の Go の `flow_default` を書き直した。
- 悪くなった欄は無い。`-numeric-taint` の側(`baseline.json`、`combos-baseline.json` の `flow`)は、`-char-taint` が `-numeric-taint` と一緒のときは何もしないので動かない。

**P. パッケージ変数(`global_var`)の設計**。今の rivus は、パッケージ変数・static フィールドの読みに、必ず `global_var` を付ける(共有の状態で、ほかのコードが書いたかもしれないため)。注意つきの行(`match_caveat`)で動くのは Dart だけで、Go の `global_var` は注意つきの行に無い。Go の `global_var` は、暗黙の流れの行(`implicit_reported`。パッケージの初期化の順の `package-call-init`、`package-order-first`、`package-order-second`)の 3 / 6 行(既定 / `-numeric-taint`)に付く。Dart にも同じ形の行(`static-lazy-init`、`top-level-lazy-init`)が 2 / 4 行ある。この暗黙の行は `match_caveat` でないので、上の表には入れていない。

| 選択肢 | Dart の既定 / `-numeric-taint` | Go |
| --- | --- | --- |
| (1) 今のまま(どの読みにも付ける) | 動かない(2 / 4 行の `match_caveat`) | 動かない(暗黙の行 3 / 6 行に `global_var` が付いたまま) |
| (2) 同じ関数で書いたあと、間に呼び出しも `await` も無く読むなら付けない(isolate の中ではその間にほかのコードは走らない) | `top-level-write-read` の 1 / 2 行が `match`。`prefixed-static`(static のセッターとゲッターを通る)は、間の呼び出しがその変数を書かないことまで見る必要があり、これも外すなら 2 / 4 行、外さないなら 1 / 2 行(`caveats-dart.md` の P) | Go は goroutine があり、間にほかのコードが走りうるので、同じ前提は成り立たない。Dart だけの規則になる(`caveats-dart.md` の P のとおり、両言語の設計として別に決める。片方だけ変えてよいかも決める)。Go の暗黙の行(`package-*`)は、初期化の順の注で、この規則とは別 |

(2) の直しは `internal/taint/transfer.go` の `globalNote` に手が入る(`caveats-dart.md` の P)。`silent_miss` への影響は測っていない。

**決め(P、2026-12-08、00250)**: ユーザーは (1) を選んだ。**P は今のまま(どの読みにも `global_var` を付ける)にして、理由を書いて閉じる。** 理由:

- 動くのは Dart の 1〜2 行(既定 / `-numeric-taint`)だけ。
- Dart の「同じ関数で書いたあと、間に呼び出しも `await` も無く読むなら付けない」は理屈では正しい(isolate の中ではその間にほかのコードが走らない)。しかし「間に呼び出しが無い」の判定には、暗黙の呼び出し(getter、setter、演算子、文字列の補間の `toString` など)まで含める必要があり、数え忘れると注を誤って外すことになる。得るものに対して危険が大きい。
- Go は goroutine があるので、同じ前提がそもそも成り立たない。

照合の表の P は「理由つきで残す」。理由の場所は `scripts/bench/caveats-dart.md` の P。

#### 5. 理由が無かった原因の調べ(00248)

前の版(00231)で「理由が無い」とした 4 つの原因(E6、E7、Q、R)を、行ごとの `analyze` の注の位置と、原因の命令・コードを読んで調べた。結果は、**注は正しいので理由つきで残す 1 つ(E6 の `defer` のループ)と、注が rivus の作りから出ていて直せる 6 つの形(E6 の 3 つ、E7、Q、R)**。直せるものは、直し方・触るファイル・動く行の数の見込みを書いた(別のタスクにできる形。ここでは直していない)。

調べ方: 各フィクスチャを、benchcmp と同じ規則(`-no-builtin-sources-sinks -no-project-rules`、`-numeric-taint` 付き。`scripts/benchcmp/rules.go.yaml.tmpl` と同じ source/sink)で `rivus analyze -detail summary` にかけ、finding の `uncertainties` の位置(行:桁)を読んだ(Go の元の行は `flow.sh` の `BENCH_ANALYSIS_DIR` の結果と同じもの。Dart と Go の組み合わせは `rules.dart.yaml` と、`combos/*/fixtures/<fixture>` の `rules.combo.go.yaml.tmpl` と同じ source/sink で直接走らせた)。直す案が効くかは、**手元で最小の差分を当てた rivus を作って測り**(コミットしていない)、Go の元の行 844 行の分類が、狙った行だけ動いたかを `rows.tsv` で見た(E6 の構造体の要素と E7 を同時に当てた測り: 狙った 3 行が `match_caveat` → `match`、ほかの 841 行は同じ。`silent_miss` と構造的な `false_positive` は 0 のまま)。組み合わせの行(文脈ごと)は、この差分では測っていない。

| 原因 | 行(既定 / `-numeric-taint`) | 見立て | 注の場所と理由 | 直す案(ファイル、規模、動く行) |
| --- | ---: | --- | --- | --- |
| **E6 の `append`**(callexpr--builtin `builtin-append`) | 0 / 0 | **直した**(#1015、G18 PR 3/4、00250) | 注は 3 つ: 93:13 `append([]int{}, a)`、95:6 `copy(t, s)`、96:13 `t[0]` の読み。`internal/taint/calls_model.go` の `builtin` の `append` が、追加する要素の値を `put(Loc{…, "/[]"}, …)` で「どれかの要素」のセルに入れる(先の要素の数が分からないので、位置が決められない)。そのあとの `copy` は添字を保つが、入っているのが `[]` なので注を引き継ぎ、`t[0]`(定数の添字 0)の読みは `[]` を拾うので `withContainerNote`(`state_notes.go`)が付ける。要素は本当に位置 0 にあり、流れは本物 | **スライスの値の長さを持つ**(`goir/slicelen.go`): `append(x, y)` の呼び出しの `Index` に、`x` の長さ n が分かり 8 未満なら n+1 を持たせる。長さが分かるのは、配列の `Slice`(`[]T{…}`、`s[1:3]`)、`make([]T, 定数)`、`append` の結果(長さの和)、それらだけを持つ局所変数(最初の書き込みが宣言の直後で、キャプチャされず、書き込みが全部同じ長さ)。`taint` の `append` は、追加するスライスの要素 `[j]` を `[n+j]` に写す(`shiftIdx`。分からないときは今までどおり `[]`)。動いた行: 元の行 1 / 2(`builtin-append`、`builtin-append-string`)、組み合わせは文脈ごとに `arg` 2(既定 1)、`ret` 1。**手元の見込みと違った点**: 古い `constidx` のケース(`AppendAnyF`、`AppendLit0F`)は「追加した要素が先頭の `s[0]` にも出る」ことを期待していたが、本当はそこには無い(読む先の要素が違う)ので `C` に直した |
| **E6 の構造体の要素のフィールド**(compositelit--elided `elided-field`) | 0 / 0 | **直した**(#1013、G18 PR 1/4、00250) | 注は 41:12(`s[0].x` の `.x`。文字列の版は 49:12)だけだった。`s[0]` は `IndexAddr` で、その結果に `FieldAddr` が続くので `addr_of` に `StepIndex` だけを持たせて出していて、`locs.go` が `[]` と書き、`fixedElem` の定数が捨てられていた | `ir.Step` の添字の step が、定数の添字 k(8 未満。要素がポインタ・コンテナのときは付けない)の k+1 を `Field` に 10 進で持つ(`ir.IndexStep`・`Step.ElemNumber`。IR のスキーマの形は変わらないので `rivus.ir/3` のまま)。`goir.go` の `IndexAddr` の出し方(`addrElem`)と、`locs.go` の `OpAddrOf` が `[k]` を使う(`elemSegLocs`。`[~]` の下では `[]` に戻す。`elemLocs` と同じ)。動いた行: 元の行 1 / 2(`elided-field`、`elided-field-string`)、組み合わせは文脈ごとに `arg` 2(既定 1)、`ret` 1 |
| **E6 の 2 番目から始まるスライス**(sliceexpr--two-index `two-shared`) | 0 / 0 | **直した**(#1015、G18 PR 3/4、00250) | 注は 37:4(`t[0] = c`)と 39:8(`s[1]` の読み)。`t := s[1:]` の `view` の `copy` は、`goir/elem.go` の `fromFirst` で「最初から始まるか(1)、そうでないか(0)」しか持たず、後者の `t` の位置は `[~]`(`elemidx.go` の `viewSeg`)の下に入り、`t[0]` の書き込みは `elemLocs` で `[]` になる。`s[1]` の読みは `[1]` のセルと `[]` の和を読むので注が付く。`t[0]` は本当に `s[1]` で、定数の下限から決まる | **下限の定数を持つ**: `goir/elem.go` の `fromFirst` が、下限が定数 k(8 未満)なら k+1 を `Index` に持つ(1 は今までの「最初から」)。`taint` の `viewLocs` が `[~k]` を付け(スライスのスライスは足し算。8 以上、定数でない下限は `[~]`)、`normPath` が `[~k]` の次の `[j]` を `[k+j]` にする(`elemSegLocs` と `elemLocs` も)。8 以上は `[~]` に飽和するので、ループで切り続けても経路は伸びない。`s[1:][1:]` のテストと、ループ・下限が変数・8 以上のテストを `constidx` に足した。動いた行: 元の行 1 / 2(`two-shared`、`two-shared-string`)。**組み合わせの fixture には `two-shared` は無い**(文脈ごとの行は動かない)。`SubSliceWriteBeforeF`(`t := s[1:]; t[0] = …; sink(s[0])`)は、本当は流れが無いので `C` に直した |
| **E6 の `defer` のループ**(deferstmt--loop `defer-lifo`・`ctrl-1`・`ctrl-2`) | 2 / 4 | **理由つきで残す(注は正しい)** | 注は 31:36 `defer store(p, xs[i])`(`ctrl-*` は 67:27、85:27)の、`for i := 0; i < 2; i++` の `i` で配列を読むところだけ。`i` は定数でないので `[]` を読み、注は「どの要素か決まらない」と正しく言う。どの `defer` がいつ走るかの順(LIFO)は rivus は持たない。**添字を直しても `ctrl-1`・`ctrl-2` は直らない**: 同じ形の定数版(`defer st(&x, 10)` のあとに `defer st(&x, b)`。実行は LIFO なので `b` の書き込みが先、`10` が最後に勝つ)を作って走らせると、`b`(source)から `x` の sink への流れが、注なしで出た(構造的な `false_positive`。ポインタ越しの書き込みは足されるだけで、`defer` の順で上書きを数えない)。今は `i` の注があるので `uncertain_false_positive` で済んでいる | F(チャネルの順)・E4(`range` の途中の書き込み)と同じ、回・呼び出しの順を持たない設計の注。消すには、回ごとに添字を分ける(数が定数のループの展開)のと、`defer` の呼び出しの順の強い上書き(ポインタ引数への書き込みを順に上書きとして扱う)の両方が要り、行(元の行で 2 / 4)の割に大きい。**直さない**。もし E4・F の順のモデルを作るなら、その一部として `ctrl-*` の誤検出と一緒に扱う(添字だけを直すと、`ctrl-*` が構造的な `false_positive` になって、G18 の数字が悪くなる) |
| **E7**(incdecstmt--map `step-elem`) | 0 / 0 | **直した**(#1013、G18 PR 1/4、00250) | 注は 19:20(リテラル)と 23:8(`sink(m[0])`)だった。`m[0]++` は `t := m[0]; m[0] = t + 1` で、`mapKeyCell` が、リテラルの書き込みから `sink` の読みへの道に必ず入る `m[0] = t + 1` を「上書き」と数え、キーを「どれかの要素」にしていた。実際は `t + 1` は `t` を読んで作られるので、リテラルの値は引き継がれる | `mapelem.go` の `carriesLookup`: 更新の値が「同じキーの読み(同じブロックで、間に別の更新も `delete` も無いもの)と定数の足し算・引き算」なら、ほかの更新を止めるものから外し、その更新自身の「届く」確認もしない。キーに `delete` がある map は今まで通り。`m[k] += y`(`y` が定数でない)は外さない(`y` の taint が読みに見えない)。動いた行: 元の行 0 / 1(`step-elem`)、組み合わせは文脈ごとに `arg` 1、`ret` 1(`-numeric-taint` だけ) |
| **Q**(組み合わせの文脈 `generic` の `functype--param` `param-call`) | 0 / 0(組み合わせだけ) | **直した**(#1014、G18 PR 2/4、00250) | 注は `apply` の `f(n)`(35:10)で、`candidates` が `ctxGenE$1` と `ctxGenE[int]$1` の 2 つ。`ctxGenE[ctxT ~int]` は型パラメータを持ち、go/ssa は本体(`ctxGenE`)と具体化(`ctxGenE[int]`)の 2 つの関数を作る(`gossa/load.go` の `InstantiateGenerics`)。どちらも `apply(f, x)` を呼び、どちらも同じ関数リテラル(48:7)から別の関数値を作るので、`apply` の `f` の候補(`internal/valuecalls/valuecalls.go` が呼び出し元から集める)が 2 つになり、`calls.go` の `valueCandidates` が `dynamic_dispatch` を付ける。ほかの 8 文脈は、`ctxCallE` のような型パラメータを持たない関数なので、呼び出し元も候補も 1 つ。実際に呼ばれる関数リテラルは 1 つ | `internal/valuecalls/generic.go` の `dropGenericBodies`: 候補に、インスタンス(`F[int]$1`)と、その元の本体(`F$1`。型引数を除いた ID が同じで、関数リテラルの位置が同じ)の両方があれば、本体を外す(インスタンスが 2 つ(`F[int]$1`、`F[string]$1`)なら、そのまま 2 つ)。`extractor` の候補と、`funcsOf` の候補の両方に効く。動いた行: 組み合わせの文脈 generic の `param-call`(`arg` 2(既定 1)、`ret` 1)。**ついでに** `rangestmt--func-iterator` `iterator-yield` の generic の `dynamic_dispatch` の注も外れた(`pointer_alias` は残るので `match_caveat` のまま)。元の行と呼び出しの行は動かない |
| **R**(Dart の組み合わせの `ret`、`assertstatement` `assert-message`) | 0 / 0(組み合わせだけ) | **直した**(#1016、G18 PR 4/4、00250) | 注は `x = e.message as int;`(`ctxCallE` の 21:11 など。文脈ごとに 1 行、8 文脈)の「read field」で、`access_path_truncated`: 「`e/*/*/*` で読んだ、もっと長い経路から」。**K=3 を 4、5、6 に上げても、同じ注が `e/*/*/*/*`、`e/*/*/*/*/*`、…と毎回切れる**: 深さが足りないのではなく、経路が回ごとに伸びている。`internal/taint/state.go` の `collect` が、関数の引数の記号の要素(`Param`)の経路に、読む経路の続き(`rest`)を足して `pathTrunc` で K に切る所(491 行ほど)で切れる。この切り方は `Param` の要素だけに行う作りで(具体の source の要素は切らない)、戻り値の向き(関数の要約に引数の記号が入る)の行にだけ注があり、引数の向きの行に無いことと合う。何が伸ばすのか: 切り分けると、(1) `on AssertionError catch (e)` の型つきの `catch` と、`e.message` の読みの両方が要る(型なしの `catch (e)` と `(e as dynamic).message`、`throw` した int を `on int catch (e)` で受ける形では出ない)、(2) **`transfer.go` の `OpExceptionValue` の 2 つ目のコピー**(`excRoot` の `/*` を `e` にコピーする。「`e as T` でも `e.field` でも読めるようにする」ための 2 通りの形)を外して作った rivus では、8 文脈の注が全部消え、8 つの流れは残った(下の「試したこと」) | `transfer.go` の `OpExceptionValue` の 2 つ目のコピー(`excRoot/*` を `e` へ)で、箱の外(`excRoot` の `""` のセル)に引数の記号の要素(`Param`)があるとき、それを `/*` で延ばして持ち込まないようにした(`state.inBox`、`copyLoc`)。投げた値が箱に入るのは `pointerLike` のとき(`OpThrow`)だけなので、箱の外の記号の要素の `/*` は、箱の中の物ではない。箱の中(`/*` の下)の要素と、`e as T` の 1 つ目のコピーは今までどおり。`cmd/rivus` の例外のテスト(`TestThrownObjectFieldsReachTheHandler`: 型つき、動的、呼び先の `throw`)は通る。動いた行: 組み合わせの Dart の `ret` の 8 文脈で 1 行ずつ = 8 行(`match_caveat` → `match`)。元の行、`arg` の組み合わせ、既定のフラグ、呼び出しは動かない |

(「試した」差分はコミットしていない。E6 の構造体の要素と E7 は #1013 で入れた。R: `transfer.go` の `OpExceptionValue` の 2 つ目の `copyLocs` を消しただけ(これは直しではなく、原因の確認)。)

#### 6. 結論

- 直した: Dart の R(#1016)、Go の E1・E2・H(局所)・B・C、E6 の構造体の要素のフィールド・E7(#1013)、Q(#1014)、E6 の `append`・2 番目から始まるスライス(#1015)、関数値の候補(G17 の `extra`)、Dart の K1〜K4・E1・M・F2・O。
- 理由つきで残す: Dart の P(ユーザーの決め、00250。上の 4)、Go の E3・E4・E5・F・G・H(残る 4 行)・I・J、**E6 の `defer` のループ**(00248。注は正しく、添字だけ直すと `ctrl-*` が構造的な `false_positive` になる)、Dart の F1・L・I。
- **直す案は無くなった**(00250 のスタック。PR 1/4 #1013 で E6 の構造体の要素のフィールドと E7、PR 2/4 #1014 で Q、PR 3/4 #1015 で E6 の `append`・2 番目から始まるスライス、PR 4/4 #1016 で Dart の R を直した)。残る注意つきの行はどれも「理由つきで残す」(E6 の `defer` のループ、P を含む)か、A(決まった)。
- ユーザーが決める: A は決まった(`-char-taint` を Go の既定で on)。P は決まった(理由つきで残す。上の 4)。
- 「理由が無い」の原因は無くなった: 4 つ(E6、E7、Q、R)は、理由つきで残す(E6 の `defer`)か、直す案が書かれている(ほか)。G18 の終わりの条件「原因ごとに、直したか、理由が書かれている」は、直す案を**直す**か**理由つきで残す**かの決定を除いて満たした。直す案を直すかは、タスクにするかで決める。
- 値の流れと呼び出しの数字は、G18 の始めより悪くなっていない(上の 1)。この変更は文書だけで、数字は動かない。

#### 確かめていないこと

- 原因への当ては、`rows.tsv`・`combo-rows.tsv` の `fixture` と `uncertainty_kinds` で行った。行ごとの `analyze` の結果の注の位置は、00248 で E6(全部の形)・E7・Q・R について読んだ(上の 5)。それ以外の原因は、前の版のまま(文書の原因の行との照合だけ)。
- 00248 の調べは、Go の元の行(`-numeric-taint` 付き。`flow.sh` と同じ source/sink の規則)と、組み合わせの 2 つのフィクスチャ(Go の `functype--param`、Dart の `assertstatement`。どちらも `-numeric-taint` 付きの int の行)の直接の `analyze` で行った。既定のフラグ(`-numeric-taint` なし)の文字列の行は、種類は 00231 の測り(`rows.tsv` の `uncertainty_kinds`)で分かっているが、注の位置は読んでいない(同じ形の文に付くと見た)。
- E6 の構造体の要素のフィールドと E7 は #1013 で直し、`gmake bench-flow`(Go、`-numeric-taint` あり・なし、組み合わせつき)で測った(元の行の分類は狙った 3 行(既定は 1 行)だけが `match_caveat` → `match`、組み合わせは 45 行(`-numeric-taint`)・9 行(既定)だけが動き、呼び出しの行は同じ)。残りの「直す案」の効果は、手元で作った差分(コミットしていない)で測ったものか、コードを読んだだけのもの。測ったのは Go の元の行 844 行(`-numeric-taint`)で、組み合わせの行、既定のフラグ、Dart、基準のファイルの照合(`benchcmp ratchet` など)、`gmake test` のテストは走らせていない。E6 の `append`・2 番目から始まるスライス、Q の案は、コードを読んだだけで、差分は作っていない(行の数は、フィクスチャと原因の構造から数えた見込み)。R は、2 つ目のコピーを外すと注が消えて流れが残ることだけを測った(外してよいかは確かめていない)。
- R は、`/*` を足す命令の連なりを追わずに、箱の外の記号の要素を持ち込まないようにして直した(#1016)。8 行の注が消え、流れは残ったことと、`cmd/rivus` の例外のテストが通ることを測った。`gmake test` の全部は走らせていない(CI が確かめる)。
- `defer` のループで添字だけ直すと構造的な `false_positive` になる、は、定数の添字の同じ形を作って 1 つ走らせた結果(`defer st(&x, 10)` のあとに `defer st(&x, b)`)。`defer-lifo`・`ctrl-*` の実物を直して測ったのではない。
- A の (2) は 4 つのフィクスチャの直接の `analyze` で、benchcmp の分類(`match_caveat` になるか)は通していない。
- 規模の見張り(`gmake scale-watch`)、Rust(G19)、`gmake test` の全部のテストは走らせていない(CI が確かめる)。

### G12 のあとの main の呼び出しの数字(G12 の確認)

G12(暗黙の呼び出しを黙って抜けないようにする)の終わりの条件を、main の push の CI(`bench-flow` と `bench-flow-default`)と Pages の数字で照合した。G12 の PR(Go と Dart の暗黙の辺・uncertainty、#897 の候補 0 の interface 呼び出しの uncertainty、静的な行の欄、#899〜#901 の follow-up)が main に入ったあとの 3 回を見た。rivus-bench は 3 回とも v0.5.0(`df1134f7`)。#902(4dc2ca41)の CI は、この節を書いた時点では実行中で、数に入れていない。

CI の実行(どの回も `main` の push で、`bench-flow`(`-numeric-taint` などの `rivusFlags` つき)、`bench-flow-default`(`-numeric-taint` なし)、呼び出し・値の流れ・既定のフラグの 3 つのラチェットが success。`pages` の run は 79650239 が success、2cde83bc は後続の push に取り消された(`cancelled`)、4c51df12 は success):

| main の push(rivus の SHA) | CI の実行 | `bench-flow` | `bench-flow-default` | ラチェット |
| --- | --- | ---: | ---: | --- |
| 79650239(#901 のあと) | https://github.com/yagihash/rivus/actions/runs/47747523006 | 5 分 48 秒 | 3 分 12 秒 | 3 つとも ok |
| 2cde83bc(#900 のあと) | https://github.com/yagihash/rivus/actions/runs/47747161605 | 5 分 36 秒 | 4 分 35 秒 | 3 つとも ok |
| 4c51df12(#899 のあと) | https://github.com/yagihash/rivus/actions/runs/47746359867 | 5 分 45 秒 | 4 分 40 秒 | 3 つとも ok |

時間(ジョブの開始から終了。`gh run view --json jobs`)は、3 回とも目安の 6 分の中。ただし `bench-flow` は 5 分 36 秒〜5 分 48 秒で、余裕は 12〜24 秒しかない(G9 の見張りの続き。G8 のあとの 4 分 2 秒〜5 分 6 秒、G9 のあとの 4 分 24 秒〜6 分 31 秒より、6 分に近い所で並ぶ)。`bench-flow-default` は 3 分 12 秒〜4 分 40 秒。

呼び出しの数字(79650239 の run のログの `calls-summary.md` と、Pages の `coverage.json` の `calls`。`-numeric-taint` などの `rivusFlags` つき。rivus 79650239、rivus-bench v0.5.0):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 303 | 0 | 0 | 22 | 77 | 14 | 0 | 109 | 7 | 0 |
| go | 264 | 172 | 3 | 0 | 3 | 89 | 0 | 0 | 0 | 0 | 0 |

(`extra_unprobed` は両方 0。静的な行は「正解の行」に入れない別の数え方で、Dart だけに 116 行ある。)

2 回以上の一致: 79650239、2cde83bc の 2 回の `bench-flow` のログで、`calls-summary.md` の表(上の数)、分類した行の数(値の流れ 1981 行 = Go 844 + Dart 1137、呼び出し 658 行 = Go 264 + Dart 394)、既定のフラグの行の数(830 = Go 370 + Dart 460)が同じだった。Pages の `history.jsonl` では、4c51df12、79650239 と、その前の 88c1788f、8703a494、2afa8b4f も、呼び出しの数と値の流れの数がすべて同じ。`calls.tsv` / `rows.tsv` そのものは artifact に上げていないので、表とラチェットのログで比べた。

#### 1. 暗黙の呼び出しの「辺も uncertainty も無い」行(`implicit_no_edge`)は Go と Dart で 0

Go 0、Dart 0(上の表)。G12 の始め(上の「G9 のあと」の節)は Go 30、Dart 22 で、途中は Go 26、Dart 13 だった。行は `implicit_edge`(Go 59 → 89、Dart 69 → 77)と `implicit_uncertain`(Go 0、Dart 14)に動いた。3 回の CI のラチェットが `calls-baseline.json` と一致していて、0 から戻れば落ちる。

#### 2. 静的な行の `static_silent_miss` は Go と Dart で 0

Go 0、Dart 0。Dart の静的な行 116 は `static_edge` 109 と `static_uncertain` 7(辺は無いが、その位置に uncertainty がある)。実行で届かないと分かって外した行は無いので、外した行と理由の記録は要らない。`static_silent_miss` は、最初に v0.5.0 を測った 4355d088 では Dart 17(`static_edge` 76、`static_uncertain` 23)で、2afa8b4f では 0(`static_edge` 109、`static_uncertain` 7)になり、そのあとの 4 回(8703a494、88c1788f、4c51df12、79650239)は動いていない。

#### 3. 値の流れの数字は悪くなっていない

整数の行(`bench-flow`、`-numeric-taint` 付き。`baseline.json`。`coverage.json` の `langs`):

| 言語 | 正しく検出 | 注意つき | サイレントな見逃し | uncertainty つきの見逃し | 誤検出 | uncertainty つきの誤検出 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| go | 355 | 75 | 0 | 14 | 0 | 12 |
| dart | 518 | 68 | 0 | 0 | 0 | 0 |

`silent_miss` と `false_positive` は Go も Dart も 0。G10 の終わり(48804c06、上の節の「3.」の表)と、数がすべて同じ。

文字列の行(`bench-flow-default`、`-numeric-taint` なし。`baseline-default.json`。`coverage.json` の `default_flags`):

| 言語 | 正しく検出 | 注意つき | サイレントな見逃し | uncertainty つきの見逃し | 誤検出 | uncertainty つきの誤検出 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| go | 162 | 35 | 0 | 11 | 0 | 6 |
| dart | 235 | 34 | 0 | 0 | 0 | 0 |

`silent_miss` と `false_positive` は 0 のまま。G10 の終わりの数(Go の `uncertain_miss` 11、`uncertain_false_positive` 6、Dart は 0)と同じで、悪くなっていない。これは、`benchcmp ratchet: ok (the same as the baseline)` が両方の基準に対して 3 回とも出ていることとも合う。

#### 00148(#897)で増えた uncertainty の数

#897 は、候補が 0 件の Go の interface 呼び出し(モデルがあっても)に `dynamic_dispatch` を出すようにした。PR の本文の数: `rivus analyze -detail summary ./...` を rivus 自身に、既定のフラグで、uncertainty の総数が 1,630 → 1,728(+98、約 6%)。増えたのは全部 `dynamic_dispatch`(249 → 347)で、finding は前後とも 0 件。ベンチの表は動いていない: #897 の前後(2afa8b4f と 8703a494)で、`history.jsonl` の値の流れ(Go の `uncertain_miss` 14、`uncertain_false_positive` 12 など)と呼び出し(Go の `uncertain` 3 など)の数は同じ。上の 3 回の数もそのまま。ここでは rivus 自身への数え直しはしていない(PR の本文の数を写した)。

#### 結論

3 つの条件はすべて満たされた。満たさない行はない。注意として、(1) `bench-flow` が 5 分 36 秒〜5 分 48 秒で、6 分の目安に近い(超えてはいない)。(2) 暗黙の呼び出しの 14 行(Dart)と静的な 7 行(Dart)は、辺ではなく uncertainty で言っている行で、`silent_miss` ではない。(3) 既定のフラグの Go の uncertainty つきの悪い行(`uncertain_miss` 11、`uncertain_false_positive` 6)は G10 の終わりのまま残っている(サイレントではないので、G12 の終わりの条件には入らない)。

### G13 のあとの main の数字(G13 の確認)

G13(std の呼び出しの表を graph と analyze でそろえる)の終わりの条件を照合した。G13 の PR は #912(`stdFuncs` の表を `go-callbacks.yaml` の `calls` の行にまとめ、graph の暗黙の辺をそこから作る)と #913(analyze が `Callee.Implicit` を適用する)。照合した main は 104d487f(#913 のマージ)。

#### 1. 表が 1 か所から読まれる(コードの場所)

- stdFuncs(関数値を呼ぶ std の関数): 表は `internal/model/builtin/go-callbacks.yaml`(`ruleset: rivus/go/callbacks@1`)の `calls` の行。graph 側は `internal/frontend/goir/stdfuncs.go` の `stdFuncArgs` が同じ行の `fn: argN` を読んで `Callee.Implicit` を作る(`callsFuncs` の表は無い)。analyze 側は同じ行をモデルの `calls` として適用する。
- stdFmt・stdChain・stdMethods(`fmt`、`errors`、`sort.Sort`): 表は `internal/frontend/goir/stdcalls.go` の `stdRules`。`goir` が `Callee.Implicit`・`Callee.ImplicitOperand` に解いて、graph(`graphdb`)も analyze(`internal/taint/implicitcalls.go`)もそれを読む。

#### 2. 表の種類ごとに値の流れのテストがある

`testdata/go/cases/stdcalls/stdcalls.go` に 4 つ(`Fmt`、`Chain`、`Methods`、`Funcs`。source の印は `std_fmt`、`std_chain`、`std_methods`、`std_funcs`)、`internal/taint/cases_stdcalls_test.go` の `TestCaseStdCalls` が固定している。

#### 3. 値の流れの数字は悪くならなかった

main 104d487f の CI の run https://github.com/yagihash/rivus/actions/runs/47765265318 は success。rivus-bench は v0.5.0(`df1134f7`)。#906(`bench-flow` を言語ごとのジョブに分ける)はこの時点でまだマージされていないので、分けていない `bench-flow`(5 分 39 秒。`-numeric-taint` などの `rivusFlags` つき)と `bench-flow-default`(4 分 38 秒。`-numeric-taint` なし)の数字で照合した。

- `benchcmp ratchet: ok (the same as the baseline)` が、`bench-flow`(`baseline.json`)と `bench-flow-default`(`baseline-default.json`)の両方で出た。基準のファイルは変えていない。つまり、整数の行(Go: 正しく検出 355、注意つき 75、`uncertain_miss` 14、`uncertain_false_positive` 12、Dart: 518、68、0、0)も、文字列の行も、G12 の終わりの節の数と同じ。`silent_miss` と `false_positive` は Go も Dart も 0。
- 分類した行の数も同じ: 値の流れ 1981 行(Go 844 + Dart 1137)、呼び出し 658 行(Go 264 + Dart 394)。Pages の `history.jsonl` でも、#912(4a664224)の行は、その前の行と値の流れ・呼び出しの数がすべて同じ。

#### 4. 呼び出しの数字(`bench-calls`)は動かなかった

`benchcmp calls-ratchet: ok (the same as the baseline; dart: 394 lines, go: 264 lines)`(`calls-baseline.json`)。`calls-summary.md` の表は G12 の終わり(79650239)と同じ(`-numeric-taint` などの `rivusFlags` つき):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 303 | 0 | 0 | 22 | 77 | 14 | 0 | 109 | 7 | 0 |
| go | 264 | 172 | 3 | 0 | 3 | 89 | 0 | 0 | 0 | 0 | 0 |

`implicit_no_edge` と `static_silent_miss` は Go も Dart も 0。#912 で graph の辺が新しく付いた `(*sync.Once).Do`、`os.Expand`、`(*regexp.Regexp).ReplaceAllStringFunc`・`ReplaceAllFunc` は、`bench-calls` の数字に影響しなかった(Go の `implicit_edge` は 89 のまま、`extra` も 3 のまま)。理由は、rivus-bench の正解の行に、この 4 つを呼ぶ暗黙の呼び出しの行が無いためと考えられる(正解の行のファイルは読んでいない。数が動かなかったことだけが確かめた事実)。

#### 5. 規模の見張り(Pages)

- #912(4a664224)の `history.jsonl` の `scale` は `ok: true`。全形(30 の測定)の `work` の値が、その前の 3 回(92ec82d2、2edec934、8df41680)と完全に同じ。#912 は graph の辺だけを足し、analyze の仕事の量は変えていない。
- #913(104d487f)の `history.jsonl` の行(2026-12-07 に Pages から取った。141 行目で最後の行。これより後の main の行はまだ無い)の `scale` は `ok: true`(`elapsed_seconds` 23)。全形(10 の形 × 3 つの n = 30 の測定)の `work`(`adds_total`、`functions`、`largest_scc`、`levels`、`passes`、`reanalyses`、`summary_elems`、`summary_steps`)の値が、その前の 4 回(4a664224、8df41680、2edec934、92ec82d2)と完全に同じ。つまり、#913 は仕事の量を変えていない。ゲートの 4 つの量(`reanalyses`、`adds_total`、`summary_elems`、`summary_steps`)の比は、10 の形のすべてで上限の中(`ok: true`)。上限は量と形ごとに違う。上限との差が小さいのは(差は「上限 − 比」の絶対値。比は n を 2 倍にしたときの量の比で、上限は `shapes*.json` の `limits`)、`scc`(`ring`)の `summary_steps` の 2.44(上限 2.8、差 0.36)と、`callchain` の `summary_steps` の 3.98(上限 4.3、差 0.32)。`scc` の `summary_elems` の 2.37(上限 2.7、差 0.33)も同じくらい近い。ただし、差が 0.4 以下の比はこの 3 つだけではなく、多い(2026-12-07 に、同じ `history.jsonl` の #913 の行で確かめた): ゲートの 4 つの量 × n の隣り合う組(10 の形で 80 の比)のうち 55 あり、10 の形のすべてに出る。差の最小は 0.30(`typeschain`、`giant`、`deepstruct` の、比が 1 で上限が 1.3 の平らな量。比が 1 より大きい中では `widen` の `adds_total`〔32 → 64〕の比 1.999、上限 2.3 の 0.30)。これは上限の決め方(`scripts/scalecmp/README.md` の「上限の決め方」: N→2N と 2N→4N の比の大きい方に 0.3 を足し、0.1 の刻みで切り上げる)から来る。大きい方の比の差は作りから 0.3〜0.4 になり、量が動いていなくても差 0.4 以下になる。だから、差 0.4 以下は「上限に近づいた」しるしにならない。上の 3 つは、比が 2 を超える(n より速く伸びる)量の中で差が小さいものとして挙げた。見張りの基準は今のまま、ゲートの `ok`(上限を超えた比が 0)で見る。上限を超えた形も、終わらなかった実行も無い。
- 「2 回で一致」は、#913 の行 1 つと、その前の 4 回の行の `work` が同じ、という意味でしか確かめていない(同じコミットを 2 回測った行は `history.jsonl` に無い)。
- #913 で `testdata/go-scale/expected` の `dynamic_dispatch` が増えた(`all-w1.json` 93 → 104。`stderr-w1.json` +8、`types-w1.json` +1、`typeschain-w1.json` +1。差の 1 は内訳を確かめていない)のは、`ImplicitUnknown` の呼び出し(operand の型が分からない `fmt` などの呼び出し)に uncertainty を出すようにしたためで、finding は増えていない。

### B と D のあとの main の数字(G13 の終わりの条件 (B)(D) の確認)

G13 の終わりの条件に足された (B)(暗黙の呼び先の戻り値が、呼んだ側の結果に流れる。#919、00168)と (D)(Dart のコアライブラリのコールバックの閉包への辺が graph に出る。#918、00169)を照合した。main の SHA と CI の run:

- D のあと: 0febf3e9(#918 のマージ)。CI の run https://github.com/yagihash/rivus/actions/runs/47774883420 は success。Pages(`history.jsonl`)に行がある。
- B のあと: 04b0ff58(#919 のマージ。D も入っている)。CI の run https://github.com/yagihash/rivus/actions/runs/47778131095 は success、pages の run https://github.com/yagihash/rivus/actions/runs/47778131031 も success。Pages の `history.jsonl` に行がある(147 行目で最後)。以下の数字は、特に断らなければ 04b0ff58 の行と、その前の 0febf3e9 の行を比べたもの。

#### 1. B: Go と Dart のケースがあり、テストが固定している

- Go: `testdata/go/cases/stdcallsret/stdcallsret.go`(`Sprintf`、`Println`、`Errorf`、`Fprintf`、`Unwrap`、`Clean`)を `internal/taint/cases_stdcallsret_test.go` の `TestCaseStdCallsRet` が固定している。`fmt` の `String()` / `Error()` と `Errorf`、`errors.Unwrap` を含む。コードは `internal/taint/implicitcalls.go`。
- Dart: `testdata/dart/cases/interpb`(補間の `toString` が source を返し、補間の文字列が sink へ)を `cmd/rivus/dart_interpb_test.go` の `TestDartInterpolationToStringResult` が固定している。Dart の extractor が補間の `toString` の戻り値を補間の文字列の部品に足す。
- Dart のテストは `RIVUS_DART` が要るので、このタスクの sandbox では走らせていない(CI の `test` が走らせる)。

#### 2. D: Dart のコールバックの graph の辺

- `testdata/dart/cases/stdcallbacks` を `cmd/rivus/dart_stdcallbacks_test.go` の `TestDartGraphCallsCoreCallbacks` が固定している(`forEach`、`map`、`where`、`sort`、tear-off、`Ctor.new`)。
- 辺はモデルの `calls` の行から作られる: `internal/graphdb/dartcalls.go` の `dartCallbackSelectors` が built-in のモデルの `calls` の行(`fn: argN`)を一度だけ読んで表にし、`dartImplicit` が呼びの引数の関数値からその辺を作る。呼び元は `internal/graphdb/implicit.go:21`。関数値が決まらないときは `implicit_callee_unknown` の uncertainty。

#### 3. 値の流れの基準のファイル

04b0ff58 の `bench-flow`(`-numeric-taint` つき。Go と Dart のジョブ)と `bench-flow-default` は success(0febf3e9 も同じ)。ジョブが通ったので、ラチェットは 3430a54a で上げた基準で通っている。基準のファイルは G13 の節(104d487f)のあとに、B のタスクで 2 行だけ変わった(3430a54a):

- `baseline.json`(整数の行、`-numeric-taint` つき): Go の `match` 355 → 357。
- `baseline-default.json`(既定のフラグの文字列の行): Go の `match` 162 → 163。
- どちらも**良くなる向き**で、B が `String()` / `Error()` の戻り値を結果に流すので、正しく検出する行が増えた。ラチェットは悪くなる向きだけを落とすので、基準を上げた。Dart の基準は変わらない。
- `silent_miss` と `false_positive` は、`history.jsonl` の 104d487f から 04b0ff58 までの 7 行のすべてで 0(`total`。Go も Dart も含む)。`uncertain_miss` 14 と `uncertain_false_positive` 12 も同じ。
- 04b0ff58 の行(`-numeric-taint` つき)の Go: `match` 357(0febf3e9 は 355)、`match_caveat` 73(75)。注意つきの 2 行が、注意の無い正しい検出になった(B の戻り値の流れで、`fmt` の結果に来る値が見えるようになったため)。Dart は 518 / 68 で動かない(補間の `toString` の行は、既存の行の数を変えなかった)。合計は `match` 875、`match_caveat` 141。既定のフラグの `baseline-default.json` の 162 → 163 は `history.jsonl` に入らない(履歴は既定のフラグを持たない)ので、ジョブの success だけが根拠。

#### 4. 呼び出しの数字

`calls-baseline.json` は 104d487f のあとに 1 か所だけ変わった(d54959df): Dart の `implicit_edge` 77 → 79。D で、コアライブラリのコールバックの暗黙の辺がベンチの行に 2 つ付いたため。`history.jsonl` の 0febf3e9 の行(`calls`)。04b0ff58 の行の `calls` は 0febf3e9 と完全に同じ(B は呼び出しの表を動かさなかった):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 394 | 303 | 0 | 0 | 23 | 79 | 12 | 0 | 109 | 7 | 0 |
| go | 264 | 172 | 3 | 0 | 3 | 89 | 0 | 0 | 0 | 0 | 0 |

G13 の節の表との差は Dart の 3 欄だけ: 暗黙: edge 77 → 79、暗黙: uncertain 14 → 12、`extra` 22 → 23。暗黙の 2 行が uncertainty から辺になった(D の狙いどおり)。`extra` の +1 は、辺が新しく付いた呼び出しが、正解の行に無い呼び先も持つようになった数と読めるが、その行は特定していない(確かめていない)。`implicit_no_edge` と `static_silent_miss` は Go も Dart も 0。Go は表も 104d487f と同じ。

#### 5. 規模の見張り(Pages)

`history.jsonl` の `scale` は、104d487f から 04b0ff58 までの 7 行のすべてで `ok: true`(`elapsed_seconds` は 22〜81。04b0ff58 は 47)。共通の 10 の形(30 の測定)の `work` の値は 7 行で完全に同じで、04b0ff58 の 48 の測定の `work` も 0febf3e9 と同じ。つまり B も D も仕事の量を動かしていない。動いたのは測定の数だけ: 940ecf50 で Dart の 6 つの形(`dart-chain`、`dart-scc`、`dart-callsites`、`dart-nest`、`dart-dispatch`、`dart-closure`。別のタスクが足した)が加わり、16 の形、48 の測定になった。

#### 確かめていないこと

- ジョブのログ(`benchcmp ratchet: ok` の行)は、sandbox から取れなかった(`gh` のログがキャッシュに書けない)。ジョブの結論(success)と、`history.jsonl` の数字から照合した。
- 既定のフラグの Go の文字列の行の数(`baseline-default.json` の 163)は `history.jsonl` に無く、`bench-flow-default` ジョブの success から読んだ。
- `extra` の +1(上の 4.)の行は特定していない。
- B の Go の `silent_miss` が無いことは、ベンチの表で見た。個々の `fmt` 以外の暗黙の呼び先(`stdcalls-analyze.md` の 54 項目の全部)は、`testdata` のケースが固定する分だけを確かめた。

### G15 のあとの main の Rust の数字(G15 の終わりの条件の確認)

G15(Rust を測り始める)の終わりの条件 3 つ(Rust の全部の行が分類される、2 回同じ結果になる、Pages に出る)と、CI の時間の増え方を照合した。照合の元は、Rust のジョブを持つ main の push の CI の run の 7 回と、Pages(`history.jsonl`、`coverage.json`)。CI のジョブのログは `gh api repos/yagihash/rivus/actions/jobs/<ID>/logs` で読んだ(sandbox では `gh run view --log` がキャッシュに書けない)。rivus-bench は v0.5.0(`df1134f7`)で、どの run も同じ。

#### 照合した main の run

Rust のジョブ(`bench-flow (rust)`、`bench-flow-default (rust)`)が CI に入ったのは #926(`f8ea52c4`)から。それより前の main の CI には Rust のジョブが無い(#924 の `c40cac25` は基準のファイルに Rust の行を入れただけ)。

| rivus の commit | CI の run | 結論 | pages の run | 結論 |
| --- | --- | --- | --- | --- |
| `f8ea52c4`(#926) | 47791063158 | success | 47791063371 | failure |
| `de33a40f`(tagpr) | 47794644926 | success | (pages が走らない変更) | |
| `c8e8fea6`(#927) | 47794804638 | success | 47794804650 | failure |
| `da61b4d9`(#929) | 47794962408 | success | 47794962453 | cancelled |
| `c8382e93`(#928) | 47794970979 | success | 47794970715 | failure |
| `bc027821`(#932) | 47797524265 | success | 47797524237 | cancelled |
| `811595ba`(#931) | 47798202523 | success | 47798202473 | failure |
| `749ae486`(#935) | 47802535906 | success | 47802536124 | success |

最後の `749ae486` は、Pages の build が初めて成功した run(節 3)なので足した。上と下の「7 つの run」(ログ、ジョブの時間)はその前の 7 行のことで、`749ae486` の CI の run は数に入れていない(結論が success であることだけを見た)。

#### 1. Rust の全部の行が分類される: 満たした

- `bench-flow (rust)`: 値の流れ(`-numeric-taint` つき)1259 行、呼び出し 451 行を分類した(`rows classified (rust): 1259`、`call rows classified (rust): 451`)。`bench-flow-default (rust)`: 既定のフラグの値の流れ 525 行(`rows classified (default flags, rust): 525`)。分類できない行を失敗にする検査(0 行で失敗)は通っている。
- 2 回(`f8ea52c4` と `de33a40f`)のログを突き合わせた: 3 つの行の数は同じ。7 つの run の `bench-flow (rust)` と `bench-flow-default (rust)` は、ラチェット(`benchcmp ratchet: ok (the same as the baseline)`、`calls-ratchet: ok`)も含めて、すべて success。ログまで読んだのは上の 2 回だけで、残りはジョブの結論から読んだ。

#### 2. 2 回同じ結果になる: 満たした(ただし、バイト単位の一致は確かめられなかった)

- 基準(`baseline.json`、`baseline-default.json`、`calls-baseline.json`)は、`f8ea52c4` から 7 回のあいだ変わっていない。ラチェットは「基準と同じ」(良くなる向きにも動かない)でないと通らないので、7 回とも Rust の数が基準と同じだった。
- 2 回のログの呼び出しの表(下)は完全に同じ。
- `rows.tsv`、`calls.tsv`、`calls.json` は CI の成果物にしていないので、バイト単位の一致は見ていない(成果物は `cicd-sensor` のものだけ)。
- 同じ commit を 2 回測ってはいない(rerun はしていない)。「2 回」は、別の commit の run の 2 回で、そのあいだの変更(#927 の文書など)は Rust の解析を動かさない。
- macOS(手元)との 7 行の差は、CPU の種類(`cfg(target_arch)`)による。基準は CI(x86_64)の数が正([`../bench/rust-platform-diff.md`](../bench/rust-platform-diff.md)、#927)。以下の数は CI の数。

#### 3. Pages に Rust が出る: 満たした

Pages の build は、Rust を足した最初の main(`f8ea52c4`)から 4 回続けて失敗した(`f8ea52c4`、`c8e8fea6`、`c8382e93`、`811595ba`。`da61b4d9` と `bc027821` は次の push で cancelled)。失敗はどれも同じで、`scripts/ci/pages-build.sh: line 128: /usr/bin/jq: Argument list too long`(Rust の行が入って `rows` が 3240 行になり、JSON を引数で渡せなくなった)。#934(4e34c97d「pages-build.sh が大きな JSON を引数で渡さず、ファイル経由にする」)がこれを直し、`749ae486` の pages の run 47802536124 が成功した(`build` と `deploy` が success)。

公開中のサイト(`https://yagihash.github.io/rivus/`、2026-12-07 に取得。公開中の最後の行は、これより新しい `4fa0d576` の run のもの)で確かめた:

- `coverage.json` の `languages` は `["dart","go","rust"]`。`history.jsonl` は 153 行で、`rust` の行を含む最初の行は `749ae486`。
- 値の流れ(`-numeric-taint` つき)の Rust の合計は、上の表と同じ: `match` 256、`match_caveat` 93、`silent_miss` 360、`false_positive` 8、`uncertain_false_positive` 6、`control_ok` 418、`implicit_not_reported` 106、`implicit_reported` 12(`uncertain_miss` は 0)。
- 値の流れ(既定のフラグ)の Rust は `silent_miss` 299、`control_ok` 195、`implicit_not_reported` 31、`match` 0。
- 呼び出しの Rust は 451 行、`edge` 263、`silent_miss` 4、`implicit_edge` 91、`implicit_no_edge` 81。
- 規模の見張りの Rust の形は 6 つ(`scale.shapes` は全部で 22)。

数は、この節の表(CI のログと基準のファイルから出したもの)と同じ。

#### 4. Go と Dart は悪くならなかった: 満たした

7 つの run の `bench-flow` と `bench-flow-default`(Go、Dart)はすべて success で、ラチェットは基準のまま。基準の数は G13・B と D の節のとおり: `-numeric-taint` つきの Go は `match` 357、`match_caveat` 75、`silent_miss` 0、`false_positive` 0(Dart は 518、68、0、0)。既定のフラグの Go は `match` 163、Dart は 235。呼び出しの基準は Go と Dart で `silent_miss` 0、`implicit_no_edge` 0、`static_silent_miss` 0(Dart の `implicit_edge` 79、Go は 89)。Pages の最後の行(`c40cac25`)の Go と Dart の数も、この基準と同じ(Go の `match` 357、`uncertain_miss` 14、`uncertain_false_positive` 12。Dart の `match` 518)。Pages の行は、`749ae486` 以降、Rust を足したあとのものになった(3)。

#### Rust の欄ごとの数(CI の `f8ea52c4` と `de33a40f` で同じ)

値の流れ、`-numeric-taint` つき(合計 1259。`match`、`match_caveat`、`silent_miss`、`false_positive` は基準のファイル `baseline.json` の値、`uncertain_false_positive`、`control_ok`、`implicit_*` は `rust-platform-diff.md` の Linux の数。`uncertain_miss` 0 は、合計が 1259 になることから出した。CI のログには表が出ない):

| 欄 | 行数 |
| --- | ---: |
| 正しく検出(`match`) | 256 |
| 正しく検出(注意つき。`match_caveat`) | 93 |
| サイレントな見逃し(`silent_miss`) | 360 |
| uncertainty つきの見逃し(`uncertain_miss`) | 0 |
| 誤検出(構造的。`false_positive`) | 8 |
| uncertainty つきの誤検出(`uncertain_false_positive`) | 6 |
| 検出なし(正常。`control_ok`) | 418 |
| 暗黙の流れ: 検出された(`implicit_reported`) | 12 |
| 暗黙の流れ: 検出されない(`implicit_not_reported`) | 106 |
| 合計 | 1259 |

値の流れ、既定のフラグ(`-numeric-taint` なし。型が string の行だけ。`baseline-default.json` の `silent_miss` 299、`match` 0、`match_caveat` 0、`false_positive` 0。`control_ok` 195 と `implicit_not_reported` 31 は `rust-ci-estimate.md` の数で、基準のファイルには無く、CI のログにも出ない):

| 欄 | 行数 |
| --- | ---: |
| 正しく検出 / 注意つき | 0 / 0 |
| サイレントな見逃し | 299 |
| 誤検出(構造的) | 0 |
| 検出なし(正常) | 195 |
| 暗黙の流れ: 検出されない | 31 |
| 合計 | 525 |

呼び出し(`bench-calls`。`-numeric-taint` などの `rivusFlags` つきの値の流れの出力を使う。`calls-summary.md` の表):

| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | extra_unprobed | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| rust | 451 | 263 | 3 | 4 | 20 | 0 | 91 | 9 | 81 | 0 | 0 | 0 |

次のゴールの材料として: Rust の値の流れは、`-numeric-taint` つきで `silent_miss` が 360(1259 行の約 3 割)、既定のフラグでは string の行 525 のうち 299 がサイレントな見逃しで、正しく検出が 0。呼び出しは `silent_miss` 4、暗黙の呼び出しで辺も uncertainty も無い行が 81。これらは直していない。

#### CI の時間

7 つの run の、ジョブ全体と `Measure` の step(秒。`最小〜最大`。1 run に 1 回ずつなので、runner のばらつきを含む):

| ジョブ | ジョブ全体 | `Measure` |
| --- | --- | --- |
| `bench-flow (go)` | 2:31〜4:06 | 2:24〜3:59 |
| `bench-flow (dart)` | 2:00〜2:59 | 1:46〜2:41 |
| `bench-flow (rust)` | 3:08〜4:38 | 2:32〜4:06 |
| `bench-flow-default (go)` | 2:01〜2:53 | 1:50〜2:46 |
| `bench-flow-default (dart)` | 2:04〜2:32 | 1:47〜2:17 |
| `bench-flow-default (rust)` | 2:00〜2:54 | 1:29〜2:30 |

- G12 の終わりは 1 つの `bench-flow` が 5:36〜5:48 だった。言語ごとに分けた今は、いちばん長い `bench-flow (rust)` でも最大 4:38(`da61b4d9`)。最初の run(`f8ea52c4`)は 4:06(キャッシュが無かった分を含むと考えられるが、確かめていない)で、残りの 5 回は 3:08〜3:29。どのジョブも 6 分以内。
- `rust-ci-estimate.md` の見積もり(`bench-flow (rust)` 4〜5.5 分、`bench-flow-default (rust)` 2.5〜4 分)の中に収まる。`bench-flow (go)` は 2:31 から 4:06 に増えている(`c8382e93` 以降、3:56〜4:06。見積もり 3.5〜4.5 分の中)。Go の解析が遅くなったかは、`c8382e93` の前後で確かめていない。
- Pages の build(3 言語を 1 つのジョブで測る): 失敗した 4 回の時間は 14:32、12:55、15:41、17:12(失敗までの時間。規模の見張りが 60〜119 秒を含む)。見積もりの 17〜20 分に近い。直したあとの成功した build(`749ae486`、run 47802536124)の `build` のジョブは 11:27(`Measure` 5:53、`Measure with the default flags` 3:39、サイトの build 1:15)。これは見積もりの 17〜20 分より短い(見積もりより 6〜9 分短く、`timeout-minutes` の 30 分に対して 18 分半の余裕がある。失敗した 4 回が 13〜17 分かかった理由は、この節では調べていない)。そのうち規模の見張り(`scale.json` の `elapsed_seconds`)は全体で 74 秒。形ごとの `elapsed_seconds` は記録されないので、その run の成果物(`github-pages` の `latest/scale/scale.json`)の Rust の 6 つの形・18 の run の時間を足すと、analyze の外から測った時間(`wall_ms`)が 13.8 秒、`rivus index` が 12.8 秒、`rivus graph` の 2 つの引きが 0.4 秒で、合わせて約 27 秒(74 秒の約 36%。入力の生成と `Cargo.lock` の生成の時間は記録されないので入っていない)。`scripts/scalecmp/README.md` の「約 19%」は、このうち analyze の `wall_ms`(13.8 秒)だけの割合。
- 時間の増え方: 言語ごとのジョブが並列なので、CI 全体の待ちは、いちばん長い 1 ジョブ(Rust の 3〜4.5 分)で決まる。G12 の終わりの 5:36〜5:48 より短い。Pages は、Rust を足したぶん長くなっている(Dart を足したあとの Pages の時間との比べは、していない)。

#### 結論

- 満たした: 全部の行が分類される(1)、Go と Dart が悪くならない(4)、2 回同じ結果(2。バイト単位の一致を除く)。
- 満たした: Pages に Rust が出ること(3)。Pages の build は `f8ea52c4` から 4 回落ちたが、#934 が直し、`749ae486` の run 47802536124 が成功した。公開中の `coverage.json` に Rust の 3 つの形(値の流れ、呼び出し、規模の見張り)が、CI と同じ数で出ている。
- 上の 1〜4 はすべて満たした。

### Rust の本体の文字列の行を、文字列の規則で測る

`scripts/benchcmp/rules.rust.yaml.tmpl` に `source_string`・`sink_string`(`<crate>::rt::source_string`、`<crate>::rt::sink_string`)を足した。組み合わせの規則(`rules.combo.rust.yaml.tmpl`、#1000)と同じ形で、Go(`sourceString`・`sinkString`)・Dart と揃う。それまで `truth/rust` の文字列の行 525 は、規則に文字列の source・sink が無く、全部がサイレントな見逃しになっていた。

数(CI の run 48042059783。Rust、基準 → 測定。前は規則を足す前の基準):

| フラグ | `silent_miss` | `false_positive` | `match` | `match_caveat` |
| --- | ---: | ---: | ---: | ---: |
| `-numeric-taint` あり(全 1259 行) | 360 → 113 | 8 → 16 | 256 → 413 | 93 → 183 |
| 既定のフラグ(文字列の 525 行) | 299 → 52 | 0 → 8 | 0 → 157 | 0 → 90 |

- G15 の節の「既定のフラグで正しく検出が 0 行(文字列の 525 行のうち `silent_miss` 299)」は、この規則の抜けによるもの: 299 のうち 247 が文字列の規則で `match`(157)と `match_caveat`(90)に動いた。52 は残る(規則の抜けではなく、Rust の解析の見逃し。G19 の材料で、ここでは直していない)。`-numeric-taint` ありでも同じ向きに、`silent_miss` が 247 減り、`match` が 157 増えた(`match_caveat` は 93 → 183 で、`uncertain_miss` から上がる向きの変化。悪い側は無い)。
- `false_positive` の +8(どちらのフラグも)は、悪い向きの動き。規則の抜けで `silent_miss` に隠れていた文字列の行が見えるようになったもの。CI のラチェットが出した動いた行(`-numeric-taint` あり)は、8 つのフィクスチャ(`attributes-outerattribute--derive`、`conditional-compilation-cfgattrattribute--derive`、`expressions-field-expr-fieldexpression--deref`・`--field`、`expressions-method-call-expr-methodcallexpression--auto-ref`、`expressions-return-expr-returnexpression--return`、`expressions-tuple-expr-tupleindexingexpression`、`patterns-identifierpattern--ref-mut`)の `ctrl-1` と `ctrl-2` の 16 行で、int の行の構造的な誤検出 8 件と同じフィクスチャ(`ctrl-2` が文字列の行で、新しく見えた 8)という見当(**見当。int の 8 件との行ごとの照合まではしていない**)。組み合わせの文字列の行は、文脈ごとに `false_positive` 7 で、同じ形。G19 の材料にする。
- 呼び出し(`calls-baseline.json`)と組み合わせの基準は動かさない(ラチェットは基準と同じ)。
- 基準 `baseline.json`・`baseline-default.json` の Rust を上の数に書き直した。数は CI の実測。

## Rust

`-lang rust` / `BENCH_LANGS=rust` で Rust のフィクスチャを測る(3 つの基準 `baseline.json`、`baseline-default.json`、`calls-baseline.json` には Rust を入れた(G15)。`BENCH_LANGS` の既定は `go,dart` のまま: 手元の `make bench-flow` に Rust の道具(nightly と抽出器)を要求しないため。Rust も測るときは `BENCH_LANGS=go,dart,rust` を渡す。言語ごとに分けた CI のジョブは `-langs` で自分の言語だけ基準と比べる)。Dart と同じく行だけで比べる。必要なもの: `rivus-rust`(`-rust-extractor` か `RIVUS_RUST_EXTRACTOR`)と、その nightly。最初の 1 回の数字と条件は `scripts/bench/rust-first-numbers.md`。

## 組み合わせ(`benchcmp combos`、rivus-bench v0.6.0、G16 手順 1)

rivus-bench v0.6.0 から、`combos/<lang>/` に「構文 × 文脈」の行がある(`combo-flow` 6,665 行、`combo-calls` 8,045 行。Go は 9 つの文脈 call、closure、iface、field、elem、file、pkg、generic、ref、Dart は ref を除く 8 つ。Rust は v0.8.0、Dart の 22 の fixture は v0.7.0)。行は `ctx`(文脈)、`combo`(`<lang>-<fixture>@<ctx>`)、`hops` を持つ。`benchcmp combos` はこの行を、値の流れの 7 つ(と暗黙の 2 つ)の分類と呼び出しの分類で数え、**文脈ごと**に集計する。`truth/<lang>/` の行の表・TSV・ラチェットとは混ぜない。

```
benchcmp combos -bench $RIVUS_BENCH [-rivus rivus] [-lang go,dart] [-dir arg|ret|both] [-calls=false] [-default-flags] [-tsv combo-rows.tsv] [-calls-tsv combo-calls.tsv] [-json combos.json] [-summary FILE]
```

- フィクスチャ 1 つにつき `rivus analyze -graph` を 1 回走らせ、その graph に `rivus graph calls` をかける(フラグは値の流れと同じ `flowFlags()`)。分類の規則は上の「分類」と「呼び出し」のまま。
- `scripts/bench/flow.sh` が値の流れのあとに走らせ、`combo-rows.tsv`、`combo-calls.tsv`、`combos.json` を出し、`summary.md` の終わりに節「組み合わせ(文脈ごと)」を足す。`BENCH_FLOW_FLAGS=default` では呼び出しを測らない(`-calls=false`。呼び出しは `rivusFlags` で測るもの)。Pages の `coverage.json` には `combos` の欄として入る。ページには節「組み合わせ(文脈ごと)」(言語 × 文脈の表)として出し、`history.jsonl` には言語ごとの合計(文脈なし)を `combos` の欄として足す(G16 手順 2)。
- ラチェットは `scripts/bench/combos-baseline.json`(下の「組み合わせのラチェット」)。
- 組み合わせの正解が無い言語(v0.7.0 までの Rust)は測らず、要約に「正解が無い」と書く。失敗にはしない。

### 組み合わせのラチェット(G16 手順 3)

`scripts/bench/combos-baseline.json` は組み合わせの基準のファイル。言語ごと・文脈ごとに、`combos.json`(`benchcmp combos -json`)の数を持ち、`benchcmp combos-ratchet` が判定する。決まりは今の 2 つのラチェットと同じで、それを文脈ごとにしたもの。

```
benchcmp combos-ratchet -counts combos.json [-baseline scripts/bench/combos-baseline.json] [-langs go] [-dir arg|ret]   判定(CI の bench-combos が呼ぶ)
benchcmp combos-ratchet -counts combos.json -update                                                      基準を測った数で書き直す(測った言語は全部の欄を書き直し、ほかの言語は残す)
benchcmp combos-ratchet -base <base の combos-baseline.json> [-baseline <PR のもの>] [-warn]                PR の基準が base の基準より悪くなっていないか
```

```json
{"go": {"extra": 918, "contexts": {"call": {"flow": {"silent_miss": 0, "false_positive": 0, "match": 120, "match_caveat": 31},
                                            "calls": {"silent_miss": 0, "implicit_no_edge": 0, "edge": 519, "implicit_edge": 56, "static_silent_miss": 0, "static_edge": 0}}, ...}}}
```

- 値の流れ(`flow`): 文脈ごとに、上の「ラチェット」の 4 つ。`silent_miss`・`false_positive` は増えたら、`match` は減ったら失敗、`match_caveat` は基準と違えば失敗(00197 と同じ)。
- 呼び出し(`calls`): 文脈ごとに、「呼び出しのラチェット」の守る欄のうち `extra` を除く 6 つ(同じ向き)。`extra` は文脈を持たないので、言語ごとに 1 つ(`extra`)。読むだけの数(`uncertain`、`extra_unprobed`、`lines`、`control_ok` など)は置かない。
- 良くなった数も、基準を書き直すまで失敗する。基準に無い文脈(や言語)を測った、基準にある文脈を測らなかったときも失敗する。文脈の名前は失敗の行に `go/call flow`、`go/call calls`、`go calls`(`extra`)の形で出る。
- `-langs`: 言語ごとのジョブ用(`ratchet` と同じ)。組み合わせの正解が無い言語(`combos.json` の `no_truth`。v0.7.0 までの Rust)は、基準に無ければ「正解が無い」と出して通す。基準にあるのに正解が無ければ失敗する。`scripts/ci/bench-langs_test.sh`(基準の言語 = matrix の言語)は、このファイルの言語をジョブ `bench-combos` の matrix(Go、Dart、Rust)と比べる。
- 戻り値の向き(rivus-bench v0.11.0 から、`:ret`): 言語の別の欄 `go:ret` に、文脈ごとの `flow`・`calls` と言語ごとの `extra` を持つ(向きごとに別で数え、基準も別)。失敗の行は `go:ret/call flow`、`go:ret calls` の形。`-langs go` は `go:ret` も見る(`withRet`: 基準か測定にあるとき)。正解の無い向き(rivus-bench v0.13.0 で Go・Dart・Rust の全部に入ったので、今は無い)は `combos.json` の `no_truth` に `<言語>:ret` の名で入り、「正解が無い」と出して通す。`scripts/ci/bench-langs_test.sh` は `go:ret` を Go として数える。
- 呼び出しを測っていない `combos.json`(`-calls=false`、既定のフラグの計測)は、`-default-flags` なしでは読めない。
- 既定のフラグ(`-default-flags`、rivus-bench v0.9.0 から): `benchcmp combos -default-flags -calls=false` の `combos.json`(型が文字列の行だけ、`-numeric-taint` なし、呼び出しなし)を、同じファイルの文脈の欄 `flow_default` と比べる。判定は値の流れ(`flow`)と同じ 4 つ。失敗の行には `go/call flow_default` の形で出る。`-update` は `flow_default` だけを書き直し、`flow`・`calls`・`extra` は残す(`-default-flags` なしの `-update` は逆に `flow_default` を残す)。型が文字列の行が無い言語(rivus-bench v0.12.0 までに Go・Dart・Rust の全部に入った。向き `:ret` にはまだ無い)は、基準に `flow_default` が無ければ「文字列の行が無い」と出して通す。`-base` はどちらの欄も読む。CI ではジョブ `bench-flow-default`(`scripts/ci/bench-flow-default.sh`)が、測った `combos.json` に `BENCH_FLOW_FLAGS=default scripts/ci/bench-combos.sh` をかける(節「ラチェット(combos-baseline.json、既定のフラグ)」)。
  ```
  benchcmp combos-ratchet -default-flags -counts default/combos.json [-baseline FILE] [-langs go] [-update]
  ```
- `-base`: `ratchet -base` と同じ。悪くなった数と、base にあって PR の基準から消えた文脈は失敗。`match_caveat` の動きはログに出すだけ。base にまだファイルが無いときは見送る。定義や正解だけを変える PR(`bench-base-mode.sh` が `warn`)では警告にする(行の一覧は出さない)。
- CI: 別のジョブ `bench-combos`(`scripts/ci/bench-combos-measure.sh`、言語 × 向きごと: Go・Dart・Rust の `arg` と `ret` の 6 つ。下の「ジョブ `bench-combos` を向きごとに分ける」)が `BENCH_COMBOS=only make bench-flow` で組み合わせだけを測り、その `combos.json` に `scripts/ci/bench-combos.sh` をかける。組み合わせの表はジョブのログにも出る。`bench-flow` のジョブ(`BENCH_COMBOS=without`)は組み合わせを測らない。`pages.yml` は、今までどおり `scripts/ci/bench-flow.sh` が `make bench-flow` の測った `combos.json` に `bench-combos.sh` をかける(測り直さない)。結果は `summary.md` の終わりの節「ラチェット(combos-baseline.json)」とログに出る。落ちたときは、測った数を `-update` の形でログに出す(基準の数は CI の実測で書く)。

### 今の行との違い

- 位置のファイルは、フィクスチャの中の相対パスのまま比べる(`fileKey`)。文脈 file の `carrier.go` と文脈 pkg の `carrier/carrier.go` が同じ名前で、ベース名にすると別の行が同じ位置になるため。rivus が絶対パスで出すファイル(ハーネス、ライブラリ)は今までどおりベース名。平らなフィクスチャでは何も変わらない(v0.6.0 で `rows.tsv`、`calls.json` は前と同じバイト列。`calls.tsv` は `importspec--*` の 2 行の呼び先が正解どおり `dep/dep.go` と出るようになった)。
- Go: 文脈 pkg の本体は下のパッケージ(`<fixture>/carrier`)の `sink` を呼ぶので、ルール(`rules.combo.go.yaml.tmpl`)はそれも sink にする。ソース(`LoadSourceTree`)は下のディレクトリの `.go` も読み、`carrier.CtxPkgE(...)` を呼び先に数える。
- Dart: `combos/dart/fixtures` には `pubspec.yaml` が無いので、一時ディレクトリに写し、`fixtures/dart/pubspec.yaml`(ランタイムのパスを絶対にしたもの)を置いて `dart pub get --offline` してから解析する。rivus-bench の checkout には書かない。
- `extra_unprobed`: 組み合わせには `_bodiless_ctors.json` が無い。代わりに、フィクスチャの関数の先頭のプローブ(Go `rt.P("<file>:<line>:<col> <name>")`、Dart `p('...')`)を読み、プローブの無い関数(文脈 pkg の `sink`、本体の無いコンストラクタ、コンパイラが作る 1:1 のコンストラクタ)への辺を `extra_unprobed` にする(正解はプローブのある関数への呼び出ししか持てない)。
- `extra` と `extra_unprobed` は文脈を持たない(正解の行ではない)ので、言語の合計にだけ数える。

### 最初の数(rivus 6a5deac9 + この変更、rivus-bench v0.6.0、手元の darwin/arm64)

値の流れ、`-numeric-taint` 付き(`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint`。組み合わせの行は全部 `type: int`):

| 言語 | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok | 暗黙: 検出 | 暗黙: 検出なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | call | 353 | 0 | 0 | 4 | 8 | 30 | 119 | 156 | 0 | 36 |
| go | closure | 353 | 0 | 0 | 4 | 8 | 30 | 119 | 156 | 0 | 36 |
| go | iface | 353 | 0 | 0 | 4 | 8 | 149 | 0 | 156 | 0 | 36 |
| go | field | 353 | 0 | 0 | 4 | 8 | 30 | 119 | 156 | 0 | 36 |
| go | elem | 353 | 0 | 0 | 4 | 8 | 30 | 119 | 156 | 0 | 36 |
| go | file | 353 | 0 | 0 | 4 | 8 | 30 | 119 | 156 | 0 | 36 |
| go | pkg | 353 | 0 | 0 | 4 | 8 | 30 | 119 | 156 | 0 | 36 |
| go | generic | 353 | 0 | 0 | 4 | 8 | 31 | 118 | 156 | 0 | 36 |
| go | ref | 353 | 0 | 0 | 4 | 8 | 30 | 119 | 156 | 0 | 36 |
| go | **合計** | 3177 | 0 | 0 | 36 | 72 | 390 | 951 | 1404 | 0 | 324 |
| dart | 8 つの文脈それぞれ | 436 | 0 | 0 | 0 | 0 | 18 | 160 | 190 | 3 | 65 |
| dart | **合計** | 3488 | 0 | 0 | 0 | 0 | 144 | 1280 | 1520 | 24 | 520 |

- Go の iface は、見つけた 149 行が全部 `dynamic_dispatch` つき(match_caveat)。ほかの文脈は今ある行とほぼ同じ形。Dart は 8 つの文脈で同じ数。

既定のフラグ(`-numeric-taint` なし。上の「既定のフラグ」の決まりで、数えるのは型が string の行だけ): 組み合わせの行は全部 int なので、**数える行は 0**(Go 3,177 行、Dart 3,488 行が対象外)。参考に、int の行を `-numeric-taint` なしで走らせると(決まりの外の 1 回の計測。CI では測らない)、Go は silent_miss 1,111・uncertain_miss 266・match 0、Dart は silent_miss 1,219・uncertain_miss 205・match 0 で、どの文脈でも流れる行は 1 つも見つからない(int を追わないので当然)。

呼び出し(`rivusFlags` 付き):

| 言語 | 文脈 | 正解の行 | edge | uncertain | silent_miss | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | call、closure、iface、file、pkg、generic、ref(それぞれ) | 575 | 519 | 0 | 0 | 56 | 0 | 0 |
| go | field、elem(それぞれ) | 222 | 166 | 0 | 0 | 56 | 0 | 0 |
| go | **合計** | 4469 | 3965 | 0 | 0 | 504 | 0 | 0 |
| dart | call、closure、iface、file、pkg、generic(それぞれ) | 556 | 550 | 0 | 0 | 4 | 2 | 0 |
| dart | field、elem(それぞれ) | 120 | 114 | 0 | 0 | 4 | 2 | 0 |
| dart | **合計** | 3576 | 3528 | 0 | 0 | 32 | 16 | 0 |

- 言語の合計の extra: Go 918(全部 `forstmt--loopvar-closure`、`rangestmt--loopvar-closure`、`sendstmt--func-value` の 3 つ、306 ずつ。関数値の呼び出しが fixture の閉包を全部候補にする)、Dart 0。extra_unprobed: Go 659(うち文脈 pkg の `sink` が 353)、Dart 543(本体の無いコンストラクタ)。

### CI の時間

手元(darwin/arm64、4 workers)で `flow.sh`(Go と Dart)の `benchcmp combos` は 1 分 55 秒(値の流れ 6,665 行と呼び出し 10,165 行)。今ある行の計測(値の流れと呼び出しで 1 分 18 秒)の 1.5 倍ほど。CI のジョブは言語ごとに分かれているので、`bench-flow (go)` と `bench-flow (dart)` がそれぞれ 1 分前後増える見込み(今の main で 2〜4 分)。`bench-flow-default` と `bench-flow (rust)` は rivus を走らせない(対象の行が無い)のでほぼ増えない。CI 全体はいちばん長い `test` のジョブ(5〜7 分)で決まっていて、6 分の目安は bench のジョブでは超えない見込み。

この変更の PR(#957)の CI の run 47866959565 で測った数: `bench-flow (go)` 269 秒、`bench-flow (dart)` 255 秒(main の 2 回の run ではそれぞれ 181〜231 秒、132〜172 秒。それぞれ 40〜120 秒増えた)。`bench-flow-default` は go 176 秒・dart 144 秒・rust 159 秒、`bench-flow (rust)` 246 秒で、main と同じくらい。run 全体は 4 分 47 秒で、6 分の目安に収まった。いちばん長いジョブは `bench-flow (go)` になった。

その後、main の `bench-flow (go)` は 5 回のうち 4 回で 6 分を超えた(`a6a74808` の run 47913987516 で 6 分 38 秒。内訳は `rivus` のビルド 41 秒、値の流れ 2 分 28 秒、組み合わせ 2 分 29 秒、呼び出し 49 秒)。組み合わせは CPU で決まる(フィクスチャ 164 個のどれも、依存の標準ライブラリをソースから型検査する。手元の 12 コアで workers 1 → 4 → 8 が 90 → 39 → 35 秒、CPU 時間は 4 workers で user 198 秒・sys 81 秒)。CI のランナー(公開リポジトリの `ubuntu-latest`、4 vCPU)では workers は既に 4 で、並列の数を上げても縮まない。フィクスチャを 1 回の解析にまとめると、解析の範囲が変わって数が変わりうる。そこで組み合わせの測りを別のジョブ `bench-combos`(Go、Dart)に分け、`bench-flow` と並べて走らせる(`ci-ok` が両方を待つ)。数は同じ `benchcmp combos`・同じフラグ・同じ基準で測る。

#### ジョブ `bench-combos` を向きごとに分ける

`bench-combos (go)` が 6 分 5 秒になり、目安の 6 分を超えた(v0.11.0 の Go の `:ret`、#997 の分。v0.13.0 で Rust の `:ret` も入るので、Rust も延びる見込み)。main の最近の CI の run と #1000 の PR の run の `bench-combos (go)` は 239〜357 秒(4 分 0 秒〜5 分 57 秒)、`bench-combos (dart)` は 2 分 0 秒〜3 分 10 秒、`bench-combos (rust)` は 3 分 40 秒〜5 分 11 秒(`gh run view --json jobs` の開始〜終了)。

分け方: matrix を言語 × 向き(`lang: [go, dart, rust]`、`dir: [arg, ret]`)にした。各ジョブは自分の向きだけを測り(`benchcmp combos -dir`、`BENCH_COMBOS_DIR`)、自分の向きだけをラチェットにかける(`benchcmp combos-ratchet -dir`、`scripts/ci/bench-combos.sh` が呼ぶ)。2 つの向きは別の数(`go` と `go:ret`)なので、測る中身・基準のファイル・判定は今までと同じで、6 つのジョブの結果を合わせると、今の 3 つのジョブと同じ判定になる(どの向きの基準も、その向きのジョブが測らなければ「測っていない」で落ちる)。`-base` の検査(PR の基準が base より悪くないか)は、基準のファイル全体を見る検査で、どのジョブでも同じものが走る。Pages の成果物は `bench-combos-<lang>-<arg|ret>` の 2 つで、`pages-merge.sh` が 2 つの `combos.json` を 1 つに合わせる(2 つのどちらが欠けても落ちる)。Rust の `ret` は rivus-bench v0.12.0 までは正解が無く(`no_truth` の `rust:ret`)、すぐ終わる。

分けたあとの時間(#1002 の CI の run 48036365134、開始〜終了): `bench-combos` は go の arg 2 分 31 秒・ret 3 分 32 秒、dart の arg 2 分 22 秒・ret 2 分 17 秒、rust の arg 4 分 51 秒・ret 1 分 8 秒。いちばん長い `bench-combos` が 4 分 51 秒で、6 分の目安の内。同じ run のほかの bench ジョブは `bench-flow` が 2 分 53 秒〜4 分 26 秒、`bench-flow-default` が 2 分 45 秒〜5 分 57 秒(rust。この変更で変えていない)。

### rivus-bench v0.7.0(Dart の組み合わせが揃った)

v0.7.0 で Dart の組み合わせのフィクスチャは 190 → 212(`todo` は 0)。`combo-flow` は +384 行(Dart 3,488 → 3,872)、`combo-calls` は +968 行。Go と `truth/<lang>/` の行は変わらない(`rows.tsv` は v0.6.0 と同じバイト列)。

- **`flow_implicit_calls` は使わない。** v0.7.0 の新しい省略できる欄で、組み合わせの本体だけが作る暗黙の呼び出しの種類を書く。ただし欄があるのは rivus-bench の表の行(`templates/<lang>/rows/*.json`)と rivus-bench の coverage で、benchcmp が読む正解の行(`combos/<lang>/truth/*.jsonl`)には無い。その暗黙の呼び出しは、正解の `implicit: true` の呼び出しの行(`kind` つき)として入っていて、benchcmp は今の暗黙の行の分類(`implicit_edge` など)で数える。正解の行にこの欄(や知らない欄)が付いても読み飛ばす(`combos_fields_test.go`)。
- v0.6.0 からある組み合わせの行で分類が動いたのは、`yieldstatement--yield` の暗黙の呼び出し 16 行(8 つの文脈で 2 行ずつ)だけ。`implicit_edge` → `implicit_uncertain`(`graph:no_candidates`)。v0.7.0 がフィクスチャを直した(`for (final x in gen(a))` → `final Iterable<int> ctxIt = gen(a); for (final x in ctxIt)`。#484)ので、rivus は変わっていない。黙った見逃しではない。
- Dart の `extra` が 0 → 36(`blockfunctionbody--sync-star`、`yieldstatement--yield`、`yieldstatement--yield-star` に 12 ずつ)。v0.7.0 が反復元を型付きのローカルに置いたので、`sync*` の関数を呼んで `Iterable` を作るだけの呼び出し(`final Iterable<int> ctxIt = gen(a);`)が for-in と別の文になった。rivus はそこに `sync*` の関数への辺を出すが、本体はそこでは走らない(正解は、本体が走る反復の位置に暗黙の `sync-star-iterate` の行を持つ)ので、正解に無い辺になる。直すかどうかは別のタスク。`extra_unprobed` は 543 → 867。

値の流れ(`-numeric-taint` 付き。rivus 21e9c94e、手元の darwin/arm64)の Dart:

| rivus-bench | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok | 暗黙: 検出 | 暗黙: 検出なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| v0.6.0 | 8 つの文脈それぞれ | 436 | 0 | 0 | 0 | 0 | 18 | 160 | 190 | 3 | 65 |
| v0.7.0 | 8 つの文脈それぞれ | 484 | 0 | 0 | 0 | 0 | 21 | 178 | 212 | 4 | 69 |
| v0.7.0 | **合計** | 3872 | 0 | 0 | 0 | 0 | 168 | 1424 | 1696 | 32 | 552 |

呼び出し(`rivusFlags` 付き)の Dart:

| rivus-bench | 文脈 | 正解の行 | edge | uncertain | silent_miss | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| v0.6.0 | call、closure、iface、file、pkg、generic(それぞれ) | 556 | 550 | 0 | 0 | 4 | 2 | 0 |
| v0.6.0 | field、elem(それぞれ) | 120 | 114 | 0 | 0 | 4 | 2 | 0 |
| v0.7.0 | call、closure、iface、file、pkg、generic(それぞれ) | 689 | 601 | 0 | 0 | 78 | 10 | 0 |
| v0.7.0 | field、elem(それぞれ) | 205 | 117 | 0 | 0 | 78 | 10 | 0 |
| v0.7.0 | **合計** | 4544 | 3840 | 0 | 0 | 624 | 80 | 0 |

時間: 手元で `benchcmp combos`(Go と Dart)は 1 分 15 秒〜1 分 50 秒で、v0.6.0 と同じくらい。


### rivus-bench v0.8.0(Rust の組み合わせ)

v0.8.0 で Rust の組み合わせが入った(`combos/rust/`、フィクスチャ 232、`combo-flow` 4,419 行、`combo-calls` 7,514 行。9 つの文脈 call、closure、iface、field、elem、file、pkg、generic、ref で 491 行ずつ)。前からある行(`truth/<lang>/` の flow、calls)と Go・Dart の組み合わせは動かない(3 つの言語の `bench-flow`・`bench-flow-default`、Go・Dart の `bench-combos` のラチェットが基準と同じ)。

- 走らせ方: Rust の組み合わせのフィクスチャは、`Cargo.toml` と `main.rs` が実行時の crate を `../../../harness/rt/rust`(`ext/` からは `../../../../`)で指す。rivus-bench のハーネスがフィクスチャを `fixtures/rust/<id>` に写してビルドするための道で、`combos/rust/fixtures/<id>` のままでは解決しない。そこで Dart と同じく一時ディレクトリに写し(`fixtures/rust/<id>` と `harness/rt/rust`)、フィクスチャごとに `cargo generate-lockfile --offline` で `Cargo.lock` を作ってから解析する(`rustComboWorkspace`)。checkout には書かない。
- ルール(`rules.combo.rust.yaml.tmpl`): フィクスチャの crate の `<crate>::rt::source`・`<crate>::rt::sink`(`mod rt` で取り込む)と、文脈 pkg の crate `ext`(path 依存)が使う `rivus_bench_rt::rt::source`・`rivus_bench_rt::rt::sink`。比べるのは `truth/rust` と同じく行だけ。`extra_unprobed` はプローブ `p("<file>:<line>:<col> <name>")`(`.rs`)で分ける。
- CI: ジョブ `bench-combos` の matrix に rust を足した。nightly・抽出器・`RIVUS_UNSAFE_HOST_EXEC=1` は `bench-flow (rust)` と同じ。`bench-flow (rust)` は組み合わせを測らない(`BENCH_COMBOS=without`)。

最初の数(PR #980 の CI の run 47948360134、rivus `c97eeb61`(この PR の head `c997c1d1` を main に重ねたもの)、rivus-bench `d48b56c9`、Linux/x86_64)。値の流れ、`-numeric-taint` 付き(`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint`。組み合わせの行は全部 `type: int`):

| 言語 | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok | 暗黙: 検出 | 暗黙: 検出なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| rust | call | 491 | 29 | 7 | 0 | 6 | 52 | 127 | 219 | 11 | 40 |
| rust | closure | 491 | 29 | 5 | 0 | 8 | 52 | 127 | 219 | 11 | 40 |
| rust | iface | 491 | 29 | 0 | 0 | 13 | 179 | 0 | 219 | 10 | 41 |
| rust | field | 491 | 29 | 7 | 0 | 6 | 52 | 127 | 219 | 11 | 40 |
| rust | elem | 491 | 29 | 0 | 0 | 13 | 179 | 0 | 219 | 11 | 40 |
| rust | file | 491 | 29 | 7 | 0 | 6 | 52 | 127 | 219 | 11 | 40 |
| rust | pkg | 491 | 208 | 0 | 0 | 0 | 0 | 0 | 232 | 0 | 51 |
| rust | generic | 491 | 29 | 7 | 0 | 6 | 51 | 128 | 219 | 11 | 40 |
| rust | ref | 491 | 29 | 7 | 0 | 6 | 52 | 127 | 219 | 11 | 40 |
| rust | **合計** | 4419 | 440 | 40 | 0 | 64 | 669 | 763 | 1984 | 87 | 372 |

呼び出し(`rivusFlags` 付き):

| 言語 | 文脈 | 正解の行 | edge | uncertain | silent_miss | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| rust | call、closure、file、generic、ref(それぞれ) | 944 | 731 | 4 | 0 | 135 | 8 | 66 |
| rust | iface | 944 | 731 | 4 | 0 | 110 | 8 | 91 |
| rust | field、elem(それぞれ) | 453 | 240 | 4 | 0 | 135 | 8 | 66 |
| rust | pkg | 944 | 491 | 0 | 244 | 0 | 0 | 209 |
| rust | **合計** | 7514 | 5357 | 32 | 244 | 1055 | 64 | 762 |

- 言語の合計の extra 1,680、extra_unprobed 1,088。静的の 3 欄は 0。
- 文脈 pkg は値の流れの見つけた行が 0(silent_miss 208、control_ok 232)で、呼び出しも `ext` の中の 244 行が silent_miss。`ext` は path 依存で workspace の member ではないので、抽出器(`RUSTC_WORKSPACE_WRAPPER` で member だけを読む)が本体を読まないためと見られる(確かめてはいない)。直すのは G19。
- ほかの文脈の silent_miss 29 行(8 つの文脈で同じ数)と構造的な false_positive(call、field、file、generic、ref で 7、closure で 5)も G19 の材料。ここでは数えてラチェットで守るだけ。
- 基準(`combos-baseline.json`)の Rust は、この run のログに出た `-update` の形の数(判定する欄だけ、全部の欄)。

既定のフラグ(`-numeric-taint` なし): Rust の組み合わせの行も全部 int なので、**数える行は 0**(4,419 行が対象外)。ラチェットは付けない(Go・Dart と同じ)。

CI の時間(同じ run): `bench-combos (rust)` 4 分 52 秒(うち `benchcmp combos` 3 分 41 秒、Cargo.lock を含む)、`bench-flow (rust)` 4 分 28 秒(組み合わせを測らない)、`bench-flow-default (rust)` 2 分 46 秒。どれも 6 分の目安の内。
### rivus-bench v0.9.0(Go の文字列の組み合わせ、G13-STR-GO)

v0.9.0 で Go の組み合わせに `type: string` の行が入った(`combo-flow` +2,574、`combo-calls` +3,964。フィクスチャは同じ 143 で、それぞれの終わりに文字列の代表の本体が足された。文脈は 9 つ)。`truth/<lang>/` と Dart・Rust の組み合わせの正解は v0.8.0 と同じファイル(`diff -r`)。Dart と Rust の文字列の組み合わせ(00407、00408)は次の版。v0.9.0 の G14(戻り値の向き、`:ret`)の仕組みは、行がまだ無いので何もしていない。

- 前からある行は動かない: Go の組み合わせを v0.8.0 と v0.9.0 で測り(手元の Darwin/arm64、`-numeric-taint` 付き)、v0.9.0 の `combo-rows.tsv` の `type: int` の行は v0.8.0 の `combo-rows.tsv` と同じバイト列。v0.8.0 の呼び出しの行(`extra_unprobed` を除く)も全部 v0.9.0 に同じ分類で残る(足されたのは `edge` 3,478、`implicit_edge` 486)。v0.8.0 の手元の数は `combos-baseline.json` の Go と同じ(`combos-ratchet -langs go` が ok)。Dart・Rust の組み合わせと `truth/` の行は正解が同じなので、CI の `bench-combos`・`bench-flow`・`bench-flow-default` のラチェットが基準と同じであることで確かめる。
- `-numeric-taint` 付き(ジョブ `bench-combos (go)`): 文字列の行も測る(`truth/<lang>/` の行と同じく、全部の行)。Go は値の流れ 3,177 → 5,751 行、呼び出しの正解の行 4,469 → 8,433。基準の Go の `flow`・`calls` を測った数で書き直した(int の行の数は上のとおり動いていない)。
- 既定のフラグ(`-numeric-taint` なし。ジョブ `bench-flow-default (go)`): Go の文字列の行 2,574 を数える(int の 3,177 行は対象外)。基準の文脈の欄 `flow_default` に入れた。Pages では節「組み合わせ(文脈ごと)」の表「値の流れ(既定のフラグ、文字列の行)」(`coverage.json` の `combos_default`)。

Go の文字列の組み合わせ、既定のフラグ(`rivus analyze -no-builtin-sources-sinks -no-project-rules`):

| 言語 | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok | 暗黙: 検出 | 暗黙: 検出なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | call | 286 | 3 | 0 | 1 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | closure | 286 | 3 | 0 | 1 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | iface | 286 | 1 | 0 | 3 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | field | 286 | 3 | 0 | 1 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | elem | 286 | 0 | 0 | 4 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | file | 286 | 3 | 0 | 1 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | pkg | 286 | 3 | 0 | 1 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | generic | 286 | 3 | 0 | 1 | 8 | 22 | 109 | 135 | 0 | 8 |
| go | ref | 286 | 3 | 0 | 1 | 8 | 21 | 110 | 135 | 0 | 8 |
| go | **合計** | 2,574 | 22 | 0 | 14 | 72 | 190 | 989 | 1,215 | 0 | 72 |

同じ文字列の行、`-numeric-taint` 付き(参考。`bench-combos` の数の一部): 文脈ごとに `silent_miss` 0、`false_positive` 0、`uncertain_miss` 0、`uncertain_false_positive` 8、`match_caveat` 23(generic は 24)、`match` 112(generic は 111)、`control_ok` 135、暗黙: 検出なし 8。呼び出し(`-numeric-taint` 付き、文字列の組み合わせの分を含む Go 全体)は `silent_miss` 0、`implicit_no_edge` 0、`extra` 0。

- **`silent_miss` 22**(と、同じ 4 つの行の残りの `uncertain_miss`): `indexexpr--string` `string-byte-string`、`sliceexpr--string` `string-substring-string`、`rangestmt--string` `string-rune-string`。文字列を 1 文字(`byte`・`rune`)にしてから文字列に戻す行で、`truth/go` では同じ行が `numeric_stop` の `uncertain_miss`(上の「A」)。見当: 1 文字ずつ読む所で流れが止まると、rivus は `summary.numeric_stops` には関数を数えるが、uncertainty(`numeric_stop`)を出すのはその止まりが行の関数そのもの(文脈 elem)か、そこからの動的な呼び出し(文脈 iface。`sliceexpr` を除く)にあるときだけで、止まりが呼び先(文脈 call・closure・field・file・pkg・generic・ref の本体の関数)にあるときは、呼び元に注が届かない(手元で `indexexpr--string` を解析し、`numeric_stop` の uncertainty は 3 つ、ほかの 7 つの文脈の本体の関数には無いのを見た)。`-numeric-taint` 付きでは流れが止まらないので、この行は全部 `match`。直し(00233): 見当のとおりで、原因は `carriesOut` だった。呼び先が文字を読んで、その文字をそのまま呼び出し(本体の中の sink)に渡すだけで何も返さない形は「持ち出すものが無い」と見なされ、`char_read_in_callee` の注が呼び元に出なかった。文字の読み取りから作った値を呼び出しに渡す関数も持ち出す関数に数えるようにした(`passesCharOn`)。`flow_default` の `silent_miss` は 22 → 0 の見込み(CI の実測で確かめる)。
- `uncertain_miss` のうち 9 行は `strings-map` `map-callback-string`(全部の文脈。`truth/go` と同じ A)。
- 構造的な `false_positive` は 0、余計な辺(`extra`)も 0。`uncertain_false_positive` 72 と `match_caveat` 190 は、`truth/go` の文字列の行と同じ種類の注(E2〜E6、F、G、H、I、J。文脈ごとに 8 と 21)。generic の `match_caveat` 1 行は `functype--param`。

CI の時間: 手元(Darwin/arm64、4 workers)で Go の `benchcmp combos` は `-numeric-taint` 付きで 34 秒 → 42 秒(v0.8.0 → v0.9.0)、既定のフラグで 0 → 29 秒(v0.8.0 では Go のフィクスチャを走らせない)。CI の数は PR の本文に書く。

### rivus-bench v0.10.0(Dart の文字列の組み合わせ、G13-STR-DART)

v0.10.0 で Dart の組み合わせに `type: string` の行が入った(`combo-flow` +2,864、`combo-calls` +3,668。フィクスチャは同じ 179 で、それぞれの終わりに文字列の代表の本体が足された。文脈は 8 つ: call・closure・elem・field・file・generic・iface・pkg。ref は無い)。Rust の文字列の組み合わせ(rivus-bench 00408)は次の版。

- 前からある行は動かない: 手元で Dart の組み合わせを `-numeric-taint` 付きで測り、基準と比べた。動いたのは `match`(186 → 346、文脈ごと +160)、`match_caveat`(13 → 26)、呼び出しの `edge`・`implicit_edge` だけで、`silent_miss`・`false_positive`・`uncertain_*`・`extra` は 0 のまま、増えた分は文字列の行。Go の数(int と文字列)は v0.9.0 の基準のままで、このタスクでは Go の基準を書き換えていない。Rust の組み合わせの `truth/` と int の行は、CI のラチェットが基準と同じであることで確かめる。
- `-numeric-taint` 付き(ジョブ `bench-combos (dart)`): 値の流れ 3,872 → 6,736 行、呼び出しの正解の行は 8,212(`edge` 6,868、`implicit_edge` 1,344、`silent_miss` 0、`extra` 0)。基準の Dart の `flow`・`calls` を測った数で書き直した。
- 既定のフラグ(`-numeric-taint` なし。ジョブ `bench-flow-default (dart)`): Dart の文字列の行 2,864(文脈ごと 358)を数える。基準の文脈の欄 `flow_default` に入れた。Pages では節「組み合わせ(文脈ごと)」の表「値の流れ(既定のフラグ、文字列の行)」に Dart の行が出る。

Dart の文字列の組み合わせ、既定のフラグ(`rivus analyze -no-builtin-sources-sinks -no-project-rules`)。文脈 call・closure・elem・field・file・generic・iface・pkg は全部同じ数:

| 言語 | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok | 暗黙: 検出 | 暗黙: 検出なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | 各文脈 | 358 | 0 | 0 | 0 | 0 | 13 | 160 | 179 | 4 | 2 |
| dart | **合計** | 2,864 | 0 | 0 | 0 | 0 | 104 | 1,280 | 1,432 | 32 | 16 |

- `silent_miss` 0、構造的な `false_positive` 0、余計な辺(`extra`)0。直すものは無い。
- Dart の文字列の行は、`-numeric-taint` の有無で `uncertain_*` が出ない(数値の止まりが無い)。`match_caveat` 13 は文脈ごとに同じ行(int の行の数と同じ)。
- 手元(Darwin/arm64)の時間: `benchcmp combos` は既定のフラグで 17 秒(2,864 行)、`-numeric-taint` 付きで 19 秒(6,736 行、呼び出し 9,945 行)。CI の時間は PR の本文に書く。

### rivus-bench v0.11.0(Go の戻り値の向き、G14-GO)

v0.11.0 で Go の組み合わせに戻り値の向きの行(`:ret`)が入った。呼ばれた側が構文を走らせて結果を返し、呼んだ側が sink に渡す形。ファイルは `combos/go/return/{fixtures,truth}/`(164 のフィクスチャ、9 つの文脈)、行の id は `<lang>-<fixture>@<ctx>:ret`、行に `"dir":"ret"`(`combo-flow` は `combo-ret-flow` +3,177、`combo-calls` は `combo-ret-calls` +5,175)。Dart・Rust の `:ret`(G14-DART、G14-RUST)は後の版。

- 前からある行は動かない: 手元(Darwin/arm64)で Go の組み合わせを `-numeric-taint` 付きで測り、`combos-ratchet -langs go` にかけると、基準の Go と同じ数(`go: 9 contexts, 5751 flow rows, 8433 calls lines`)で、足されたのは `go:ret` の行だけ。基準の Go の欄は 1 行も書き換わっていない(`combos-baseline.json` の差は足しだけ)。既定のフラグでも Go の文字列の行 2,574 は基準と同じ。Dart と Rust の組み合わせ、`truth/` の行は、`benchcmp` が `combos/<lang>/` の直下(`return/` の外)だけを今までどおり読むので変わらない。CI のラチェットが基準と同じであることで確かめる。
- 数え方: 戻り値の向きは、言語の別の項目として `go:ret` の名前で数える(`combos.json` の `languages`・`flow`・`calls`・`out_of_scope`・`no_truth`、`combos-baseline.json` の言語の欄)。文脈・`extra` は向きごとに別で、足し合わせない。`benchcmp combos` が 2 つの向きを続けて測る(フィクスチャは別なので `rivus analyze` は 164 回ふえる)。`-lang go,dart` は両方の向きの意味で、`combos-ratchet -langs go` も `go:ret` を見る(基準か測定にあるとき。正解の無い向きは `go:ret: no ground truth` と出して通す)。表と TSV には欄 `向き`(TSV は `dir`: `arg` または `ret`)が付く。Pages の表も言語と向きの欄を分けた。
- 文字列の行は戻り値の向きにまだ無い(rivus-bench は `-dir ret` で `-type string` を断る)ので、既定のフラグの `go:ret` は「文字列の行が無い」と出て通る。

`-numeric-taint` 付き、Go の戻り値の向き(`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint`)。文脈 call・closure・iface・field・elem・file・pkg・ref は全部同じ数(行 353)、generic だけ `match_caveat` 24・`match` 129:

| 言語 | 向き | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok | 暗黙: 検出 | 暗黙: 検出なし |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | ret | 各文脈(generic 以外) | 353 | 0 | 0 | 0 | 7 | 23 | 130 | 157 | 0 | 36 |
| go | ret | generic | 353 | 0 | 0 | 0 | 7 | 24 | 129 | 157 | 0 | 36 |
| go | ret | **合計**(9 文脈) | 3,177 | 0 | 0 | 0 | 63 | 208 | 1,169 | 1,413 | 0 | 324 |

呼び出し(文脈ごとに同じ): 正解の行 575(`edge` 519、`implicit_edge` 56、`uncertain` 0、`silent_miss` 0)。合計 5,175、`extra` 0、`extra_unprobed` 0。

- `silent_miss` 0、構造的な `false_positive` 0、呼び出しの `silent_miss` 0、`extra` 0。直すものは無い。
- `uncertain_false_positive` 7(文脈ごと): どれも対照の行 `ctrl-1`(流れが無い行)で、`deferstmt--loop`、`exprstmt--receive`、`forstmt--loopvar-closure`、`rangestmt--array-pointer`、`rangestmt--loopvar-closure`、`rangestmt--slice`、`sendstmt--buffered`。引数の向きの `uncertain_false_positive`(文脈ごと 14)と同じフィクスチャ・同じ理由(`container_element_imprecision`、`concurrency`)の行で、引数の向きは `ctrl-1` と `ctrl-2` の 2 本、戻り値の向きは `ctrl-1` の 1 本なので半分。新しい種類の取りこぼしではない。
- `match_caveat` 23: 引数の向きの同じ構文のもの(`container_element_imprecision`、`dynamic_dispatch`、`concurrency`、`pointer_alias`)と同じ印。generic だけ 1 行、`match` が `match_caveat` になる。引数の向きの generic(`match` 241、`match_caveat` 47)も他の文脈より 2 行ずれていて、同じ種類。
- 暗黙の 36 は「検出なし」(`暗黙: 検出なし`)として数えるだけで、判定する欄ではない。
- 基準: Go の `go:ret` を `combos-baseline.json` に足した(判定する欄だけ、測った数で全部の欄: `flow`・`calls`、`extra`)。`flow_default` は足していない(文字列の行が無い)。
- 手元(Darwin/arm64、4 workers)の時間: Go の `benchcmp combos` は `-numeric-taint` 付きで 1 分 29 秒(両方の向き、8,928 行・呼び出し 14,247 行)、既定のフラグで 49 秒(`make bench-flow` 全体)。CI の時間は PR の本文に書く。

### rivus-bench v0.12.0(Rust の文字列の組み合わせ G13-STR-RUST、Dart の戻り値の向き G14-DART)

v0.12.0 で 2 つ入った。Rust の組み合わせに `type: string` の行(`combo-flow` +3,339、`combo-calls` +6,566、185 のフィクスチャ、9 つの文脈)。Dart の戻り値の向き `dart:ret`(`combo-ret-flow` +3,872、`combo-ret-calls` +5,512、212 のフィクスチャ、8 つの文脈、置き場は `combos/dart/return/`)。Rust の `:ret`(G14-RUST)は次の版。

- 前からある行は動かない: 手元(Darwin/arm64)で Go と Dart を `-numeric-taint` 付きと既定のフラグで測り、基準と比べた。差は `dart:ret` が基準に無いことだけで、Go・Go の `:ret`・Dart の引数の向きは同じ数(Go の文字列 2,574、Dart の文字列 2,864 も同じ)。`combos-baseline.json` の Go・Dart の欄は 1 行も書き換わっていない。Rust の int の行は CI のラチェットで比べた: 基準の `flow`・`calls` が動いたのは、文字列の行が足された分(下)。
- benchcmp: Dart の `combos/dart/return/` を読む(Dart の作業用のワークスペースは向きごと)。Rust の combos 用の規則 `rules.combo.rust.yaml.tmpl` に `source_string`・`sink_string` を足した(v0.12.0 の Rust の文字列の行が使う。足す前は文字列の行 164 が文脈ごとに全部 `silent_miss` に数えられ、規則の隙間だった)。
- Rust の呼び出しの数の揺れ(同じコードの CI で `extra` 5505〜5507、iface の `implicit_no_edge` 204〜206・`implicit_edge` 152〜154): 原因は Rust の抽出器の `drop_call` が、同じ型の頭を持つ Drop の impl を `HashSet` の回る順の最初で選んでいたこと(2 回の測定の `combo-calls` の差 169 行は全部 `Drop::drop` の辺)。PR 1/2(#999)で名前の最小のものを取るようにした。この節の Rust の数は、その直しの入った抽出器で測った。
- 基準: Dart の `dart:ret`(測った数)。Rust は `flow`・`calls`・`extra` を文字列の行込みの数で書き直し、`flow_default`(既定のフラグ)を足した。数は CI のログの「測った数」から取った(Rust の拡張は手元でビルドできない)。

Dart の `:ret`(`-numeric-taint` 付き)。8 文脈とも同じ数:

| 言語 | 向き | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dart | ret | 各文脈 | 484 | 0 | 0 | 0 | 0 | 11 | 188 | 212 |
| dart | ret | **合計** | 3,872 | 0 | 0 | 0 | 0 | 88 | 1,504 | 1,696 |

呼び出し(各文脈): 正解の行 689(`edge` 601、`implicit_edge` 88)、`silent_miss` 0。合計 5,512、`extra` 0。直すものは無い。

Rust の文字列の行、既定のフラグ(`flow_default`、行 164 + 対照 = 文脈ごと): `silent_miss` 23(pkg は 164)、`false_positive` 7(call・closure・field・file・generic・ref。elem・iface・pkg は 0)、`match` 90、`match_caveat` 51(elem・iface は `match` 0、`match_caveat` 141、pkg は 164 が全部 `silent_miss`)。

Rust の `-numeric-taint` 付き(int + 文字列)の文脈ごとの `flow`:

| 文脈 | silent_miss | false_positive | match | match_caveat |
| --- | ---: | ---: | ---: | ---: |
| call・field・file・ref | 52 | 14 | 217 | 103 |
| closure | 52 | 12 | 217 | 103 |
| generic | 52 | 14 | 218 | 102 |
| elem・iface | 52 | 0 | 0 | 320 |
| pkg | 372 | 0 | 0 | 0 |

(前: int だけ。call 29/7/127/52、pkg 208。文字列の行の増えた分は int の行と同じ形で、文脈ごとの違いも同じ文脈に出る。)

- Rust の `silent_miss`: 文脈ごと 23(文字列)。pkg は文字列も int と同様に全部見逃し(別の crate `ext/` の関数を通す形)。見当: int の行で既に数えている Rust の見逃しと同じ形で、文字列の行が同じ構文に同じ形で出ているだけ。直しは別のタスク(G19 の材料)。
- Rust の `false_positive` 7(文字列、文脈ごと): int の 7 と同じ数で、同じ構文の対照の行と見られる(行ごとの照合は未)。
- Rust の呼び出し: `silent_miss` は pkg だけ 244 → 520(文字列の行の分 +276)。`extra`(余計な辺)は 1,680 → 5,507(+3,825)。見当: 文字列の行のフィクスチャに増えた標準ライブラリ呼び出し(`format!`・`to_string`・`as_ref` など)の辺を、正解(probe のある関数だけ)が持たないため。直しは別のタスク。
- CI の時間(ジョブ全体、PR の head 124f1da7): `bench-combos (rust)` 3 分 41 秒(`benchcmp combos` 2 分 39 秒)、`bench-combos (dart)` 4 分 9 秒(2 分 38 秒、10,608 行)、`bench-flow-default (rust)` 4 分 50 秒(2 分 18 秒)、`bench-flow-default (dart)` 4 分 2 秒、`bench-flow-default (go)` 4 分 27 秒。どれも 6 分の目安の内。`bench-combos (go)` は 6 分 5 秒(`benchcmp combos` 5 分 11 秒、8,928 行)で、v0.11.0 で足された Go の `:ret` の分。このタスクは Go を変えていないが、目安は超えている(別のタスクで matrix を分ける)。

### rivus-bench v0.13.0(Rust の戻り値の向き G14-RUST。これで 3 言語とも `:ret` が揃う)

v0.13.0 で Rust の `:ret` が入った(`combo-ret-flow` +4,167、`combo-ret-calls` +7,668、218 のフィクスチャ、9 つの文脈、置き場は `combos/rust/return/`)。ほかに、Rust の文字列の組み合わせの 4 つのループのフィクスチャの対照の直し(rivus-bench #540)が入った。`:ret` のセルは `check-grammar --no-todo` の対象になった。

- 前からある行は動かない: 手元(Darwin/arm64)で Go(`-numeric-taint` 付き)を測り、基準と同じ数(go・go:ret とも)。Dart は手元のサンドボックスで dartdev が動かず測れていない(CI の `bench-combos (dart)`、`bench-flow*` は通った)。Rust は CI で測った: 動いたのは #540 の分だけ(次)。
- #540 で動いた Rust の行: 値の流れ(`flow`)の文脈ごとの数は基準と同じ(行は動いていない)。呼び出しの `edge` が、`silent_miss` でない文脈ごとに 4 行増えた(call・closure・file・generic・iface・ref で 1374 → 1378、pkg で 862 → 866。`combo-calls` +28 のうち、基準に出る分は 7 文脈 × 4 = 28)。`silent_miss`・`extra`(5,507)は同じ。基準を測った数に書き直した。
- benchcmp: Rust の `combos/rust/return/` を読む(作業用のワークスペースは向きごとの `rust-combos-ret`。構成は引数の向きと同じ)。規則(`rules.combo.rust.yaml.tmpl`)は v0.12.0 のままで足りた(`source`・`sink`・`source_string`・`sink_string`)。
- 基準: `rust:ret` を足した(`flow`・`calls`・`extra`)。`flow_default` は足していない(向き `:ret` には文字列の行が無い)。数は CI のログの「測った数」から取った(Rust の拡張は手元でビルドできない)。

Rust の `:ret`(`-numeric-taint` 付き)の文脈ごとの `flow`(行 463 = 正解 + 対照):

| 文脈 | silent_miss | false_positive | uncertain_false_positive | match_caveat | match | control_ok |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| call・field・file・pkg・ref | 24 | 7 | 6 | 52 | 125 | 205 |
| closure | 24 | 5 | 8 | 52 | 125 | 205 |
| generic | 24 | 7 | 6 | 51 | 126 | 205 |
| elem・iface | 24 | 0 | 13 | 177 | 0 | 205 |
| **合計**(4,167 行) | 216 | 47 | 70 | 717 | 876 | 1,845 |

(引数の向きの Rust は、前から pkg だけ見逃しが多い(372)。`:ret` は pkg も他と同じ形で、見逃しは文脈ごとに 24。)

呼び出し(`:ret`): 正解の行 852 / 文脈(合計 7,668)。`silent_miss` は pkg だけ 216(他は 0)、`extra` 1,687(`extra_unprobed` 1,168)。

- Rust の `silent_miss` 24(文脈ごと): 引数の向きの 52 の見逃しと同じ構文が戻り値の向きに出ている、と見られる(行ごとの照合は未)。直しは別のタスク(G19 の材料)。
- Rust の `false_positive` 7(closure は 5): 引数の向きの 14(closure は 12)の半分で、同じ形の対照の行と見られる(照合は未)。構造的な誤検出で、直しは別のタスク。
- Rust の呼び出しの `silent_miss`: pkg だけ 216(引数の向きの pkg の 520 と同じ「別の crate `ext/` の関数を通す形」)。`extra` 1,687: 見当は v0.12.0 と同じ(標準ライブラリ呼び出しの辺を、正解がプローブのある関数だけにしか持たないため)。
- Rust のラチェットの揺れ: 同じ rivus-bench で、v0.12.0 の直し(Drop の呼び先を決まった順で選ぶ)のあとの `extra` は 5,507 のまま(この PR の CI 1 回目。再実行の数は PR の本文)。

### G16 のあとの main の組み合わせの数字(G16 の終わりの条件の確認)

G16(組み合わせの行)の終わりの条件(Go と Dart の組み合わせの行でサイレントな見逃しと構造的な誤検出が 0、文脈ごとの数字が CI と Pages に出る、今ある値の流れの数字が悪くならない、CI の時間を記録する)を、00209(#964、Dart の `sync*` の辺)のマージのあとの main の CI の実測で照合した。手元の数ではない。

#### 照合した main の run

| 何 | run | rivus の commit | rivus-bench | 結論 |
| --- | --- | --- | --- | --- |
| CI(push) | 47913987516 | `a6a74808`(#964) | v0.7.0(`63a3c462`) | success |
| pages(push) | 47913987514 | `a6a74808`(#964) | v0.7.0(`63a3c462`) | success(`build`、`deploy`) |
| pages(比べる元。#964 の前) | 47896374043 | `fd177074`(#962) | v0.7.0(`63a3c462`) | success |

- CI のジョブのログは `gh api repos/yagihash/rivus/actions/jobs/<ID>/logs` で読んだ。`bench-flow` のログには組み合わせの表は出ない(ラチェットの 1 行だけ)ので、言語 × 文脈の数は、同じ commit の pages の run が公開したもの(`coverage.json` の `combos`、`latest/combos.json`、`latest/combo-rows.tsv`、`latest/combo-calls.tsv`、`latest/summary.md`、2026-12-07 21:06 UTC に取得)から読んだ。
- #963(`13b4ba8d`、Pages の節)の CI の run 47899659308 は `startup_failure` で、pages の run 47899659023 は `queued` のまま。`history.jsonl` の `combos` の欄は `fd177074` の行までは `null` で、`a6a74808` の行(177 行目)が `combos` を持つ最初の行。

#### 値の流れ(`-numeric-taint` つき。`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint`。組み合わせの行は全部 `type: int`)

| 言語 | 文脈 | 行 | silent_miss | false_positive | uncertain_miss | uncertain_false_positive | match_caveat | match | control_ok | 暗黙: 検出 | 暗黙: 検出なし |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | call、closure、field、elem、file、pkg、ref(それぞれ) | 353 | 0 | 0 | 2 | 8 | 31 | 120 | 156 | 0 | 36 |
| go | generic | 353 | 0 | 0 | 2 | 8 | 32 | 119 | 156 | 0 | 36 |
| go | iface | 353 | 0 | 0 | 2 | 8 | 151 | 0 | 156 | 0 | 36 |
| go | **合計** | 3177 | 0 | 0 | 18 | 72 | 400 | 959 | 1404 | 0 | 324 |
| dart | 8 つの文脈それぞれ | 484 | 0 | 0 | 0 | 0 | 21 | 178 | 212 | 4 | 69 |
| dart | **合計** | 3872 | 0 | 0 | 0 | 0 | 168 | 1424 | 1696 | 32 | 552 |

#### 呼び出し(`rivusFlags` つき)

| 言語 | 文脈 | 正解の行 | edge | uncertain | silent_miss | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| go | call、closure、iface、file、pkg、generic、ref(それぞれ) | 575 | 519 | 0 | 0 | 56 | 0 | 0 | 0 | 0 | 0 |
| go | field、elem(それぞれ) | 222 | 166 | 0 | 0 | 56 | 0 | 0 | 0 | 0 | 0 |
| go | **合計** | 4469 | 3965 | 0 | 0 | 504 | 0 | 0 | 0 | 0 | 0 |
| dart | call、closure、iface、file、pkg、generic(それぞれ) | 689 | 601 | 0 | 0 | 86 | 2 | 0 | 0 | 0 | 0 |
| dart | field、elem(それぞれ) | 205 | 117 | 0 | 0 | 86 | 2 | 0 | 0 | 0 | 0 |
| dart | **合計** | 4544 | 3840 | 0 | 0 | 688 | 16 | 0 | 0 | 0 | 0 |

- 言語の合計の `extra`: Go 918、Dart 0(#964 の前の `fd177074` は 36)。`extra_unprobed`: Go 353(全部、文脈 pkg の下のパッケージの `sink` への辺)、Dart 873(`fd177074` は 867)。
- Dart の文脈ごとの `暗黙: edge` 78 → 86、`暗黙: uncertain` 10 → 2 は #964 の分(`sync*` の反復の位置の暗黙の辺)。値の流れの Dart の数と、Go の数は全部 `fd177074` と同じ。
- 上の v0.6.0 の最初の数(Go の文脈ごとの `uncertain_miss` 4、`match` 119、iface の `match_caveat` 149、`extra_unprobed` 659)とは違う。v0.6.0 → v0.7.0 と、そのあいだの rivus の変更で動いたもので、ここでは内訳を調べていない。

#### 1. サイレントな見逃しと構造的な誤検出が 0: 満たした

Go の 9 つの文脈と Dart の 8 つの文脈のすべてで、値の流れの `silent_miss`・`false_positive` が 0、呼び出しの `silent_miss`・`暗黙: edge なし`(`implicit_no_edge`)・`静的: silent_miss`(`static_silent_miss`)が 0(上の表)。

#### 2. 文脈ごとの数字が CI と Pages に出る: 満たした

- CI: `bench-flow (go)` のログに `benchcmp combos-ratchet: ok (the same as the baseline; go: 9 contexts, 3177 flow rows, 4469 calls lines)`、`bench-flow (dart)` に `... dart: 8 contexts, 3872 flow rows, 4544 calls lines`。`bench-flow (rust)` は `rust: no ground truth of the combos in this rivus-bench (not measured)` で通る。`summary.md` の節「組み合わせ(文脈ごと)」と「ラチェット(combos-baseline.json)」に出る(ログには表は出ない)。
- Pages: ページに節「組み合わせ(文脈ごと)」があり、`coverage.json` の `combos`(`languages` は `dart`、`go`、`no_truth` は `rust`)と `history.jsonl` の最後の行の `combos`(言語ごとの合計)が上の表と同じ数。pages の run の計測(`latest/summary.md`)の `combos-ratchet` も ok。

#### 3. 今ある値の流れと呼び出しの数字は悪くならなかった: 満たした

- CI の 3 つの `bench-flow` と 3 つの `bench-flow-default` はすべて success。ログは `benchcmp ratchet: ok (the same as the baseline)`(`baseline.json`、`baseline-default.json`)、`benchcmp calls-ratchet: ok (the same as the baseline; go: 264 lines)`(dart 394、rust 451)。
- G15 の終わり(`749ae486`)の基準との比べ: `baseline.json` の Go は `match` 357 → 359、`match_caveat` 75 → 81、Dart は 518 → 526、68 → 60。`baseline-default.json` の Go は `match` 163 → 164、Dart は 235 → 239。`silent_miss`・`false_positive` は Go と Dart で 0 のまま。Rust は同じ。`calls-baseline.json` は Dart の `implicit_edge` 79 → 82 で、ほかは同じ(`silent_miss`・`implicit_no_edge`・`static_silent_miss` は Go と Dart で 0。`extra` の欄は G15 のあとに入った: Go 0、Dart 17、Rust 20)。悪くなった欄は無い。

#### 4. 2 回同じ結果になる: 一部だけ(Dart の全部の欄の一致は 1 回の計測しか見ていない)

- `a6a74808` を 2 回測った: CI の `bench-flow (go)`・`bench-flow (dart)` と、pages の `build`(別の runner で、Go と Dart を 1 つのジョブで測る)。2 回とも `combos-ratchet` が「基準と同じ」なので、ラチェットの欄(値の流れの `silent_miss`・`false_positive`・`match`・`match_caveat`、呼び出しの 6 つの欄と `extra`)は 2 回で同じ。
- Go は、#964 の前の `fd177074` の pages の計測(`coverage.json`)とも、全部の欄(`uncertain_*`、`control_ok`、暗黙、`extra_unprobed` を含む)が同じ。#964 は Dart だけを変える。
- Dart のラチェットに無い欄(`uncertain_miss`、`uncertain_false_positive`、`control_ok`、暗黙の 2 つ、`暗黙: uncertain`、`extra_unprobed`)は、#964 のあとでは pages の 1 回でしか見ていない。CI は `combos.json` を成果物にしない。同じ commit の rerun はしていない。

#### 既定のフラグ(文字列)の組み合わせ

v0.7.0 の組み合わせの行は全部 `type: int` で、`bench-flow-default` の 3 つのログは `benchcmp combos: 0 flow rows, 0 calls rows`(`coverage.json` の `combos.out_of_scope` は `{"dart":0,"go":0}`)。G16 の「整数と文字列(既定のフラグ)の両方で測る」のうち、文字列の側は数える行が無く、まだ測れていない。

決まったこと(ユーザー、2026-12-08): 文字列の組み合わせの行は rivus-bench の G13-STR を待ち、出たら取り込む。G13-STR は rivus-bench のタスク 00405 の土台のあと、Go・Dart・Rust の順に、int の組み合わせと同じ作りで `type: string` の行を足す。rivus の側では行を作らない。

#### CI の時間

ジョブの開始から終了まで(`gh run view --json jobs`。秒)。組み合わせは #957(`21e9c94e`)から CI で測る。`b2231fb2` はその前の main。

| rivus の commit | CI の run | `bench-flow (go)` | `bench-flow (dart)` | `bench-flow (rust)` | `bench-flow-default` go / dart / rust | `test (0)` | run 全体 |
| --- | --- | ---: | ---: | ---: | --- | ---: | ---: |
| `b2231fb2`(#956、組み合わせの前) | 47868166382 | 239 | 132 | 262 | 167 / 149 / 121 | 290 | 378 |
| `21e9c94e`(#957) | 47872650544 | 302 | 208 | 217 | 150 / 138 / 121 | 290 | 378 |
| `19b2a66f`(#961) | 47882018840 | 383 | 264 | 180 | 177 / 149 / 143 | 397 | 425 |
| `6f698daf`(#960) | 47887706660 | 300 | 185 | 196 | 168 / 133 / 175 | 394 | 418 |
| `6a1c95fe`(#959) | 47887719414 | 380 | 268 | 227 | 127 / 115 / 159 | 406 | 435 |
| `fd177074`(#962) | 47896374080 | 397 | 247 | 268 | 172 / 155 / 131 | 411 | 429 |
| `a6a74808`(#964) | 47913987516 | 398 | 238 | 229 | 172 / 137 / 184 | 381 | 552 |

#971(`7a3cefc9`)で組み合わせを別のジョブ `bench-combos`(Go、Dart)に分けた。そのあとの main の成功した run(`gh run list -b main -w CI`、`gh run view --json jobs`。秒)。run 全体は最初のジョブ(`changes`)の始まりから `ci-ok` の終わりまで。

| rivus の commit | CI の run | `bench-flow (go)` | `bench-flow (dart)` | `bench-flow (rust)` | `bench-combos (go)` | `bench-combos (dart)` | `bench-flow-default` go / dart / rust | `test (0)` | いちばん長いジョブ | run 全体 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- | ---: | --- | ---: |
| `7a3cefc9`(#971) | 47928529556 | 210 | 164 | 180 | 198 | 120 | 131 / 108 / 123 | 276 | `test (1)` 338 | 353 |
| `5e198c3c`(#976) | 47943903060 | 233 | 170 | 227 | 186 | 148 | 171 / 145 / 153 | 354 | `test (0)` 354 | 377 |
| `0f4a3d19`(#979) | 47947604178 | 240 | 172 | 224 | 148 | 157 | 136 / 109 / 167 | 380 | `test (2)` 382 | 401 |

- `a6a74808` の `bench-flow (go)` の内訳(ログの時刻): rivus の build(モジュールの取得を含む)約 40 秒、`flow.sh` 約 5 分(うち `benchcmp combos: 3177 flow rows, 5740 calls rows in 2m29s`)、`calls.sh` 49 秒。`bench-flow (dart)` は `benchcmp combos ... in 1m5s`。
- 組み合わせの前(#957 の README の記録: main で `bench-flow (go)` 181〜231 秒、`bench-flow (dart)` 132〜172 秒、上の `b2231fb2` は 239 秒、132 秒)と比べ、`bench-flow (go)` は 300〜398 秒(1〜2.5 分増)、`bench-flow (dart)` は 185〜268 秒(1〜2 分増)。`bench-flow-default` と `bench-flow (rust)` は組み合わせの前と同じくらい。
- **6 分の目安を超えた**: `bench-flow (go)` は `19b2a66f` から 5 回のうち 4 回で 6 分を超え(383〜398 秒)、`a6a74808` は 6 分 38 秒で CI のいちばん長いジョブ。#957 の見込み(「1 分前後増え、6 分の目安は超えない」)より、CI の Go の `benchcmp combos`(2 分 29 秒)が長い。run 全体は組み合わせの前から 6 分を超えていて(`b2231fb2` で 6 分 18 秒。`test (0)` も 290 → 381〜411 秒に延びた)、`a6a74808` の 9 分 12 秒には、ジョブが runner を待った約 2 分を含む。ここでは縮めていない。
- **#971 のあと、bench のジョブは 6 分の目安の内に戻った**: `bench-flow (go)` は 210〜240 秒(組み合わせの前の 181〜239 秒と同じくらい)、`bench-flow (dart)` は 164〜172 秒、`bench-combos (go)` は 148〜198 秒、`bench-combos (dart)` は 120〜157 秒で、どれも 4 分以下。run 全体は 353〜401 秒(5 分 53 秒〜6 分 41 秒)で、3 回のうち 1 回だけ 6 分の内。run 全体を決めるのは bench ではなく `test (0)`〜`test (3)`(いちばん長いジョブは 338〜382 秒)で、組み合わせの前(`b2231fb2` の 378 秒)と同じくらいに戻った。`test` のジョブはここでは縮めていない。
- Pages の `build`(3 言語を 1 つのジョブで測る): `b2231fb2` 1025 秒、`21e9c94e` 930 秒、`fd177074` 1255 秒、`a6a74808` 995 秒。run ごとのゆれが大きく、組み合わせで延びたかはこの 4 回からは言えない。`timeout-minutes`(30 分)の中。

#### G16 の終わりに挙げた残りと、そのあとの状態(G18 の確認で、直ったものと残るものに分けた)

G16 の終わりに「次のゴールに渡す」とした 7 項目を、2 つに分ける。直った項目の文は、そのときの記録のまま(`→` のあとが直した PR)。残る項目は、今の数と、上の「注意つきの行の原因ごとの照合」の原因を `→` のあとに書いた。

**直った**

- **Go の文脈 iface の 151 行が全部 `match_caveat`**(ほかの文脈の `match` 120 と `match_caveat` 31 が、全部 `match_caveat` になる)。151 行すべての uncertainty に `dynamic_dispatch` が付く(128 行は `dynamic_dispatch` だけ、23 行はほかの種類と一緒)。呼び出しの `edge` は文脈 call と同じ 519 で、辺は正しい呼び先に出ている。フィクスチャのインターフェースは実装が 1 つ(rivus-bench の `templates/go/combos/iface.tmpl`)なので、このフィクスチャの中では呼び先がほかにありえず、uncertainty が「呼び先がほかにもありうる」ことを表していない。「誤った uncertainty」に当たるか(interface の実装を全部見られるときに `dynamic_dispatch` を出さないか)は G18(注意つき)の候補で、ここでは決めていない。Dart の iface には付かない(`match_caveat` 21 は文脈 call と同じ)。→ G18 1 H で、受け手がその関数で 1 つの型から作られる形(このテンプレートの `var ctxR ctxRunner = ctxImpl{}`)として直した(「実装が 1 つ」には依らない)。iface の `match_caveat` は文脈 call と同じ数になった(この変更だけで 25 行、#976 と合わせて 24 行。上の「H を直した」の節)。
- **Go の `extra` 918**: `forstmt--loopvar-closure`、`rangestmt--loopvar-closure`、`sendstmt--func-value` に 306 ずつ(`combo-calls.tsv`)。関数値の呼び出しが、フィクスチャの閉包を全部候補にする。G17 の候補。→ #976(`5e198c3c`、関数の中だけで使うスライス・チャネルから読む関数値の候補を絞る)で 918 → 0 になった。
- **Go の文脈 iface の `match_caveat` 151 → 24**: #977(`5cf058c5`、受け手の型が関数の中で 1 つに決まる interface の呼び出しに `dynamic_dispatch` を付けない)で、#976 と合わせて 24 行(文脈 call と同じ数)になった(上の iface の項)。
- **Dart の `暗黙: uncertain` 16**: #964 のあとに残るのは全部 `implicitcallreference`(8 つの文脈で 2 行ずつ。uncertainty は `analysis:unresolved_callee`、`graph:no_candidates`)。 → #986(G18 O、`ImplicitCallReference` を `call` の tear-off として書く)で 0。main(9710ff9a)の組み合わせの `暗黙: uncertain` は Go・Dart とも 0。
- **既定のフラグ(文字列)の組み合わせの行が 0**(上の節)。rivus-bench の G13-STR(Go・Dart・Rust の順、`type: string`)を待ち、出たら取り込む(ユーザー、2026-12-08)。→ Go は v0.9.0 で取り込んだ(上の「rivus-bench v0.9.0」の節)。 Dart は v0.10.0、Rust は v0.12.0 で入った。Go と Dart の文字列の組み合わせは、既定のフラグで測っている(`combos-baseline.json` の `flow_default`)。
- **`bench-flow (go)` が 6 分の目安を超えた**(上の「CI の時間」)。→ #971 で組み合わせを `bench-combos` に分け、bench のジョブは全部 4 分以下に戻った。run 全体(353〜401 秒)は `test` のジョブで決まる。

**残る**

- **Go の各文脈の `uncertain_miss` 2・`uncertain_false_positive` 8**(9 つの文脈で 18 と 72)。`uncertain_miss` は `deferstmt--panic` と `deferstmt--recover-indirect`(文脈ごとに 1 行ずつ)。`uncertain_false_positive` は `deferstmt--loop`、`exprstmt--builtin`、`exprstmt--receive`、`forstmt--loopvar-closure`、`rangestmt--array-pointer`、`rangestmt--loopvar-closure`、`rangestmt--slice`、`sendstmt--buffered`(文脈ごとに 1 行ずつ。uncertainty は `container_element_imprecision`、`concurrency`、`dynamic_dispatch`)。 → `uncertain_miss`(`deferstmt--panic`、`deferstmt--recover-indirect`)は #985(G18 C)で 0。`uncertain_false_positive` は #996(G18 E2)で `exprstmt--builtin` が外れ、残るのは `deferstmt--loop`、`exprstmt--receive`、`forstmt--loopvar-closure`、`rangestmt--array-pointer`、`rangestmt--loopvar-closure`、`rangestmt--slice`、`sendstmt--buffered` の 7 つ(int の行だけの文脈ごとの数。int と文字列の行を数えると 14)。原因は E4・E6・F・G の `ctrl-2` で、上の「注意つきの行の原因ごとの照合」の表の理由つきの行(E6 の `defer` のループは理由つきで残す。00248)。

#### 結論

- 満たした: サイレントな見逃しと構造的な誤検出が 0(1)、文脈ごとの数字が CI と Pages に出る(2)、今ある値の流れと呼び出しの数字が悪くならない(3)、CI の時間を記録した。
- 一部だけ: 2 回同じ結果(4)。ラチェットの欄は 2 回、Go は全部の欄が 2 回で同じ。Dart のラチェットに無い欄は 1 回。
- 残り: 文字列(既定のフラグ)の組み合わせは数える行が 0 で、まだ測れていない。rivus-bench の G13-STR を待って取り込むと決まった(ユーザー、2026-12-08)。`bench-flow (go)` が 6 分の目安を超えたのは #971 で直った。
- **G16 は完了**(ユーザー、2026-12-08: 「G16 は完了でよい。Go と Dart の全部の文脈で、値の流れと呼び出しのサイレントな見逃し・構造的な誤検出・余計な辺が 0 になった」)。

## Pages を CI の計測の結果から作る(2026-12-08)

main の pages の `build` は、G15 の後の 888 秒(15 分)から約 1,453 秒(24 分)に延びていた(`timeout-minutes: 30` に近く、マージが続くと前の run が取り消された)。原因は、`build` が CI の `bench-flow`、`bench-flow-default`、`bench-combos` と同じ計測を、1 つのジョブで 3 言語分、順番にやり直していたこと。

- CI: main への push のときだけ、3 つのジョブが言語ごとに結果を成果物として残す(`bench-flow-<lang>` は `bench-out`、`bench-combos-<lang>` は `bench-out/combos`、`bench-flow-default-<lang>` は `bench-out/default`。保存は 3 日。PR では残さないので、PR の CI の時間は変わらない)。
- `pages.yml`: `workflow_run`(workflow `CI` の `completed`)で動く。動くのは、元の run が `push`、ブランチが `main`、結論が `success` のときだけ(`build` の `if`)。`actions: read` を `build` にだけ足し(ほかは `contents: read` のまま)、元の run の `head_sha` をチェックアウトして、その run の成果物を取る。成果物は `scripts/ci/pages-merge.sh` が、言語ごとのファイルを 1 つの `bench-out`(`rows.tsv`、`calls.*`、`combos.json`、`combo-*.tsv`、`default/`)に直し、`scripts/ci/pages-build.sh` に渡す。成果物の中は TSV・JSON・Markdown としてだけ読み、実行しない。`pages-merge.sh` は、成果物が欠けているとき、空のファイルがあるとき、ファイルの測った commit(`summary.md` の `- rivus:` と `- rivus-bench:`)が揃わないときに失敗する。
- CI の run が失敗・取り消しのときは `build` が動かない(公開は前のまま)。push でも計測のジョブが飛ばされた run(計測に関係の無い変更)は成果物が 0 個なので、`build` は「公開しない」と言って終わり、`deploy` は動かない。
- 計測のステップ(Rust の toolchain と extractor、Dart の SDK)は pages から外した。規模の見張りと履歴の追記、`gate_failed` の仕組みはそのまま。
- 同じ commit の `coverage.json` の確かめ(Go だけ。この環境では Dart と Rust は動かせない): 1 つのジョブで測った形(`bench-flow.sh` と `bench-flow-default.sh`)と、CI の 3 つのジョブの形(`bench-flow.sh` の `BENCH_COMBOS=without`、`bench-combos-measure.sh`、`bench-flow-default.sh`)を `pages-merge.sh` で 1 つにした形から `pages-build.sh` で作った `coverage.json` と `history.jsonl` は、バイト単位で同じ。`rows.tsv`、`calls.*`、`combo-*.tsv`、`default/rows.tsv` も同じで、`combos.json` は JSON として同じ。`summary.md` は、ラチェットの出力の置き場所だけが違う(測った数は同じ)。
- `build` の時間: 前 1,453 秒。変更の後の時間は下の「終わりの条件の確かめ」に書いた(21 秒)。

### 規模の見張りを CI で測る(2026-12-08、#989 のあと)

#989 のあとの最初の main(61d77581)の pages の `build` は、規模の見張り(`scale-watch.sh`)が Rust の抽出器を要るために 12 秒で落ち、Pages が公開されなかった(`the config has Rust shapes and there is no Rust extractor`)。#989 が Pages から Rust の toolchain と抽出器の準備を外したが、規模の見張りは Pages の中で rivus を走らせていた。

- 選んだ形: (a)。規模の見張りも CI で言語ごとに測り、成果物にして Pages が読む。(b)(Pages で抽出器のキャッシュを復元する)は取らなかった。抽出器のキャッシュは `main` の push の CI だけが保存するが、規模の見張りは Rust の `cargo`(固定した nightly)も要るので、Pages に nightly の取得と、キャッシュが外れたときの抽出器の build を戻すことになる。#989 の「Pages は計測しない」に反し、`build` の 3 分の目安を cache の当たり外れに預ける。(a) はその準備が元々ある `bench-flow` のジョブに足すだけで済む。この環境では GitHub Actions の時間を測れないので、時間の比較は理由にしていない(上の理由は構成から)。
- CI: `bench-flow` の各言語のジョブに、main への push のときだけ `scripts/ci/bench-scale.sh <lang> scale-out` を足した(go は `shapes.json`、dart は `shapes-dart.json`、rust は `shapes-rust.json`)。結果は成果物 `bench-scale-<lang>`(`scale.json`、`scale.md`)。PR の CI は変わらない。ゲートが失敗しても、`scale.json` に `"ok": false` と形が書かれていればそのステップは成功にする(CI が success でないと Pages が動かず、ページに「ゲート: 失敗」が出ないため)。測れなかったときは落とす。判定(`scalecmp` のゲート)と `gate_failed` の仕組みは変えていない。
- Pages: `pages-merge.sh` が 3 言語の `scale.json` を 1 つ(形は全部つなぐ、`ok` は全部が true のとき、`elapsed_seconds` は足し合わせ)にして `scale/` に出し、`pages-build.sh` はそれを読む(規模の見張りを走らせない)。`bench-scale-<lang>` が欠けていると `pages.yml` の確認で失敗する。`pages.yml` から `SCALE_WATCH_FORCE` を外した。
- 履歴の抜け: 公開が止まっている間の main のコミット(61d77581 と、この直しまで)は `history.jsonl` に行が付かない。この直しのあとの最初の commit の `history-check.sh` が「前のコミットの行が無い」と警告するが、警告だけで build は止まらない。抜けた行は、あとから補わない(その commit の計測は CI の成果物の保存期間(3 日)で消えるため、古い commit の run は再計測が要る)。
- 終わりの条件の確かめ(2026-12-08、00243。#995 のマージのあとの main の 4346a0d0 の pages の run 48010759234 と、同じ commit の CI の run 48009815350 を使った。数は、公開されたサイト(`https://yagihash.github.io/rivus/`)を取って読んだもの):
  - `build` の時間: **21 秒**(07:27:19〜07:27:40。目安 3 分以内、前 1,453 秒)。`deploy` は 7 秒で成功、`gate` は skipped。ほかの後の run も 12〜19 秒(f3467bf2 の run 47996265034 は 12 秒、1b4d03ed の run 47997312163 は 19 秒、3a001449 の run 48007025154 は 12 秒)。規模の見張りは pages では走らず、CI の 3 つの `bench-flow` のジョブの中(go 17 秒、dart 40 秒、rust 41 秒の合計 98 秒)で測られている。
  - Pages の数字と CI の数字(同じ commit):
    - CI の成果物(`bench-flow-*`、`bench-flow-default-*`、`bench-combos-*`、`bench-scale-*` の 12 個)を取って `pages-merge.sh` で 1 つにし、`pages-build.sh` に渡して作った `coverage.json` は、公開された `coverage.json` と**バイト単位で同じ**(`history.jsonl` の最後の行の md5 も同じ、198 行)。`latest/` の `rows.tsv`、`summary.md`、`calls.tsv`、`calls.json`、`calls-summary.md`、`combos.json`、`combo-rows.tsv`、`combo-calls.tsv`、`default/rows.tsv`、`default/combos.json`、`default/combo-rows.tsv` の 11 個も、公開されたものと同じ(`cmp`)。`default/summary.md` と `scale/` はサイトに公開されない(`scale` は `coverage.json` の中)。
    - CI のジョブのログ(`gh api repos/yagihash/rivus/actions/jobs/<id>/logs`)の数との照合: 値の流れの行数(`rows classified`)は go 844、dart 1,137、rust 1,259 で、`coverage.json` の `langs.<lang>.total` の合計と同じ。呼び出しの行数(`call rows classified`)は go 264、dart 394、rust 451 で、`calls.langs.<lang>.lines` と同じ。go の呼び出しの表の行(正解の行 264、edge 172、uncertain 3、silent_miss 0、extra 0、extra_unprobed 0、暗黙: edge 89、暗黙: uncertain 0、暗黙: edge なし 0)は `calls.langs.go` の欄と同じ。既定のフラグの行数(`rows classified (default flags)`)は go 370、dart 460、rust 525 で、`latest/default/rows.tsv` の言語ごとの行数と同じ。組み合わせの行数(`combo rows classified`)は go 5,751、dart 6,736、rust 4,419 で、`combos.flow.<lang>.rows` と同じ。規模の見張りは、測った形が go 10 + dart 6 + rust 6 = 22、走らせた回数が 30 + 18 + 18 = 66、時間が 17 + 40 + 41 = 98 秒で、`scale.shapes` の数(22)、その `runs` の数(66)、`scale.elapsed_seconds`(98)、`scale.ok`(true、各ジョブのログは `## scale: ok`)と同じ。
    - 照合は、ログに出ている数(行数と go の呼び出しの表)と、成果物から作り直した `coverage.json` が公開のものとバイト単位で同じことの 2 つで足りるとした。dart と rust の呼び出しの表と、クラスごとの数のログとの 1 つずつの照合は、していない(成果物からの作り直しが同じであることで代えた)。
  - 前の形(自分で計測)と後の形の `coverage.json` が同じこと: **この回は確かめられなかった**。前の形は 3 言語を `bench-flow.sh` などで測り直すもので、この環境には Dart と Rust の抽出器が無い。Go だけの確かめは上の節(#989)に書いたとおりで、それが今も当てはまる。代わりに、上の後の形の確かめ(CI の成果物から作り直した `coverage.json` が公開のものと同じ)を取った。前の形で Pages が測った最後の公開(afdd2318 の run 47978038583)と 4346a0d0 の `bench-flow` の数は、commit が違うので突き合わせられない。
  - CI が失敗・取り消しの run で Pages が動かない(前の公開が残る)こと: **main の push の CI が失敗・取り消しだった run は、この形になってからまだ無い**(`gh run list --workflow ci.yml --branch main --status failure` の最後は 12-07 17:20 の 5777910d で、#989 の前)。そのため実際の run では見られなかった。見られたのは次の 2 つ。(1) `build` の `if`(元の run が push、ブランチが main、結論が success)が `pages.yml` にある。(2) 公開しない run: 1b4d03ed の run 47996547046 は、`build` が成功(6 秒)して `deploy` が skipped(`publish=false`)。#989 の直後に fed038a1(run 47991505748)、61d77581(run 47980954940)、f3467bf2(run 47995706863)の `build` は落ち(61d77581 は上の節のとおり規模の見張りが Rust の抽出器を要したため。ほかの 2 つの原因はここでは調べていない)、`deploy` は skipped で、公開は前のままだった(次の成功の run 47996265034 まで)。CI が失敗した run の確かめは、次に main の CI が失敗したときに、その run の pages の run が `build` skipped で終わることを見る(この README では閉じない)。
- 手元の確認: `scripts/ci/pages-merge_test.sh`、`scripts/ci/pages-build_test.sh`(規模の見張りの成果物から読む形に直した)。`bench-scale.sh` を実際に 3 言語で走らせるのは CI(この環境に Dart と Rust の抽出器は無い)。

### Pages の workflow_run の形の残り(2026-12-08、#989 の follow-up)

1. 公開の判断(ユーザーの決め、2026-12-08): 公開の条件は `conclusion == 'success'` のまま。計測の 3 ジョブ(と規模の見張り)だけで判断する形にはしない。計測と関係の無いジョブの失敗でその commit の行が `history.jsonl` から抜けるのは許す。理由(ユーザー): 計測と関係の無いジョブで main が落ちるのはまれで、そのコミットの行が抜けても推移に点が 1 つ欠けるだけ。赤い main の数字を公開すると、ページからは赤かったことが分からない。#989 の守り(CI が緑のコミットの数字だけを公開する)は、分かりやすいまま保つ。
2. `pages-paths.sh` は入力を最後まで読む(最初に当たった行で `exit 0` しない)。約 64KB を超える一覧で `git diff` が SIGPIPE で終わり、`pipefail` のもとで「公開しない」に倒れるのを防ぐ。あわせて `pages.yml` に `defaults.run.shell: bash`(`bash --noprofile --norc -eo pipefail`)を足し、この説明が実際に当たるようにした(それまでの `run` は `bash -e` で `pipefail` が無かった)。`pages-paths_test.sh` に 10 万バイト超の一覧(先頭・末尾で当たる、当たらない)を足した。
3. `extractor/*/README.md` は正規表現(`^extractor/[^/]+/README\.md$`)にして、深い階層の README は外さない(`ci.yml` の `code` の `!extractor/*/README.md` と同じ)。テストを足した。
4. 順番: workflow_run は CI の終わった順に動くので、`concurrency` だけでは古い commit が後に公開されうる(待ちが 1 つに詰められる点も同じ)。`build` の確認のステップで公開中の `history.jsonl` を取り、最後の行の commit が、この run の commit より先(`compare` の `status` が `ahead`)なら公開しない。`concurrency` で 1 つずつ動くので、その時点の `history.jsonl` が最新。公開を飛ばされた古い commit の行は補わない(1 の「公開しない」と同じく、その commit の成果物は 3 日で消える)。待ちの run が新しい run に置き換えられて落ちるのは前からで、変えていない。
