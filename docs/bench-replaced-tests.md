# rivus-bench で置き換えられる既存のテストの一覧

rivus-bench より前からある、正解つきのテストを全部挙げ、rivus-bench の行で置き換えられるかを決めた一覧(2026-12-08、rivus-bench は v0.9.0 で調べた。同じ日に、今の main の rivus-bench v0.12.0 と、Dart の litcells の変更(005dc720、G18 の K3・K4・M)に合わせて確かめ直した。下の「v0.12.0 での確かめ直し」)。置き換えられるものを消す PR は、この一覧に従う。

## 決め方

「消す」は、次の全部を満たすときだけ:

1. 同じ言語・同じ形で、同じ結果(流れる・流れない・注のある見逃し)を正解に持つ rivus-bench の行がある。
2. その行が CI のラチェット(`scripts/bench/baseline.json`、`baseline-default.json`、`combos-baseline.json`、`calls-baseline.json`)で守られ、数が悪くなれば CI が落ちる。
3. そのテストにしか無い確かめ(uncertainty の `kind`・`detail`、出力形式、内部の単体、規模、プロジェクトに似せた形、実行で裏づけた正解など)を含まない。

テスト関数の一部だけが置き換えられるなら「一部消す」(消すのはそのケースだけ)。迷えば「残す」。

## 結論

| 区分 | 消す | 一部消す | 残す |
| --- | --- | --- | --- |
| Go の case(`testdata/go/cases` 62 dir と、読むテスト) | 0 | 3 テスト(4 関数: `overwrite` の `SourceLaterF` `ClosureAfterF`、`constidx` の `KeyF`、`funcvalue` の `Literal`。C 系 7 関数を残すユーザーの決めの後) | それ以外すべて |
| Dart(`testdata/dart/cases` 12 dir、`numeric`、`dart-curated`、`cmd/rivus/dart_*_test.go`) | 1 ファイル(`dart_exttype_ctor_test.go`) | 8(case 7 dir と `dart_callable_test.go` の `direct`) | それ以外すべて |
| zoo(`testdata/zoo*`、`zoo_*_test.go`) | 0 | 0 | すべて |
| それ以外(curated・gcp・scale・dogfood・`internal/**`・`scripts/**`・`extractor/**`) | 0 | 0 | すべて |

消せるものは少ない。理由:

- rivus-bench の行は、1 構文ずつの fixture で「source から sink に流れるか」と「注があるか」だけを比べる。sanitizer、rules の source・sink、uncertainty の `kind`・`detail`、path の中身、実行で裏づけた正解(zoo の vuln / fixed / decoy)は見ない。
- ラチェットが守るのは、言語ごとの分類の数(`silent_miss`・`false_positive`・`match`・`match_caveat`)。「流れない」行(`ctrl-*`)が壊れて注つきの誤検出(`uncertain_false_positive`)になっても `false_positive` は増えず、CI は落ちない。旧テストは finding が 1 つでもあれば落ちる。そのため「流れない」側のテストを消すと、守りが少し弱くなる(判断が要る。下の「判断が要る所」)。

## 判断が要る所

1. 「流れない」側(C 系)の置き換え。`ArrayCopyC` `MethodValueC` `RangeC` `AmpC` `ClosureC` `KeyC` `NilRecvC` の 7 関数。上のとおりラチェットが `uncertain_false_positive` を見ないので、消すと守りが弱まる。厳密には条件 2 を満たさない。
2. `funcvalue` の `ThroughParameter` は名前つきの関数を渡す形で、bench は閉包を渡す形。完全な同形ではない。
3. `dart_exttype_ctor_test.go` は `unmodeled_library_call` が出ないことも見ている。bench の行が注なしの `match` であることで足りるとみなして「消す」にしたが、重く見るなら「一部消す」。
4. Dart の litcells の bench 行の現在の分類(`match` か `match_caveat` か)と、seqorder の `awaitForTwiceU` の形は、細かく確かめていない。消す PR で `rows.tsv` を見て確かめる。

## ユーザーの決め(2026-12-08)

1. 「流れない」側(C 系)の旧テスト 7 関数(`ArrayCopyC` `MethodValueC` `RangeC` `AmpC` `ClosureC` `KeyC` `NilRecvC`)は**残す**。ラチェットが `uncertain_false_positive` を守らないので、消すと守りが弱まる(上の「判断が要る所」の 1)。下の表で「消せる」とある C 系も、この決めで残す。
2. ラチェットで守られる「流れる」側の関数と、Dart の「一部消す」「消す」を消す(PR 2)。消すときに bench 行の今の分類を `rows.tsv` で確かめ、守られていない行に当たるものは残す。`funcvalue` の `ThroughParameter` は名前つきの関数を渡す形で bench と同形でないので残す。

## PR 2 で消したもの

bench 行の分類は、rivus-bench v0.9.0 に対して `make bench-flow`(`-numeric-taint` つきと既定のフラグ。Go と Dart)を走らせ、`rows.tsv` で確かめた。どの行も `flow: true` の `match`(注なし)で、ラチェットの `match` の数に入る。

- Go: `overwrite` の `SourceLaterF`(`unaryexpr--amp` `amp-alias-string`)と `ClosureAfterF`(`funclit--closure` `capture-by-reference-string`)、`constidx` の `KeyF`(`keyvalueexpr--index` `index-key-string`)、`funcvalue` の `Literal`(`functype--param` `param-call-string`、`funclit--immediate` `immediate-arg-string`)。期待する流れの一覧(`overwrite_test.go`、`constidx_test.go`)からも外した。
- Dart: `testdata/dart/cases/litcells` の `ifThenN` `ifSkipN` `ifCaseN` `nullAwareN` `forThreeN` `forInN` `awaitForN` `forPatternN`(`ifelement--if` `ifel-then`/`ifel-skip`、`ifelement--case` `case-bind`、`nullawareelement` `null-aware-elem`、`forelement--for-3` `for-3-body`、`forelement--for-in` `for-in-elem`、`forelement--await-for` `await-for-elem`、`forelement--for-pattern` `for-pattern-bind`、どれも `match`)と、それだけが使う `gen`。`dart_exttype_ctor_test.go` は全部(`extensiontypedeclaration` `extension-type-arg`)。

一覧で「一部消す」とした残りの Dart(`implicitcallref`、`implicitcalls`、`interpb`、`seqorder`、`stdcallbacks`、`syncstariter`、`dart_callable_test.go` の `direct`)は、この PR では消さずに残した。理由: 呼び出しの辺の検査は `calls-baseline.json` が数でしか守らない、`stringinterpolation` の行は `implicit_reported`、`seqorder` の行は `match_caveat`(注の位置を見る旧テストは別)、`direct` は bench が結果を sink する形で、旧テストは呼ばれた側の中の sink を見る、と同形と言い切れないため。同形と確かめられたら、別の変更で消す。

## CI の時間とカバレッジ

- 変更前の CI(main、2026-12-08 の実行): test のシャード 4 つが並んで 263〜392 秒(最も遅いのが全体を決める)、bench-flow(go)232 秒、bench-combos(rust)300 秒。
- 消せるものは Go の 4 関数と Dart の 8 関数・1 ファイルで、どれも数秒に満たない。CI の時間は、測れるほどは変わらない見込み(PR 2 の後の実測は、PR 2 の本文に書く)。
- 変更前のカバレッジ(`go test -short -count=1 -coverprofile ./...`、sandbox の中): 全体 68.2%。PR 2 の後も 68.2%(Dart のテストは RIVUS_DART 無しで skip されるので、この数には入らない)。

## v0.12.0 での確かめ直し

調べた版は v0.9.0 だったので、今の main(`scripts/bench/rivus-bench.version` の v0.12.0)で確かめた。

- Go: `BENCH_LANGS=go` で `make bench-flow`(`-numeric-taint` つき)を v0.12.0 に対して走らせ、PR 2 で消した Go の行(`amp-alias-string` `capture-by-reference-string` `index-key-string` `param-call-string` `immediate-arg-string`)が、どれも `flow: true` の `match` のままであることを `rows.tsv` で見た。
- Dart: 消した行の id(`ifel-then` `ifel-skip` `case-bind` `null-aware-elem` `for-3-body` `for-in-elem` `await-for-elem` `for-pattern-bind` `extension-type-arg`)は、v0.12.0 の `truth/dart/` に今もある。`await-for-elem` は `forelement--await-for` のほかに `foreachpartswithdeclaration` にもある。sandbox では Dart を走らせられなかったので、Dart の分類は測り直していない。005dc720 は Dart の 10 行を `match_caveat` から `match` に動かした(`baseline.json` の `match` 546→556、`baseline-default.json` の `match` 249→254)だけで、消した行は PR 2 の時点でもう `match` だった。残した Dart の「一部消す」のうち `seqorder` が `match_caveat` のままかは、同じ理由で測り直していない(消すときに `rows.tsv` で確かめる)。
- 「判断が要る所」の 4(litcells の行の分類)は、PR 2 で `rows.tsv` を見て確かめ済み。

## 各テストの判断

次の 4 つの節は、範囲を分けて調べた表。「理由と置き換える rivus-bench の fixture(行)」の列に、同じ形の fixture と行 id を書いてある。


---

## A: testdata/go/cases と、それを読むテストの棚卸し(読むだけの調査。この節を書いた時点の下調べで、リポジトリのファイルは変えていない)

### 前提(判断の物差し)

- 比べた rivus-bench: `rivus-bench`(fixtures/go と truth/go の `flow.jsonl`)。行 id は truth の `id`。string の行(`-string` / `ctrl-2`)は既定フラグの `baseline-default.json`、int の行(`ctrl-1` など)は `-numeric-taint` の `baseline.json` で守られる。
- ラチェットが判定するのは言語ごとの `silent_miss` / `false_positive` / `match` / `match_caveat` の数だけ(`scripts/benchcmp/README.md`、`baseline*.json` の欄はこの 4 つ)。そのため次の限界がある。
  - 「流れる」行が壊れる(`silent_miss` が増える、`match` が減る)のは守られる。
  - 「流れない」行(`ctrl-*`)が壊れて **注(uncertainty)つきの誤検出(`uncertain_false_positive`)になる**と、`false_positive` は増えず、ラチェットは落ちない。旧テストは「finding が 1 つでもあれば落ちる」ので、C 系(流れない)の旧テストを消すと、この分だけ守りが弱くなる。下の「一部消す」の C 系はこの点を承知で挙げている(要判断)。
  - `match_caveat` は数の一致だけで見るので、「この流れに注が付く / 付かない」を 1 本ずつ見るテスト(`container_element_imprecision` の有無、`dynamic_dispatch` など)は bench では守れない。
- `internal/taint/seqmark.go`・`seqdrop.go` はテスト専用のヘルパーではなく**本番コード**(`seqdrop.go` は `engine_finding.go` が使い、`seqmark.go` の `seqMark` は `result.go` の `Uncertainty.seq` が持つ)。消せない。
- 旧 case は `lib.Source()` / `lib.Sink()` と `testdata/go/rules.yaml` の行を使い、bench は harness の `sourceString()` / `sinkString()` を使う。流れの有無だけを見る形では同じ扱いにした。
- 1 つの case dir を複数のテスト(`cmd/rivus/cli_test.go`、`internal/sites`、`internal/frontend/goir` など)が読むものは、1 つのテストを消しても dir は残る。

### 結果の表

