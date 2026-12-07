# scalecmp

rivus を、形(`internal/testutil/goscalegen` の shape)ごとに大きさ N、2N、4N の入力で走らせ、出力の `stats` から「入力だけで決まる仕事の量」を集め、大きさを倍にしたときの比を出して、上限を超えたら失敗にするコマンド。CI と Pages への接続は `scripts/ci/scale-watch.sh`(main への push の `pages` ジョブ。下の「CI と Pages」)。

```sh
make scale-watch                       # ./rivus を作って全部の形を測る
make scale-watch SCALE_JSON=out.json   # JSON(1 回の測定 = 履歴の 1 行)も書く
make scale-watch SCALE_ONLY=scc,dyn    # 一部の形だけ
go run ./scripts/scalecmp -rivus ./rivus -config scripts/scalecmp/shapes.json -json out.json
```

Markdown の表は標準出力、JSON は `-json` のファイル。終了コード: 0 = ゲートを全部通った、1 = ゲートに失敗(どの形、どの指標、どの段で、比がいくつかを出す)、2 = 測れなかった(形が 0、`-only` が知らない形、goscalegen / rivus の失敗、`stats` に指標がない)。測れなかったときは成功にしない。時計の上限(`func_timeouts` / `run_timeouts` / `timed_out`、まとめた `load_dependent`。`load_dependent` が無い古い rivus は数で判定)が効いた測定も「測れなかった」(終了コード 2)で、その形・大きさの仕事の量は決定的でないので、`history.jsonl` にも書かない。

## 何を測るか

- 仕事の量(`work`): `stats` の `functions` `passes` `reanalyses` `adds_total` `summary_elems` `summary_steps` `levels` `largest_scc`。`-workers 1` に固定して走らせる。同じ入力で 2 回走らせて、全部の形と大きさで同じ数になることを確かめてある(`duration_ms` と時間、メモリは別)。
- 時間とピークのメモリ(`duration_ms`、外から測った `wall_ms`、`summary.memory_peak_bytes`)は記録するだけで、ゲートには使わない。
- ゲート: 形ごとの `gate` の指標(`reanalyses` `adds_total` `summary_elems` `summary_steps`)について、N→2N と 2N→4N の比(後 / 前)が、その形のその指標の上限(`limits`。なければ `max_ratio`)を**超えたら**失敗(ちょうどは通る)。仕事の量の値そのものはゲートにしない。0 / 0 は比がない(通る)。前が 0 で後が 0 でないときは無限大で失敗。

## 設定(`shapes.json`)

`defaults` を各形が上書きする。`name`、`gen`(入力を作るもの。`goscalegen`(既定)または `rivus-bench`)、`lang`(`go`(既定)、`dart` または `rust`。`goscalegen` は Go だけ)、`gen_shapes`(goscalegen の `-shapes`、gen-scale の `-shape`)、`param`(大きくするフラグ。gen-scale では `n`)、`base`(N)、`steps`(大きさの数、2 から 6)、`fixed`(ほかのフラグ。ballast を小さく固定して、比が薄まらないようにする)、`record`、`gate`、`max_ratio`(`limits` にない指標の上限)、`limits`(指標ごとの、その形の上限。`gate` にある指標だけ)。

今の形: `scc` `widen` `typeschain` `dyn` `giant` `selfcopy` `middleware` `callchain` `closures` `deepstruct`(大きな SCC、長い呼び出しの鎖、1 つのヘルパーに多くのクロージャ、多くの実装を持つインターフェース、深く入れ子の構造体の 5 つの形を全部含む)。わざと 2 乗の形 `quadratic`(ゲートが動くことの確認用)は、ふだんの設定に入れない(`scripts/ci/scale-watch_test.sh` が別の設定で、ゲートが失敗することを固定している)。`chain` は入れていない: 鎖が長いと pass の上限(12)に届いて rivus が終了コード 4(不完全)で返り、仕事の量が入力の関数にならない。`gate` の 4 つの指標の上限は、下の「形ごとの上限」の表のとおり。

## 形ごとの上限

`summary_elems`(要約の要素の数)と `summary_steps`(要約の経路の段の数)は、要約の大きさの数で、メモリの決定的な代わりの指標。どちらも入力だけで決まる数で(`-workers 1`、全部の形と大きさで、2 回の測定で同じ値になることを確かめてある)、`reanalyses` `adds_total` と並べてゲートにしている。

### 上限の決め方

一律の 2.5 は、線形の形(今の比が 2.0 付近)には緩すぎる: 2 乗になっても比がちょうど 2.5 を超えるまで気づかない。そこで、形ごと・指標ごとに、**今の比の大きい方(N→2N と 2N→4N)に 0.3 を足して、0.1 の刻みで切り上げた値**を上限にする(`shapes.json` の `limits`)。比が下がる向きは止めない。今の数字を通すために緩めることはしない: 比が上限を超えて直すときは、まず rivus の側を見る。上限を上げるのは、形が本当にそう伸びる(下の `callchain` の `summary_steps` のように)と確かめたときだけ。

測った比(`make scale-watch` の表。rivus `main` の 2026-12-06 時点)と上限:

| 形 | reanalyses(N→2N / 2N→4N / 上限) | adds_total(N→2N / 2N→4N / 上限) | summary_elems(N→2N / 2N→4N / 上限) | summary_steps(N→2N / 2N→4N / 上限) |
|---|---|---|---|---|
| `scc` | 2.04 / 2.00 / **2.4** | 2.09 / 2.05 / **2.4** | 2.37 / 2.30 / **2.7** | 2.44 / 2.35 / **2.8** |
| `widen` | 1.71 / 1.83 / **2.2** | 1.95 / 2.00 / **2.3** | 1.73 / 1.84 / **2.2** | 1.86 / 1.92 / **2.3** |
| `typeschain` | 1.33 / 1.49 / **1.8** | 1.00 / 1.00 / **1.3** | 1.00 / 1.00 / **1.3** | 1.00 / 1.00 / **1.3** |
| `dyn` | 1.79 / 1.88 / **2.2** | 1.68 / 1.81 / **2.2** | 1.77 / 1.87 / **2.2** | 1.76 / 1.86 / **2.2** |
| `giant` | 1.00 / 1.00 / **1.3** | 1.93 / 2.01 / **2.4** | 1.00 / 1.00 / **1.3** | 0.96 / 1.03 / **1.4** |
| `selfcopy` | 1.73 / 1.85 / **2.2** | 1.52 / 1.68 / **2.0** | 1.49 / 1.66 / **2.0** | 1.43 / 1.60 / **1.9** |
| `middleware` | 1.55 / 1.71 / **2.1** | 1.35 / 1.51 / **1.9** | 1.11 / 1.20 / **1.6** | 1.12 / 1.21 / **1.6** |
| `callchain` | 1.77 / 1.87 / **2.2** | 1.86 / 1.93 / **2.3** | 1.94 / 1.97 / **2.3** | 3.95 / 3.98 / **4.3** |
| `closures` | 1.76 / 1.87 / **2.2** | 1.53 / 1.69 / **2.0** | 1.64 / 1.78 / **2.1** | 1.76 / 1.86 / **2.2** |
| `deepstruct` | 1.00 / 1.00 / **1.3** | 1.00 / 1.00 / **1.3** | 1.00 / 1.00 / **1.3** | 1.00 / 1.00 / **1.3** |

