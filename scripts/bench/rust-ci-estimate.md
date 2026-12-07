# Rust を CI の計測に足すときの時間の見積もりと対策(G13、文書だけ)

G13(Rust を測り始める)の最初の仕事。今の main で Rust を測り直し、`bench-flow`・`bench-flow-default`・`bench-calls` に Rust を足したときの CI の時間を見積もって、対策を 1 つに決める。**CI、スクリプト、解析のコードは変えていない。** 対策を入れるのは次のタスク。`baseline*.json` に Rust は入れていない。Rust の悪い行も直していない。

前の記録は [`rust-first-numbers.md`](rust-first-numbers.md)(G8、rivus-bench v0.2.0、1 回だけ)。あれは抽出を 2 回やる時代の数字で、そのままは使えない。

## 結論

- **対策: 言語ごとにジョブを分ける**(案 a)。`bench-flow` と `bench-flow-default` を `go`・`dart`・`rust` の matrix にして、各ジョブは自分の言語だけ測る(`BENCH_LANGS` を 1 つにする)。Pages(`pages.yml`)は分けず、1 つのジョブで 3 言語を全部測る。
- そのために **ラチェットを言語の部分集合で動かす変更が要る**(`benchcmp ratchet` と `calls-ratchet` に `-langs`)。今の作りは、基準にあって測っていない言語を失敗にするので、Rust だけのジョブは Go と Dart の欠けで落ちる。
- 見込み(CI): Go 約 3.5 〜 4.5 分、Dart 約 2 分、Rust 約 4 〜 5.5 分(`-numeric-taint` 付きと呼び出し)。既定のフラグはそれぞれ Go 約 2 〜 3 分、Dart 約 1.5 分、Rust 約 2.5 〜 4 分。**どのジョブも 6 分以内に収まる見込み**。ただし Rust の `-numeric-taint` ジョブは余裕が小さい(下の「不確かなところ」)。
- 分けずに Rust を足すと、`bench-flow` は約 9 〜 10 分、`bench-flow-default` は約 5.5 〜 6.5 分になり、6 分を超える。
- **今の main の Rust は 1 回の流しに 1 分弱(手元)**。G8 の記録(値の流れ 1 分 21 秒 + 呼び出し 1 分 30 秒)の 3 分の 1 ほど。抽出を 1 回にまとめた(`analyze -graph`)効果が大きい。

## 測った条件

| 項目 | 値 |
| --- | --- |
| rivus | `7e87d7a7bed46f9ec0e03a3f71244836ae79731b`(main。この文書を足す前) |
| rivus-bench | v0.5.0 = `df1134f73fdde54425f1001ddc15c5347deab6f5`(`scripts/bench/rivus-bench.version` のまま) |
| 手順 | `scripts/ci/bench-flow.sh <dir>`(値の流れ + `BENCH_ANALYSIS_DIR` を使い回す呼び出し + ラチェット)と `scripts/ci/bench-flow-default.sh <dir>`(既定のフラグ)を、`BENCH_LANGS=<1 つの言語>` で流した。どちらも CI が流す手順そのまま。`make` は `gmake` への shim で呼んだ |
| フラグ | `bench-flow.sh`: benchcmp が渡す `-no-builtin-sources-sinks -no-project-rules -numeric-taint`(`-numeric-taint` 付き)。`bench-flow-default.sh`: `-numeric-taint` 無しの既定のフラグ(型が string の行だけ。int の行は範囲外) |
| ワーカー | 4(benchcmp の既定) |
| 場所 | cage の sandbox の中。**コア数は sandbox が見せなかった**(`sysctl` が使えない)。1 台のマシンを他の作業と分け合っているので、秒の数は ±1 割ほど動く |
| Rust の抽出器 | `extractor/rust` を `cargo build --locked`(debug)で作ったもの。nightly-2026-11-15 |
| 環境(Rust) | `RIVUS_UNSAFE_HOST_EXEC=1`、`RIVUS_RUST_DIRECT=1`、`DEVELOPER_DIR` と `SDKROOT` を Command Line Tools に、`CARGO_HOME` を書ける場所に。rust-first-numbers.md と同じ理由。PATH に nightly の `bin` と抽出器 |
| 環境(Dart) | `HOME` を書ける場所に、`PUB_CACHE` を読み出し専用のキャッシュに、`DART_SUPPRESS_ANALYTICS=true`(Dart の CLI が `~/.dart-tool` に書けず落ちるため)。抽出器は `flow.sh` が `dart compile exe` で作る(時間に含まれる) |
| Go | `GOMODCACHE` を読み出し専用のキャッシュに、`GOPROXY=off` |

