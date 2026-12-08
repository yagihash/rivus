# Dart の閉じた世界の前提(52eac892)が崩れる場合と、出力で言う方法の案

調べて書くだけの文書で、解析と出力は変えていない。どの案にするかは決めていない(ユーザーが決める)。

52eac892(`fix: Dart のインスタンスメンバの呼び出しで、候補が 1 つに決まるものを static で出す`)は、解析の根のパッケージのクラスについて「読んでいない依存からサブクラスにされない(依存は根を import しない)ので、読んだコードに全部のオーバーライドがある」と置いた。この前提が崩れると、オーバーライドへの辺が黙って消える(`dynamic_dispatch` の注も付かない)。サイレントな見逃しの種類なので、崩れる場合を先に洗い出した。

## 結論

- 前提を使っている判断は **1 か所**(`Program.singleRootCandidate`)。「根のクラスか」(`rootClasses`)と「候補がちょうど 1 つで本体がある」の 2 つで決まる。「サブクラスが無い」という事実は確かめていない。確かめているのは「読んだファイルにサブクラスが無い」だけ。
- 崩れる場合は 3 種類に分かれる。
  1. **読んでいない根のコードがサブクラスにする**(テストと `example/`、読まない兄弟パッケージ、拒否した依存、`--no-deps`、読めない `part`)。実際に起こり、辺は黙って消える。このうち、rivus が読まなかったことを `summary.unread` / `stats.tests_skipped` / `skipped_dirs` で言っているものと、まったく言っていないものがある(後者が危ない)。
  2. **ディスクに無いコードがサブクラスにする**(ライブラリとして公開した根を、使う側が継承する。実行時の `Isolate.spawnUri` など)。どの案でも見えない。
  3. **読んだのに前提が崩れる(実装の問題)**。`-C` が複数パッケージの親のとき、別パッケージのサブクラスが候補に入らない。`--body-replaced` の依存のクラスが根のクラスに数えられる。これは前提ではなく実装の問題なので、直す別タスクにするのがよい。
- 前提の使用量: rivus 自身の Dart extractor(`extractor/dart`、`--no-deps`)では、呼び出し 3252 のうち **810 件**(旧 dynamic 2475 のうち 33%)が、前提で static になっている。`dynamic_dispatch` は 1984 → 1174、プログラム全体の uncertainty は 2151 → 1340(`mixed` は 868 → 58)。
- 出力で言う案は 5 つ(下の「案」)。案は排他ではない。いちばん小さい組み合わせは、**案 B(summary に注)と案 A2(読んでいないものがあるときだけ呼び出しに注)**。

## 確かめ方

- 入力は小さな Dart パッケージで、この文書の各節に載せた。rivus は HEAD(d7a64f2f)を `go build`、extractor は同じソースを `dart compile exe` したもの。比べるために、52eac892 の 1 つ前のソースからも extractor を作った(「旧」)。
- `rivus analyze -C <dir> -rules rules.yaml -no-builtin-rules`。`-numeric-taint` は付けていない(既定のフラグ)。ルールは `source()` を source、`sink(String)` を sink にするだけ。`rivus-dart` を直接動かして、呼び出しの `kind`(static / dynamic)と `candidates` も読んだ。
- sandbox では `dart pub get --offline` と、`HOME` を一時ディレクトリにしての実行を使った。bench の fixture(rivus-bench)は sandbox から読めないので、bench の行数は 52eac892 のコミットメッセージの値を使い、新しくは測っていない。
- 共通の入力(以降「共通」): `lib/main.dart` に `source()`、`sink(String)`、`class Base { void go(String s) {} }`、`main` で `pick(...).go(source())`。サブクラス `Sub extends Base { void go(String s) { sink(s); } }` をシナリオごとに別の場所に置く。

## 1. 前提がどこで使われているか

