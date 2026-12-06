# 全体の uncertainties の量と内訳、要約の出し方を変える余地

`rivus analyze -detail summary ./...` の出力で、トップレベルの `uncertainties`(以下「全体の一覧」)が、finding の数よりずっと多い。
実プロジェクトの 1 回の実行(memos、rivus 9e6d3915 の出力で operator が数えた値)では、finding 225 件に対して 6,286 件(約 28 倍)。
出力を読む LLM や人が、この一覧から判断に効くものを探すのは難しい。この文書は、(1) 一覧に何がなぜ入るかをコードから確かめ、
(2) `summary.on_findings` が何を数えるかを確かめ、(3) 要約の出し方を変える案を並べる。**解析も出力も変えていない。どの案にするかは決めない。**

調べたのは `internal/taint` と `internal/report` のコード(このコミットの時点)と、`testdata/go-curated` の実行結果。
memos の出力は sandbox から読めないので、そちらの数は operator が出した値をそのまま書く(確かめていない)。
コードから分かることと、分からないこと(実プロジェクトでの内訳の理由)は分けて書く。

## 1. 全体の一覧に何が入るか

### 入る経路は 2 つだけ

全体の一覧(`Report.Uncertainties`)は `internal/taint/engine_collect.go` の `collect` で作り、`internal/report/report.go` の `Build` が 2 種類を足す。

1. **呼び出しの 1 件ごとの注**: `state.newNote`(`internal/taint/calls.go`)が作り、`state.uncertain` に積む。`collect` が、プロジェクトの関数(`fn.Dep == false`)の状態の `uncertain` だけを集める。同じ `kind|symbol|func|位置` は 1 件にまとめる。**これが件数の大半を作るはず**(下の表のうち「呼び出しごと」の行)。
2. **まとめて 1 件の記録**: 関数の集合や source の種類ごとに 1 件(`path_limit`、`out_limit`、`scc_coarsened`、`numeric_stop` の source ごとの記録、`global_holds_nothing` など)。`Build` が足す `generated_code_missing` と `expansion_limit` もここ。

### 経路にしか載らない注は入らない

`state.pathNote`(`internal/taint/state_notes.go`)で作る注は `state.uncertain` に積まれず、finding の経路の 1 手(`Step.Notes`)にだけ付く。
次の kind は、finding の `uncertainties` には出るが、全体の一覧には出ない(`internal/taint/state_notes.go`、`ptrcells.go`、`transfer.go`、`seqnotes.go`、`provenance.go`)。

`access_path_truncated`、`container_element_imprecision`、`pointer_alias`、`concurrency`、`global_var`、`char_transform`。

`on_findings` に `access_path_truncated` や `container_element_imprecision` があって、全体の一覧にないのは、このため。

### kind ごとの、出す場所と条件

「一覧に入る」は、プロジェクトの関数の中の呼び出しの注として。依存の関数の中で作った注は `state.inDep()` が真で、`uncertain` に積まない(`calls.go` の `inDep` のコメント)。