- 比が 1.00 の形(`typeschain` `deepstruct`、`giant` の一部)は、入力を大きくしても仕事の量が変わらない形(下の上限の頭打ち)。上限 1.3 は、頭打ちが外れて伸び始めたら落ちる。
- `callchain` の `summary_steps` は、鎖の長さの 2 乗で伸びる(比 約 4.0)。要約が鎖の先の全部の段を持つため。ほかの指標は線形なので、この指標だけ 4.3 にした。さらに悪くなる(3 乗など)のは止められるが、今の 2 乗は止めない。ここを直すのは性能の作業で、この見張りの外。
- `scc` は `summary_elems` `summary_steps` が 2.3〜2.4 で、線形より少し高い(リングの要約が N とともに大きくなる)。上限 2.7 / 2.8 は、その今の値に 0.3 を足したもの。

## rivus の上限と、3 段がまたぐか

数を頭打ちにするもの(入力の大きさで値が変わらなくなる)の一覧。`grep -rn` で `internal/` の `max*` / `*Limit` / `Budget` などを探して、解析の結果の数に効くものを挙げた(報告の見た目だけを切るもの、たとえば `maxReasons` `maxCutNotes` `maxOtherSources` `maxProv*` `maxSnippetLines` は入れていない)。

| 上限 | 値 | 場所 |
|---|--:|---|
| 出力の widening(1 つの出力の要素) | 24 | `internal/taint/summary.go` `maxOutElems` |
| セルの要素(これを超えるとシンボリックな要素を合わせる) | 96 | `internal/taint/state.go` `maxCellElems` |
| 1 つの行を具体化する関数(クロージャ)の数 | 4 | `internal/taint/callrows.go` `maxCallbacks` |
| 1 つの flow のガード | 4 | `internal/taint/guards.go` `maxGuards` |
| シンボリックな要素の sanitizer の操作 | 4 | `internal/taint/elem.go` `maxOps` |
| 実装のメソッド | 8 | `internal/taint/bodyreplaced.go` `maxImplMethods` |
| 配列の固定の添字 | 8 | `internal/frontend/goir/elem.go` `maxFixedElem` |
| 1 つのセルへの書き込みの命令 / 順序を見るブロック | 64 / 4096 | `internal/taint/cellorder.go` |
| 経路の追跡の段(finding の経路の表示) | 200 | `internal/taint/result.go` `maxPathSteps` |
| アクセスパスの長さ(`K`)/ 依存の深さ(`DepK`) | 3 / 2 | `internal/taint/engine_types.go` `DefaultOptions` |
| 大きな SCC の粗い解析 | 5500 関数 | `internal/taint/engine_types.go` `DefaultSCCCoarsen` |
| pass の数(超えると終了コード 4) | 12 | `DefaultOptions().MaxPasses` |
| 1 つの関数の解析の仕事(adds) | 400000 | `DefaultOptions().Budget` |
| 粗くする package の数 | 10 | `internal/taint/coarse.go` `MaxCoarsenedPackages` |
| 呼び出し元をたどる深さ / 形 | 3 / 256 | `internal/sites/callback.go` |
| 値の呼び出しをたどる深さ / 回 / セル | 3 / 2 / 16384 | `internal/valuecalls` |
| `match: implementations` の実装 | 300 | `internal/model/expand.go` `DefaultMaxImplementations` |

形ごとに、N・2N・4N の 3 段がこれらをまたぐか(`stats` の `out_widened_outputs` `budget_exhausted` `scc_coarsened` `largest_scc` `passes` `adds_max_single_run` と、形の大きさから確かめた):

| 形 | 3 段 | どうしたか、理由 |
|---|---|---|
| `scc` | 全部下 | `largest_scc` 200〜800 は 5500 より下、`passes` 2〜3 は 12 より下、要約の要素 37〜49 は 96 より下。またがない。 |
| `widen` | 全部上 | 幅 16 でもう widening が起きていて(`out_widened_outputs` 31 → 62 → 124)、24 の頭打ちを 3 段とも超える。そろっているので、そのまま。頭打ちのせいで `summary_elems` の伸びが小さく見える(1.7〜1.8)が、3 段で同じ。 |
| `typeschain` | 全部上 | 鎖の段(16〜64)は `K`=3、`DepK`=2 より上で、3 段とも頭打ち。仕事の量が変わらない(1.00)。上限 1.3 で、頭打ちが外れたら落ちる。 |
| `dyn` | またぐが、効かない | 実装 200 / 400 / 800 は `DefaultMaxImplementations` 300 をまたぐが、goscalegen の規則は `match: implementations` を使わない(上限は規則の展開にだけ効く)ので、仕事の量に段がない(比 1.7〜1.9 で滑らか)。そろえない。 |
| `giant` | 全部下 | `adds_max_single_run` は 6384 / 12536 / 25474 で、`Budget` 400000 より下(`budget_exhausted` は 0)。要約の要素は 6。 |
| `selfcopy` | 全部下 | 関数ごとに 1 つのセルで、1 つのセルへの書き込みは 64 より下。またがない。 |
| `middleware` | 全部上 | `out_widened_outputs` は 3 段とも 21 で、24 の widening が全部の段で効いている。要素は 220 で変わらない。全部上にそろっていて、`summary_elems` の比は 1.1〜1.2(頭打ちで伸びが隠れている)。そのぶん上限を低く(1.6)してある。 |
| `callchain` | またぐが、効かない | 鎖 100 / 200 / 400 は `maxPathSteps` 200 をまたぐが、この上限は finding の経路の表示にだけ効き、ゲートの 4 つの指標(要約の数)は変わらない(比 1.77〜3.98 で段がない)。そろえない。 |
| `closures` | 全部上 | 1 つのヘルパーに 50 / 100 / 200 のクロージャで、`maxCallbacks` 4 を 3 段とも超える。そろっている。 |
| `deepstruct` | 全部上 | 深さ 20 / 40 / 80 は `K`=3、`DepK`=2 より上で、3 段とも頭打ち(比 1.00)。上限 1.3 で、頭打ちが外れたら落ちる。 |