| 位置 | 内容 |
| --- | --- |
| `extractor/dart/lib/extract.dart:522` `_Index._type` | `if (!dep) prog.rootClasses.add(el)`。`dep` でないファイルのクラス・mixin・enum・extension type を「根のクラス」に入れる。 |
| `extract.dart:244` | `_Index(prog, dep: u.dep)`。`u.dep` は、`-C` の下のファイルなら false、`-C` の外の依存なら true(`extract.dart:219`: `--allow-deps-under` の下の依存は `dep: false`、つまり根と同じ扱い)。 |
| `extract.dart:248` | `_Index(prog).library(lib)`。`--body-replaced` の依存のライブラリを、`dep` の指定なし(= false)で索引する。→ 3 の B2。 |
| `program.dart:162-167` `Program.singleRootCandidate` | **判断そのもの**。`rootClasses` に受け手のクラスがあり、`candidates(m, cls)` がちょうど 1 つで、その本体がある(`bodies`)ときだけ、その関数を返す。 |
| `exprs.dart:380-388` | `singleRootCandidate` が返したら `kind: static, recv: true`、それ以外のインスタンスメンバは `kind: dynamic` と `candidates`。 |
| `program.dart:134-156` `candidates` | 候補は `methods`(読んだ本体のあるメンバ)と `classes`(読んだクラス)だけから作る。**読んでいないコードにあるサブクラスは、ここに現れようがない**。 |

「サブクラスが無い」と判断する材料は、`candidates` が 1 つであることだけ。`candidates` は読んだコードの範囲なので、前提は「読んだコード = 根のクラスのサブクラスの全部」と同じ。

`extends` / `implements` / `with` / `on` のどれでも、サブクラスは `candidates` に入る(`impl.cls.allSupertypes` は interface も含む)。S6 で `implements` だけの外のパッケージを試した(読めば dynamic になる)。

## 2. 崩れうる場合(一つずつ試した結果)

「辺」はオーバーライドへの辺。「rivus が言うか」は、前提が崩れたときに出力のどこかで言っているか。

| # | 場合 | 起こるか | 旧(52eac892 の前) | 今 | rivus が言うか |
| --- | --- | --- | --- | --- | --- |
| S2a | `part 'main.g.dart'` があるのにファイルが無い(build_runner を実行していない) | 起こる | dynamic(候補 1)、finding 無し | **static、finding 無し** | `load_errors` に `Target of URI hasn't been generated`(`unread` も `func` も無い)。`summary.unread` も stderr も無い |
| S2b | 同じ `part` があり、`lib/main.g.dart` にサブクラス | — | dynamic(候補 2) | dynamic(候補 2)。finding あり | 不要(読めている) |
| S2c | `part` が隠しディレクトリ(`lib/.gen/`)にある | 起こる(build_runner の出力先) | dynamic | **dynamic のまま**(依存として読むため候補 2。`_skipped` のファイルを import されたとき依存として読む、`extract.dart:140` 付近)。ただし依存のコードの sink は finding に出ず、finding 無し | `summary.skipped_dirs` |
| S2d | `analysis_options.yaml` で `*.g.dart` を exclude、`import 'sub.g.dart'` | 起こる | dynamic | dynamic。finding あり | 不要(根のコードとして読む) |
| S3 | `import 'impl_stub.dart' if (dart.library.html) 'impl_web.dart'`、`impl_web.dart` にサブクラス | 起こる | dynamic | dynamic。finding あり(`impl_web.dart#Sub.go`) | 不要。選ばれなかった設定のファイルも `lib/` にあれば根のファイルとして単独で読まれる |
| S4 | `test/` と `example/` にサブクラス(`import 'package:app/main.dart'`) | 起こる(モックの `implements` がふつう) | dynamic(候補 1) | **static、finding 無し**。`-tests` を付けると dynamic、finding 2 | stderr に `2 test files were not read`、`stats.tests_skipped: {files: 2}`。呼び出しには何も無い |
| S5 | `--body-replaced package:dep`(`dependency_body_unread` の系)で、依存のクラス `Widget` の呼び出し | 起こる | dynamic(候補 1) | **static**(`Widget` を根のクラスに数える。3 の B2)。ただし本体の無い関数への static なので `unmodeled_library_call` になり、モデルがあれば当たる。出力は旧と同じ | `summary.body_replaced_packages` |
| S6 | 外のパッケージが根に依存し(pub は循環を許す)、`implements Base` する | 起こる(path 依存、dev 依存のテスト補助、プラグイン) | dynamic(候補 1) | 読まれなければ **static、finding 無し**。`--allow-deps-under` で読めば dynamic、finding あり | 読まれなかったとき `summary.unread`(`dependency_not_allowed`)。`--no-deps` のときは何も言わない |
| S8 | `dart pub get` 前(`package_config.json` が無い) | 起こる | dynamic | **static、finding 無し**(`package:app/...` が解決せず、サブクラスの `extends` が未解決の型になる) | `summary.unread`(`package_config.json is not there`)、stderr |
| S9 | `package_config.json` が古い(`pubspec.yaml` の依存が載っていない) | 起こる | dynamic | 根のコードは読めるので dynamic。依存を読めないとき上と同じ | `summary.unread`(`package_config.json is old`)、stderr |
| S10 | `final class` / `sealed class` / 先頭が `_` のクラスの呼び出し | — | dynamic | `final` と `_P` は static、`sealed` はサブクラスがあるので dynamic | — |
| S11 | `-C` が `iface` だけで、`iface` に依存する兄弟パッケージ `impl`(誰も import しない)にサブクラス | 起こる(federated plugin の interface 側を解析するとき) | dynamic(候補 1) | **static、finding 無し** | **何も言わない**(`impl` は読むものに import されていないので、unread にも出ない) |
| S12 | 公開ライブラリを解析し、使う側がサブクラスにする | 常に起こりうる | dynamic | static | 言えない(コードがディスクに無い) |
| S13 | `Isolate.spawnUri`、`dart:mirrors` | 推論のみ(試していない) | — | — | 言えない |