| kind | 出す場所 | 条件 | 粒度 | attributable_to |
|---|---|---|---|---|
| `dynamic_dispatch` | `calls.go`(静的でない呼び出し、候補が複数の呼び出し)、`calls.go` の `valueCandidates`(関数値の候補)、`callrows.go` / `unmodeledcb.go`(ライブラリに渡した関数が複数候補)、`calls.go`(interface 上の sink)、`report.go`(ルール展開の上限 `expansion_limit`) | interface / trait / 関数値の呼び出しで、候補が複数、または 0 | 呼び出し 1 件ごと。`candidates` に全候補を入れる(最大で数十の関数 ID) | `mixed`。候補が 0 件のときだけ `rivus`(`calls.go` で上書き) |
| `unmodeled_library_call` | `calls.go`(`externalKind`)、`unmodeledcb.go` | 呼び先に本体がなく(標準ライブラリなど)、`model` も `calls:` もない | 呼び出し 1 件ごと。`symbol` は呼び先。`recv` / `operands` に型を入れる | `rivus` |
| `numeric_stop` | `engine_notes.go` の `numericStopRecords`、`summary_apply.go` の `char_read_in_callee`、`state_numeric.go` | source のデータが数値・bool になった(既定では追わない)、または 1 文字ずつ読む関数に渡した | source の種類(symbol と label)ごとに 1 件、`char_read_in_callee` は(呼ぶ関数, 読む関数)の組ごとに 1 件 | `rivus` |
| `depth_limit` | 下の別表 | 上限・時間・近似で打ち切った | 理由ごとに違う | `rivus` |
| `unresolved_callee` | `calls.go`(呼び先が分からない、`ValuePartial`)、`summary_apply.go`(渡した関数が呼ばれるが、どれか分からない)、`funccells.go`(`func_cells`)、`callrows.go`、`bodyreplaced.go`、`report_callbackparam.go` | 呼び先の関数が絞れない | 呼び出し 1 件ごと | `mixed` |
| `assumed_call` | `calls_capture.go`(`capturedDepends` のあるクロージャ)、`calls_model.go`(flow の `assumed`)、`callrows.go`、`unmodeledcb.go`、`bodyreplaced.go` | 呼ばれる所の見えないクロージャを、作った所で呼ばれたものとして扱った | クロージャを作る所 1 件ごと(`symbol` はクロージャの ID) | `mixed` |
| `stored_data_boundary` | `calls_model.go` | `propagators` に `boundary:` のあるモデルの呼び出し | 呼び出し 1 件ごと | `target` |
| `dependency_body_unread` | `calls.go`、`calls_capture.go` | 本体を読んでいない依存の関数が、モデルのある interface の候補にある、または本体を extractor が読めなかった依存の関数 | 呼び出し 1 件ごと | `rivus` |
| `unsupported_construct` | `transfer.go`(`OpUnsupported`)、`calls_model.go`(`recover()`、知らない組み込み関数) | extractor が下げられなかった構文 | 構文 1 件ごと | `rivus` |
| `global_holds_nothing` | `heldnothing.go` | `holds: nothing` のルールのある変数に、関数が書いた | 変数ごとに 1 件 | `rivus` |
| `reflection` | `calls.go`(`externalKind`) | 呼び先が `reflect.*` | 呼び出し 1 件ごと | `target` |

ほかに、一覧には入るが operator の数にほとんど出ていない kind: `ffi_boundary`、`project_body_unread`、`missing_source`(読めなかったパッケージ、生成コード未生成)、`recursion_approximation`、`func_value_into_dependency`、`field_imprecision`、`field_unresolved`、`named_unresolved`、`model_approximation`、`config_read` / `exported_api_param` / `global_var`(`provenance.go`、数の来歴をたどるときだけ)。

#### `depth_limit` の内訳(detail の頭の語で分けられる)

`depth_limit` は 1 つの kind に、理由の違うものを詰めている。operator の数では 979 件で、全体の約 16%。detail の頭の語で分けられる。

| detail の頭 | 出す場所 | 粒度 |
|---|---|---|
| `candidate_limit:` | `summary_apply.go`、`funccells.go` | 呼び出し 1 件ごと(関数値の候補が `ValueEnumerateMost` を超えた) |
| `capture_unbound:` | `summary_closure.go` | クロージャを作る所と、返された所の呼び出しごと |
| (値の候補の上限の文) | `calls.go` の `ValueLimitDetail()` | 呼び出し 1 件ごと |
| `guard_limit:` | `engine_collect.go` | 関数ごと |
| `scc_coarsened:` | `coarse.go` | 大きな再帰の塊ごと |
| `path_limit:`、`out_limit:` | `engine_collect.go`、`engine_shared.go` | 全体で 1 件(関数 ID の一覧を `candidates` に入れる) |
| 予算・関数ごとの時間切れ(`degradedDetail`) | `engine_collect.go` | 関数ごと(依存の関数も含む) |
| `the time limit was reached` | `engine_collect.go` | 全体で 1 件 |

`path_steps_omitted:` と、`access_path_truncated` が上限を超えたときの「あと N 件」は finding の `uncertainties` にだけ付く(`engine_finding.go`)。

実プロジェクトで 979 件のどれが多いかは、この文書では確かめていない(出力が読めない)。operator が `detail` の頭の語で数えられる(下の jq)。