時間は `bash` の `time` の wall / user。ラチェットは基準に Rust が無い(`measured, but it is not in the baseline`)ので、Rust の実行は終了コードが 1 になる。これは今の作りで当然で、時間と数の測りには関係しない。

## 今の main での Rust

### 値の流れ、`-numeric-taint` 付き(9 欄、1259 行)

| 欄 | 行数 |
| --- | ---: |
| 正しく検出 | 249 |
| 正しく検出(注意つき) | 93 |
| サイレントな見逃し | 367 |
| uncertainty つきの見逃し | 0 |
| 誤検出(構造的) | 8 |
| uncertainty つきの誤検出 | 6 |
| 検出なし(正常) | 418 |
| 暗黙の流れ: 検出された | 12 |
| 暗黙の流れ: 検出されない | 106 |
| 合計 | 1259 |

### 値の流れ、既定のフラグ(同じ 9 欄、型が string の 525 行)

| 欄 | 行数 |
| --- | ---: |
| 正しく検出 | 0 |
| 正しく検出(注意つき) | 0 |
| サイレントな見逃し | 299 |
| uncertainty つきの見逃し | 0 |
| 誤検出(構造的) | 0 |
| uncertainty つきの誤検出 | 0 |
| 検出なし(正常) | 195 |
| 暗黙の流れ: 検出された | 0 |
| 暗黙の流れ: 検出されない | 31 |
| 合計 | 525 |

既定のフラグでは Rust の string の行が 1 つも検出されない(正しく検出 0)。これは直していない。ラチェットの基準に入れるときは、この数が基準になる(次のタスクで知っておくこと)。

### 呼び出し(`-numeric-taint` 付きの値の流れの出力を使い回す。7 欄 + 暗黙・静的の欄)

| 欄 | 行数 |
| --- | ---: |
| 正解の行 | 451 |
| edge | 263 |
| uncertain | 3 |
| silent_miss | 4 |
| 暗黙: edge | 91 |
| 暗黙: uncertain | 9 |
| 暗黙: edge なし | 81 |
| extra(正解に無い辺) | 20 |
| extra_unprobed | 0 |
| 静的: edge / uncertain / silent_miss | 0 / 0 / 0 |

(263 + 3 + 4 + 91 + 9 + 81 = 451。G8 のあとに rivus-bench の正解が 443 行から 451 行になり、「暗黙: uncertain」の欄ができた。)

### 2 回流して数が一致するか

- `-numeric-taint` 付きの値の流れ(`rows.tsv`)、呼び出し(`calls.tsv`、`calls.json`)、既定のフラグの値の流れ(`rows.tsv`)を、`Cargo.lock` がそろった状態で 2 回(run 4 と run 5)流して **バイト単位で一致した**。run 3 の `-numeric-taint` 付きの値の流れ、run 1・3 の既定のフラグの値の流れも run 4 と一致した。
- 一致しなかったものはなく、解析の結果は決まっている。ただし **`Cargo.lock` の競合で実行そのものが落ちる**ことがある(次の節)。

### `Cargo.lock` の競合(CI に入れるときの問題)

rivus-bench のフィクスチャの `Cargo.lock` は git の対象外で、最初の `cargo` が作る(rust-first-numbers.md にも記録がある)。5 回の実行(計 10 回の測り)で、次の通り落ちた:

| 実行 | 状態 | 結果 |
| --- | --- | --- |
| run 1 | `Cargo.lock` が一部だけある | 値の流れが `assert-eq` で `Cargo.lock changed while it was being read`、実行が失敗(終了コード 2) |
| run 2 | `Cargo.lock` を全部消した | 同じ `assert-eq` で同じエラー、失敗 |
| run 3 | そろっている | 値の流れは通ったが、呼び出しが `attributes-codegen-inlineattribute--always` で同じエラー、失敗 |
| run 4・5 | そろっている | 通った |

既定のフラグの 5 回(run 1 〜 5)は全部通った。つまり、冷えた状態(CI の新しい checkout)では **値の流れが決まって落ちる**。そろっていても 1 回は落ちた(原因は調べていない。`rivus` が読んでいる間に `cargo` が `Cargo.lock` を書き直したように見える)。**次のタスクで手を打つ**:

- 測る前に、全フィクスチャの `Cargo.lock` を 1 度作っておく(`cargo generate-lockfile --offline` を `fixtures/rust/*` に。クレートの依存が無ければ取得は要らないはずだが、CI で確かめる)。
- それでも出る競合に備えて、このエラーだけ 1 回やり直す(benchcmp の抽出の呼び出しで)か、ワーカーを 1 にする手もある(時間が延びるので、まず前者)。

## 今の main の Go と Dart と、言語ごとの比

同じ手元、同じ手順、`BENCH_LANGS` を 1 つにして流した(Go と Dart は 1 回ずつ。Rust は Cargo.lock がそろった run 3、4、5)。

| 言語 | `bench-flow.sh`(`-numeric-taint` + 呼び出し + ラチェット) wall / user | `bench-flow-default.sh` wall / user | 行数(`-numeric-taint` / 既定) |
| --- | ---: | ---: | ---: |
| Go | 42.3 秒 / 245 秒 | 22.6 秒 / 173 秒 | 844 / 370 |
| Dart | 24.1 秒 / 92 秒 | 17.2 秒 / 75 秒 | 1137 / 460 |
| Rust | 53.5 〜 54.2 秒 / 214 〜 217 秒 | 32.7 〜 33.3 秒 / 126 〜 127 秒 | 1259 / 525 |
| Go + Dart(今の CI の中身) | 66.4 秒 / 337 秒 | 39.8 秒 / 248 秒 | |

(Dart の秒には `dart compile exe` と `dart pub get --offline` が入っている。呼び出しの行数は Go 264、Dart 394、Rust 451。)

Rust の `bench-flow.sh` の中身は、値の流れ約 30 秒、呼び出し 16 秒(`rivus` の出力を使い回すので抽出は無い)、`go build` と benchcmp のビルドで数秒。

**Rust ÷ (Go + Dart)**: `-numeric-taint` 付きで wall 0.81、user 0.64。既定のフラグで wall 0.82、user 0.51。Go は user が大きい(理由は調べていない)。Rust の抽出器は 1 フィクスチャ 0.8 〜 1.6 秒(G8 の記録)で、debug のまま。

## CI での時間の見積もり

### CI の実測(main の直近 5 回の run の `Measure` の step)

`gh run view` の step の開始と終了から。run は 47752638522、47750953017、47747523006、47747161605、47746359867(7e87d7a7 とその前の 4 つ)。

| ジョブ | 各回 | 平均 |
| --- | --- | ---: |
| `bench-flow`(Go + Dart、値の流れ + 呼び出し) | 5:45、5:26、5:34、5:23、5:30 | 約 5:32 |
| `bench-flow-default`(Go + Dart) | 3:30、2:59、2:52、4:16、4:23 | 約 3:36 |

ジョブ全体は Measure に 10 〜 20 秒の準備が足される(7e87d7a7 の run で 6:02 と 3:51)。既定のフラグは run ごとの揺れが大きい(2:52 〜 4:23)。

### CI は手元の約 5 倍遅い

手元の Go + Dart の wall は 66 秒、CI の `bench-flow` は 332 秒で、約 5 倍(既定のフラグも 40 秒に対して 216 秒で約 5.4 倍)。user で割ると、CI の ubuntu-latest(公開リポジトリは 4 vCPU)は手元の約 4 倍の CPU 時間を使っている計算になる。Go と Dart の 2 言語から出した比なので、Rust にそのまま当てるのは目安。

### Rust の分(CI)

比を 2 通りで当てる(wall の比と user の比。Rust は user が小さいので、user の比は小さく出る):

| 作業 | wall の比で | user の比で | 見積もり |
| --- | ---: | ---: | ---: |
| `-numeric-taint` 付きの値の流れ + 呼び出し | 0.81 × 332 = 270 秒 | 0.64 × 332 = 212 秒 | **約 3.5 〜 4.5 分** |
| 既定のフラグの値の流れ | 0.82 × 216 = 177 秒 | 0.51 × 216 = 110 秒 | **約 2 〜 3 分** |

### 準備の分(Rust のジョブに足されるもの)