### 補足

- **S2a** は、extractor が `Target of URI hasn't been generated` という `load_error` を出している(`unread` を付けず、`func` も付けていない)ので、`load_errors` には入るが、finding も `summary.unread` も stderr も見ない。`part` が無いということは、そのライブラリのクラスの一部が読めていないということで、前提を最も直接に壊す。**extractor は知っているが言っていない**。
- **S4** は、前提のコメントにある「テストを読まないとき」。`stats.tests_skipped` に `files` があるので、読んでいないことは言っている。ただしそれは呼び出しの結果とは結びついていない。
- **S5** は、旧と今で IR が変わる(dynamic → static)が、出力は変わらない。害が出るのは、同じクラスを、読まないもう 1 つのパッケージがサブクラスにするとき。
- **S6** は `--no-deps` も同じ形(依存を読まないので `Sub` を読まない)。そのとき `summary` には何も出ず、`makeExt` の呼び出しの `unmodeled_library_call` が program の uncertainty に 1 つ出るだけ。
- **S9** の `package_config.json` に無いパッケージが根に依存している場合は、根のコードに `import` が無ければ、そもそもそのパッケージは読まれない(S11 と同じ)。
- **`dependency_body_unread`**: 「サブクラス」の問題ではなく、本体を読んでいない依存から、根のオーバーライドを呼ぶ辺(**呼び出し元**)が無いという別の限界。依存は根を継承できないので、前提は崩れない。閉じた世界の前提を入れる前後でも変わらない。
- **条件つき import**: 選ばれなかった設定のファイルが根のパッケージにあれば、根のファイルとして読まれる(S3)。依存の選ばれなかった設定は読まないが、依存は根を継承しない(循環の依存は S6 に入る)。
- **ジェネレータのコードを `build/` の下(最上位)に出す場合**: `build/` は `_skipped` で読まないが、そのコードは `import` されないので、そこにサブクラスがあっても元々実行されるコードではない。調べていない。

## 3. 読んだのに前提が崩れる場合(実装の問題、前提そのものではない)

### B1. `-C` が複数パッケージの親のとき、別パッケージのサブクラスが候補に入らない(S11 の `-C packages`)

`iface`(根)と `impl`(`iface` に依存、`Sub extends Base`)を `-C packages` で一緒に読むと、`Sub` は読まれる(`type` の行に `Sub` が `Base` のサブタイプとして出る)のに、`Base.go` の `candidates` に `Sub.go` が入らない。旧は `dynamic`・候補 `[Base.go]` の 1 つ(`dynamic_dispatch` の注は付く)で、今は static。**finding 無し、注も無し**。疑う原因は、`impl` を解決する分析のコンテキストが別なので、`Sub` の `Base` が `candidates` の `s.element == start`(`program.dart:143`)と別のオブジェクトになること(未確認)。前提の問題ではなく、旧でも辺が消えていたもの(ただし注は付いていた)。別タスクで直す。

### B2. `--body-replaced` の依存のクラスが根のクラスに数えられる