またぐ形(`dyn` `callchain`)は、上の「効かない」の理由で、段をそろえずに今の `base` のままにした。この確かめは `stats` と形の大きさでしたもの。上限や形のコードを変えたら、この表を見直す。

## Rust の形(rivus-bench の `gen-scale`)

`shapes-rust.json`(`-config scripts/scalecmp/shapes-rust.json`)は、Dart と同じく rivus-bench の `harness gen-scale -lang rust -shape <shape> -n <N>` で入力を作る(形は `chain` `scc` `callsites` `nest` `dispatch` `closure`。Rust の `nest` は n が 2500 まで)。main への push の `pages` ジョブ(`scripts/ci/scale-watch.sh`)が、`shapes.json` `shapes-dart.json` と一緒にこれも測る(既定の `SCALE_CONFIG`)。Rust の抽出器は `RIVUS_RUST_EXTRACTOR`(ジョブが作ったもの)、`cargo` は PATH、`RIVUS_UNSAFE_HOST_EXEC=1` はジョブの環境にある。抽出器がなければ測る前に失敗する。Rust の形が 0 個、`index` の時間がある run が 0 なら失敗する。つないだ確かめは `scripts/ci/scale-watch-rust-check.sh`(手で。Rust の抽出器が要る)。

- 入力の整え方(`prepareRust`): gen-scale の出力は、そのまま 1 つの crate(`Cargo.toml` `main.rs` `bench.rs` `run.rs` `u*.rs`、crate 名 `scalebench`)。足すのは `rules.yaml`(crate 名は `Cargo.toml` から読む。source / sink は `<crate>::bench::source` `source_string`、`sink` `sink_string`、値は引数 1)と、`cargo generate-lockfile --offline` で作る `Cargo.lock`(git に入っておらず、rivus が読んでいる間に最初の cargo が作ると失敗するため。`scripts/bench/rust-lockfiles.sh` と同じ理由。依存がないので取得は要らない)。
- rivus の引数: `analyze -workers 1 -no-deps -lang rust -detail summary`。`-numeric-taint` は付けない(測った数は付けない場合のもの)。
- 環境: Rust の抽出器 `rivus-rust`(`RIVUS_RUST_EXTRACTOR` か PATH)、固定された nightly(`extractor/rust/rust-toolchain.toml`)の `cargo` が PATH に要る。scalecmp は環境をそのまま子に渡す。手元の例: `RIVUS_UNSAFE_HOST_EXEC=1`(抽出器のサンドボックスを使わない。gen-scale の入力は信頼できるコード)、`RIVUS_RUST_DIRECT=1`(rustup の `+toolchain` を使わず PATH の nightly を使う)、macOS では `DEVELOPER_DIR` と `SDKROOT` を Command Line Tools に。rivus は `make build` のものでなくても動く(抽出器のハッシュを確かめられない旨の警告が出る)。
- 大きさ: 1 つの入力が数秒以内、4N で pass の上限(12)に届かない大きさにした。`scc` の pass は N とともに増える(N=16 で 3、32 で 5、64 で 9)ので基準は 16。`nest` は基準 25(25 / 50 / 100)。50 / 100 / 200 だと最大のメモリが約 1.7 GiB になる(下の「わかったこと」)。ほかは Dart と同じ基準(100 または 50)。
- 同じ入力で 2 回走らせて、全部の形と大きさ(6 形 × 3 サイズ)で仕事の量(`functions` `passes` `reanalyses` `adds_total` `summary_elems` `summary_steps` `levels` `largest_scc`)が一致することを確かめた(2026-12-07、手元)。

測った比と上限(rivus `main` 0c4b3da1 の 2026-12-07 時点、手元。上限は「上限の決め方」のとおり。N→2N / 2N→4N):

| 形(N) | reanalyses | adds_total | summary_elems | summary_steps |
|---|---|---|---|---|
| `rust-chain`(100) | 1.89 / 1.94 / **2.3** | 1.45 / 1.62 / **2.0** | 1.00 / 1.00 / **1.3** | 1.00 / 1.00 / **1.3** |
| `rust-scc`(16) | (ゲートにしない) | (ゲートにしない) | 1.70 / 1.82 / **2.2** | 1.25 / 1.40 / **1.7** |
| `rust-callsites`(100) | 1.88 / 1.94 / **2.3** | 1.63 / 1.77 / **2.1** | 1.00 / 1.00 / **1.3** | 1.00 / 1.00 / **1.3** |
| `rust-nest`(25) | 1.00 / 1.00 / **1.3** | (ゲートにしない) | 1.76 / 1.86 / **2.2** | 3.40 / 3.75 / **4.1** |
| `rust-dispatch`(50) | 1.89 / 1.94 / **2.3** | 1.84 / 1.91 / **2.3** | 1.93 / 1.97 / **2.3** | 1.89 / 1.94 / **2.3** |
| `rust-closure`(100) | 1.94 / 1.97 / **2.3** | 1.86 / 1.92 / **2.3** | 1.96 / 1.98 / **2.3** | 1.93 / 1.96 / **2.3** |

### わかったこと(解析の側。ここでは直さない)