| 項目 | 見積もり | 根拠 |
| --- | ---: | --- |
| checkout、setup-go、`go build` | 10 〜 20 秒 | 今のジョブの `Set up job` と Measure の頭 |
| nightly の取得(`ci.yml` の `test` ジョブにある rustup のキャッシュを復元) | 約 10 秒(hit)、miss は測っていない | 今の `test` ジョブの `Cache the pinned nightly` step が 6 〜 10 秒、`Install the pinned nightly` が 0 〜 1 秒(hit)。miss のときは取得に加えて保存(ci.yml のコメントに「58 秒」)。PR は復元だけ、main が保存する作りなので、**キャッシュが無い最初の 1 回だけ** 1 〜 2 分延びうる |
| 抽出器のビルド | 手元で 3.4 秒(クレートはキャッシュ済み)。CI の初回はクレートの取得で 10 〜 30 秒と見る | 手元の清潔な `cargo build --locked`。`test` ジョブは抽出器をハッシュでキャッシュしている(`rustexe-…`)。同じキャッシュを使えば hit で 0 秒 |
| `Cargo.lock` の事前の生成 | 10 秒未満(333 個) | 見積もり。測っていない |

準備は合わせて 0.5 〜 1 分(キャッシュが効いているとき)。

### 見積もりの合計

| ジョブ | Rust を足さない(今) | 分けずに Rust を足す | 言語ごとに分ける(Rust のジョブ) |
| --- | ---: | ---: | ---: |
| `bench-flow`(`-numeric-taint` + 呼び出し) | 約 5:32(+準備、6:02) | 約 9 〜 10 分 | 約 4 〜 5.5 分 |
| `bench-flow-default` | 約 3:36(+準備、3:51) | 約 5.5 〜 6.5 分 | 約 2.5 〜 4 分 |

**分けずに足すと両方が目安の 6 分を超える**(`bench-flow` はすでに 6:02)。

### 不確かなところ

- **CI の Linux での Rust の抽出**: 手元は `RIVUS_UNSAFE_HOST_EXEC=1`(抽出器のサンドボックスを使わない)で測った。CI の Linux で抽出器が自分のサンドボックスの中で `cargo` を動かすなら、1 個ごとの起動の分だけ遅くなる。測っていない。次のタスクの最初の CI の run で見る。信頼できるコード(正解のフィクスチャ)なので `RIVUS_UNSAFE_HOST_EXEC=1` を CI の Rust のジョブに付ける選択もある(決めるのは次のタスク)。
- **CPU の数**: 手元のコア数が分からない。user の比を使った値(下限)と wall の比を使った値(上限)の幅で見積もった。
- **CI の揺れ**: 既定のフラグの `bench-flow-default` は 2:52 〜 4:23 と揺れる。Rust の分も同じくらい揺れると見る。

## 対策の比較

比べるときに見たこと: ラチェットの作り、Pages、各ジョブの時間、手間。

### ラチェットの作り

3 つの基準(`baseline.json`、`calls-baseline.json`、`baseline-default.json`)は **同じ作り**。`scripts/benchcmp/ratchet_counts.go` の `checkCounts` を共有している:

- 基準にあって測っていない言語は失敗(`it is in the baseline, but it was not measured`)。測ったのに基準に無い言語も失敗(`measured, but it is not in the baseline`)。数が悪くなっても、良くなって基準を更新していなくても失敗。
- 基準どうしの比べ(`-base`、`checkCountsAgainstBase`)は、base にあって PR に無い言語を失敗にし、数が悪くなったら失敗にする。**測りには依らない**(ファイルどうし)ので、言語の部分集合で動かす必要はない。`-warn -rows` のときも、渡した行の分(そのジョブの言語)だけ並べる。
- `make bench-baseline` と `benchcmp ratchet -update` は「持っていない言語は残す」作りで、言語ごとの更新にもう耐える。
- `bench-flow.sh`、`bench-flow-default.sh`、`bench-calls.sh` が `BENCH_LANGS` の言語ごとに行数を数える所(`need_nonzero`)と、呼び出しのラチェットの「その言語の行を比べた」確認は、もう `BENCH_LANGS` を回っている。部分集合でも動く。

だから言語で分けるなら、**`benchcmp ratchet` と `benchcmp calls-ratchet`(基準に対して測った数を比べるほう)に `-langs` を足し、基準と測った数の両方をその言語に絞って比べる**変更が要る。`-langs` に書いた言語が基準か測った数に無いときは、今のとおり失敗にする(言語が無言で消えない)。`BENCH_LANGS` をそのまま渡す。