| 対象(テスト関数/ファイル/ケースdir) | 判断(消す/一部消す/残す) | 理由と置き換える rivus-bench の fixture(行) |
| --- | --- | --- |
| **cellorder** / `TestCellReadDoesNotSeeLaterWrite`(cellorder_test.go) | 一部消す | 同じ形で同じ結果の bench 行がある関数だけ消せる: `ArrayCopyC` = `compositelit--array` の `ctrl-2`(`b := a` のあとに `a[0] = source`、`b` を読む。流れない)、`MethodValueC` = `selectorexpr--method-value` の `ctrl-2`(メソッド値を作ったあとに受け手を書く)、`RangeC` = `rangestmt--array` の `ctrl-2`(range が配列のコピーを回る)。いずれも流れない側なので、`uncertain_false_positive` に落ちても気づけない点に注意(上の限界)。残す: `ArrayCopyF`/`MethodValueF`/`LoopCopyF`/`BranchF`/`BranchC`/`EscapedF`/`GoroutineF`/`CapturedF`/`AddrWriteC`/`AddrWriteF`(bench に同じ形が無い。bench の F 行は書き込みが逆向きで形が違う) |
| **overwrite** / `TestCellReadDoesNotSeeOverwrittenWrite`(overwrite_test.go) | 一部消す | 消せる: `AmpC` = `unaryexpr--amp` の `ctrl-2`(`x := source; p := &x; x = "k"; *p`)、`SourceLaterF` = `unaryexpr--amp` の `amp-alias-string`(`p := &x` のあとに `x = source`)、`ClosureC` = `funclit--closure` の `ctrl-2`(閉包を作ったあとに捕まえた変数を上書き)、`ClosureAfterF` = `funclit--closure` の `capture-by-reference-string`。残す: `FieldC`/`FieldF`/`WholeC`(構造体のフィールドの上書き)、`BothBranchesC`/`BranchF`/`LoopC`/`LoopF`/`LoopBodyF`、`EscapedF`/`AfterF`/`PartF`/`AmpF`、`ClosureF`/`ClosureTwiceF`/`ClosureWritesF`/`ClosureEscapesF`/`ClosureGoF`/`ClosureBranchF`/`ClosureLoopF`(bench に同じ形が無い)。C 系は上の限界あり |
| **constidx** / `TestConstantIndexesAreToldApart`(constidx_test.go) | 一部消す | 消せる: `KeyC` = `keyvalueexpr--index` の `ctrl-2`(`[]string{2: "c10", 0: source}` の `s[2]`。流れない)と `KeyF` = 同 fixture の `index-key-string`。ほかの 24 関数(サブスライス、引数で渡す、可変長、`append`、`sort.Slice`、定数でない添字、範囲外の定数など)は bench の `sliceexpr--*`/`compositelit--slice` が形も読み方も違い(bench は `rt.D()` で読み先を選ぶ)、同じ結果を守る行が無いので残す。C 系は上の限界あり |
| **nilselect** / `TestNilChannelSelectCaseNotChosen`(nilselect_test.go) | 一部消す | 消せるのは `NilRecvC` のみ: `commclause--nil-channel` の `ctrl-2`(`var none chan string` の `case v := <-none:` の本体の `source`。流れない。既定フラグの string 行)。`scripts/bench/false-positives-go.md` が「既定のフラグでも効くか」をこのテストに任せていたが、いまは bench に string の `ctrl-2` があり `baseline-default.json` が守る。`OtherRecvF` は bench の `nil-other-string`(source が `ch` に送られる側)と形が違う。`AssignedF`/`AddrF`/`NilDefaultC`(過大近似を固定する)は bench に無いので残す。C 系は上の限界あり |
| **recover** / `TestRecoverGetsThePanicValue`(recover_test.go) | 一部消す(実質は残す) | `Direct` = `deferstmt--panic` の `panic-value-string`(`panic(a)` と、defer した閉包の `recover().(string)`)だけが同形。`FromCallee`/`Named`/`SinkInClosure`/`Indirect`/`NoPanic`/`OtherGoroutine` は bench に無い(`deferstmt--recover-indirect` の `indirect-recover` は「流れる」で、旧 `Indirect`(流れない)と結果が逆)。さらにテスト本体が `unsupported_construct`(`recover():` の detail、`Recoverer`、`Given$1`)を見るので、テスト関数は残す |
| **funcvalue** / `TestFunctionValues`(cases_test.go) | 一部消す(要判断) | `ThroughParameter`/`Literal`(関数値を引数で渡して、受けた側で呼ぶ)は `functype--param` の `param-call-string`(閉包を `apply(f, x)` に渡す)と `funclit--immediate` の `immediate-arg-string` で近い形が守られる。ただし `ThroughParameter` は名前つきの関数を渡す形で、厳密な同一ではない。`Chosen`(実行時に `constant` か `id` を選ぶ)は bench に無い(`callexpr--func-value` の `flowPick` は固定の関数値)ので、case は残す。不安なら残す |
| **intra** / `TestIntra`(cases_test.go) | 残す | `Concat` は `binaryexpr--plus` の `left-string`、`Append` は `callexpr--builtin` の `builtin-append-string` など、形の近い行はあるが、case は `lib.Sanitize`(`Reassign`/`Sanitized`/`SanitizedOnOneBranch`)、`strings.ToUpper`/`Join`/`fmt.Sprintf` のモデル、`len`・比較が何も運ばないこと、`@sink(none)` の対照を 1 つの checkCase(パッケージ全体の finding の集合)で見る。bench には sanitizer も標準ライブラリのモデルも無い。cli_test.go、categories_test.go も読む |
| **inter** / `TestInter`、`TestDispatchIsRecordedWithCandidates`、`TestDispatchWithOneCandidateStaysMixed`、`TestBudgetCutsAFunctionShortAndRecordsIt`、`TestTimeoutStopsTheRunAndSaysSo`(cases_test.go) | 残す | 流れの部分(`Pass`/`DeepChain`/`Closure` など)は `callexpr--function`・`funclit--closure` 等と近いが、sanitizer(`Wrapper`/`CrossPackageSanitized`)、パッケージをまたぐ呼び、再帰・相互再帰、package 変数、`dynamic_dispatch` の `Candidates` と `AttributableTo`、予算と時間切れの `depth_limit` を見る。bench に無い。helper_test.go、limits_test.go、summarydump_test.go、cli_test.go も読む |
| **heap** / `TestHeap`、`TestUnmodeledCallIsRecordedOnThePath`(cases_test.go) | 残す | `strings.ToValidUTF8`(未モデルの呼び)の `unmodeled_library_call`、`NumberStopsTaint`、`PureFunctionsDoNotPropagate`、`encoding/json` への書き込み、レシーバに捕まえた変数の 20 種ほどの形(`Captured*`)を 1 つの checkCase で固定する。bench に同じ形が無い。unsupported_test.go、bigoffset_test.go、cli_test.go も読む |
| **uncertain** / `TestUncertain`、`TestPathUncertaintyKinds`、`TestGlobalVarNoteListsTheWriters`、`TestDispatchWithoutImplementationIsRivusToImprove`(cases_test.go) | 残す | 経路の注の種類(`concurrency`/`container_element_imprecision`/`global_var`/`reflection`)と `AttributableTo`、`Candidates`、detail の文言を見る。bench は注の有無を数でしか見ない。graph 系、`depuncertain_test.go`、`sharedstate_test.go`、`scripts/benchcmp` のテストも読む |
| **guard** / `TestGuard`、`TestConditionalNode*`、`TestEarlyReturnIsNotAConditionalNode`、`TestTooManyGuardsAreDropped...`、`TestProvenance*`(cases_test.go)、guard/provenance.go | 残す | ガード・sanitizer・`ConditionalNodes`・`Provenance`・`guard_limit` の出力の中身を見るテスト。bench に sanitizer も出力の形も無い。helper_test.go、bigoffset_test.go も読む |
| **guarddup** / `TestGuardOfElementInTwoCells`、**guardnear** / `TestGuardsNearAnUnguardedHop`、**guardreapply** / `TestGuardsBeyondAnUnguardedHop`(cases_test.go) | 残す | ガード(条件つき sanitizer)の決まり方を見る checkCase。bench に sanitizer の行が無い |
| **dispatch** / `TestDispatchIsNarrowedByTheTypeTheCallerPassed`(cases_test.go)。scalecmp/gen_test.go も読む | 残す | 呼び手が作った具体型だけが呼ばれる絞り込み(`Serve` は流れない、`CLI` は流れる)、`pick()` で型が分からないときに全実装が残る形、グローバルなインターフェース変数は bench に無い。`PtrRecv`/`ValRecv`/`MethodValue` は `callexpr--interface-method`・`selectorexpr--method-value` に近いが、同じテスト内に絞り込みの対照があるので残す |
| **exactrecv** / `TestExactReceiverHasNoDispatch`(exactrecv_test.go)、cases_test.go の `TestSinkBehindOwnInterfaceKeepsTheDispatchUncertainty` | 残す | flow の有無でなく `dynamic_dispatch` の注が付く / 付かないを 11 の形で見る。bench の match / match_caveat は数でしか守らない |
| **ownif** / `TestSinkBehindOwnInterface`、`TestSinkBehindOwnInterfaceKeepsTheDispatchUncertainty`、`TestFindingListsTheCategoriesOfRowsWithTheSamePositions`(cases_test.go) | 残す | プロジェクトのインターフェースに書いた sink 規則、`Categories` の出力。ルールの動作で bench の対象外 |
| **impl** / `TestImplementations`、`TestImplementationsStopAtTheLimit`(cases_test.go)。cli_test.go、goir_test.go、gossa/load_test.go も読む | 残す | インターフェースの sink 規則を実装へ展開する(`Expand` の上限、`Limited`)。ルールの動作 |
| **generics** / `TestGenerics`(cases_test.go) | 残す | 汎用関数・汎用型のメソッド・メソッド値の**本体の中の** sink(go/ssa が package なしで作る本体、#50)を見つける。bench の `indexexpr--generic-func`/`typespec--generic`/`indexlistexpr--*` は sink が呼び元の側にあり、本体の中の sink の検出は守られない |
| **funcsink** / `TestFunctionValueSinks`(cases_test.go)。internal/sites/sites_test.go も読む | 残す | 関数値が指す関数に規則(sink)が掛かる。ルールの動作 |
| **recvcond** / `TestWhenArgTypeOfAMethod`(cases_test.go) | 残す | `when_arg_type` と `recv: true` の数え方。ルールの動作 |
| **entry** / `TestEntryPoints`(cases_test.go)。graph_filter_test.go、graphq の filters_test.go、helper_test.go も読む | 残す | `kind: param` の source 規則(エントリーポイント)。bench は呼びの source だけ |
| **typealias** / `TestTypeAliasInRules`(cases_test.go)。goir/shadow_test.go も読む | 残す | 型の別名と規則の照合(ADR-083)。ルールの動作 |
| **dbsrc** / `TestDBSources`、`TestStoredDataBoundaryIsRecorded`(cases_test.go) | 残す | DB の読みを source にする規則と `stored_data_boundary` の注 |
| **sinkret** / `TestSinkOnlyRuleDoesNotMakeTheCallAModel`(cases_test.go) | 残す | sink だけの規則はモデルでないこと、`unmodeled_library_call` の symbol |
| **approx** / `TestApproximateFlowLeavesAnUncertaintyOnThePath`(cases_test.go)。scripts/ci/pages-build.sh も参照 | 残す | モデルの `approximate` が `model_approximation` の注と confidence になる。detail の文言まで見る |
| **callbacks** / `TestCallbackRowsApplyTheFunctionThatWasGiven`(cases_test.go)。cmd/rivus/zoo_callbacks_test.go も読む | 残す | モデルの `calls` の行と `assumed_call` の有無を見る |
| **nomodelcb** / `TestUnmodeledCallAssumesTheResultOfTheFunctionGiven`(cases_test.go) | 残す | 本体もモデルも無い関数に閉包を渡したときの `assumed_call` と、step がモデルの行を指さないこと |
| **writer** / `TestWriterContentIsNotTheWritersFields`(cases_test.go) | 残す | `io.Writer`・`bytes.Buffer`・`httptest` の標準ライブラリのモデル(書いた内容 `.content` と writer のフィールドを分ける)。bench に標準ライブラリの writer が無い |
| **sanitizeown** / `TestSanitizerOfAnInterfaceReadsTheImplementationsWithoutTheirResult`(cases_test.go) | 残す | インターフェースのメソッドの sanitizer 規則。bench に sanitizer が無い |
| **grpcsrv** / `TestGRPCServerModels`、**grpcunary** / `TestGRPCHandlersAreFoundFromTheGeneratedCode`、**grpcnogen** / `TestMissingGeneratedCodeIsReported`(cases_test.go)。grpcsrv は cli_test.go、unsupported_test.go も読む | 残す | gRPC のモデルと生成コードの検出。ルールの動作。`testdata/go/stubs/grpc` はこの 3 つ専用 |
| **mapkey** / `TestCaseMapKey`(cases_mapkey_test.go) | 残す | 定数キーの map の `container_element_imprecision` の F(注なし)/ U(注あり)を見る。`indexexpr--map`・`compositelit--map`・`exprstmt--builtin`(`delete`)の bench は形が違い、注の有無は 1 本ずつ守られない(`exprstmt--builtin` の `ctrl-2` は `uncertain_false_positive` のまま) |
| **mapkv** / `TestMapKeyAndValueApart`、`TestMapValueFindingIsTheCut`(mapkv_test.go) | 残す | zip の `FileHeader.Name`(組み込みの field source)をキーにする形、`access_path_truncated` の注。`rangestmt--map` の `map-key-string`/`map-value-string` は形が違う |
| **elemnote** / `TestContainerNoteOnlyWhereElementsAreNotToldApart`(elemnote_test.go) | 残す | 注(`container_element_imprecision`)の有無だけを見る。bench では守れない |
| **calleeelem** / `TestCandidatesOfElementsAndYield`(calleeelem_test.go)、**calleeloop** / `TestCandidatesOfLocalSlicesAndChannels`、`TestNotesOfLocalSlicesAndChannels`(calleeloop_test.go) | 残す | 関数値の呼びの候補の集合(`@calls(...)`)と注を見る。`calls-notes.md` も、この形を `TestCandidatesOfLocalSlicesAndChannels` で固定したと書く。calls の bench は行の辺の有無で、候補が過大でないことは守らない |
| **seqorder** / `TestSequenceUncertainties`、`TestGlobalWrittenByGoCalleeHasGlobalNote`(seqnotes_test.go)、`TestChanSendSets`、`TestChanSendSetsFromParams`、`TestChanSendSetsOfMarks`(seqchan_test.go)。dart_seqorder_test.go も読む | 残す | N / U の形で注が付く / 付かない、内部関数 `chanSendSets` の送りの数、注の mark を見る。`element-notes.md` もこの組を bench の代わりに明記している。`internal/taint/seqmark.go`・`seqdrop.go` は本番コードで消せない |
| **fieldsink** / `TestFieldSinksFindings`、`TestFieldSinksSayWhenTheFieldIsNotTold`(fieldsink_test.go) | 残す | フィールドを指す sink 規則と `field_imprecision`/`field_unresolved` の注と why の文言 |
| **variadicdst** / `TestFlowIntoVariadicDestination`(fieldsink_test.go) | 残す | モデルが可変長の宛先(`lib.ReadInto(&a, &b)`)に書く規則の動作。bench に同じモデルが無い(`callexpr--variadic` は普通の引数) |
| **closurebind** / `TestClosureBoundThroughContainers`、`TestAssumedCallOnlyWhereTheCallsDoNotBindIt`、`TestAssumedCallStaysWhenTheContainerLeaves`(closurebind_test.go) | 残す | φ・slice・map・channel を通る閉包の流れ(`Cond`/`Slice`/`Map`/`Chan`/`Loop`)は bench に同じ形が無く、加えて `assumed_call` の有無を関数ごとに見る |
| **capcell** / `TestCapturedValuesCarriedByTheClosure`、`TestAssumedCallOfACarriedClosure`、`TestNoCaptureUnboundWhereTheValueCarriesIt`(capcell_test.go)。dart_capcell_test.go も読む | 残す | 返す閉包・引数の閉包・range-over-func は `funclit--returned`/`rangestmt--func-iterator` に近いが、`NestedOtherField`(フィールドが混ざらない)、`WholeTainted`(`lib.FillAny`)、`HandedToLib`(`lib.Thunk`)を含み、`assumed_call` と `capture_unbound` の有無を見る |
| **capstop** / `TestCarriedClosureKeepsAssumedCallWhenTheCalleeStopped`、`TestCarriedClosureCase`(capstop_test.go) | 残す | 予算(`Budget: 100`)で打ち切られたときの `assumed_call` と `depth_limit`。bench に予算の指定が無い |
| **cbparam** / internal/sites/callback_test.go、cmd/rivus/callback_unresolved_test.go | 残す | コールバック引数の sites の出力(sites の形)。flow の bench の対象外 |
| **givensink**、**givensource** / internal/sites/sites_test.go | 残す | sites の出力 |
| **sites** / cmd の sites.go 系テスト(emptyinput、commands、graph_lang、nosourcessinks、flagsides、flaginfo、graph_test、cli_test)、internal/sites/sites_test.go | 残す | `rivus sites` の出力形式 `@literal`/`@dyn` など |
| **hello** / cmd の lang_test、extractorcheck_test、categories_test、unread_test、cli_test、gossa/load_test、goversion_test | 残す | 最小の Go プログラム。CLI・ロードの確認用で、flow の bench の対象外 |
| **illtyped** / cmd/rivus/unread_test.go の `TestUnreadPackagesAreTold` | 残す | 型エラーで読めなかった package の `summary.unread` と `missing_source`(出力形式)。`TestUnreadIsAbsentWhenEverythingBuilt` は hello を使う |
| **numeric** / unsupported_test.go、dart_numeric_test.go、**numnone**、**numrune** / unsupported_test.go | 残す | 数に変わった入力の `numeric_stop` の記録と数。bench は `numeric_stop` の件数を見ない |
| **lenshape** / `TestLenAndCapFindingsAreFixed`(lenshape_test.go)、**fmtlen** / `TestLenAndCapCarryWithNumericTaint`(lenflow_test.go) | 残す | `-numeric-taint` の有無で `len`/`cap` の流れが変わること、finding の位置の集合の固定。`fmt-string` など bench の行は文字列の `len` を使うが、フラグを切り替えた結果と `Control` の対照は bench では守れない |
| **globalshold** / `TestGlobalHoldsNothing`、`TestGlobalHoldsNothingIsRecorded`(globalshold_test.go) | 残す | 規則が「何も持たない」と言う package 変数(`os.Stderr`)、`global_holds_nothing` の注と `stats.dropped_globals` |
| **ptralias** / ptralias_test.go | 残す | Rust 用の aliasing を Go に付けたときの注。bench の対象外 |
| **reach** / reach_test.go | 残す | `Reachability` の出力(`main` から届くか) |
| **irshape** / internal/frontend/goir/goir_test.go、internal/irssa/irssa_test.go | 残す | IR と go/ssa の突き合わせ。flow の bench の対象外 |
| **paramshare**(19 個の package)/ cmd/rivus/paramshare_test.go、determinism_test.go | 残す | `kind: param` の source が呼び元に書き戻されないこと、`other_sources_count`、`offSourcePath`、`wrong` の記録。規則と出力の動作 |
| **stdcalls** / `TestCaseStdCalls`、`TestCaseStdCallsUnknownOperand`(cases_stdcalls_test.go) | 残す | `fmt`・`errors.Is`・`sort.Sort`・`sort.Slice` が呼ぶ**メソッドの中の** sink に届くこと、`any` 型の operand の `dynamic_dispatch` の注。bench の `fmt-string`/`errors-is`/`sort-sort` などは operand から結果への流れで、メソッドの中の sink は見ない |
| **stdcallsret** / `TestCaseStdCallsRet`(cases_stdcallsret_test.go) | 残す | メソッドが `lib.Source()` を返し、`Sprintf`/`Sprintln`/`Errorf`/`Fprintf`/`errors.Unwrap` の結果に出る向き(B)と、clean を返す流れない対照。bench の `fmt-string`/`fmt-error`/`errors-unwrap` は source が operand のフィールドにある向きで、逆向きの形が無い |
| **testdata/go/cases/\*(上に無い残り)** | — | 上の表で 62 の case dir を全部挙げた(approx、callbacks、calleeelem、calleeloop、capcell、capstop、cbparam、cellorder、closurebind、constidx、dbsrc、dispatch、elemnote、entry、exactrecv、fieldsink、fmtlen、funcsink、funcvalue、generics、givensink、givensource、globalshold、grpcnogen、grpcsrv、grpcunary、guard、guarddup、guardnear、guardreapply、heap、hello、illtyped、impl、inter、intra、irshape、lenshape、mapkey、mapkv、nilselect、nomodelcb、numeric、numnone、numrune、overwrite、ownif、paramshare、ptralias、reach、recover、recvcond、sanitizeown、seqorder、sinkret、sites、stdcalls、stdcallsret、typealias、uncertain、variadicdst、writer) |
| **testdata/go/lib/lib.go、rules.yaml、go.mod** | 残す | 全 case とその CLI テストの土台(`lib.Source`/`Sink`/`Sanitize` と規則)。`rules.yaml` は `cmd/rivus` のテストが `-rules rules.yaml` で直接読む。case を消すときは、その case だけが使う `lib` の関数と `rules.yaml` の行を一緒に整理する |
| **testdata/go/stubs/grpc**(go.mod の `replace`) | 残す | grpcsrv / grpcunary / grpcnogen だけが使う。この 3 つを消すまで残す |
| **testdata/go-unwrap** + cmd/rivus/unwrap_case_test.go の `TestUnwrapCasePutsAnUncertaintyAtACallWithNoCallee` | 残す | 本体の無い `u.Error()` の呼びの位置(`unwrap.go:18:13`)に `dynamic_dispatch`(`attributable_to: rivus`)が付くことと、`graph calls` が `unresolved: no_candidates` を出すこと。位置・種別・出力形式を見るもので、bench の行の比べに無い |
| **他の読み手**(`cmd/rivus` の cli_test、zoo_callbacks_test、graph_filter_test、graph_query_test、calls_implicit_g12_test、determinism_test、skill_examples_test 等、`internal/graphq`、`internal/graphdb`) | 残す | `analyze`/`graph` の出力形式、フィルタ、決定性、終了コード。bench に無い |

### 数の集計

- 消す(全部): 0
- 一部消す: 5(cellorder、overwrite、constidx、nilselect、funcvalue(要判断)。recover は実質残す) ※ C 系を残す決めの後は 3(overwrite、constidx、funcvalue)。
- 残す: 上の表の残り。case dir は 62 のうち、一部でも消せるのは 5。どれも dir 自体は残る(残りの関数のため)。
- 下調べの時点では、一部消す全体で消せるテスト関数は合計 12 前後(`ArrayCopyC` `MethodValueC` `RangeC` / `AmpC` `SourceLaterF` `ClosureC` `ClosureAfterF` / `KeyC` `KeyF` / `NilRecvC` / `ThroughParameter` `Literal`)。C 系 7 関数を残すユーザーの決め(上)の後は、消すのは `SourceLaterF` `ClosureAfterF` `KeyF` `Literal` の 4 関数で、一部消すテストは `overwrite` `constidx` `funcvalue` の 3 つ(`cellorder` と `nilselect` は C 系だけなので、そのまま残る)。

### いちばん不確かな所

1. 流れない側(C 系)の置き換え: bench の `ctrl-*` は、壊れて**注つきの誤検出**になっても `false_positive` が増えず、ラチェットが落ちない。旧テストは落ちる。cellorder の 3、overwrite の `AmpC`/`ClosureC`、constidx の `KeyC`、nilselect の `NilRecvC` は、この弱まりを許せる場合だけ消してよい。
2. funcvalue の `ThroughParameter`: 名前つき関数を渡す形と、bench の閉包を渡す形が完全に同じではない。
3. recover の `Direct` は同形だが、テスト関数が注も見るので、消すと関数ごと残る。

### rivus-bench に足してほしい形

「残す」のうち、**注や出力の形でなく、純粋な流れの有無**だけを守っていて、bench に同じ形が無いもの。足せば、旧テストの流れの部分を bench に移せる。

- セルの順序・上書き(cellorder / overwrite): 構造体のフィールドの上書き(`a.f = source; a.f = "k"; read a.f`、別のフィールドの上書き、構造体全体の再代入)、両方の分岐で上書き、ループの中で読みの前に上書き(`LoopC`)、アドレスが関数の外に出たあとの上書き(`EscapedF`)、閉包を goroutine で呼ぶ / 閉包を関数に渡す(`ClosureGoF`/`ClosureEscapesF`)、閉包を 2 回呼ぶ間の上書き(`ClosureTwiceF`)。
- 定数の添字(constidx): サブスライスの要素の書き込みと読み(`t := s[1:]; t[0]`)、関数に渡した配列の要素の読み書き(`get0(s)`、`set1(s, v)`)、サブスライスを返す・フィールドに持つ、可変長引数の位置、`append` の後の添字、`sort.Slice` のあと、範囲外の定数。
- nil チャネルの `select`(nilselect): チャネルが代入される / アドレスを取られる場合に本体が実行されうる形(`AssignedF`、`AddrF`)、nil チャネルと `default`(`NilDefaultC`)。
- `recover()`: panic が呼ばれた関数から上がる(`FromCallee`)、defer した名前つき関数が `recover()` する(`Named`)、panic が無い / 別の goroutine の panic のとき `recover()` が nil(`NoPanic`、`OtherGoroutine`)。
- 関数値: 実行時に 2 つの関数のどちらかが選ばれる呼び(`Chosen`)。
- インターフェースの絞り込み(dispatch): 呼び手が具体型を作って渡したとき、別の実装の sink へ流れない形(`Serve`)と、埋め込まれたフィールドから昇格したメソッドの sink(`Embedded`)。
- 閉包の置き場: slice・map・channel に入れて呼ぶ(`closurebind` の `Slice`/`Map`/`Chan`/`Loop`)、引数を捕まえて返す閉包(`makeReader`、2 段)、2 つの helper と goroutine を通して渡す閉包でフィールドが混ざらない形(`NestedOtherField`/`NestedSameField`)、`range` over func のイテレータの `yield` が別関数にある形。
- map のキーと値(mapkv): キーに書いたものは `range` のキーにだけ届き、`m[k]` の値と range の値には届かない形。
- 標準ライブラリが呼ぶメソッド: `String()`/`Error()`/`Unwrap()` が source を返して `Sprintf`/`Sprintln`/`Errorf`/`Fprintf`/`errors.Unwrap` の結果に出る向き(`stdcallsret`)、`fmt`/`errors.Is`/`sort.Sort`/`sort.Slice` が呼ぶメソッドの**中の** sink に届く向き(`stdcalls`)、clean を返す対照。
- 型引数: 汎用関数・汎用型のメソッド・メソッド値の**本体の中**に sink がある形(`generics`)。
- `len`/`cap` の数(lenshape): フィールドを持つ要素の slice の `len`、map の `len`、構造体の隣の clean なフィールドは流れない形。
- 標準ライブラリのモデル: `strings.ToUpper`/`TrimSpace`/`Join`、`fmt.Sprintf`、`[]byte` と `string` の相互変換(intra 側。bench に `strings.*` の行が `strings-map` だけ)、`io.Writer`/`bytes.Buffer`/`strings.Builder` に書いた内容(writer)。
- sanitizer(bench には無く、`intra`/`inter`/`guard*` が頼る): 通すと流れが止まる関数、片側の分岐だけで通す形、両側の分岐で通す形。これは「ルール」の機能なので、bench の方針として足すか別に決める必要がある。

---

## B-dart: Dart の旧 ground-truth テストと rivus-bench の対応

調べ方: 読むだけ(下調べの時点で、テストは走らせていない)。rivus-bench は `fixtures/dart/<構文>/fixture.dart` と `truth/dart/<構文>.{flow,calls}.jsonl` を直接読んで、形と期待結果を比べた。
ラチェットの守り方: `baseline.json` / `baseline-default.json`(Dart の `match`/`match_caveat`/`silent_miss`/`false_positive` の件数)、`calls-baseline.json`(`edge`/`implicit_edge`/`static_edge`/`silent_miss`/`extra` など)、`combos-baseline.json`。件数のラチェットなので、行を名指しで守るのではなく「その行が `match` / `match_caveat` のまま」であることを件数で守る。
bench の流れの行は 1 構文につき 1〜2 本の source -> sink で、finding のフィールド・path・kind・順序・件数は見ない。bench の list 系の行は `sink(l[0] + l[1])` のように両方の位置を sink に入れるので、「l[1] には流れない」型の区別は検査していない。

凡例: 消す / 一部消す(= テスト関数は残り、名前を挙げたケースだけ fixture から外せる) / 残す。

| 対象(テスト関数/ファイル/ケースdir) | 判断 | 理由と置き換える rivus-bench の fixture(行) |
| --- | --- | --- |
| `testdata/dart/cases/capcell` + `TestDartCapturedValuesCarriedByTheClosure` (dart_capcell_test.go) | 残す | 閉包が作った関数の外で呼ばれる形(返す / 引数で渡す / ローカル関数を渡す / 参照で書き込む)。`scripts/bench/capture-unbound.md` 1.3 節が「Dart の bench にこの形の行は無い」と明記。combos の `closure` 文脈(`closure.tmpl`)も作った場所で `ctxCl()` を呼ぶだけ。`capture_unbound` の uncertainty が出ないことも見ている |
| `testdata/dart/cases/closedcall` + `TestDartGraphCallsClosedWorld` (dart_calls_kind_test.go) | 残す | `rivus graph calls` の出力の `kind: interface` と候補数(出力形式)を見る。bench は辺の有無だけ |
| `testdata/dart/cases/elemidx` + `TestDartElementIndex` (dart_elemidx_test.go) | 残す | 40 ケース前後。リスト位置ごとのセルの区別(l[0] は流れ l[1] は流れない)は、bench の `listliteral`(`list-first/second-string`)・`indexexpression`・`assignmentexpression--index`・`listpattern`・`restpatternelement`・`spreadelement` がどれも両方の位置を sink に入れるので同じ検査にならない。insert/removeAt/sort/reverse/sublist/skip/setRange/alias/callee 越しの変更は bench に無い |
| `testdata/dart/cases/functype` + `TestDartGraphCallsFuncType` (dart_functype_test.go) | 残す | 関数型の部分型で呼び出し候補を絞る。出力は `graph calls` の候補集合の完全一致。bench の calls は辺の有無と `extra` 件数だけで、型で絞る形(`Object o = name; o as Op`、ジェネリクス、コンストラクタ)の fixture は無い |
| `testdata/dart/cases/implicitcallref` + `TestDartImplicitCallReference` (dart_implicit_call_ref_test.go) | 一部消す | 消せる: `echoN`(`final int Function(int) f = o; f(a)` -> sink)は `implicitcallreference` の `call-through-ref`(int, flow_call_through_ref 123:13 -> 127:3)と `call-through-ref-string`(string)と同形で、`match` 行。呼び出しの辺(`Box.call`、実行 80:14 と std-callback 82:9)も `calls.jsonl` にある。残す: `dropC` と `argN`/`argC`(引数で渡す)、`twoN`/`superN`(2 クラス・親クラスの候補)、`call$bound` の中間辺、`unresolved_callee` が無いこと、IR に `"op":"unsupported"` が無いこと(内部の形・uncertainty の検査) |
| `testdata/dart/cases/implicitcalls` + `TestDartGraphCallsImplicit` (dart_implicit_calls_test.go) | 一部消す | 消せる辺の検査: 既定コンストラクタ -> 親(`withclause`・`classtypealias`・`mixindeclaration` などの `super-ctor` 行、`static_edge` で守られる)、補間の `toString`(`stringinterpolation`・`interpolationexpression` の `tostring`)、定数パターンの `==`(`constantpattern` 35:16 `Num.==`)、関係パターンの `<`(`relationalpattern` 34:14 `Num.<`)、redirecting factory(`constructordeclaration--redirecting-factory` の `redirect-ctor`)、sync* の for-in(`blockfunctionbody--sync-star` 22:17、`yieldstatement--yield` 28:17 の `sync-star-iterate`)。残す: `lazy$init` の呼び出しが `no_candidates` の「呼び先なし」印で出ること(bench の `lazy-init` は `compilationunit`・`fielddeclaration`・`toplevelvariabledeclaration` の辺の期待で、「印が出る」形は見ない) |
| `testdata/dart/cases/interpb` + `TestDartInterpolationToStringResult` (dart_interpb_test.go) | 一部消す | 消せる: `heldY`(フィールドで持った値が `toString` 経由で文字列に入り sink)は `stringinterpolation` の `to-string` / `to-string-string`(`'tag$n'` を返す `toString`、`'v${o}'` -> sink)と同形で、`ctrl-1/2` が対照。残す: `returnedY`/`returnedN`(`toString` の本体が `source()` / 定数を返す。bench の `toString` は source を呼ばない)。`stdcalls-analyze.md` 290 行が根拠の記述 |
| `testdata/dart/cases/litcells` + `TestDartLiteralCells` (dart_litcells_test.go) | 一部消す | 消せる(同形の bench 行、注なしの `match` 行): `ifThenN`=`ifelement--if` `ifel-then(-string)` 82:40->83:3、`ifSkipN`=同 `ifel-skip(-string)`、`ifCaseN`=`ifelement--case` `case-bind`、`nullAwareN`=`nullawareelement` `null-aware-elem`、`forThreeN`=`forelement--for-3` `for-3-body`、`forInN`=`forelement--for-in` `for-in-elem`、`awaitForN`=`forelement--await-for` `await-for-elem`、`forPatternN`=`forelement--for-pattern` `for-pattern-bind`。caveats-dart.md の K1/K2 で `match_caveat` -> `match` に動いた行(rows.tsv で現在の class は未確認)。残す: `ifElseN`、`ifOtherC`(l[1] に流れない)、`forLaterN`、`forBeforeC`、`forInPhiN`、`forInPhiTwoU`、`passedU`・`capturedU`・`forThenElemU`・`writtenU`・`twoIfU`・`forDynamicU`(注が残る形。bench に同形無し) |
| `testdata/dart/cases/seqorder` + `TestDartSeqOrderNotes` (dart_seqorder_test.go) | 一部消す | 消せる: `yieldOnceN`=`yieldstatement--yield` `yield-value-string`(54:6 のローカル `sync*` 1 回 yield、`match`)、`listTwoU`=`forstatement--for-in` `forin-first/second`(`for (e in [source, 'c20'])`、`match_caveat` 6 行の F1)、`awaitForTwiceU`=`forstatement--await-for` `awaitfor-first/second`(`match_caveat`)、`yieldStarU`=`yieldstatement--yield-star` `yield-star-value`(`match_caveat` F2)。残す: 注の位置が 0:0 でないことの検査、`awaitForOnceN`・`listOneN`・`listVarOneN`・`yieldTwiceU`・`yieldLoopU`・`listAddU`・`listPassedU`・`listWrittenInLoopU`(bench に同形が無い) |
| `testdata/dart/cases/recvtype` + `TestDartGraphCallsReceiverType` (dart_recvtype_test.go) | 残す | `MA = Mid with A` の受け手の型で候補を絞る(getter・setter・演算子・index・cascade・関係パターン・オブジェクトパターン)。`calls-notes.md` 224 行が「bench の行は 1 行も動かない。bench に mixin のメンバを getter や演算子で呼ぶ形が無い」と明記。候補集合の完全一致 |
| `testdata/dart/cases/stdcallbacks` + `TestDartGraphCallsCoreCallbacks` (dart_stdcallbacks_test.go) | 一部消す | 消せる: `c_forEach`(閉包)=`functionexpression` の std-callback `List.forEach` 32:10->32:18、`c_ctorRef`(`map(Item.new).toList()`)=`constructorreference` の std-callback `Iterable.toList` 40:8->`Box`、`c_sortTearoff`=`functionreference` の std-callback `List.sort` 44:6->`cmp`(いずれも `implicit_edge` で守られる)。残す: `c_mapList`・`c_where`・`c_sortCb`・`c_tearoff`(`forEach(use)`)と `c_unknown`(`implicit_callee_unknown` の印。bench に同形無し)。候補がちょうど 1 つという検査は bench では `extra` の件数だけ |
| `testdata/dart/cases/syncstariter` + `TestDartGraphCallsSyncStar` (dart_syncstar_test.go) | 一部消す | 消せる: 「call 越しの for-in」(`in gen(a)`)=`blockfunctionbody--sync-star`・`yieldstatement--yield` の `sync-star-iterate`、`gen(a).toList()` の辺と `yield*` で渡す形の toList 側=`yieldstatement--yield-star` の std-callback `Iterable.toList`(`inner`/`outer`)。残す: 型付きローカル・引数で渡す・ローカル `sync*`・`yield*` の for-in、「呼び出し側には辺が無い」(否定の検査)、「知らない Iterable の for は呼び先なしの印」 |
| `testdata/dart/numeric` + `TestDartNumToIntFlowWithNumericTaint` (dart_numeric_test.go) | 残す | `int.parse(source()).toInt()` の `num.toInt` モデル。bench は `binaryexpression--slash` などで `toInt` を通るが、受け手の source が `int.parse` 経由の num という同形の行ではない(bench の source は int を返す)。flow だけなら置き換えられる可能性はあるが、`@sink(none)` の対照と `checkCuratedIROpts` の注釈形式なので保守的に残す |
| `testdata/dart-curated`(`TestCuratedDart` in bench_curated_test.go、dead_rows_test.go、scripts/ci/test.sh、split-check.sh が読む) | 残す | 閉包・コールバック・tear-off・Future/Stream・入れ子の精度ベンチ。`@nosink` の相互干渉(同じ helper を 2 つの caller が呼ぶ)・`@miss`・`@fp`・`@noisy` の注釈を持つ。bench に無い形(`capture-unbound.md` 1.3 節。相互干渉の対も bench に無い)が多い。担当は ground-truth 側だが、本タスクの範囲では丸ごと残す |
| `testdata/ir/dart_exceptions.jsonl` + `dart_exceptions_rules.yaml` + `TestThrownObjectFieldsReachTheHandler` (exceptions_test.go) | 残す | `throw Boom(source())` -> `on Boom catch (e) { sink(e.msg) }`・dynamic の `d.msg`・callee の throw 越し(3 つの finding)。bench の `trystatement--on-catch` の `thrown-param`、`throwexpression--*`、`catchclause*` は、フィールドを持たない素の値(`throw sourceString()`)を投げる形で、投げたオブジェクトのフィールドを handler で読む形ではない。SDK なしで走る IR テストでもある |
| `TestDepthBoundaryDart` (depth_boundary_dart_test.go) | 残す | depth 1〜3 での近隣の区別と精度の注。bench は深さを扱わない |
| `TestDartExtractor` / `ensureDartSamplePub` / `TestDartDependenciesOutsideTheProjectAreNotReadUnlessAsked` / `TestDartPathPackagesUnderAllowedDirectoryAreTheProject` / `TestDartExtractorLeavesOutAFunctionThatFails` / `TestDartExtractorControlFlowShapes` (dart_test.go) | 残す | extractor 自体と依存の読み方・fn_skipped・CFG の形。`extractor/dart/test/sample` の注釈つきサンプル |
| `TestDartSyntaxErrorIsReported` ほか 6 つ(dart_syntax_test.go) | 残す | 構文エラー・コンパイルエラーの `missing_source` / `unsupported_construct` / `summary.unread` / `skipped_dirs`(uncertainty と summary の検査) |
| `TestDartTestsAreNotReadUnlessAsked` / `TestSitesReadsTheLanguagesOfTheDirectory` (dart_tests_default_test.go) | 残す | `-tests` の既定・`rivus sites`・`summary` の出力 |
| `dartexe_test.go`、`dartversion_test.go`、`dart_sdk_test.go`、`internal/report/dartversion_test.go` | 残す | SDK / extractor の置き場所・版・`dart compile exe` の配管 |
| `dart_callable_test.go` `TestDartCallableObjectIsCalledAsItsCallMethod` | 一部消す | 消せる: `direct`(`r(source())` で `call` を持つオブジェクトを関数のように呼ぶ)=`methodinvocation--implicit-call` の `implicit-call-arg-result(-string)`(163:13->166:3)。残す: `inSuper`・`inMixin`・`inExtension`(extension の `call`)・`generic`・`nullable`(`r!(x)`)・`field`(`H.go`)・`aFunction`(bench に同形無し。`aFunction` は `functionexpressioninvocation` が近いが未確認) |
| `dart_exttype_ctor_test.go` `TestDartExtensionTypeConstructorCarriesTheValue` | 消す | `Meters(source()).doubled()` -> sink は `extensiontypedeclaration` の `extension-type-arg(-string)`(106:13->110:3、`Mt(a).doubled()`)と同形で、`ctrl-1/2` が `otherValue`(別の値は流れない)に当たる。`unmodeled_library_call` が出ないことの検査は、この行が `match`(注なし。caveats-dart.md の `match_caveat` の一覧に無い)であることで足りる。ただし uncertainty kind の否定検査を重く見るなら「一部消す」 |
| `dart_getter_setter_test.go` | 残す | extractor の IR の呼び先(getter か setter か)を見る。bench の `methoddeclaration--getter/setter`、`propertyaccess--*` は流れの有無だけ |
| `dart_operator_members_test.go`、`dart_super_property_test.go`(2 テスト)、`dart_inherited_candidates_test.go` | 残す | IR の `Candidates` の完全一致(`<=` が `<` に行かない、`super.x` は直接の親だけ、など)。bench の `methoddeclaration--operator`・`superexpression`・`withclause` は流れの有無で、候補集合を見ない |
| `dart_closedworld_test.go`(2 テスト) | 残す | `summary.closed_world`・`closed_world_assumed` の出力と、extractor が書く接頭辞 |
| `dart_depcontext_test.go`、`dart_packageconfig_test.go`、`dart_fileuri_test.go`、`dart_fileuri_many_test.go` | 残す | package: URI での依存の命名・複数版・`package_config.json`・file: URI の import の uncertainty と stderr |
| `dart_funccells_test.go`、`dart_funcdep_test.go`、`dart_limit_test.go`(2 テスト) | 残す | `func_cells` / `func_value_into_dependency` / `candidate_limit` / `unresolved_callee` の uncertainty の kind と、worker 数に依らない結果、32 を超える候補 |
| `dart_entries_test.go` | 残す | `from_framework_callback` と `not_from_entry` の finding のフィールド(zoo-dart/app を使う) |
| `dart_named_test.go`、`dart_linkcreate_test.go` | 残す | ルールの `named:` / `parts` と built-in の `dart:io` の行(sink のモデルそのもの) |
| `internal/taint/seqdart_test.go`、`scripts/benchcmp/lang_dart_test.go`、`classify_dart_shapes_test.go`、`extractor/dart/test/*_test.dart` | 残す | extractor / 内部関数 / benchcmp 自身の単体テスト |

### notes(`scripts/bench/*.md`)について

- `calls-notes.md`(224、270 行: recvtype)、`capture-unbound.md`(269 行: capcell)、`caveats-dart.md`(123、129 行: litcells・implicitcallref)、`element-notes.md`(209 行: seqorder、332 行: elemidx)、`stdcalls-analyze.md`(290・301・360 行: interpb・stdcallbacks)、`closed-world-dart.md`(closedworld/closedcall の検討) が、これらの case dir をテストの根拠として名指ししている。テストや case dir を消すなら、名指しの文言(`testdata/dart/cases/<名前>`)を直す必要がある。消さない・一部残すものはそのままでよい。
- `closed-world-dart.md` は調べ物の文書で、dir を直接は参照しない。

### rivus-bench に足してほしい形

残す判断のテストが見ている、bench に無い「普通の流れの形」。

1. 作った関数の外で呼ばれる閉包(capcell): 返した閉包を呼ぶ、`apply(() => x)` のように引数で渡す、2 段で渡す、ローカル関数を渡す、1 つのローカル関数が書いた変数を別のローカル関数が読む(`capture-unbound.md` 1.3 節も同じ指摘)。
2. 定数インデックスのセルの区別で「流れない」側(`l[0]` に入れて `l[1]` を読む)と、`l[0]` のみを sink する形。リストを変更する操作(`insert`・`removeAt`・`sort`・`reversed`・`sublist`・`skip`・`setRange`・`remove`・`shuffle`・callee 越しの変更)の後でも流れが残る形。現行の list 系の行は両方の位置を sink に足している。
3. 投げたオブジェクトのフィールドを handler で読む形: `throw Boom(source())` -> `on Boom catch (e) { sink(e.msg) }`、dynamic `catch (e)` の `d.msg`、callee が throw する形(`exceptions_test.go`)。
4. `toString` の本体が `source()` を呼んで返す補間(interpb の `returnedY`)と、定数を返す対照(`returnedN`)。
5. 呼び出し可能オブジェクト: 親クラス・mixin・extension の `call`、ジェネリクス、`r!(x)`、フィールドが持つ呼び出し可能オブジェクト。暗黙のコール参照の `Drop`(`call` が定数を返す)の対照と、`apply(Echo(), x)`・2 クラス・親クラスの候補。
6. `l.last` の `if` の else 側(`ifElseN`)、`for` 要素の後ろの位置(`forLaterN`)、`for` 要素の前の位置を読む対照(`forBeforeC`)、単一要素のリストの `for`(`listOneN`・`listVarOneN`・`forInPhiN`)。
7. 呼び出しの辺(calls.jsonl): mixin 適用クラス(`MA = Mid with A`)への getter・setter・演算子・index・cascade・関係パターンの呼び出しが B のメンバに行かないこと、関数型で絞る候補(`Object o = name; o as Op`)、`List.where`・`map(closure)`・`sort(closure)`・`forEach(tearoff)` の std-callback、型付きローカル・引数経由・`yield*` 経由の `sync*` の for-in。
8. `int.parse(source()).toInt()`(`num` 型の受け手)と対照。

---

## C-zoo: testdata/zoo* と zoo_*_test.go の削除可否

結論: 条件 (1)(2)(3) をすべて満たすものは 0 件。消す 0 / 一部消す 0 / 残す 全件。
理由(共通):
- bench の fixture は文法構文 1 つ(rangestmt--func-iterator, selectorexpr--method-value, indexexpr--slice など)ごとの `flow_*`/`ctrl_*` 行で、source->sink の有無と不確実さだけを file:line:col で比べる。実行して答えを出す仕組み(マーカー、vuln/fixed/decoy、2 variant + 逆順の実行)ではない。
- bench には sanitizer を通す fixed 形、別 sink に逃がす decoy 形、実ライブラリ(gin/net_http/sqlx/dio/shelf/axum/reqwest 等)の package 形、標準ライブラリの callback 行の実行照合、3 言語 parity、observe harness が無い。bench の fixtures/ に外部 package は無く、標準は strings/sort/slices/errors/fmt 程度。
- zoo は `@miss`/`@fp`/`@ref` の理由付きラチェット(trace の種類、silent、recursion_approximation)を持つ。bench ratchet は class 別の件数(match/silent_miss/false_positive/match_caveat)だけで、個々の理由は追わない。
- zoo の cell は 1 cell = vuln/fixed/decoy の 3 case を 1 組で実行する。vuln の流れだけが bench と同等でも cell を分割して消せないので、消す対象にならない。

### テスト関数 / ファイル

| 対象 | 判断 | 理由と置き換える rivus-bench の fixture(行) |
|---|---|---|
| cmd/rivus/zoo_test.go (TestZooExecGo, TestZooTruthGo, TestZooGo, 共有ヘルパ) | 残す | 実行(マーカー、3 回の run)で答えを決める。bench の truth は文法 fixture から取った flow/ctrl 行のみ。fixed/decoy・@miss/@fp ラチェットの対応物が bench に無い |
| cmd/rivus/zoo_iso_test.go (TestZooMarkIndependent, zooSplit, zooCheckRecNames) | 残す | 解析が mark の実体や case 登録を見ていないことの検査と、recursion_approximation の分離検査。bench に同種の検査は無い |
| cmd/rivus/zoo_pure_test.go (TestZooPureGo) | 残す | 組み込みモデルの pure 行を実際に呼んで依存を確かめる(knownWrongPure ラチェット)。bench はモデル行を実行しない |
| cmd/rivus/zoo_grep_test.go (TestZooGreps) | 残す | zoo 内の個人情報と、エンジン内の zoo 専用扱いの grep。bench に無関係 |
| cmd/rivus/zoo_dart_test.go (TestZooExecDart, TestZooTruthDart, TestZooDart, TestZooMarkIndependentDart) | 残す | Go と同じ理由。Dart の実行裏付けと parity(@na/@elsewhere)。bench の dart fixture は構文別 flow 行のみ |
| cmd/rivus/zoo_dart_gen_test.go (TestZooDartGenerate) | 残す | zoo-dart の cases.dart と pubspec の生成物検査。zoo だけが使う |
| cmd/rivus/zoo_rust_test.go (TestZooExecRust, TestZooTruthRust, TestZooRust, TestZooMarkIndependentRust) | 残す | Go/Dart と同じ。Go cell に対する Rust 側の @na/@todo parity も検査 |
| cmd/rivus/zoo_rust_reach_test.go (TestZooRustReach) | 残す | main+フレームワーク(actix 型 trait)経由で handler に届く from_entry/from_framework_callback の検査。bench に app 形の fixture は無い(rust-pkg/rust-app 相当なし) |
| cmd/rivus/zoo_pkg_test.go (TestZooPkgGo, TestZooPkgRust) | 残す | 実ライブラリ skeleton の package 単位 cell(gin, net_http, sqlx, axum, reqwest 等)。bench に外部 package の fixture が無い |
| cmd/rivus/zoo_callbacks_test.go (TestZooCallbacksGo/Dart/Rust) | 残す | モデルの callback 行を callback に記録を渡して実際に呼んで照合。bench の calls 行は静的な呼び出し有無で、モデル行の実行照合ではない |
| cmd/rivus/zoo_callbacks_check_test.go (TestCallbackCheckFindsAWrongRow) | 残す | 上の照合が間違った行を検出できることの自己検査 |
| cmd/rivus/zoo_charreads_test.go (TestZooCharReadsDart, TestZooCharReadsRust) | 残す | char-* cell と summary.numeric_stops.char_reads の件数の照合。bench の比較対象に numeric_stops が無い |
| cmd/rivus/zoo_fieldsinks_test.go (TestZooFieldSinkRowsAreHit) | 残す | ルールのフィールド sink が cell で実際に当たること(dead rows)。bench は rules を使わない |
| cmd/rivus/zoo_partial_test.go (TestZooPartialCallersSaysItIsPartialDart) | 残す | unresolved_callee の detail が `partial:` で始まることの検査。bench は不確実さの有無しか比べない |
| cmd/rivus/zoo_path_test.go (TestZooPathDart) | 残す | package:path の行を testdata/zoo-dart/pure で実行して照合 |
| zoo を読む他テスト: dead_rows_test.go, calls_cell_test.go, bench_curated_test.go(zoo の annotOpts/zooSplit 部分), irspill_test.go(zoo サブテスト), dart_entries_test.go(zoo-dart/app), dart_sdk_test.go(zoo-dart/cells), exitincomplete_test.go, rust_callcheck_ir_test.go, accept_test.go(TestAcceptZoo), internal/frontend/goir/accept_test.go(TestAcceptOrderZoo, TestAcceptZoo) | 残す | どれも zoo の IR/ツリーを入力とする。モデル行が cell から呼ばれることの検査、IR の安定性、Flutter 形 app の entry 検査など、bench に同じ形が無い。calls_cell_test は calls-baseline の `checked_by: cell` 行が zoo cell を指すので、zoo を消すとこちらが壊れる |
| internal/taint/callrows_method_test.go, internal/sites/callback_test.go, callback_closure_twice_test.go | 残す(対象外) | 文字列に "zoo::" を使う手書き IR で、zoo ディレクトリは読まない |

### testdata / 非テスト

| 対象 | 判断 | 理由と置き換える rivus-bench の fixture(行) |
|---|---|---|
| testdata/zoo/README.md, spec.json | 残す | spec.json は 3 言語が定数とプローブを照合するマーカー仕様。README は docs/DESIGN-zoo.md を参照するがそのファイルは存在しない(リンク切れ。消す対象ではなく直す対象) |
| zoo-go/cells/call (depth3, direct, direct_in, multiret, regexp_replace) | 残す | vuln の流れは bench の callexpr--function / assignstmt--define 等と近いが、fixed/decoy と実行裏付けが bench に無い。regexp_replace は標準 regexp でモデル行の検査も兼ねる |
| zoo-go/cells/clos (callback_of_callback, capture_write_by_ref, helper_overflow(_many), inline, local_fn_from_closure, local_recursion, partial_callers, range_func, relay, returned, src_ref, stored, to_later, to_lib(_call/_map/_ref/_where), to_nomodel(_ref), to_own_helper, to_sort, two_callers, wrapped_by_dependency) | 残す | range_func の vuln は rangestmt--func-iterator(iterator-yield)、returned は funclit--returned、to_sort は sort-slice / slices-sortfunc と近いが、vuln だけの一致。decoy/fixed と @miss 理由、helper_overflow・partial_callers など bench に無い形が多い |
| zoo-go/cells/cont (map_key_vs_value, ptr_commaok_assert, ptr_commaok_map, ptr_index_slice, ptr_range_map, ptr_range_slice, ptr_type_switch, ptr_value_copy, slice, struct_whole_to_sink) | 残す | slice は indexexpr--slice、map_key_vs_value は indexexpr--map と近いが vuln 脚のみ。ptr_* は要素へのポインタ形(container_element_imprecision の decoy)で bench に無い |
| zoo-go/cells/conv (buffer_writestring, builtin_minmax, char_*, exec_output_echo, struct_field_boxed/deep/opaque/shallow, unsafe_string) | 残す | 手書きエンコーダ(hex/base64/lexer 等)の 1 文字ずつの読み書き。bench は strings-map 程度でこの形が無い。char_* は @miss 2 件を持つものが多い |
| zoo-go/cells/dart | 残す | Go 側から Dart の dio/http/io を指す parity cell(dio_get 等)。実ライブラリ形で bench に無い |
| zoo-go/cells/dyn (fprint_writer_own, func_field, func_map, generics_ptr, global_iface, http_middleware_chain, iface_assert_ptr_recv, iface_ptr_recv_read/write, iface_val_recv, iface_write_passed, method_value(_iface), sanitizer_own_impl, sink_as_value(_field/_map), sink_behind_own_interface, sink_in_method(_iface), stdlib_writer_own, through_dependency, xtalk_n_by_m) | 残す | method_value 系は selectorexpr--method-value / functype--method-value / callexpr--interface-method と近いが、sanitizer を自前実装する形、http ミドルウェア、依存越しなど bench に無い |
| zoo-go/cells/guard (one_branch, reapply_loop, sanitize_before) | 残す | sanitizer を通す/通さない形。bench に sanitizer の概念が無い |
| zoo-go/cells/net_http (request_literal), san (other_kind) | 残す | 実 net/http の Request リテラルと、他クラスの sanitizer が効かないこと。bench に無い |
| zoo-go/cells/state (global_chain, global_direct, global_field, global_struct_copy, handler_then_reader, receiver_field_across_entries, save_restore) | 残す | グローバル経由・複数 entry 間の状態。global_chain は pass limit で止める recursion_approximation の検査。bench は 1 fixture 内の流れ |
| zoo-go/mark, rules.yaml, cmd/observe, pure, cmd/pure | 残す | マーカー、ルール、実行 harness そのもの |
| zoo-go-pkg/archive, database_sql, gin (bind, query), go_github (git, issues, repos, sources), net_http (with_context), os (root), sqlx (query), storage (move_list, names, signed), zoo_synth (echo, run) | 残す | 実ライブラリ package 単位の cell。bench の fixtures に外部 package が無い |
| zoo-dart/cells/lib (call, clos, cont, conv, dart, dyn, guard, san, state) | 残す | Go と同じ形(上記)に加え、getter/setter、mixin、super、operator、patterns、tearoff、flutter、shelf、dio、googleapis 等の Dart 固有形と実 package skeleton。bench の dart fixture(assignmentexpression--setter, extensiondeclaration 等)は構文別の flow 行のみ |
| zoo-dart/cells/packages, exec, app, callbacks, observed, pure | 残す | skeleton package、実行 harness、Flutter 形 app(dart_entries_test)、callback/pure 観測 |
| zoo-rust/cells (src/lib.rs), dep, reqwest, exec, callbacks, zoo-mark, rules.yaml | 残す | Rust 版 cell と harness。reqwest は実ライブラリ形。bench の rust fixture は構文別。silent_miss 360 の bench ratchet と zoo の @miss 理由は別物 |
| zoo-rust-app (app, zoo_web) | 残す | フレームワークが trait 経由で handler を呼ぶ形(zoo_rust_reach_test の入力)。bench に無い |
| zoo-rust-pkg/actix_web, axum, google_cloud_storage, octocrab, tar, zip, zoo_synth | 残す | 実ライブラリ package cell(zoo_pkg_test)。bench に無い |
| make/40-testdata.mk (go-warm の zoo-go 部分, zoo-dart-gen) | 残す | zoo の go.mod のウォームアップと zoo-dart の生成物 |
| scripts/ci/test.sh (dart-gen, dart-pub-get の zoo 部分, dart-zoo-analyze, rust-zoo-build, rust-zoo-test) | 残す | zoo 専用の CI ステップ。zoo を残す限り要る |
| .github/workflows/ci.yml の zoo 関連(paths-filter の `!testdata/zoo-*` 除外、Write the generated files of the Dart zoo、Analyze the Dart zoo、Build/Test the Rust zoo) | 残す(報告のみ) | workflow は変更不可。zoo を消すときはここも合わせて直す必要あり |

### rivus-bench に足してほしい形(zoo にあって bench に無い)

- fixed 形: sanitizer を通した値は sink に届かない(flow:false の ctrl とは別に、本物の sanitizer 呼び出しを通す)。クラス別(cmd/sql/html/path)で、別クラスの sanitizer は効かないこと(san/other_kind)。
- decoy 形: 同じ形で tainted 値が別の引数/フィールド/sink に行き、静かでなければならない行がある(over-approximation の検出)。
- 実行で答えを出す形: source がマーカーを返し sink が記録し、2 variant + 逆順で実行して真偽を決める。
- 実ライブラリ形: net/http, gin, sqlx, go-github, storage, dio, http, shelf, googleapis, axum, actix_web, reqwest, octocrab, tar, zip の package レベル cell。
- 1 文字ずつの読み書き(hex/base64/lexer/rune/reverse/case/replace)と numeric_stops.char_reads。
- 複数 entry 間の状態(global, receiver field across entries, handler_then_reader)と pass limit で止める連鎖(13/30 段)。
- フレームワーク経由の entry(Flutter 風 app、actix 風 trait で handler を登録)。
- 組み込みモデルの callback 行/pure 行を実際に呼んで照合する形、サードパーティ callback を呼ぶ helper(helper_overflow, partial_callers, wrapped_by_dependency)。
- interface 越しの自前 sanitizer/sink 実装(sink_behind_own_interface, sanitizer_own_impl)、http ミドルウェア連鎖、関数値フィールド/map。
- 3 言語 parity(@na/@todo/@elsewhere)。

---

## D-rest: 担当範囲(testdata/go/cases・internal/taint の cases 系・Dart・zoo* 以外)

結論: 消せるものは 0 件、一部消せるものも 0 件。全部「残す」。理由は 3 つ。(1) rivus-bench の行は構文 1 種ごとの小さなフィクスチャで、curated や gcp は実プロジェクトの形をしている。(2) 残すテストの多くは、bench に無い項目(`@miss`/`@fp` の uncertainty kind、note・detail の文言、JSON/CLI 出力、内部関数、規模、キャッシュ、sandbox、`-char-taint`・`-dep-k`・sanitizer のスコープなど)を見ている。(3) bench の rust 行は ratchet で `silent_miss: 360` を許している(baseline.json)。つまり rust の正解の行が「見つからない」状態のまま通る。

ラチェット: scripts/bench/{baseline,baseline-default,combos-baseline,calls-baseline}.json は、行の分類ごとの数(silent_miss / false_positive / match ...)を守る。個々の行の期待値や uncertainty の種類までは守らない。baseline は flow.sh の `-numeric-taint` 付き(全行)。baseline-default は既定フラグ(string 行のみ)。`-char-taint`、`-dep-k`、`-rules` で足した sanitizer、`-category` は bench のどの測定にも無い。

| 対象(テスト関数/ファイル/ディレクトリ) | 判断(消す/一部消す/残す) | 理由と置き換える rivus-bench の fixture(行) |
| --- | --- | --- |
| cmd/rivus/bench_curated_test.go: TestCuratedGo, TestCuratedRust, TestCuratedRustOpen(Dart の TestCuratedDart は B-dart の節で扱う) | 残す | testdata/go-curated は Gin/Macaron 風の実プロジェクトの形(router group、middleware、ORM、DI、functional options、alias、embedding)。`@miss(<kind>)`/`@fp`/`@noisy(N)` で uncertainty の kind と数を両側から固定する。bench の `callexpr--interface-method`、`structtype--embedded-interface`、`typespec--alias`、`typespec--generic`、`deferstmt--*`、`sendstmt--*`、`errors-*`、combos の context(field/closure/iface/elem/ref)と形は部分的に重なる。ただし (a) 単文の形でプロジェクトの形ではない、(b) kind の検証が無い、(c) go.mod 付きの複数パッケージを見る。rust-curated(`Fn`/`FnMut`/`FnOnce` を helper に渡す、`Box<dyn Fn>`、`?`、別 crate の `shared`、parseable.rs)の近い bench は `expressions-closure-expr-closureexpression--fn/fn-mut/fn-once/move/std-option/std-iterator/std-sort-by`、`callexpression--fn-pointer`。bench の rust は `silent_miss` 360 を許し、`@noisy` の数も見ないので、同じ期待結果ではない。rust-curated-lib(main の無いライブラリ)と rust-curated-ffi(FFI)に近い bench の fixture は無い。`extern` が 1 個あるだけ。 |
| cmd/rivus/bench_scale_test.go: TestScaleSynth(testdata/go-scale/expected/*.json) | 残す | 合成の規模入力(chain、scc、types、widen ...)で、findings の集合、uncertainty の kind、`converged`、passes、reanalyses、summary_elems を ±10% で固定する。bench は perf/ に規模の生成器を持つ(docs/SCALE.md)。rivus 側の ratchet は scripts/scalecmp(倍率の比のゲート)で、値そのものや converged や findings は見ない。PR の `-short` でも走る。 |
| cmd/rivus/accept_test.go: TestAcceptZoo, TestAcceptCurated, TestAcceptSeesAMissingFinding, TestAcceptSpillZoo, TestAcceptSpillCurated, TestAcceptSpillLoadOrder, TestAcceptSpillFunctionValues | 残す | curated と zoo の注釈を、spill(IR のディスク退避)の経路でも比べる。「欠けた finding を検知できること」のメタテストも含む。bench に spill 経路や、流れを検知する側のテストは無い。 |
| cmd/rivus/dead_rows_test.go: TestBuiltinRowsAreHitByTheZoo | 残す | built-in モデルの行が zoo か curated のどれかに当たるかを見る(死んだ行の検出)。流れの正解ではない。bench は `-no-builtin-sources-sinks` で測るのでモデルの行は見ない。 |
| cmd/rivus/determinism_test.go: TestDeterministicLargeSCC, TestDeterministicGlobalWriters, TestDeterministicParamshare, TestDeterministicCuratedGo/Dart/Rust, TestDeterministicDogfood, TestDeterministicPassStats, TestPassStatsChangeNothing, TestNarrowedRunIsTheSameEveryTime | 残す | 同じ入力で `-workers` を変えた結果が同じこと、`-pass-stats` が結果を変えないこと。bench は 1 回の測定の分類を数えるだけで、実行間の一致は見ない。testdata/scc(scccoarse)はこの検証の入力で、正解の注釈は無い。 |
| cmd/rivus/coverage_stub_test.go: TestModelsCoverageStubsLoseNoFinding(testdata/gcp, go-curated) | 残す | coverage stub を入れても finding が減らないこと(gcp は 27 件)。モデルの行の振る舞いで、bench は `-no-builtin-sources-sinks` で測るので対象外。 |
| cmd/rivus/gcp_test.go: TestGCPRows(testdata/gcp) | 残す | Cloud Spanner/BigQuery の公式モジュールを依存として読み、`gcpKnownMisses` の理由付き ratchet とモデル行の死活を見る。外部モジュールの実コードで、bench に同じ形は無い。`go mod download` したモジュールキャッシュが無いと skip する。 |
| cmd/rivus/go_builtin_test.go: TestBuiltinResultIsMadeOfItsArguments, TestUnknownBuiltinKeepsTheFlowAndSaysSo | 残す | `min`/`max` は bench の `callexpr--builtin`(builtin-max/min)と重なる。しかし `unsafe.String/Slice/StringData` は bench の Go に fixture が無い(grep で 0 件)。`nMin`/`nLen` の無 finding、recover の note が出ないこと、未知の builtin の `unsupported_construct` の文言も bench に無い。 |
| cmd/rivus/calls_test.go: TestGraphCallsGo, TestGraphCallsDart | 残す | static/interface/value/unresolved の edge は bench の calls 行(calls-baseline.json)と重なる。しかし `rivus graph calls` の出力形式(schema `rivus.calls/1`、site/decl の書式)、`no_candidates`、builtin の形、2 回の実行と 2 回の index が同じ、というテストでもある。 |
| cmd/rivus/calls_implicit_test.go: TestGraphCallsFmtImplicit, TestGraphCallsErrorsImplicit, TestGraphCallsFuncValueToLibraryIsUnresolved, TestGraphCallsSortSlicesStringsImplicit | 残す(重なりあり) | 正の edge は bench の `fmt-string/gostring/format/error`、`errors-as/is/unwrap`、`sort-sort/slice/search`、`slices-indexfunc/sortfunc`、`strings-map` の calls 行と重なる(calls-baseline の implicit_edge 89 件)。ただし `implicit_callee_unknown` の unresolved の理由、「呼ばない」ことの否定(`%d`、pointer receiver、`%#v`)、param の関数値、`time.AfterFunc` のようなモデルに無い関数は bench の truth に無い。truth は edge のみで、unresolved の理由を持たない。bench に足せば、4 関数のうち sort/slices/strings の正の部分だけは消せる。 |
| cmd/rivus/calls_implicit_g12_test.go, calls_implicit_table_test.go, calls_kind_test.go, calls_stdreturn_test.go, calls_cell_test.go | 残す | fmt の `%T`/ポインタの verb が何も呼ばないこと、range-over-func の unresolved、implicit edge を通る path の不確かさ、built-in モデルの calls 行(go-callbacks.yaml)、Dart の候補 1 個の kind、標準ライブラリが返す interface 値の `no_candidates`、calls 行が cell に保持されること。unresolved の理由・path の uncertainty・モデルの表そのものを見ていて、bench にどれも無い。 |
| cmd/rivus/charbridge_test.go, chartaint_test.go, charstop_callback_test.go | 残す | `-char-taint`(文字・バイトが text の taint を運ぶ)の挙動と、callee/callback の note の文言。bench はこのフラグで測らない。`basiclit--char`、`rangestmt--string`、`indexexpr--string` の bench の行は `-char-taint` 無しの結果。 |
| cmd/rivus/sanitizer_scope_test.go: 4 関数 | 残す | sanitizer の `neutralises`/`adds` のスコープ、組み込み sanitizer、積み重ね(Go/Dart)。bench に sanitizer の行は無い(`-no-project-rules`)。 |
| cmd/rivus/depth_boundary_test.go: TestDepthBoundaryGo, TestDepthSummaryValues | 残す | `-dep-k`/`-k` の深さごとの結果の表と summary の値。bench は既定の深さのみ。 |
| cmd/rivus/callback_unresolved_test.go, widened_step_test.go | 残す | `callback_param_unresolved` の summary と note、widened output の step note の順序と confidence。文言と summary の項目で、bench に無い。 |
| cmd/rivus/bodyreplaced_test.go(13 関数), bodyreplaced_rust_test.go | 残す | body_replaced の宣言された本体の扱い、index key、extractor とフィルタの一致、Dart。モデルとキャッシュの仕組みで、流れの正解ではない。 |
| cmd/rivus/path_omitted_test.go, unwrap_case_test.go(testdata/go-unwrap), paramshare_test.go, unread_test.go | 残す | 長い path の省略の note、callee の無い呼びに付く uncertainty、param source の共有オブジェクト(testdata/go/cases/paramshare は A の節で扱う cases)、読まれないファイル。note・uncertainty の文言を見る。 |
| cmd/rivus/auto_rust_test.go, rust_test.go, rust_bigoffset_test.go, rust_callcheck_ir_test.go, rust_closure_id_test.go, rust_reach_test.go, rust_skipped_test.go, rust_tests_default_test.go, extract_rust_test.go, extract_rust_linux_test.go | 残す | Rust の extractor、toolchain、build.rs の確認、大きい offset、到達性、読めない関数の扱い。`TestRustExtractor` は extractor/rust/test/sample の注釈 53 件以上を見るが、extractor の検証で、`OpUnsupported` と FFI の印も確かめる(KEEP「extractor itself」)。bench の rust は `silent_miss` が 360 で、同じ期待結果ではない。 |
| cmd/rivus/go_outside_test.go, go_project_test.go, go_tests_default_test.go, irspill_test.go, irspill_bigoffset_test.go, irspill_fault_test.go, irspill_lang_test.go, sample_test.go, skill_examples_test.go, skill_test.go | 残す | ビルド設定の外のファイル、project の範囲(workspace/replace)、テストファイルの数え方、IR spill の等価性・故障・大きい offset、`checkSampleFlows` のヘルパ、skill の例。プラミングと文書の整合で、流れの正解ではない。 |
| cmd/rivus/nosourcessinks_test.go, categories_test.go, resolve_test.go, rulesfifo_test.go, unverified_test.go, notbuiltin_test.go, adoptflags_test.go, models_versions_test.go, oldflags_test.go, flaginfo_test.go, flagsides_test.go | 残す | ルールとフラグ(built-in の無効化、category、resolve/bookmark、LLM モデルの抑制、rules の順序)。bench は built-in もプロジェクトルールも無効にして測る。 |
| cmd/rivus/cache_test.go, removework_test.go, extractor_hash_test.go, extractorcheck_test.go, extractorcheck_darwin_test.go, extractor_command_test.go, stale_extractor_test.go, extract_deterministic_test.go, lockversions_test.go, runversion_test.go, version_test.go, major_test.go | 残す | キャッシュ、extractor の hash・検査・コマンド、lock のバージョン、version/major。bench と無関係。 |
| cmd/rivus/isolate_cargohome_darwin_test.go, isolate_devdir_test.go, isolate_env_test.go, isolate_fetchplan_test.go, isolate_sandbox_darwin_test.go, isolate_sandbox_linux_test.go, isolate_sources_test.go, isolate_stderr_test.go, isolate_tell_darwin_test.go, isolate_test.go, binguard_test.go, memexceeded_test.go, memlimit_test.go, termsafe_run_test.go, termsafe_test.go | 残す | sandbox、isolate、メモリ上限、端末の安全、バイナリのガード。 |
| cmd/rivus/cli_test.go, commands_test.go, completion_test.go, lang_test.go, badflag_exit_test.go, exitincomplete_test.go, emptyinput_test.go, queryincomplete_test.go, addsstats_test.go, passstats_top_test.go(testdata/scc), sigctx_test.go, skip_test.go, offsource_test.go | 残す | CLI の形、終了コード、補完、空入力、不完全な結果の扱い、stats の項目、シグナル。 |
| cmd/rivus/analyze_graph_test.go, graph_filter_test.go, graph_impls_test.go, graph_lang_test.go, graph_query_test.go, graph_refs_test.go, graph_test.go, graphkey_isolation_test.go | 残す | `graph` サブコマンド、graph DB、index の鍵。 |
| cmd/rivus/dogfood_test.go(testdata/dogfood) | 残す | rivus 自身の解析。flows の txt を linux と darwin の 2 つ固定する。週 1 回の CI(`RIVUS_DOGFOOD`)でのみ走る。bench にこの形は無い。 |
| cmd/rivus/exceptions_test.go(testdata/ir/dart) | 残す | 注釈付きの Dart IR を直接読む。Dart の節(B-dart)の範囲だが、IR 入力の検証なので bench の行では置き換えられない。 |
| cmd/rivus/dart_*_test.go, dartexe_test.go, dartversion_test.go, zoo_*_test.go, depth_boundary_dart_test.go | 対象外 | B-dart と C-zoo の節で扱う。 |
| internal/taint(cases を読まないもの): absorb, add, applied, bigoffset(Rust の offset)、callrows_method, capstop 以外の unit、guards_chain/eval/std, helper, implicitcalls_dest, kept, kinds, limits, locsbudget, merge, notconverged, outlimit, pathtrunc, provfold, ptralias_deadline, realcode, rope, seqdart, seqmark, skipped, summarydump, transfer, cpu_thread, depuncertain | 残す | 内部関数と不変条件(join、budget、limit、rope、path の切り詰め、Kind の表、guards の評価)、Dart の生成器の手書きの形(seqdart)、`RIVUS_TEST_MODULE` の頑健性(realcode)。内部の挙動で、bench の行では置き換えられない。 |
| internal/taint(testdata/go/cases を読むが、担当表に名前が無いもの): capcell, capstop, closurebind, globalshold, lenflow, lenshape, ptralias, reach, revisit, sharedstate, unsupported(cases_stdcallsret も) | 残す(暫定。A の節の判断を優先) | 読み: capcell/closurebind は bench の `closure`/`funclit--*`/combos の closure と形が近いが、`/cap:` の path 要素と note の確認を含む。lenflow は `-numeric-taint` の有無で割れる結果を見て、bench の fmt-* の len 行は numeric のみ。lenshape は len/cap の構造。ptralias は `pointer_alias` の note。reach は reachability のフィールド。sharedstate は Finding.SharedState の証拠。unsupported は `unsupported_construct` の note。いずれも文言・フィールドを見る。 |
| internal/taint/coarse_test.go(testdata/scccoarse), determinism 用の testdata/scc | 残す | SCC の budget/coarse 化の仕様(note の文言、既定 N、worker 数に依らないこと)。正解の注釈の無い生成物。 |
| internal/frontend/goir, frontend/gossa, ssabuild, ssacheck, irssa | 残す | Go の SSA/IR 構築の検査と accept の規則(`testdata/go` を読む load_test も)。extractor の単体テスト。 |
| internal/ir, internal/irspill, internal/extractorhash, internal/graphdb, internal/graphq | 残す | IR のスキーマ、spill、hash、graph DB、グラフ照会。flow の正解ではない。 |
| internal/model(adopt, alias, bodyreplaced, calls, callwarn, expand, globals, major, model, neutralises, rejected, verified), internal/model/builtin(builtin, callbackparams, pure, results, sanitizers, sourcessinks) | 残す | モデルの読み込み・検証・展開と built-in 表の整合(`testdata/pure-carriers`、`result-first-only`、`sanitizers-reviewed` は表の構造の検査)。bench は built-in を無効にして測る。 |
| internal/report(16 ファイル), internal/sandbox(13 ファイル、linux/darwin), internal/sg, internal/sites, internal/valuecalls, internal/vcs, internal/testutil/{goscalegen,nestedsandbox} | 残す | 出力の形(JSON/SARIF 相当のスキーマ)、sandbox、解析前の site 列挙と callback/関数値の絞り込み、vcs、規模生成器と入れ子 sandbox のヘルパ。 |
| testdata/go-curated | 残す(TestCuratedGo, TestAcceptCurated, TestDeterministicCuratedGo, TestScaleSynth, coverage_stub, dead_rows, irspill が読む) | 上記 TestCuratedGo の行を参照。 |
| testdata/rust-curated, rust-curated-ffi, rust-curated-lib | 残す(TestCuratedRust(Open), dead_rows, determinism, rust_callcheck_ir が読む) | 上記を参照。ffi/lib に近い bench の fixture は無い。 |
| testdata/gcp | 残す(TestGCPRows, coverage_stub) | 実モジュールの依存。bench に無い。 |
| testdata/go-scale/expected | 残す(TestScaleSynth のみ) | 期待値の JSON。scalecmp は別の指標をゲートにする。 |
| testdata/scc, testdata/scccoarse | 残す(determinism、passstats_top、coarse、summarydump) | 注釈無しの生成プログラム。解析の決定性と budget の検査用。 |
| testdata/dogfood | 残す(TestDogfood、TestDeterministicDogfood) | rules.yaml のみ。flows の txt は cmd/rivus/testdata/dogfood-flows*.txt にある。 |
| testdata/examples | 残す(go_outside、graph_filter、dart_syntax が参照) | ドキュメント用のルール例。`skill_examples` と同じく例が壊れないことの検査。bench の行ではない。 |
| testdata/go-unwrap | 残す(unwrap_case_test) | callee の無い呼びの uncertainty。 |
| scripts/benchcmp/*_test.go, scripts/scalecmp/*_test.go, scripts/bench/*_test.sh, scripts/ci/*_test.sh, scripts/*_test.go, scripts/extractor-hash の test | 残す | スクリプト自体のテスト(分類、ratchet、combos、pages、release、scale-watch)。正解の行ではない。ratchet そのものを守るテストなので、消すと CI の保証が落ちる。 |
| extractor/dart/test/**, extractor/rust/test/**(sample、cfg_os、closure_id、dep、hostile_sandbox、reach、skipped) | 残す | extractor 自身のテスト。 |

### rivus-bench に足してほしい形(残すテストが見ていて、bench に無いもの)

1. Go `unsafe.String/Slice/StringData`(`go_builtin_test`)。bench の `callexpr--builtin` に追加する。
2. fmt の「呼ばない」ことの否定 truth(`%d`、pointer receiver の String、`%#v`、`W{S}` のような入れ子)と、unresolved の理由(`implicit_callee_unknown`、`no_candidates`)。calls truth に「edge が無いこと」と「理由」を持たせる。
3. 関数値を受ける標準ライブラリ関数のうちモデルに無いもの(`time.AfterFunc` など)と、param の関数値(`slices.SortFunc(s, f)`)。
4. `-char-taint` 用の行(文字・バイトの往復)。測定のフラグが別なので、baseline の系統を足す必要がある。
5. sanitizer のスコープ(`neutralises` の別 category、積み重ね)。ルールを bench が持つなら足せる。
6. 実プロジェクト形の Go(router の handler、ORM、DI、middleware チェーン)と、Rust の helper に closure を渡す形(`Fn`/`FnMut`/`FnOnce` を 2 つの caller から呼ぶ、`Runner<F>`、別 crate の helper)。combos の context に近いが、helper と caller が別関数という形は無い。
7. 終了条件が `converged` の流れ(12 passes を超える global の連鎖)。bench の `perf` の chain は見ているが、rivus 側 ratchet は倍率のみ。