- `rust-scc`: `reanalyses` は比が 3.5〜3.8、`adds_total` は 3.5〜3.8(N の 2 乗)。Dart の `dart-scc` と同じ(pass が N とともに増え、`reanalyses` は 周 × pass)。上限を 4.x にして通さず、この 2 つの指標はゲートに入れていない(記録はする)。`summary_elems` と `summary_steps` は線形以下でゲートしている。follow-up: `dart-scc` と同じ調べ。
- `rust-nest`: `adds_total` は比が 3.0〜3.8(N の 2 乗以上)で、ゲートに入れていない(記録はする)。`summary_steps` は 3.4〜3.8(N の 2 乗に近い。`dart-nest` と同じで、上限 4.1)。メモリも速く伸びる(N=25 で 21 MiB、50 で 55、100 で 278、200 で 1.7 GiB)。`reanalyses` は 29 のまま(入れ子は 1 つの関数の中で深くなる)。follow-up: `nest` の `adds_total` とメモリの伸び。
- `rust-chain` と `rust-callsites` の `summary_elems` `summary_steps` は N によらず一定(比 1.00)で、Go の `callchain` や `dart-chain`(`summary_steps` は 2 乗)と違う。理由は調べていない。上限 1.3 は、これが伸び始めたら落ちる。
- 外から測った時間(`wall_ms`)は、`dispatch` と `closure` で仕事の量より速く伸びる(`dispatch` N=200: `duration_ms` 65、外から 1.7 秒。`closure` N=400: 47 と 1.9 秒)。解析の前の Rust の抽出器の時間(`rivus index` の時間とほぼ同じ)。ゲートにしない。

### index と graph の引きの時間(記録だけ)

Dart と同じ作りで、Rust の形でも解析のあとで `rivus index -no-deps -lang rust`、`rivus graph callers`(sink `scalebench::bench::sink_string` の呼び手)、`rivus graph path`(`scalebench::run::run_string` から同じ sink まで)の時間を測り、`index_ms` `graph_callers_ms` `graph_path_ms` に書く。ゲートにしない。Rust でも graph は引ける。測った例(2026-12-07、手元): `index` は 0.2〜0.8 秒、`dispatch` N=200 と `closure` N=400 で 1.8〜1.9 秒。graph の引きは 5〜21 ミリ秒。

## Dart の形(rivus-bench の `gen-scale`)

`shapes-dart.json`(`-config scripts/scalecmp/shapes-dart.json`)は、rivus-bench(`scripts/bench/rivus-bench.version` の版。`scripts/bench/fetch.sh` で取る。`-bench <checkout>` で指定もできる)の `harness gen-scale -lang dart -shape <shape> -n <N>` で入力を作る。`gen` と `lang` は設定の `defaults` にある。Go の形(`shapes.json`)の設定の読み方と出力は変えていない(`scc` と `callchain` を前後で測って、比が上の表と同じことを確かめた)。

- 入力の整え方: gen-scale の出力(`bench.dart` `run.dart` `u*.dart`)を `lib/` に移し、`pubspec.yaml`(パッケージ名 `scalegen`)、`.dart_tool/package_config.json`(`dart pub get` は走らせない。依存がないので Dart の SDK は要らない。rivus の Dart の抽出器 `rivus-dart` は要る)、`rules.yaml` を書く。`lib/` の外のファイルの関数は絶対パスの名前になり、規則で指せないため。source / sink は `package:scalegen/bench.dart` の `source` `sourceString`、`sink` `sinkString`(値は引数 1)。
- rivus の引数: `analyze -workers 1 -no-deps -lang dart -detail summary`。`-numeric-taint` は付けない(つけると int の経路で仕事が増え、`scc` が pass の上限に早く届く。測った数は付けない場合のもの)。
- 大きさ: 4N で pass の上限(12)に届いて終了コード 4 になる形・大きさは入れない。`scc` は pass が N に比例して増える(N=16 で 3、32 で 5、64 で 9、100 で 12 に届く)ので、基準は 16(16 / 32 / 64)。ほかは 1 つの入力が数秒以内の大きさにした(`nest` と `dispatch` は 400 で、仕事の量は 0.3 秒以下なのに外から測った時間が 18〜45 秒になる: 抽出器の時間が伸びる。下の「わかったこと」)。
- 同じ入力で 2 回走らせて、全部の形と大きさで仕事の量が同じことを確かめた。

測った比と上限(rivus `main` の 2026-12-07 時点。上限は「上限の決め方」のとおり。N→2N / 2N→4N):

| 形(N) | reanalyses | adds_total | summary_elems | summary_steps |
|---|---|---|---|---|
| `dart-chain`(100) | 1.95 / 1.98 / **2.3** | 1.95 / 1.97 / **2.3** | 1.99 / 1.99 / **2.3** | 3.83 / 3.91 / **4.3** |
| `dart-scc`(16) | (ゲートにしない) | (ゲートにしない) | 1.94 / 1.97 / **2.3** | 1.91 / 1.95 / **2.3** |
| `dart-callsites`(100) | 1.95 / 1.97 / **2.3** | 1.99 / 2.00 / **2.3** | 1.98 / 1.99 / **2.3** | 2.00 / 2.00 / **2.3** |
| `dart-nest`(50) | 1.82 / 1.90 / **2.3** | (ゲートにしない) | 1.96 / 1.99 / **2.3** | 3.72 / 3.85 / **4.2** |
| `dart-dispatch`(50) | 1.96 / 1.98 / **2.3** | 1.99 / 2.00 / **2.3** | 2.00 / 2.00 / **2.3** | 2.00 / 2.00 / **2.3** |
| `dart-closure`(100) | 1.96 / 1.98 / **2.3** | 1.98 / 1.99 / **2.3** | 1.99 / 2.00 / **2.3** | 1.99 / 2.00 / **2.3** |

### わかったこと(解析の側。ここでは直さない)

- `dart-scc`: `reanalyses` は比が 3.6〜3.8、`adds_total` は 3.8〜3.9(N の 2 乗)。リングの 1 周ごとに pass が 1 つ要る(pass が N に比例し、`reanalyses` は 周 × pass)ためで、Go の `scc`(比 2.0)とは違う。上限を 4.x にして通すことはせず、この 2 つの指標は `dart-scc` のゲートに入れていない(記録はする)。`summary_elems` と `summary_steps` は線形でゲートしている。follow-up: リングの SCC が N / 7 pass 要る理由を調べる。
- `dart-nest`: `adds_total` は比が 2.9〜3.3 で、大きくなるほど上がる(2 乗より少し緩い)。同じ理由でゲートに入れていない(記録はする)。follow-up: `nest` の `adds_total` の伸び。
- `dart-chain` と `dart-nest` の `summary_steps` は、鎖の長さの 2 乗(比 約 3.9)。Go の `callchain` と同じ理由(要約が先の全部の段を持つ)で、上限は 4.3 / 4.2。
- 外から測った時間(`wall_ms`)は、`nest` と `dispatch` で仕事の量よりずっと速く伸びる(`dispatch` N=400: `duration_ms` 292、外から 18 秒。`nest` N=400: 223 と 45 秒)。解析の前の、Dart の抽出器の時間と思われる(`rivus index` の時間を測る PR 2 で見える)。ゲートにしない。