### `attributable_to` の決まり

`internal/taint/kinds.go` の `Kinds` の表の 1 列(`taint.attributable`)が、kind から値を引く。表にない kind は `rivus`。
`dynamic_dispatch` だけは、呼び出しごとに上書きされる(候補が 0 件のとき `rivus`、`calls.go`)。

- `target`: 読んだコードの外に元がある(`reflection`、`stored_data_boundary`、`ffi_boundary`、`global_var`、`config_read`、`exported_api_param`、`missing_source`)
- `mixed`: コードの書き方と rivus の限界の両方(`dynamic_dispatch`、`assumed_call`、`unresolved_callee`、`concurrency`)
- `rivus`: 残り全部

operator の数(rivus 3482、mixed 2555、target 249)との照合: `mixed` の kind(`dynamic_dispatch` 1666、`unresolved_callee` 723、`assumed_call` 464)の合計は 2853 で、`mixed` の 2555 より 298 多い。
`dynamic_dispatch` のうち候補 0 件のものが `rivus` に回る(上の表)ので、差はそれで説明できるはずだが、確かめていない(operator が `candidates` が空の件を数えれば分かる)。

### プロジェクトか依存かの正しい判定

一覧の各件には、プロジェクトか依存かを示す項目がない(`taint.Uncertainty` は `func` と `position` と `symbol` だけを持つ)。
内部の判定は `sg.Func.Dep`(`ir.Func.Dep`)で、Go では `internal/frontend/goir/goir.go` が `Dep: !p.Own[fn]` で決める。
`Own` は、main module、`go.work` のモジュール、ディレクトリを指す `replace` の先で、`-dep-dir` に指した所は除く。

- **一覧に入る注の大半は、プロジェクトの関数が作ったもの**。`collect` が `fn.Dep` の状態を飛ばし、`newNote` / `noteUnboundCapture` も `inDep()` のときは積まない。つまり `func` はプロジェクトの関数になる。
- 依存に関わるのに一覧に入るのは、次のとき: `func_value_into_dependency`(`symbol` が依存の関数)、`dependency_body_unread`、`scc_coarsened`(`candidates` が依存の関数)、`global_holds_nothing`(`candidates` に依存の関数)、予算・時間切れで止めた関数と `guard_limit`(`e.degraded` / `e.guardLimit` は `Dep` で絞っていない)、`path_limit` / `out_limit`(`candidates`)。
- 呼び出しの注の `position.file` は、呼び出しのある所(プロジェクトのファイル)。依存のファイルになるのは、依存の関数の中の位置を持つ記録(上の `degraded` など)。
- **位置のない注がある**: `testdata/go-curated` では `unmodeled_library_call` 22 件のうち 14 件の `position.file` が空(`curated/api.init` のような、パッケージの初期化関数の中の呼び出し)。`position.file` だけで判定すると、位置のない件が「プロジェクト」にも「依存」にも入らない。

分けるための推奨の判定(まだ出力にない。jq の例):

- 件の `func`(なければ `symbol`)から、パッケージのパスを取る(`(*pkg.T).M` と `pkg.F` と `pkg.F$1` の、`pkg` の部分)。
- それが `report.packages`(解析したパッケージ)に入っていればプロジェクト、なければ依存。`func` も `position.file` もない件(`path_limit` など、全体の記録)は「全体」として別に数える。

operator の数(プロジェクト 6178、依存 108)は `func` か `position.file` からの粗い判定で、上のものと同じかは確かめていない。
Dart と Rust のパッケージ名の取り方は、この文書では確かめていない(Go だけ見た)。

## 2. `summary.on_findings` が数えるもの

`internal/report/report_summarize.go` の `summarize`:

```go
for _, f := range r.Findings {
    seen := map[string]bool{}
    for _, u := range f.Uncertainties {
        if !seen[u.Kind] { seen[u.Kind] = true; s.OnFindings[u.Kind]++ }
```