`extract.dart:248` の `_Index(prog).library(lib)` は `dep` を渡さないので false で、`_type` が `rootClasses` に入れる(S5 の IR が static)。依存のクラスは、読んでいない別の依存からサブクラスにされうるので、前提が成り立たない。`dep: true` を渡すのが直し(別タスク)。

## 4. 出力で言う案

案の評価で見るもの: 決定的か(命令と読んだファイルだけから決まるか)、uncertainty や注の数がどれだけ増えるか、`benchcmp` の分類に効くか。

`benchcmp` の分類は、行の finding 自身の `uncertainties` の種類(`foundKinds`)と、行の関数から呼ばれる fixture の関数にある uncertainty(`uncertainFor`)だけを見る(`scripts/benchcmp/result.go`)。**summary や stderr の注は読まない**。見逃しの行は、その関数に uncertainty があれば `uncertain_miss`、なければ `silent_miss` になる。`match_caveat` は ratchet で判定しない(`ratchet_base.go`)。

### 案 A1: 前提で static にした呼び出しすべてに uncertainty を出す(新しい kind、例 `closed_world_assumed`)

- 決定的か: はい(静的な判断だけ)。
- 数: 上の 810 件に付く。rivus 自身の解析で、program の uncertainty は 1340 → 約 2150(+60%)。旧の `dynamic_dispatch`(`mixed`)の 810 件が、別の kind に置き換わる形。kind が増えるので `kinds.go`、`docs`、スキーマ、`classify_dart_shapes_test.go` の形が増える。
- `benchcmp`: finding がこの呼び出しを通ると `match_caveat` になる。52eac892 の変更は、match 102 → 116、match_caveat 31 → 17(14 行)で、この 14 行が戻る(今の値は未測定)。見逃しは `uncertain_miss` になるので、サイレントな見逃しは出ない。
- 弱点: ほとんどの呼び出しは前提が成り立っているので、注が多すぎて意味が薄くなる(旧の `dynamic_dispatch` の問題に戻る)。

### 案 A2: 前提が崩れうると extractor が知っているときだけ、A1 の注を出す

- 条件(extractor が命令とファイルから決める): `tests_skipped.files > 0`(`-tests` なし)、`skipped_dirs` がある、`unread` の `load_error` がある、`dependency_not_allowed` で拒否した依存がある、`--no-deps`、`--body-replaced`、`part` の `load_error`(S2a)、`-C` の外の `--allow-deps-under`。
- 決定的か: はい。ただし条件の一部(テストがあるか)は「読んでいないファイルがディスクにあるか」で、読んだファイルだけからは決まらず、`-C` のディレクトリの内容にも依存する。
- 数: ふつうのパッケージは `test/` があるので、条件が常に真になり、A1 と同じ数になる(rivus 自身も `tests_skipped.files = 32`)。`test/` の無いパッケージだけが減る。
- `benchcmp`: bench の fixture に `test/` があるかは未確認(sandbox から bench が読めない)。無ければ今の分類のまま、あれば A1 と同じ。
- 小さな改良 A3: 読まなかったファイルを、構文だけ(解決しない)で調べ、根のクラスの名前を `extends` / `implements` / `with` / `on` に書いているものがあるときだけ条件を真にする。名前だけの判断なので過剰に出る方に寄り、`test/` のうちモックを作っているものだけが引っかかる。S11 や S12 のようにディスクに無い・読まない対象は見えない。

### 案 B: summary に注を出す(呼び出しには何も付けない)

- 内容の例: 「根のクラスのインスタンスメンバの呼び出し 810 件は、読んだコードにしかサブクラスが無いと仮定して直接の呼び出しにした。読まなかったもの: test 32 ファイル、…」。出す条件は A2 と同じものを使うか、常に出す。
- 決定的か: はい。
- 数: uncertainty は増えない(summary に 1 行)。
- `benchcmp`: 効かない(読まない)。分類は今のまま。見逃しは `silent_miss` のままで、利用者が summary を読まないと気づけない。S2a・S11 のように今は何も言っていない場合に、少なくとも「前提を使った」と「読まなかったもの」が 1 か所で分かる。

### 案 C: 前提を使わない(52eac892 を戻す)