### index と graph の引きの時間(記録だけ)

Dart の形では、解析のあとで同じ入力に `rivus index -no-deps -lang dart`、`rivus graph callers`(sink `package:scalegen/bench.dart#sinkString` の呼び手)、`rivus graph path`(`run.dart#run_string` から同じ sink まで)を走らせ、外から測った時間を `scale.json` の各 run の `index_ms` `graph_callers_ms` `graph_path_ms` に書く(Markdown に表が出る)。**ゲートにしない**(処理の順や計算機の状態に依るため)。引く対象は gen-scale の入力のどれにもある関数で、入力だけで決まる。コマンドが失敗したとき、呼び手や経路が 1 つもないときは「測れなかった」(終了コード 2)。Go の形では走らせず、出力は変わらない。測った例(2026-12-07、手元): `index` は 0.4〜0.6 秒、`dispatch` N=200 で 3.6 秒(抽出器の時間が伸びる。上の「わかったこと」)。graph の引きは 5〜30 ミリ秒。

### Go を gen-scale に乗り換えるとき(使ってみて)

- 利点: Go と Dart と Rust で同じ形・同じ `-n` の入力が使え、形の定義を rivus の中で持たなくてよい。`flow.jsonl`(真値)が付くので、あとで再現率も同じ入力で見られる。
- 問題: (1) rivus-bench の版を上げると入力が変わり、仕事の量も上限も取り直しになる(`goscalegen` は rivus と同じコミットで変わる)。(2) 取得に GitHub への通信が要る(`fetch.sh`)。(3) 今の Go の 10 個の形(`widen` `typeschain` `selfcopy` `middleware` `deepstruct` など、性能の問題ごとに足したもの)は gen-scale にない。形の数が 6 つに減る。(4) `history.jsonl` の Go の行の形が変わり、推移がつながらない。乗り換えは、Go の形の一部だけ(`chain` `scc` `dispatch`)を足す形がよさそう。

## かかる時間

### main の CI での実測