- **数えるのは、finding 自身の `uncertainties`**(経路の 1 手ごとの注を、finding が集めたもの。`engine_finding.go`)。全体の一覧の部分集合ではない。
- 単位は「その kind の注を持つ finding の数」。同じ kind の注が 1 つの finding に何件あっても 1 と数える(finding ごと・kind ごとに 1)。
- 全体の一覧のどの件が finding に関わるか、は数えていない。経路の注の多くは `pathNote` で作られ、全体の一覧に対応する件がない(上の「経路にしか載らない注」)。
- `-pass-stats` を付けると `summary.on_findings_top`(kind ごとの、注の多い symbol 上位 10)が付く。ここまでで、finding に関わる注の「上位の symbol」は取れるが、全体の一覧の件との対応は取れない。

operator の数の読み方: `container_element_imprecision` 184 と `access_path_truncated` 183 は、finding が 225 件のうち 184 件と 183 件にその注があるという意味。全体の一覧に出ないのは、経路の注だけだから。

### 「全体の一覧のうち、finding の経路の関数に関わるもの」を出す方法

2 通り。出力だけから出せる(解析は変えない)。

**A. 経路の関数で絞る(緩い)**: finding の `source.func`、`sink.func`、`paths[].steps[].func` の集合 F を作り、全体の一覧のうち `func` が F にあるものを数える。`-detail snippet`(既定)の出力が要る(`-detail summary` は `paths` を落とす)。

**B. 同じ注で絞る(厳しい)**: finding の `uncertainties` の `(kind, symbol, position.file, position.offset)` と同じ件を、全体の一覧から数える。「finding に実際に載っている注」と一致する件だけが入る。位置のない件は数えられない。

```sh
# A: 経路の関数に関わる件
jq '([.findings[]|(.source.func, .sink.func, ((.paths//[])[]|(.steps//[])[]|.func))]|unique) as $fs
    | [.uncertainties[]|select(.func as $f|$fs|index($f))]|length' result.json

# B: finding に同じ注がある件
jq '([.findings[]|(.uncertainties//[])[]|select(.position.file!="")|[.kind,(.symbol//""),.position.file,.position.offset]|tojson]|unique) as $fk
    | [.uncertainties[]|select([.kind,(.symbol//""),.position.file,.position.offset]|tojson|IN($fk[]))]|length' result.json

# depth_limit の内訳(detail の頭の語)
jq -r '.uncertainties[]|select(.kind=="depth_limit")|.detail|split(":")[0]|.[0:30]' result.json | sort | uniq -c | sort -rn

# プロジェクトか依存か(パッケージの一覧との照合。func のない件は別。名前の最後の「.」から後ろだけを落とすので、gopkg.in/yaml.v3 のように最後の要素にドットのあるパッケージも取り違えない)
jq '.packages as $p | [.uncertainties[]|select(.func!=null)|.func|sub("\\[.*$";"")|(if startswith("(") then sub("^\\(\\*?";"")|sub("\\)\\.[^./]*$";"") else . end)|sub("\\.[^./]*$";"")|select(IN($p[]))]|length' result.json
```

### 手元の例: `testdata/go-curated`

`rivus analyze -rules rules.yaml ./...`(`testdata/go-curated` で、`-detail` の既定。2026-12-06、このコミット)。

| 数 | 値 |
|---|---|
| finding | 67 |
| 全体の一覧(`summary.program.total`) | 128 |
| 内訳 kind | `assumed_call` 44、`depth_limit` 41、`dynamic_dispatch` 15、`unmodeled_library_call` 22、`numeric_stop` 3、`reflection` 2、`unresolved_callee` 1 |
| `attributable_to` | `rivus` 66、`mixed` 60、`target` 2 |
| finding の `uncertainties` の合計 | 76 件(`container_element_imprecision` 31、`assumed_call` 20、`dynamic_dispatch` 12、`global_var` 5、`concurrency` 4、`access_path_truncated` 2、`reflection` 2) |
| `summary.on_findings` | `assumed_call` 18、`container_element_imprecision` 15、`dynamic_dispatch` 12、`global_var` 5、`access_path_truncated` 2、`concurrency` 2、`reflection` 1(finding の数) |
| 経路の関数(source・sink・各手) | 113 関数 |
| **A: 経路の関数に関わる、全体の一覧の件** | **60 / 128**(`assumed_call` 23、`depth_limit` 19、`dynamic_dispatch` 8、`unmodeled_library_call` 6、`numeric_stop` 2、`reflection` 2) |
| **B: finding に同じ注がある、全体の一覧の件** | **28 / 128**(`assumed_call` 19、`dynamic_dispatch` 7、`reflection` 2) |