- 決定的か: はい。
- 数: 810 件(rivus 自身)が dynamic に戻る。`dynamic_dispatch`(候補 1)が 1174 → 1984。
- `benchcmp`: bench の 14 行が `match_caveat` に戻る(match 116 → 102)。`baseline.json` の更新が要る。サイレントな見逃しは出なくなる(`uncertain_miss`)。
- 52eac892 が直そうとした「候補 1 つなのに注が付く」問題が戻る。

### 案 D: 前提を、言語で閉じていると証明できるクラスだけに狭める

- static にするのは、`_` で始まる(ライブラリの外から名前が書けない)クラス、`final` / `sealed` / `enum` / extension type、など。`final` と `sealed` は、同じライブラリの外からはサブクラスにできない。ただし同じライブラリの `part`(S2a)の中は別。
- 決定的か: はい(宣言だけから決まる)。
- 数: rivus 自身の 810 件のうち、`_` のクラスは 75 件(9%)。`final` / `sealed` はこのコードに無い。残る約 735 件が dynamic に戻るので、C に近い。ふつうのアプリのコードは `final class` をあまり書かない。
- `benchcmp`: bench の 14 行のうち何行が残るかは未測定。残らない行は `match_caveat` に戻る。
- `part` を読めていないとき(S2a)は、`_` のクラスも別のライブラリの `part` にサブクラスがありうるので、`part` の `load_error` があるときは使わない、が要る。

### 案 E: 前提を使い、条件が崩れる証拠(読んだファイルの中のもの)だけを注にする

- すでに読んでいるものから決められる範囲は小さい。S2a(`part` の `load_error`)、S8(`unread`)、S6 の `dependency_not_allowed` は、extractor が `load_error` として出している。これらは A2 の条件の一部で、A2 のうち、**ディスクの内容に頼らない条件**だけを使う形。S4(テスト)と S11(兄弟パッケージ)は含まれない。
- 決定的か: はい(読んだファイルと命令だけ)。
- 数: A2 より少ない(テストがあるだけでは付かない)。

### 比較

| 案 | 決定的か | 数(rivus 自身、+/−) | `benchcmp` | S2a | S4 | S11 | S12 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | はい | +810 | 14 行が `match_caveat` に戻る | 言える | 言える | 言える | 言える |
| A2 | はい(ディスクの内容に依存) | ふつう +810(`test/` がある) | A1 に近い | 言える | 言える | 言えない | 言えない |
| B | はい | 0(summary に 1 行) | 効かない | 言える | 言える | 言える(「使った」と言う) | 言える(同左) |
| C | はい | +810 | 14 行が戻る | 言える | 言える | 言える | 言える |
| D | はい | 約 +735 | 未測定(C に近い) | `part` で外す | 言える | 言える | 言える |
| E | はい | A2 より少ない | 未測定 | 言える | 言えない | 言えない | 言えない |

「言える」は、その場合でも出力のどこかに注または dynamic の `candidates` が出る、という意味。B は呼び出しではなく summary で言うだけで、結果には付かない。

## 5. 別タスクの候補(この調査ではやらない)

- B1: `candidates` が別の分析コンテキストのサブクラスを落とす(`-C` が複数パッケージの親のとき)。前提と無関係に辺が消えていて、旧は注が付いていたので、52eac892 で「注も消える」ものになった。
- B2: `--body-replaced` の依存のクラスを根のクラスに数えない(`_Index(prog, dep: true).library(lib)`)。
- S2a: `part` の `Target of URI hasn't been generated` を、`summary.unread` に出す(今は `load_errors` にだけある)。
- S2c の隠しディレクトリの `part`: 依存として読むと、そのコードの sink が finding に出ない(今回は、この点の確認だけで、原因は調べていない)。

## 6. 実装した案 B と案 E(2026-12-06)

ユーザーが選んだ案 B と案 E を実装した。