- `pages` ワークフローの実行 47597525787(#792 の merge、rivus `b4f6c091`、2026-12-06): 全部の形(10 個。5 つの要の形を含む)で `elapsed_seconds` は **16 秒**、ゲートは通過。2 分の目安に十分収まるので、`shapes.json` は変えていない。
- 公開された Pages(https://yagihash.github.io/rivus/ )の「規模の見張り」の節に、形ごとの倍にしたときの比、仕事の量・時間・メモリの欄が出ている。`coverage.json` と `history.jsonl` の最新の行に `scale` の欄がある(それ以前の行は測っていないので `scale` がない)。
- 2 回の一致(確かめた): #797(`summary_elems` `summary_steps` を足した、merge commit `418dc192`)以降の main への push で動いた `pages` ワークフローの実行のうち、次の 3 つの公開された `history.jsonl` の行の `scale` の `work` を比べた。

  | 実行 ID | rivus の sha | `elapsed_seconds` | ゲート |
  | --- | --- | --- | --- |
  | 47604958089 | `418dc192`(#797) | 24 秒 | 通過 |
  | 47605830863 | `ad000abc`(#800) | 17 秒 | 通過 |
  | 47606242162 | `2bfe4196`(#802) | 16 秒 | 通過 |

  10 個の形 × 3 つの大きさ = 30 の `work`(`summary_elems` `summary_steps` を含む全部の指標)は、3 つの行のどの 2 つを選んでも**完全に一致**した(違い 0)。rivus の sha は実行ごとに違うが、間の変更(#800 #802)は解析の値を動かしていない。時間は 16〜24 秒で、2 分の目安に十分収まる。非決定的な数え方はなかった。
- Pages(https://yagihash.github.io/rivus/ )の「規模の見張り」の節に `summary_elems` `summary_steps` が出ている。
- わざと 2 乗の入力(`quadratic`)でゲートが落ちることは `scripts/ci/scale-watch_test.sh`(「a quadratic shape: exit 1」)が固定している。

G7 の終わりの条件:

| 条件 | 状態 |
| --- | --- |
| 全部の形を main で測る | 満たした(10 個の形、`scale` が履歴の行に入る) |
| 2 回で仕事の量が一致 | 満たした(上の 3 実行、30 の `work` が完全に一致) |
| 2 乗の入力でゲートが落ちる | 満たした(`scripts/ci/scale-watch_test.sh` が固定) |
| Pages に推移 | 満たした(「規模の見張り」の節、`history.jsonl` の `scale`) |
| 増えた時間の記録 | 満たした(16〜24 秒) |

### Rust の形を足したあと(G15)

`elapsed_seconds`(ビルド、入力の生成、Dart の抽出器、全部の run)の足す前と後。足す前は上の 16〜24 秒(Go の 10 個)に Dart の形が加わったもの。Rust の形は 6 個 × 3 つの大きさで、手元の 1 つの入力は数秒以内(上の「大きさ」)。

| 実行 ID | rivus の sha | `elapsed_seconds` | ゲート |
| --- | --- | --- | --- |
| 47802536124(`pages`、push) | 749ae486 | 74 秒(`history.jsonl` の `scale.elapsed_seconds`。Go 10 + Dart 6 + Rust 6 の形、全部の run) | `ok: true` |

- #929 のあとの main の最初の成功した `pages` の run は 47802536124(749ae486、2026-12-07 10:40 UTC に開始)。#929 の push(da61b4d9)の run は cancelled、そのあとの c8382e93(47794970715)と 811595ba(47798202473)は failure(pages-build の引数が大きすぎた件。別に直った)で、`scale` の行は 749ae486 が #929 のあと最初。
- Rust の形は `history.jsonl` の行に 6 つ(`rust-chain` `rust-scc` `rust-callsites` `rust-nest` `rust-dispatch` `rust-closure`、`lang: rust`)。形ごとの `elapsed_seconds` は記録されていない(あるのは全体の 74 秒だけ)ので、Rust の 18 の run の `wall_ms` を足した値で見ると約 13.8 秒(形ごとに 1.5〜3.9 秒)。全体の 74 秒の約 19%。`scripts/benchcmp/README.md`(G15 の CI の時間)の「約 36%」は、同じ run で `rivus index`(12.8 秒)と `rivus graph` の 2 つの引き(0.4 秒)も足した約 27 秒の割合。
- ジョブ全体(`build`)は 10:40:54 〜 10:52:21 の 11 分 27 秒。`timeout-minutes` の 30 分に対して 18 分半の余裕がある。`scale-watch` 自体の 74 秒は、そのうちの 1 割ほど。
- `scale-watch-rust-check.sh` を一度回し、`scale-watch-rust-check: ok` で通った(2026-12-08、rivus `main` b2231fb2、手元の macOS aarch64。全体で 21 秒)。Rust の抽出器は `extractor/rust` を固定の nightly(nightly-2026-11-15)で `cargo build --locked` した debug のもの(`scripts/ci/test.sh` と同じ作り方)を `RIVUS_RUST_EXTRACTOR` に渡し、`RIVUS_UNSAFE_HOST_EXEC=1`、`RIVUS_RUST_DIRECT=1`、`DEVELOPER_DIR` と `SDKROOT` を Command Line Tools にした。確かめたこと(スクリプトの検査のとおり): Rust の 2 つの形(`rust-closure`、`rust-callsites`、base 20)が `scale.json` に出る、6 つの run のすべてに `index_ms` `graph_callers_ms` `graph_path_ms` がある、2 回の run で仕事の量が一致する、`scale.md` に index の時間の表がある。仕事の量の例: `rust-closure` の `reanalyses` は n=20 / 40 / 80 で 107 / 187 / 347、`rust-callsites` の `summary_steps` は 98 のまま(上の「わかったこと」の、N によらず一定のもの)。

2 分の目安を大きく超えたら、形の `base` を下げる(上限は変えない)。

### 手元

手元(Apple silicon、`-workers 1`)で全部の形と大きさを 1 回通して 15〜21 秒(`summary_elems` `summary_steps` を足したあと。測る形と大きさは変えていない)。CI のランナーで 2 分の目安に十分収まる。超えるようなら `base` を減らす。

### `giant` の時間が、仕事の量より速く伸びた原因(G7、#790 の follow-up)

`giant`(1 つの巨大な関数)は、仕事の量の比が 2.0 前後(線形)なのに、時間が超線形に伸びた。

- 再現: 手元(`-workers 1`)で、`giant` = 1000 / 2000 / 4000 / 8000 の `duration_ms` を 3 回測った。1000 で 32〜78、2000 で 147〜513、4000 で 1723〜7787、8000 で 19672〜30269 ms。倍にするごとに 5〜10 倍で、ばらつきはあるが超線形は毎回出る(GC や揺れの話ではない)。
- 原因: CPU プロファイル(4000)で、時間の 53% が `sg.(*Block).Dominates`、その呼び出し元は `taint.(*state).blockGuards`(`computeEdgeGuards` 経由)だった。`blockGuards` は、ブロックごとに、パラメータに依存する条件分岐の全部の側で `Dominates`(idom の鎖をたどる)を呼んでいた。ブロックの数 × 分岐の数 × 鎖の長さで、巨大な関数では 3 乗に近い。
- 直した(`internal/taint/guards.go`): 分岐の側(前が 1 つだけの後続)の先頭のブロックから側への表を 1 回作り、ブロックの idom の鎖を 1 回たどって、鎖の上の表のヒットだけを、元と同じ順(分岐の順、側の順)で使う。出る guard は同じ。`giant` の `stats` の数(`reanalyses` `adds_total` `summary_elems` `summary_steps`)は直す前と同じで、ゲートの値は変わらない。
- 直したあと(同じ手元): 1000 / 2000 / 4000 / 8000 で 22 / 60 / 190 / 670 ms(1 回の測定の中央付近)。4000 で約 10 倍速い。残りは GC とメモリの割り当てが目立つ(プロファイルの上位は `runtime`)。
- 新しい指標は足していない: 時間の元だった `Dominates` の段の数は、決定的に数えられるが、直したので鎖が短くなり、ゲートにする仕事ではなくなった。再び 3 乗になっても、`duration_ms`(記録のみ)に出る。時間そのものはゲートにしない。
### `giant` = 8000 で仕事の量が 2 回で分かれた件(決定性の確認)

直す前の `giant` = 8000 の `adds_total` が 2 回で 41161 と 51764 に分かれた件を調べた(手元、Apple silicon、入力は `goscalegen -shapes giant -giant N -funcs 20 -pkgs 2`、`rivus analyze -no-deps -lang go -detail summary`)。

- 今の main(#806 のあと): `giant` = 8000 と 16000 を、`-workers 1` と既定の workers で、それぞれ 5 回測った(計 20 回)。8000 は `adds_total` 51764、`summary_elems` 47、`summary_steps` 772、`reanalyses` 30、16000 は 103692 / 47 / 752 / 30 で、5 回とも、workers の違いによらず同じ。`stats` と `summary` を平らにして比べると、違うのは時間とメモリの欄(`duration_ms` `own_spent_ms` `gc_cpu_fraction` `live_heap_max_bytes` `memory_peak_bytes`)だけで、findings、`stats` の数、サマリの数は全部同じ。(`-detail summary` は IR を出さないので、IR そのものは比べていない。)
- #806 の前の commit(`ac1686f7^`)でも同じに測った: 8000 は `-workers 1` / 既定とも 5 回、仕事の量は 51764 で今と同じ。揺れは再現しなかった。ただし時間が 18〜21 秒かかる(今は 0.7 秒)。16000 は、測った回が毎回 30 秒かかって `func_timeouts` が 1、終了コード 4(不完全)になり、`adds_total` は 45237〜47435 と 4 回とも違い、finding も 0 件(今は 1 件)だった。
- 原因: 1 つの関数の解析の時間の上限 `FuncTimeout`(当時の既定 30 秒。今は 60 秒、`-func-timeout`、`internal/taint/transfer.go`)。時計に依る上限なので、これに届くと、そこまでにした仕事の量が計算機の負荷に依って変わる。`giant` = 8000 は、#806 の前は 1 つの関数に 18〜21 秒かかっていて 30 秒の近くにあり、負荷の高い計算機(同時に別の測定が走っているなど)で上限に届くと、途中で止まって 41161 になった。16000 では負荷がなくても届く。確かめ: 直す前の rivus に `-func-timeout 12s` を付けると、8000 でも `func_timeouts` 1、`adds_total` 41633、終了コード 4 になる(今の rivus は同じ 10 秒と 15 秒の上限でも 51764、0.7 秒で、上限に届かない)。
- #806 で消えたのは、偶然でなく、上限に届く原因(関数の解析の時間)が消えたため。ただし仕組みは残っている: 時計の上限そのものは変わらず、(既定は今は 60 秒)今も、1 つの関数の解析がその上限を超えれば、仕事の量は負荷に依る。今の `giant` は 16000 でも 3 秒なので届かない。
- 直さなかった理由: この上限は、解析が終わらない入力で rivus が止まるための安全弁で、外すと、止まらない入力に対して止められなくなる。かわりに、依っていることは記録される。rivus は `func_timeouts` と `load_dependent` を `stats` に出し、終了コード 4 で返り、`-func-timeout` の説明に「時計なので、結果が計算機の負荷に依る」と書いてある。scalecmp は、終了コード 0 でない rivus の結果を使わずに「測れなかった」(終了コード 2)にするので、時計の上限に届いた測定がゲートの値になることはない。8000 をふだんのゲートに入れることはしない(今の最大は 4000、CI の時間の目安のため)。

### 1 つの関数の解析の最大の時間(`FuncTimeout` の既定の値を決めるための測定、2026-12-06)

`FuncTimeout`(1 つの関数の 1 回の解析の時計の上限。既定 60 秒、`-func-timeout`)は、止まらない入力への最後の安全弁として残す。届くと出力が決定的でなくなる(goals.md の「重視すること 3」の例外)ので、普通の入力で決して届かない大きさにしたい。そのために、今の関数ごとの最大の解析時間を測った。既定は 30 秒から 60 秒に上げた(ユーザーの決定、2026-12-06。下の「決めた値」)。以下の測定と「案」は、決める前の記録。

測る道具(手元だけ。CI には入れない):

- `-pass-stats` の `stats.slowest_funcs`(新): 1 回の解析がいちばん長かった上位 10 関数(`func`、`max_ms`、`total_ms`、`analyses`、`adds`)。時間は時計で、走らせるごとに違う。`FuncTimeout` と比べられるのは `max_ms`(1 回の解析)で、`total_ms` は「関数ごとの解析の合計が `4 * FuncTimeout` を超えたら打ち切る」ほうと比べる。`-pass-stats` のときだけ出るので、ふだんの出力は変わらない(結果のスキーマは `rivus.result/8` に上げた。`slowest_funcs` はこの版の欄で、なければ出ない)。
- `scripts/scalecmp/functime.sh <rivus> <goscalegen> [workers...]`: `shapes.json` の形を N・2N・4N(`giant` は 1000・2000・4000・8000・16000)で、`-workers 1` と既定(0)で走らせ、形・大きさ・workers ごとに 1 行(`max_ms` と上位 10 関数)を出す。`func_timeouts` が 1 以上の行は使えない(下の表は、全部 0)。

測定(手元、Apple silicon、`-workers 1` と既定、1 回ずつ、`-no-deps -lang go`。全 64 の測定で `func_timeouts` は 0):

| 形 | 大きさ | 最大の 1 回の解析(`-workers 1`) | 最大(既定の workers) | 最大の関数(adds) |
|---|---|--:|--:|---|
| `scc` | 200 / 400 / 800 | 1 / 1 / 2 ms | 12 / 7 / 10 ms | `ring.R*`(40〜50) |
| `widen` | 16 / 32 / 64 | 1 / 1 / 2 ms | 4 / 7 / 9 ms | `wide.W*`(230〜580) |
| `typeschain` | 16 / 32 / 64 | 0 / 0 / 0 ms | 0 / 0 / 0 ms | (`init` など) |
| `dyn` | 200 / 400 / 800 | 1 / 0 / 0 ms | 1 / 1 / 0 ms | `p*.F*`(14〜23) |
| `giant` | 1000 / 2000 / 4000 | 20 / 60 / 196 ms | 20 / 60 / 200 ms | `giant.Giant`(6384 / 12536 / 25474) |
| `giant` | 8000 / 16000 | **674 ms / 2558 ms** | 697 ms / 2578 ms | `giant.Giant`(51502 / 103430) |
| `selfcopy` | 40 / 80 / 160 | 0 / 0 / 0 ms | 0 / 0 / 0 ms | (`init` など) |
| `middleware` | 40 / 80 / 160 | 4 / 4 / 4 ms | 11 / 10 / 13 ms | `mw.node.Handle`、`mw.S*.HandleMiddleware`(276〜600) |
| `callchain` | 100 / 200 / 400 | 0 / 0 / 0 ms | 0 / 0 / 0 ms | `cchain.C*`(15) |
| `closures` | 50 / 100 / 200 | 0 / 0 / 0 ms | 0 / 0 / 0 ms | `clos.Cl*`(3) |
| `deepstruct` | 20 / 40 / 80 | 0 / 0 / 0 ms | 0 / 0 / 0 ms | `deep.Run`(4) |

- 上位 10 関数: `giant` 以外の形では、最大が 13 ms 以下(関数名と adds は上の表の列。上位 10 の全部の行は `functime.sh` が出す)。`giant` では、最大の関数は 1 つ(`giant.Giant`)で、2 位以下は 0 ms(`init` `Sink` `Source` など)。16000 の上位 10 は `giant.Giant` 2558 ms(adds 103430)、あとは 0 ms。
- 既定の workers のほうが、小さい形で最大が大きい(12 ms 対 1 ms)のは、並んで走る解析が CPU を取り合って、1 回の解析の時計の時間が伸びるため(adds は同じ)。大きな関数は 1 つなので差がない(`giant` で 697 対 674 ms)。
- 大きさに対して: `giant` の時間は、倍にするごとに約 3.5〜4 倍(674 → 2558 ms)で、adds は倍(51502 → 103430)。時間は adds より速く伸びる(この README の前の節の、`Dominates` の件を直したあとも残る分)。`Budget`(adds 400000)に届く大きさ(`giant` で約 60000)までのばすと、同じ伸び方なら 1 回の解析が 30 秒前後になる、という見積り(測っていない外挿。`Budget` は仕事の量の上限で、時計の上限より先に効くかどうかは、この伸び方で決まる)。

**memos は測れなかった。** rivus-bench が使っている memos の版は、この sandbox から手に入らなかった:

- rivus-bench のリポジトリ(`~/go/src/github.com/yagihash/cages/rivus-bench`)は、sandbox が読めない(`Operation not permitted`)。どの版の memos を使っているかが分からない。
- 読める範囲(`~/.cache/cage-rivus-bench/pub` は Dart の pub のキャッシュ、`~/.cache/cage-rivus/gomod` は rivus 自身の Go のモジュールのキャッシュ)に、memos のソースはない。リポジトリの中に、memos の版の記録もない(`memos` は `bench_scale_test.go` `CHANGELOG.md` などの言及だけ)。
- 版が分からないまま、最新の memos を取ってきて測ると、bench の数と比べられないので、そうしなかった。

そのため、実プロジェクトの最大の時間は**まだ分かっていない**。上の表は G7 の形だけの数で、値を決める前に、memos(と、できれば bench の依存の 3 つ)の `-pass-stats` の `slowest_funcs` を、`-workers 1` と既定の workers で測る必要がある。測るには、手元(sandbox の外)で `rivus analyze -pass-stats ...`(`-func-timeout` は既定)を走らせて、`stats.slowest_funcs` と `stats.func_timeouts` を見る(1 以上なら、その測定は使わない)。

**案(ユーザーが決める。memos の測定のあとで見直す):**

- 今分かっている最大は 2.6 秒(`giant` = 16000。これは人工の、1 関数に 16000 文の形)で、普通の形は 13 ミリ秒以下。遅い機械や混んだ CI で 3〜5 倍遅くなると、2.6 秒は 8〜13 秒になる。今の 30 秒は、その 2.3〜3.8 倍しかない。人工の形でも、`giant` が 2 倍(32000)になれば、時間が 3.5〜4 倍で 10 秒、遅い機械で 30〜50 秒になり、普通の入力で届きうる。
- 案: 最大の時間の 10 倍以上で、遅い機械の 3〜5 倍の見込みを入れても 2 倍以上の余裕があるところ。今の最大(2.6 秒)なら、`3〜5 倍 × 2 倍以上 × 2.6 秒` = 16〜26 秒より上、たとえば **60 秒**(最大の 23 倍、遅い機械の見込みを入れても 4.6〜7.7 倍)。もっと確実にするなら 120 秒。
- 上の値は、memos の最大がこの 2.6 秒より小さい場合の案。memos の最大のほうが大きければ、その最大に同じ計算(`最大 × 3〜5 × 2 以上`)をする。
- 関数ごとの合計の上限(`4 * FuncTimeout`)は、`FuncTimeout` と一緒に動くので、値を変えるときは両方見る(60 秒なら 240 秒)。止まらない入力を止めるまでの時間も同じ倍率で長くなる(1 つの関数で、30 秒のかわりに 60 秒)。

#### memos の測定と、決めた値(2026-12-06)

上の「memos は測れなかった」は、このあと手元で測れた。memos(a05e7cc3)を rivus 2f15bf65 で `-pass-stats` を付けて走らせた(`func_timeouts` は 0)。

| workers | 全体の時間 | 解析の時間 | ピークのメモリ |
|---|--:|--:|--:|
| 既定 | 73 秒 | 46 秒 | 5.1 GB |
| `-workers 1` | 163 秒 | 135 秒 | 5.3 GB |

- 1 回の解析の最大: `apiconnect.NewUserServiceHandler$1` の 0.63 秒。adds は 118 で、adds に数えない重い仕事の例(`Budget` の件は別のゴールの候補で、ここでは直さない)。
- 1 つの関数の合計の最大: `cel-go` の `types.msgSetMapField` の 10.6 秒(27 回の解析)。
- G7 の形では、`giant` = 16000 の 1 回 2.6 秒(#809)が最大。

**決めた値: `FuncTimeout` の既定を 30 秒から 60 秒に上げた。** 理由は、普通の入力で決して届かない大きさにするため。式は `最大 × 遅い機械の 3〜5 倍 × 余裕 2 倍以上`:

- 1 回の解析(最大 2.6 秒): 16〜26 秒が要る。60 秒なら足りる(30 秒でも足りるが余裕は小さい)。
- 1 つの関数の合計(最大 10.6 秒、上限は `4 * FuncTimeout`): 64〜106 秒が要る。30 秒のままでは上限が 120 秒で、余裕が約 1.1 倍しかなかった。60 秒なら上限が 240 秒で足りる。
- 変えたのは `FuncTimeout` の値だけ。`Budget` と `4 * FuncTimeout` の倍率は変えていない。止まらない入力を止めるまでの時間は、1 つの関数で 30 秒から 60 秒に伸びる。

## CI と Pages

`scripts/ci/scale-watch.sh <出力ディレクトリ>` が、`rivus` を作って `scalecmp` を走らせ、`scale.json` と `scale.md` を書く。`GITHUB_EVENT_NAME` が `push` でなければ、走らせずに、走らせなかったことをログに出して成功で終わる(PR の CI では走らない)。測った形の数が 0 のときは失敗。ゲートの失敗は終了コード 1。呼ぶのは `scripts/ci/pages-build.sh`(main への push でだけ動く `pages` ワークフロー)で、結果は `history.jsonl` の行の `scale` の欄に入り、Pages の「規模の見張り」の節に出る。

main への push の見張り(`scale-watch.sh`)は、`shapes.json` と `shapes-dart.json` と `shapes-rust.json` の 3 つを測る(`-config` はコンマで区切って複数のファイルを取れる。形の名前は重ならない)。Dart の形があるときは、Dart の抽出器(`RIVUS_DART_EXTRACTOR`、PATH の `rivus-dart`、runner では同じ job の `bench-flow` が作ったもの、どれもなければここで `dart compile exe`)が要る。Rust の形(`shapes-rust.json`)も同じ run で測る。Rust の抽出器(`RIVUS_RUST_EXTRACTOR`、ジョブが作ったもの)と `cargo`、`RIVUS_UNSAFE_HOST_EXEC=1` が要り、前の「Rust の形」の節に書いた条件で失敗する。Dart の形が 0 のとき、`index` の時間が 1 つもないときは失敗する。`history.jsonl` の `scale` の形は、Dart のものに `lang` があり、run に `index_ms` `graph_callers_ms` `graph_path_ms` がある(Go のものは変わらない)。Pages の「規模の見張り」の表に、Dart の形と index の推移の列が出る。