### 案の比較

| 案 | 内容 | 時間の見込み(CI) | ラチェットの変更 | Pages | 手間と費用 |
| --- | --- | --- | --- | --- | --- |
| **(a) 言語ごとにジョブを分ける(matrix)** | `bench-flow` と `bench-flow-default` を `langs: [go, dart, rust]` の matrix に。各ジョブは自分の言語の道具だけ入れる | Go 約 3.5 〜 4.5 分、Dart 約 2 分、Rust 約 4 〜 5.5 分(既定のフラグは 2 〜 3 分、1.5 分、2.5 〜 4 分)。全部 6 分以内 | `-langs`(要る) | 分けない(下) | ジョブが 4 つから 6 つに。準備(checkout、go、キャッシュ)が 6 回。ランナーの分数は 2 〜 3 分ほど増える。言語を足すときは matrix に 1 行 |
| (b) Rust だけを別のジョブにする | 今の `bench-flow`、`bench-flow-default` はそのまま(Go + Dart)。`bench-flow-rust`、`bench-flow-rust-default` を足す | Go + Dart は今のまま(5:32 + 準備で 6:02、すでに目安に届いている)。Rust は 4 〜 5.5 分と 2.5 〜 4 分 | `-langs`(要る) | 分けない | ジョブが 4 つから 6 つに。ci.yml が 2 つの書き方になる。**Go + Dart が 6 分に張り付いたまま**で、Go か Dart が延びると同じ問題がまた出る |
| (c) ワーカーを増やす・抽出を共有する | `-workers` を上げる、フラグ違いの測りで抽出を共有する | ワーカーは効かない(下) | 要らない | 分けない | 1 つのジョブのまま。分けずに足すと 9 〜 10 分、5.5 〜 6.5 分 |

(c) の補足:

- ubuntu-latest は 4 vCPU で、ワーカーの既定が 4。手元の user ÷ wall は Rust で約 4(217 ÷ 54)で、すでに 4 つ分を使い切っている。ワーカーを上げても速くならない(メモリの圧が増えるだけ)。
- 抽出の共有は、値の流れと呼び出しの間ではもうやっている(`BENCH_ANALYSIS_DIR`、#852 ほか)。残るのは `-numeric-taint` 付きと既定のフラグの間(別のジョブにしてあるので、今は共有していない)。IR をフラグに依らず使い回せるかは rivus の側の変更で、このタスクの範囲を超える。

### 決めた対策: (a) 言語ごとにジョブを分ける

理由:

1. **全部のジョブが 6 分以内に収まる**。(b) は Go + Dart を 6 分に張り付けたままにする。いまの 5:32 + 準備で 6:02 は、G12 の終わり(5:36 〜 5:48)より長く、Go か Dart が延びれば越える。(a) は Go を 4 分前後に、Dart を 2 分前後に戻せる。
2. ラチェットの変更(`-langs`)は (a) も (b) も同じだけ要る。(a) が (b) より余計に要るのは ci.yml の書き方だけで、matrix の方がむしろ短い。
3. 言語を足すとき(Rust の次)は matrix に 1 行。
4. 各ジョブは自分の言語の道具だけ入れる(Go のジョブに Dart SDK も Rust の nightly も要らない)ので、準備が軽い。
5. 費用は、ジョブ数(4 から 6)とランナーの分数(2 〜 3 分ほど)。ci-ok の `needs` は名前が `bench-flow`、`bench-flow-default` のままなので変えなくてよい(matrix のジョブはまとめて 1 つの needs になる)。

Rust の `-numeric-taint` 付きのジョブは見積もりの上限が 5.5 分で、余裕が小さい。最初の CI の run で測り、6 分に近ければ、その場で手を打つ(呼び出しを別のジョブにする、`Cargo.lock` の生成を別の step にして時間を見る、`RIVUS_UNSAFE_HOST_EXEC=1` を付けるなど)。

### Pages(`pages.yml`)

**分けない。** 1 つのジョブで `BENCH_LANGS=go,dart,rust` として `bench-flow.sh` と `bench-flow-default.sh` を流し、`pages-build.sh` は今のまま 1 つのディレクトリ(`bench-out`)を読む。理由:

- `pages-build.sh` は 1 つのディレクトリの `rows.tsv`、`summary.md`、`calls.*` と、そこに書かれた rivus と rivus-bench の commit が、値の流れと呼び出しで同じことを確かめる。matrix の結果を 1 つにまとめる(`rows.tsv`、`calls.json`、`summary.md` を言語ごとの成果物から合わせる)には、まとめる処理と成果物の受け渡しの変更が要り、確かめもやり直しになる。
- Pages は main への push だけで、PR の目安(6 分)に縛られない。`timeout-minutes: 30` で足りる見込み: 今の Go + Dart(約 5.5 + 3.5 分)に Rust(約 4.5 + 2.8 分)を足して約 16 分、準備を入れて 17 〜 20 分。10 分ほどの余裕。20 分を超えるようになったら、そのときに `pages.yml` の分け方を決め直す。
- ラチェットは、Pages のジョブでは全部の言語(`BENCH_LANGS=go,dart,rust`)で動き、`-langs` に全部の言語を渡す。基準に Rust が入れば今のとおり動く。

## 次のタスクで変えるファイル

次のタスクは「`baseline*.json` に Rust を入れる」と同時にやる。入れないと、Rust のジョブはラチェットで `measured, but it is not in the baseline` になり、入れてから Rust のジョブを足すと基準が測りと一致しないので、**同じ変更で両方**。基準に入れる数は上の表(今の main の Rust。既定のフラグは「正しく検出」が 0 のまま)。

| ファイル | 変更 |
| --- | --- |
| `.github/workflows/ci.yml` | `bench-flow` と `bench-flow-default` を `langs: [go, dart, rust]` の matrix に。`BENCH_LANGS` を渡す。Dart のジョブにだけ Dart SDK、Rust のジョブにだけ rustup のキャッシュ(`actions/cache/restore`、PR は復元だけ、main は保存)、nightly のインストール、抽出器のハッシュとキャッシュとビルド(`test` ジョブと同じキー)、`RIVUS_RUST_EXTRACTOR`(または PATH)。Rust のジョブに `RIVUS_UNSAFE_HOST_EXEC=1` を付けるか決める(上の不確かなところ)。コメントの「9 min」などの数を直す |
| `.github/workflows/pages.yml` | `BENCH_LANGS=go,dart,rust` で流す。Rust の準備(rustup のキャッシュとインストール、抽出器のビルド)を足す。タイムアウトは 30 分のまま |
| `scripts/ci/bench-flow.sh`、`scripts/ci/bench-flow-default.sh`、`scripts/ci/bench-calls.sh` | `ratchet`、`calls-ratchet` を呼ぶところで `-langs "$BENCH_LANGS"` を渡す。`BENCH_LANGS` の既定(`go,dart`)の扱いを決める(Pages と matrix で明示する)。測る前に Rust のフィクスチャの `Cargo.lock` を作る(または競合を 1 回やり直す)。Rust のときだけの準備はここか `scripts/bench/flow.sh` に |
| `scripts/bench/flow.sh`、`scripts/bench/calls.sh` | 既定の `BENCH_LANGS` と先頭のコメントに rust を足す(`go,dart` と書いてある所)。Rust の `Cargo.lock` の事前の生成をここに入れるなら |
| `scripts/ci/lib.sh` | `bench_ratchet_base` は変えなくてよい(基準どうしの比べは言語に依らない)。`-warn -rows` で言語の部分集合の行を渡しても動くことを確かめる |
| `scripts/benchcmp/ratchet.go`、`ratchet_counts.go`、`calls_ratchet.go`、`main.go`、`calls_main.go` | `ratchet` と `calls-ratchet` に `-langs`。`checkCounts` に渡す前に、基準と測った数を言語で絞る。`-langs` の言語が基準か測った数に無いときは失敗 |
| `scripts/benchcmp/README.md`、`make/30-bench.mk` の説明 | `BENCH_LANGS` の既定と、Rust を足したこと |
| `scripts/bench/baseline.json`、`calls-baseline.json`、`baseline-default.json` | Rust の行を足す(`make bench-baseline`、`make bench-baseline-default`、`benchcmp calls-ratchet -update`) |
| `scripts/benchcmp/*_test.go`、`scripts/ci/bench-calls_test.sh`、`scripts/ci/bench-ratchet-base_test.sh`、`scripts/ci/pages-build_test.sh` | `-langs` の試験(部分集合で通る、基準に無い言語、測っていない言語、空の `-langs`)、Rust を足した `BENCH_LANGS` の試験 |
| `scripts/bench/rust-first-numbers.md` | (このタスクで 1 行だけリンクを足した) |

## まとめ(次のタスクの最初に見ること)

1. 手元の Rust は `-numeric-taint` 付きで約 54 秒、既定のフラグで約 33 秒(G8 の約 3 分から短くなった)。数は 2 回の流しでバイト単位で一致した。
2. CI の見積もりは、分けずに足すと 9 〜 10 分と 5.5 〜 6.5 分で 6 分を超え、言語ごとに分けると Rust のジョブが 4 〜 5.5 分と 2.5 〜 4 分で収まる。
3. 言語で分けるには、ラチェットに `-langs` が要る。Pages は分けず 3 言語を 1 回で測る。
4. `Cargo.lock` の競合が冷えた checkout で必ず出るので、先に作る手が要る。
5. 最初の CI の run で、Linux での抽出の時間(サンドボックスの有無)と rustup のキャッシュ miss の時間を測り直す。

## `Cargo.lock` の事前の生成(G13)

`scripts/bench/rust-lockfiles.sh` を足した。`BENCH_LANGS` に rust があるとき、`scripts/bench/flow.sh` と `scripts/bench/calls.sh` が測る前に呼び、`fixtures/rust/*/Cargo.toml` を持つ全ディレクトリで `cargo generate-lockfile --offline` を 1 回流す。失敗(cargo が無い、フィクスチャが 0 個、1 つでも失敗)は計測の失敗になる。Rust を測らないときは何もしない。

- `--offline` で 342 個全部が通った(依存が無いので取得は要らない)。
- 時間は `Cargo.lock` を全部消してから 2 回測って 12.0 秒と 14.3 秒(同じサンドボックスの手元。見積もりの「10 秒未満」より少し長い。CI で測り直す)。
- 終わりの条件の 3 回ずつの測り(`BENCH_LANGS=rust` で `scripts/ci/bench-flow.sh` と `scripts/ci/bench-flow-default.sh`)は、この環境では **流せなかった**: Rust のフィクスチャの解析には `rivus-rust`(nightly と crates.io が要る)が要るが、サンドボックスでは crates.io に届かず(自己署名の証明書)ビルドできなかった。競合が消えたかは、手元か CI で確かめる。

## CI での実測(G15)

Rust を `bench-flow`・`bench-flow-default` の matrix に足した PR の CI(run 47786677992、ubuntu-latest、`RIVUS_UNSAFE_HOST_EXEC=1`)。ジョブ全体の時間と、見積もりの比べ:

| ジョブ | 実測(ジョブ全体) | 見積もり |
| --- | ---: | ---: |
| `bench-flow (rust)` | 3:24(最初の run は 4:45 で、キャッシュが無かった分) | 4 〜 5.5 分 |
| `bench-flow-default (rust)` | 3:13 | 2.5 〜 4 分 |
| `bench-flow (go)` / `(dart)` | 3:44 / 2:11 | Go 3.5 〜 4.5 分 / Dart 約 2 分 |
| `bench-flow-default (go)` / `(dart)` | 2:15 / 2:26 | Go 2 〜 3 分 / Dart 約 1.5 分 |

どのジョブも 6 分以内で、Rust の `-numeric-taint` 付きも余裕がある(「その場で手を打つ」は要らなかった)。`Cargo.lock` の競合で落ちた run は無かった(事前の生成 `rust-lockfiles.sh` が効いている)。

Linux の CI では `-numeric-taint` 付きの Rust が macOS の手元と 7 行違った(`silent_miss` 367 → 360、`match` 249 → 256)。基準は CI の数にしてある。原因は下の節(手元の macOS との 7 行の差)。

### 手元(macOS)との 7 行の差

手元の macOS の `-numeric-taint` 付きの数(silent_miss 367、match 249)と CI の数(360、256)の 7 行の差は、`inline-assembly-*` のフィクスチャの `#[cfg(target_arch = "x86_64")]` による(CI は x86_64、手元は aarch64)。rivus の非決定性ではない。**基準は CI(Linux、x86_64)の数が正**。詳しくは [`rust-platform-diff.md`](rust-platform-diff.md)。