- **案 B(`summary.closed_world`):** 前提で static にした呼び出し(IR の `callee.closed_world`)の件数と、読まなかったもの(読まなかった test のファイル数、`skipped_dirs`、`unread`、拒否した依存、`--no-deps`、`--body-replaced`、選ばれなかった設定のファイル)を並べた注。件数が 0 なら出さない。数は入力と指定したフラグだけから決まる。
- **案 E(`closed_world_assumed`):** 読んだファイルと命令の中に前提が崩れる証拠があるときだけ、前提で static にした呼び出し(`callee.closed_world_doubt`)に付く uncertainty(`attributable_to: target`)。証拠は、無い `part`(`part_not_read`)、無いか古い `package_config.json`、`dependency_not_allowed` で拒否した依存、**選ばれなかった設定のファイルを読めなかった条件つきの import**(`conditional_import_not_read`、下)。テストがあるだけ(S4)や兄弟パッケージ(S11)では付けない。
- IR は `rivus.ir/2`(`callee` に `closed_world`、`closed_world_doubt`)、結果は `rivus.result/8`。(版は実装した 2026-12-06 の時点のもの。IR はそのあと #965 で `rivus.ir/3` に上がった。今の版は `internal/ir/ir.go` の `SchemaVersion` を見る。)

### 条件つきの import(S3 の続き)

`import 'impl.dart' if (dart.library.html) 'impl_web.dart'` で、選ばれなかった設定のファイル `impl_web.dart` にサブクラスがあるとき。入力は小さな Dart パッケージ(`Base.go` が sink に届く、`main.dart` が `pick().go(source())`、サブクラス `Sub` は `impl_web.dart` だけにある)。解析は `dart.library.html` が偽の環境で、`impl.dart`(サブクラス無し)が選ばれる。

| 選ばれなかったファイルの場所 | 読まれるか | 前提(今まで) | サブクラスの辺 | 今 |
| --- | --- | --- | --- | --- |
| `lib/impl_web.dart` | 読まれる(根のファイル) | dynamic(候補 2) | あり、finding あり | 変わらない(前提を使わない) |
| `lib/.gen/impl_web.dart`(隠しディレクトリ) | 読まれない | static | **黙って消える**(`summary.skipped_dirs` はある) | `conditional_import_not_read` が証拠になり、呼び出しに `closed_world_assumed` |
| `build/impl_web.dart`(最上位の `build`) | 読まれない | static | 黙って消える | 同上 |
| `test/impl_web.dart`(`../test/...` で import) | 読まれない(`-tests` なし) | static | 黙って消える(`tests_skipped` はある) | 同上 |
| ファイルが無い | — | static | 黙って消える。**何も言わない**(`load_errors` も空) | 同上 |
| 選ばれた設定にサブクラス、選ばれなかった方は `lib/` | 両方読まれる | dynamic | あり | 変わらない |

つまり、`lib/` の外・`skipped_dirs` の下・無いファイルでは、サブクラスが抜けて何も言わなかった(隠しディレクトリとテストは件数だけ別の所で言っていた)。そこで、条件つきの import の設定の URI を、読んだプロジェクトのファイルの `import` / `export` から調べ、読んだファイルの集まりに無いものを証拠にした(`extract.dart` の `_unreadConfigurations`)。読んだ依存の中の条件つきの import は調べない(依存は根を継承しない)。

## 7. `classKey` の時間(2026-12-06)

#829(5fb23970)で `Program.candidates` が、`classes` × `allSupertypes` の比較ごとに `classKey`(`typeId` の文字列を組み立てる)を呼ぶようになった。大きなプロジェクトで遅くならないかを、rivus 自身の `extractor/dart` で測った。

- 旧: 1906d20e(#829 の 1 つ前)の `extractor/dart`、新: 68f52d68(#829 のマージ)の同じもの。どちらも `dart compile exe bin/rivus_dart.dart` で作った。
- コマンド: `rd-<旧|新> --no-deps <68f52d68 の extractor/dart>`(extractor を直接動かす。`rivus analyze` を通さないので `-numeric-taint` などのフラグは関係しない)。旧・新を交互に 3 回ずつ、`HOME` は一時ディレクトリ。

| | 1 回目 | 2 回目 | 3 回目 | 中央値 |
| --- | --- | --- | --- | --- |
| 旧 | 1.96 s | 1.42 s | 1.48 s | **1.48 s** |
| 新 | 1.46 s | 1.44 s | 1.48 s | **1.46 s** |

- 差は -1%(誤差の範囲)。10% の基準を超えないので、キャッシュは足さない。旧の 1 回目 1.96 s は、最初の実行で遅かった外れ値。
- 出力(IR)は旧・新でバイト単位で同じ(4,037,710 バイト、`cmp` が一致)。