読み取れること:

- `on_findings` の kind(7 種)のうち、全体の一覧にもあるのは `assumed_call`、`dynamic_dispatch`、`reflection` だけ。`container_element_imprecision`、`global_var`、`concurrency`、`access_path_truncated` は経路の注で、全体の一覧に対応する件がない。
- finding に載る注は、全体の一覧の 128 件のうち 28 件(約 22%)。経路の関数まで広げても 60 件(約 47%)。**finding に関わらない件が半分以上**。
- 全体の一覧の `unmodeled_library_call` 22 件は、symbol で数えると 8 種類(同じ関数の呼び出しが繰り返される)。`assumed_call` 44 件は、symbol が全部違う(クロージャごと)。(kind, func) で数えると 128 件が 88 件になる。
- `-detail summary` の出力は、finding の `paths` と snippet を落とすが、**全体の一覧は落とさない**: 113 件の snippet も残る(`report_detail.go` の `WithDetail` は `out.Uncertainties` に触れない)。この例では出力 261 KB のうち、全体の一覧が約 57 KB。件数が 6,286 件なら、一覧が出力の大半になる。`dynamic_dispatch` の `candidates` も一覧ごとに残る(この例では最大 38 件)。

実プロジェクト(memos)の A・B の数は、operator が上の jq で出す。

## 3. 要約の出し方を変える案

どの案も、まだ実装していない。どれにするかは決めない。共通の前提:

- 出力の形は `rivus.result/8`(`internal/report/report.go` の `SchemaVersion`)。`report.Load` は版が違う保存済みの結果を読まない(`unsupported schema`)ので、**項目の追加でも版を上げる運用なら、保存済みの結果が読めなくなる**。`kinds.go` のコメントも、kind を足すときに版を上げると書く。項目を足すだけで版を上げるかは決まりがあるか、この文書では確かめていない(CHANGELOG を見ると、`summary` に項目を足すときに版を上げている: `rivus.result/6`、#642)。
- 全体の一覧を読む既存の処理がある: `rivus models coverage`(`internal/report/coverage.go`。`unmodeled_library_call` の `recv` / `operands` を使う)、`summary.callback_param_unresolved`(`report_callbackparam.go`)、`benchcmp` など。一覧の形や既定を変えると、これらに効く。
- 利用者は 2 通り: LLM(一覧を丸ごと文脈に入れる、件数が文脈の大きさになる)と人(finding から入って、その経路の注を読む。全体の一覧は「解析の限界がどこに多いか」を見る)。

### 案 1: kind ごとの件数だけを既定で出し、一覧は `-detail` で出す

- 中身: `-detail summary` では `summary.program`(kind ごと・`attributable_to` ごとの件数。もうある)と `top_symbols` だけを出し、`uncertainties` は空にする。`-detail snippet`(または新しい水準)で今のとおり出す。
- 失われるもの: 一覧の件ごとの `func` / `position` / `detail`。「どの関数の呼び出しがモデルなしか」は、`top_symbols`(上位 10)でしか分からなくなる。LLM が、finding に関わらない件の `detail` を見て「ここは確かめたい」と判断することはできなくなる。`rivus models coverage` が読むのが保存済みの結果なら(`Load` を使うか、この文書では確かめていない)、保存を完全なまま出力だけ減らせば効かない。
- 互換: `-detail summary` の出力が変わる(既定の水準を使う人には中身が変わる)。形は同じで、配列が空になるだけなら版は上げずに済むかもしれないが、「空の一覧」と「件がない」を区別できなくなるので、`summary.program.total` と並べて読ませる必要がある。
- 効果: この例では出力の約 22% が減る。実プロジェクトでは、finding 225 件に対して一覧が大半になるはずだが、数は確かめていない。

### 案 2: finding に関わる件を先に出す(順を変える)

- 中身: 一覧を、A(または B)に当たる件、残りの順に並べる。または、各件に `on_finding: true` のような印を付ける。`engine_collect.go` の並べ替え(`position.file` / `offset` / `kind`)を変える。
- 失われるもの: なし(並べ替えと印だけ)。位置の順で読むのが自然な使い方(ファイルごとに見る)は崩れる。
- 互換: 並べ替えだけなら形は同じ。項目を足すなら版を上げるかどうか。`determinism_test` など、順に頼るテストが変わる。
- 限界: 件数は減らない。LLM が全部読む場合は、先に出るだけで文脈の大きさは同じ。途中で切る使い方(先頭の N 件だけ読む)なら効く。B は位置のない件を数えられず、A は緩い(この例で 60 / 128 と 28 / 128)ので、どちらの定義にするかを決める必要がある。

### 案 3: 同じ関数・同じ kind(または同じ symbol)をまとめる

- 中身: `(kind, func)` または `(kind, symbol)` で 1 件にして、`count` と、代表の位置と、位置の一覧(上限付き)を持たせる。`func_value_into_dependency` は既にこの形(`engine_collect.go` の `fvNotes`: 「N places in M functions」)。
- 失われるもの: 件ごとの位置と `detail`(同じ symbol でも、呼び出しごとに `recv` / `operands` の型が違うことがある)。`models coverage` が `operands` を件ごとに使うので、まとめるなら代表の 1 件に `operands` を持たせるか、まとめる前の形を別に残す必要がある。`dynamic_dispatch` は `candidates` が呼び出しごとに違うので、まとめにくい(まとめるなら候補の和)。
- 互換: `uncertainties` の件の意味が変わる(1 件 = 1 か所ではなくなる)ので、`rivus.result/N` を上げるのが妥当。`summary.program` の件数の意味(「か所の数」)も変わるので、その数を使う `benchcmp` などに効く。
- 効果: この例では (kind, func) で 128 → 88、`unmodeled_library_call` を symbol でまとめると 22 → 8。実プロジェクトでは `unmodeled_library_call` 1024 件は、symbol で数えると大きく減るはず(`top_symbols` にある同じ symbol の繰り返し)。確かめていない。

### 案 4: kind の中の理由を分ける(`depth_limit` など)

- 中身: `depth_limit` の detail の頭の語(`candidate_limit` など)を、別の項目(`reason`)や `summary.program.by_reason` にして、数と内訳を出す。`rivus_share` と `depth_limit_share`(`Summary` のコメントに「下げたい数」とある)の読み方が詰めやすくなる。
- 失われるもの: なし(項目の追加)。
- 互換: 項目の追加。kind は増やさない(増やすと `kinds.go` の表と文書の表が要る)。
- 効果: 件数は減らない。「979 件の depth_limit のうち、何が多いか」が 1 目で分かる。

### 案 5: 依存かプロジェクトかを項目にする

- 中身: 件ごとに `scope: project | dependency | program` を付ける(上の判定を解析側で持つ)。既定の出力は `project` だけにして、依存と全体は件数だけにする、という使い方ができる。
- 失われるもの: 件数が少ないので(operator の数で依存 108 件)、既定で絞るほどの効果はない。分類として足すだけなら失うものはない。
- 互換: 項目の追加。

### まとめ(判断の材料)

| 案 | 件数が減る | 情報が失われる | 版・互換 |
|---|---|---|---|
| 1 一覧を既定で出さない | 大きく減る | 件ごとの位置・detail | `-detail summary` の中身が変わる |
| 2 finding に関わる件を先に | 減らない(読む順が変わる) | なし | 順だけなら形は同じ |
| 3 同じ関数・kind でまとめる | 減る(例では 3 割、`unmodeled_library_call` は大きく) | 件ごとの位置・型 | 件の意味が変わる(版を上げる) |
| 4 理由を分ける | 減らない | なし | 項目の追加 |
| 5 scope を付ける | 減らない | なし | 項目の追加 |

案の組み合わせもできる(例: 4 と 5 を足したうえで、2 で並べ、1 で既定を絞る)。実プロジェクトの数(A・B、`depth_limit` の理由別、symbol ごとの重複)は、operator が上の jq で出せば、案の効果を見積もれる。
