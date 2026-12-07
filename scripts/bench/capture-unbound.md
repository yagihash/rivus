# G18: `capture_unbound` / `assumed_call` の行の一覧と、捕まえた値の束縛の設計の案

文書だけ。コード・基準・CI は変えていない。実装は別のタスクで、`internal/taint/` を触る 00177 のマージのあとに始める。

`capture_unbound` は、閉包が「作った場所」から離れて呼ばれるとき、閉包が捕まえた値(`FreeVars`)が呼び出しの位置で結ばれず、その値を通る流れを追わない、と言う uncertainty(kind は `depth_limit`)。`assumed_call` は、閉包を別の関数に渡した・格納した・返したときに、作った場所で「呼ばれたものとして」捕まえた値の分だけ適用した、と言う uncertainty(kind は `assumed_call`)。この 2 つは、閉包を作る位置に対で付く。

## 測定の条件

| 項目 | 値 |
| --- | --- |
| rivus | `880da9495eaa987612f72198a4c39cf8425b6339`(main。この文書を足す前の作業ツリーはきれい) |
| rivus-bench | `df1134f73fdde54425f1001ddc15c5347deab6f5`(v0.5.0、`scripts/bench/rivus-bench.version`) |
| 機械 | Darwin/arm64(手元) |
| Dart の extractor | この commit のソースから `dart compile exe` で作ったもの。PATH にあった `rivus-dart` は別のソースで作られていて(rivus が警告を出す)、最初の Dart の測定はそれで走ったので、作り直して測り直した(分類の数は変わらなかった) |

測り方(rivus の作業ツリーで。`./rivus` は `go build` したもの):

```
BENCH_LANGS=go   BENCH_FLOW_FLAGS=default BENCH_ANALYSIS_DIR=<dir>/go-default   scripts/bench/flow.sh <out>
BENCH_LANGS=go   BENCH_FLOW_FLAGS=numeric BENCH_ANALYSIS_DIR=<dir>/go-numeric   scripts/bench/flow.sh <out>
BENCH_LANGS=dart BENCH_FLOW_FLAGS=default BENCH_ANALYSIS_DIR=<dir>/dart-default scripts/bench/flow.sh <out>   # RIVUS_DART_EXTRACTOR=<この commit の extractor>
BENCH_LANGS=dart BENCH_FLOW_FLAGS=numeric BENCH_ANALYSIS_DIR=<dir>/dart-numeric scripts/bench/flow.sh <out>
```

- `default`: `rivus analyze -no-builtin-sources-sinks -no-project-rules`(`-numeric-taint` なし)。文字列の行だけ(Go 370 行、Dart 460 行)。
- `numeric`: 上に `-numeric-taint` を付けたもの。全部の行(Go 844 行、Dart 1137 行)。`scripts/bench/flow.sh` と `make bench-flow` の数は、いつもこちら。

行ごとの `analyze` の結果(`<dir>/<lang>-<flags>/<lang>/<fixture>.analysis.json`)から、`kind` が `assumed_call` か、`detail` が `capture_unbound` で始まる uncertainty を全部取り出し、位置がフィクスチャのファイル(`fixture.go`、`main.go`、`lib/…`)にあるものと、ハーネス(`harness/rt/…`)にあるものを分けた。

## 1. 一覧

### 1.1 数

分類は `rows.tsv`(`benchcmp`)のもの。「CU/AC が付く行」は、その行の関数(か、その中の閉包)に `capture_unbound` と `assumed_call` の対が付いている行。

| 言語・フラグ | 行 | match | match_caveat | uncertain_miss | uncertain_false_positive | control_ok | 暗黙 | **CU/AC が付く行** |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Go `default` | 370 | 163 | 34 | 11 | 6 | 139 | 3 + 14 | uncertain_miss **5**、control_ok 5 |
| Go `numeric` | 844 | 357 | 73 | 14 | 12 | 299 | 6 + 83 | uncertain_miss **10**、control_ok 10 |
| Dart `default` | 460 | 235 | 34 | 0 | 0 | 181 | 6 + 4 | **0** |
| Dart `numeric` | 1137 | 518 | 68 | 0 | 0 | 396 | 12 + 143 | **0** |

- **`match_caveat` と `uncertain_false_positive` に、`capture_unbound` / `assumed_call` が付く行は 0**(4 通りとも)。finding 自身の `uncertainties`(行ごとの TSV の `uncertainty_kinds`)に両方とも一度も出ない。出るのは、結果全体の `uncertainties` の中だけ(`scripts/benchcmp/README.md` の分類の定義のとおり、これは検出しなかった行の `uncertain_miss` を決める)。出る種類は `container_element_imprecision`、`dynamic_dispatch`、`concurrency`、`global_var`、`unresolved_callee` だけ。
- 検出しなかった行(`uncertain_miss`)のうち、`capture_unbound` が理由の行は、Go の既定のフラグで **5 行**(`uncertain_miss` 11 行の 5)、`numeric` で **10 行**(14 行の 10)。残りは別の原因: 既定のフラグの 6 行は `deferstmt--panic`・`deferstmt--recover-indirect`・`indexexpr--string`・`rangestmt--string`・`sliceexpr--string`・`strings-map` の文字列の行、`numeric` の 4 行は `deferstmt--panic`・`deferstmt--recover-indirect`(`recover()` の値を追わない `unsupported_construct`)。この 4 つの fixture のファイルには `assumed_call` も `capture_unbound` も無い。
- `control_ok` の行(流れない行)にも、同じ閉包が付く(`ctrl_1`/`ctrl_2`)。検出しないので、分類は `control_ok` のまま。数には入れない(`CU/AC が付く行` の `control_ok` は、この意味)。
- ほかに、ハーネスの位置にある対がある: Go は fixture ごとに `harness/rt/go` の `Explore`・`ExploreND`・`P` などに、Dart は全 215 fixture の `rt.dart` の `runSeq$1`(1 つ捕まえる)に付く(Go は `numeric` も `default` も 166 fixture)。`benchcmp` は数えない(ハーネスの位置)。さらに Go は、全 fixture の `main.go` に `assumed_call: flag.Visit has no body and no model`(166)があり、これは閉包の束縛とは別物で、行の関数ではない。

### 1.2 Go: 行ごとの一覧(`capture_unbound` が理由の `uncertain_miss`)

fixture は `rivus-bench/fixtures/go/<fixture>/fixture.go`。`CU/AC の位置` は閉包を作る位置(`行:列`)。`numeric` の行は int と文字列の 2 つ(`<id>` と `<id>-string`)、`default` は文字列の行だけ。

| # | fixture | 行(int / 文字列) | source → sink | CU/AC の位置 | 形 | フラグ |
| --- | --- | --- | --- | --- | --- | --- |
| B1 | `forstmt--loopvar-closure` | `loopvar-first` / `loopvar-first-string` | `28:17` → `34:2` / `39:17` → `45:2` | `29:19` / `40:19` | ループで作った閉包をスライスに積み、あとで `fs[0]()` | numeric は両方、default は文字列だけ |
| B2 | `funclit--returned` | `returned-capture` / `returned-capture-string` | `36:7` → `41:2` / `52:7` → `57:2` | `29:9` / `45:9` | 関数が閉包を返し、呼び出し側が `c()` | 同上 |
| B3 | `rangestmt--loopvar-closure` | `loopvar-capture` / `loopvar-capture-string` | `27:13` → `35:2` / `39:16` → `47:2` | `30:19` / `42:19` | range のループ変数を捕まえた閉包をスライスに積み、`fs[0]()` | 同上 |
| B4 | `sendstmt--func-value` | `func-captured` / `func-captured-string` | `38:7` → `48:2` / `52:7` → `62:2` | `39:7` / `53:7` | 閉包をチャネルに送り、受けた値を呼ぶ | 同上 |
| B5 | `rangestmt--func-iterator` | `iterator-yield` / `iterator-yield-string` | `40:7` → `47:2` / `57:7` → `64:2` | `44:11` / `61:11`(2 つ捕まえる) | range-over-func: 本体が閉包として渡り、`yield(n)` で呼ばれる | 同上 |

- 数は B1〜B5 × int/文字列 = 10 行(`numeric`)、文字列の 5 行(`default`)。`scripts/benchcmp/README.md` の B の節と `scripts/bench/uncertain-miss.md` のまとまり 1(rivus-bench v0.2.0 の時点の 5 行)と同じ行で、**v0.5.0 の今も増減も位置の動きも無い**。
- 同じ閉包は、`ctrl_1`・`ctrl_2`(流れない行)、`fixture()`(ハーネスが全部の variant を呼ぶ関数。`forstmt--loopvar-closure` の `11:19`、`rangestmt--loopvar-closure` の `11:19`(2 つ捕まえる))、`funclit--returned` の `counter`(`20:9`)にも付く。行にならない。
- `numeric` の一覧は 23 対(行 10 + ctrl 10 + 行にならない 3)、`default` は 10 対(行 5 + ctrl 5)。

### 1.3 Dart

**フィクスチャの位置の `capture_unbound` / `assumed_call` は 0**(`default`・`numeric` とも)。Dart の rivus-bench の閉包の行(`functionexpression`・`functionexpressioninvocation`・`functiondeclarationstatement`・`functionreference`・`implicitcallreference`・`methodinvocation--implicit-call`)は、全部**閉包を作った関数の中で呼ぶ**(または捕まえるものが無い)ので、`match`(か、関数値の呼び出しの `dynamic_dispatch` / `unresolved_callee` が付く `match_caveat`)で、束縛の問題に当たらない。

つまり Dart には、閉包が「作った関数の外に出て呼ばれる」行が rivus-bench に無い。Dart の穴は、次の節のプローブで測った。

## 2. 形

### 2.1 rivus-bench の行の形

| 形 | 行 | 作る関数と呼ぶ関数 | 呼び先を決めるもの |
| --- | --- | --- | --- |
| スライスに積んで、あとで `fs[0]()` | B1、B3 | 同じ関数 | 呼び出しの候補(型で決まる `Callee.Candidates`。`valuecalls` も 1 つ見つける) |
| 閉包を返す | B2 | 別の関数(作る関数が返し、呼び出し側が呼ぶ) | 同上 |
| チャネルで送る | B4 | 同じ関数 | 同上 |
| range-over-func の本体を渡す | B5 | 別の関数(`yield` を呼ぶ関数に、本体の閉包が渡る) | `valuecalls`(`yield` の引数から) |

プローブ(下)で、`bench` に無い形も測った。

### 2.2 プローブ(bench に無い形)

使い捨ての小さなプロジェクトに、1 つの形ごとに `source()` を捕まえた閉包を作り、`sink` に流す関数を並べた(リポジトリには足していない)。`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint`、rules は `source` / `sink` だけ。結果は「sink の finding があるか」と「閉包を作る位置の `capture_unbound` / `assumed_call`」。

| 形 | Go(finding / uncertainty) | Dart(同) |
| --- | --- | --- |
| 閉包を返し、呼び出し側で呼ぶ(B2) | **見逃し**。CU+AC(返す関数の中の位置) | **見逃し**。CU(AC は無い) |
| 返した閉包を 2 段通す(`mkTwice`) | **見逃し**。CU+AC | **見逃し**。CU |
| 引数で渡して、渡された関数が呼ぶ(`apply(f)`) | **見逃し**。CU+AC(作る位置) | **見逃し**。CU+AC |
| 引数を 2 段通す(`twice(f)`) | **見逃し**。CU+AC | **見逃し**。CU+AC |
| ローカル関数を引数で渡す(`apply(g)`) | (形が無い) | **見逃し**。CU+AC |
| フィールドに入れて `b.f()` | **見逃し**。CU+AC+`dynamic_dispatch`。候補に、別の関数が作った同じ型の閉包が混ざる(型だけで決まる) | **検出**(`func_cells`、`unresolved_callee` + AC) |
| マップに入れて `m["k"]()` | **見逃し**。CU+AC | **検出**(同) |
| スライスに入れて `fs[0]()`(B1 の形) | **見逃し**。CU+AC | **検出**(同) |
| チャネルで送る(B4) | **見逃し**。CU+AC | (Dart にチャネルは無い) |
| グローバルに入れて呼ぶ | **見逃し**(作る関数で呼ぶ形も、別の関数で呼ぶ形も)。CU+AC+`dynamic_dispatch` | **検出**(作る関数の中で呼ぶ形。同) |
| 枝で別の閉包を選んで呼ぶ(`if … { f = closure } else { f = other }`) | **見逃し**。**CU だけ**(AC は無い。同じ関数で作って呼ぶのに結ばれない) | **検出**(`dynamic_dispatch`) |
| メソッド値・ティアオフ(`g := t.Get`) | **検出** | **検出**(`func_cells`) |
| 閉包の中の閉包を呼ぶ | **検出** | **検出** |
| その場で `go`・`defer`・`sort.Slice`・`forEach`・`map`・`Future.then` に渡す | **検出** | **検出** |
| 引数の関数が呼ぶ閉包を、さらに引数に取る(`h := func(g func() int) int { return g() }; h(closure)`) | **見逃し**。CU+AC | — |
| range-over-func(`for v := range seq`、`seq` はローカルの閉包) | **検出** | — |

読み取れること:

1. **ことの核は、閉包を作った関数と呼ぶ関数が別のとき**(返す、引数で渡す、フィールド・マップ・チャネルに入れて別の関数で呼ぶ)。B2 と同じ原因。
2. **同じ関数で作って呼ぶときも、Go は結ばれないことがある**: 枝の選び(φ)、スライス・マップ・チャネルを通ると、`valuecalls` が候補を見つけても `Bind`(作った命令)が付かない。`DBG` の出力(一時的に入れて戻した)で、`s_cond`・`s_chan`・`s_map` の呼び出しは候補が 1〜2 つ見つかっているのに、`ci.CandidateBindings` が空で、`applySummary` が足りない引数を `KUndef` で埋めて `capture_unbound` を出す。なぜ φ(同じ関数)で `Bind` が付かないかは、この文書では確かめていない(`valuecalls.funcsOf` の `f == home` の条件の近くのはず)。
3. **Dart は、同じ関数で作って別の値の中から呼ぶ形を、`func_cells`(関数値をセルに運ぶ)で結んでいる**。Go には無い(`funcCellsOn` が Dart だけ)。Dart も、返す形と引数で渡す形は Go と同じ穴。

## 3. 今の仕組み(読んだこと)

- 閉包は関数(`sg.Func`)で、`Params`(宣言した引数)のあとに `FreeVars`(捕まえた値。Go で書き換えるものは `OpAlloc` のセルのポインタ)が続く。閉包を作る `OpMakeClosure` の `Args` が、捕まえた値。
- 閉包の summary は、捕まえた値を `Param` の要素(`Index >= declared`)として持つ(`usesCaptures`)。
- **作った場所で閉包を直接呼ぶ**(`in.Bindings = mc.Args`、`sg.link`): `FreeVars` は作った場所の値に結ばれる。ここまでは問題が無い(Dart の rivus-bench の閉包の行が全部 `match` なのは、これ)。
- **`valuecalls` の候補**(`ValueCands`)に、閉包を同じ関数で作ったときだけ `Bind` が付き(`valuecalls.go` の `refClosure`)、`CandidateBindings`(`sg/build.go` の `resolveValueCalls`)として、`valueCandidates` と `callBody` の `applySummary(cx, fn, b, …)` に渡る。
- **束縛が無いとき**: `applySummary`(`summary_apply.go`)が、足りない引数を `KUndef` で埋め、`usesCaptures` なら `noteUnboundCapture`(`summary_closure.go`)で `capture_unbound` を出す。位置は閉包を作った場所(`closureMakers`)。呼び出しが「関数が返した閉包」なら(`ValueCands` の `Returned`)、呼び出しに経路の注も付く。
- **`captured`(`calls_capture.go`)**: 作った場所で、閉包が `Escapes`(渡す・格納・返す)なら、summary を捕まえた値に適用する(`applyMade`。`assumed_call`)。宣言した引数は `KUndef`、結果と throw は適用しない(`what it returns is not applied`)。だから「捕まえた値が書き込む先(セル・出力)」は作った場所で結ばれるが、「捕まえた値が結果に届いて、呼び出し側が受ける」流れ(B1〜B4)は結ばれない。B5 の本体は、`yield` の引数(宣言した引数)と、`r` への書き込み(捕まえた値のセル)の両方が要る。
- モデルの `calls` の行が閉包を具体化する場合は、`coveredByModel`(`callrows.go`)が `assumed_call` を外す。**二重に数えないための前例**。
- Dart の `func_cells`(`funccells.go`): 作った閉包の ID を `FUNC` の要素としてセルに入れ、関数値の呼び出しで、セルが持つ関数の summary を `closureBindings(fn)`(**今の関数で作ったものだけ**)で適用する。

## 4. 設計の案

3 つの案。評価は、(a) 失敗の重さの順(`silent_miss` → `false_positive` → `uncertain_miss` → `uncertain_false_positive` → `match_caveat` → `match` → `control_ok`)に沿うか、(b) 決定性と規模(G7: `closures` 形、`summary_elems`・`summary_steps`)、(c) `assumed_call` をどうするか、(d) 直らない形と、そこに残す uncertainty。

### 案 1: `Bind` を広げる(同じ関数で作って呼ぶ形を結ぶ)

`valuecalls` の `Bind` を、φ・コピーのほか、スライス・マップ・チャネル・フィールドを通って見つけた候補でも付ける(閉包を作った命令が、呼び出しと同じ関数にあるとき)。`valueCandidates` / `callBody` は今の経路のまま、`CandidateBindings` が埋まる。Go のセルに関数値を運ぶこと(Dart の `func_cells` を Go にも)は、候補を見つける側(今は `valuecalls` と型)のままにして、触らない。

- 直る: B1、B3、B4(3 行 / int と文字列で 6 行)。プローブの φ の選び、`s_map`・`s_slice`・`s_chan`・`s_global`(作る関数の中で呼ぶもの)。
- 直らない: B2、B5、引数で渡す形、別の関数で呼ぶフィールド・グローバル。
- (a) 見逃し(`uncertain_miss`)を `match_caveat` に動かす向き。**ただし**、同じ要素のセルを共有するスライス・マップは、`fs[0]` が全部の要素を読むので、流れない行(`ctrl_1`・`ctrl_2`)が `control_ok` から `uncertain_false_positive`(`container_element_imprecision` つき)に動く。B1・B3 の ctrl の 4 行(`numeric`。`default` は 2 行)が当たりうる(B4 のチャネルも、要素を混ぜるなら同じ)。実際にどの行が動くかは、PR 1 の測定で決まる。`control_ok` → `uncertain_false_positive` は、重さの順で 1 段の悪化だが、同じ PR で `uncertain_miss` → `match_caveat` が起きる。ラチェットは言語ごとの全体で比べるので、基準の更新(`gmake bench-baseline`、`gmake bench-baseline-default`)に、行ごとの動きを書く。
- (b) 呼び出しの束縛が増えるだけで、summary の形は変わらない。`callSig` は `bindings` を読むので、再解析の回数は今と同じ程度のはず。`closures` 形(1 つのヘルパーに 50〜200 の閉包)は `maxCallbacks` / `ValueEnumerateMost` を超えて、候補を追わない(`candidate_limit`)ので当たらない。規模のゲートは、PR ごとに `scalecmp` で確かめる。
- (c) `assumed_call` は、その閉包の使い方が**全部**束縛つきの呼び出しなら外す(`coveredByModel` と同じ作り: `coveredByCalls`)。1 つでも別の関数に渡る・格納されるなら、残す。判定は実行前に決まる(プログラムの形だけ)ので、決定的。
- (d) 残る形と uncertainty: `capture_unbound` は、束縛が見つからない呼び出し(型だけで決まった候補、別の関数で作った閉包)に付く今の文言のままでよい。

### 案 2: 閉包の値に、捕まえた値のセルを持たせる

閉包を作る `OpMakeClosure` で、閉包の値のセル(`Loc{own(dst), ""}`。`funccells` が `FUNC` を入れているのと同じ根)に、`/cap:<閉包の ID>:<i>` の道で、捕まえた値 `i` を置く(値ならコピー、書き換えるセルならそのセルへのポインタ = 別名)。関数値の呼び出しで、候補が閉包 `fn` で束縛が無いとき、`FreeVars[i]` を「呼ぶ値のセルの `/cap:<fn の ID>:<i>`」に結ぶ(`sg.Value` の見かけの値を作る)。道に ID を含めるので、1 つのスライスに別の閉包が入っていても、候補の ID の分だけを結ぶ。

- 直る: 案 1 の全部と、B2(返す)・引数で渡す形(`apply(f)`、`twice(f)`)・フィールドとマップとグローバルを別の関数で呼ぶ形。B5(range-over-func)は、本体が書き込む `r`(捕まえたセル = 別名が要る)と `yield` の引数(宣言した引数。呼び出しの側が持つ)の両方が要るので、**別名が運べれば**直る。
- 決め手の確認(**実装の PR 1 で最初に確かめる**): セルの中に、ポインタ(別名)を置いて、あとで読み、書き込みが元のセルに届くか(`ptrAlias` / `copyOf`)。届かなければ、「書き換えない捕まえた値(`onlyLoaded`、`cellclosure.go`)だけをコピーで運ぶ」に縮める(B2 の `n += 0` や B5 の `r = v` は書き換えるので、この縮めでは直らない。B1・B3・B4 は読むだけなので直る)。
- (a) 案 1 と同じ向き(見逃し → `match_caveat`)。セルの粒度は 1 つの `make_closure` の位置(ループの繰り返しで作った閉包は 1 つに混ざる)なので、流れない行(`ctrl`)の悪化は案 1 と同じ型(スライスに積む B1・B3 の ctrl)。B2 の ctrl は、同じ関数を別の引数で呼ぶだけなので、混ざらなければ増えない。
- (b) **summary が大きくなる**: 閉包を返す関数・閉包を引数に取って呼ぶ関数の summary に、`/cap` の道の要素が入る(捕まえた値の数 × 候補の数)。候補は `ValueEnumerateMost` までで、超える呼び出しは `candidate_limit` のまま。`closures` 形(上の理由で超える)は影響が小さい見込みだが、`summary_elems` と `summary_steps` の上限(`closures` で 2.1 / 2.2)に対して**測る必要がある**。順序に依らないこと(候補の和集合を全部適用する。`applyFuncCells` と同じ決まり)を保つ。
- (c) `assumed_call`: 閉包の候補になる呼び出し(`ValueCands` / `Candidates` に ID がある、プログラムの形で決まる)が 1 つでもあれば、作った場所では適用しない(呼び出しが束縛して適用するので)。候補になる呼び出しが無い閉包(ライブラリに渡す、`go` で渡す)は、今の `assumed_call` のまま。「実行中に束縛できたか」で決めない(順序に依ると決定的でなくなる)。
- (d) 残る形: ライブラリ・依存先(本体を読まない)に渡った閉包、`any`・`reflect` を通った閉包、同じ `make_closure` で作った複数の実体の区別(ループの繰り返しなど。1 つに混ざる = 過大近似の向き)。`capture_unbound` は、呼び出しの候補が閉包だが、セルに `/cap:<ID>` が無いときだけ残す(文言は「セルに束縛が無い」に直す)。

### 案 3: 作った場所で、閉包の結果と引数も仮に結ぶ(`assumed_call` の延長)

作った場所の `applyMade` で、結果と宣言した引数も適用する: 閉包の値のセルに `/ret` と `/arg:<j>` の道を作り、作った場所で `/arg:<j>` の内容を宣言した引数として適用して、結果を `/ret` に書く。関数値の呼び出しは、引数を `/arg:<j>` に書き、結果を `/ret` から読む(束縛ではなく、セルを通した約束)。

- 候補の ID を決めなくてよい(閉包の値のセルに付く)ので、`valuecalls` / 型の候補に依らない。B1〜B4 は直る。B5 も、`yield(n)` の引数が `/arg:0` に書かれ、作った場所の本体が読む。
- (a) 見逃しを減らす向きだが、**関数値のすべての呼び出しの意味が変わる**(結果を `/ret` から読むので、候補が型で決まる呼び出しの `ValueCands` を使う今の経路と、二重の経路になる)。誤検出の増え方が、案 1・案 2 より読みにくい。
- (b) すべての関数値の呼び出しの summary が変わる(引数のセルへの書き込みと、`/ret` の読み)ので、`summary_elems` が一番広く動く。
- (c) `assumed_call` は延長して残す(「呼ばれたものとして」を、結果と引数まで広げる)。外せない。
- (d) 捕まえた値の束縛は、作った場所だけなので、閉包の実体の区別は案 2 より粗い。

### 比較

| | 案 1 | 案 2 | 案 3 |
| --- | --- | --- | --- |
| bench の B1・B3・B4 | 直る | 直る | 直る |
| B2(返す) | 直らない | 直る | 直る |
| B5 | 直らない | 別名が運べれば直る | 直る見込み |
| 引数で渡す形 | 直らない | 直る | 直る |
| 規模(`summary_elems` など) | 変わらない | 増える(測る) | 一番広く動く |
| `assumed_call` | 全部束縛された閉包では外す | 候補になる閉包では外す | 残す(延長) |
| 変更の大きさ | 小 | 中 | 大 |
| 確かめること | `Bind` が付かない原因 | セルに別名が置けるか | 呼び出しの意味の変更の影響 |

## 5. 勧める案と、PR の分け方

**勧める: 案 1 を先に、案 2 を次に。**

- 案 1 は、B の 5 行のうち 3 つ(B1・B3・B4。int と文字列で 6 行)を、summary の形を変えずに結べる見込み。同じ関数で作って呼ぶのに結ばれない形(`s_cond` など、プローブで Go だけ)は、バグに近い。
- B2 と B5 は、作った関数と呼ぶ関数が別なので、案 1 では直らない。案 2 が要る。B5 は別名が運べるかに依り、G12(暗黙の呼び出し。`yield` → range の本体の辺)の直しとも別に要る(`scripts/benchcmp/README.md` の B の節にあるとおり、辺が付いても束縛が要る)。
- 案 3 は勧めない: 関数値のすべての呼び出しの意味を変えるわりに、案 2 より精度が低い。

分け方(各 200 行ほど。実装は 00177 のマージのあと):

1. **PR 1: 同じ関数で作った閉包の束縛が付かない原因を直す(案 1)**。`valuecalls` の `Bind` を φ・スライス・マップ・チャネルを通った候補にも付ける。固定するテスト(`internal/taint`、`internal/valuecalls`)は、プローブの形(`s_cond`・`s_map`・`s_slice`・`s_chan`)と、B1・B3・B4 の形。`assumed_call` は、まだ外さない。`bench` の基準の更新(B1・B3・B4 が `match_caveat` へ、ctrl の一部が `uncertain_false_positive` へ)。
2. **PR 2: `assumed_call` の二重を外す(`coveredByCalls`)**。閉包の使い方が全部、束縛つきの呼び出しなら、作った場所の適用を外す(`coveredByModel` に並べる。`callrows.go`)。`capture_unbound` の `Returned` の注はそのまま。
3. **PR 3: 閉包の値のセル(`/cap`)を置く(案 2 の前半)**。作る側だけ: 道に置く(コピーまたは別名)。呼び出しは読まない。なので結果は変わらず、`summary_elems` の増え方だけを測る(`closures` 形と、B2 の形)。**ここで別名が置けるか**を確かめて、置けなければ縮める。
4. **PR 4: 呼び出しで `FreeVars` をセルに結ぶ(案 2 の後半)**。束縛が無いときだけ、候補の `/cap:<ID>:<i>` を読む。B2・引数で渡す形が直る。`assumed_call` を候補になる閉包で外す(PR 2 の延長)。
5. **PR 5: B5(range-over-func)**。別名が運べるときだけ。G12 の暗黙の辺の直しと、順序を合わせる。

各 PR のあとに `gmake bench-flow`(`numeric`)と `BENCH_FLOW_FLAGS=default`(既定のフラグ)の両方、`scalecmp`(`closures`・`deepstruct`)を測る。Dart は、PR 1〜2 の閉包に影響しない見込みだが、PR 3〜4 で `funccells`(`closureBindings` は今の関数で作ったものだけ)に同じ `/cap` を使えば、Dart の「返す・引数で渡す」の穴(プローブの `sReturned`・`sArgApply`・`sLocalFnArg`)も同じ PR で直る。Dart の rivus-bench に、この穴の行が無いので、直ったことは rivus-bench の行では見えない(行を足すのは rivus-bench の側の仕事)。

## 6. この文書でやっていないこと

- コード、基準、CI は変えていない。
- Rust は測っていない(G18 のこの項目は Go と Dart)。
- 案 1 の「`Bind` が付かない原因」と案 2 の「セルに別名が置けるか」は、確かめていない(それぞれ PR 1・PR 3 の最初の手順)。プローブの表は一回の手元の実行で、`DBG` の出力は一時的な出力を入れて戻したもの(`internal/taint/calls.go` に差分は残っていない)。

## 7. 案 1 の直し(PR 1)の後の数

「`Bind` が付かない原因」(2 節の 2 の確かめ): φ の形でも、スライス・マップ・チャネルの形でも、`valuecalls` の `funcsOf` が `Bind` を付けないのではなかった。**抽出器の呼び出しグラフが、関数値の型で決めた候補(`Callee.Candidates`)を持つとき、`valuecalls.resolve` はそれを `ValueCands` に写すだけで `Bind` を付けず、`sg.resolveValueCalls` は `len(Candidates) > 0` の呼び出しを丸ごと飛ばしていた**(`CandidateBindings` が作られない)。`s_cond`・`s_slice`・`s_map`・`s_chan` は、全部これ(候補は 1〜2 つ。型が同じ閉包)。

直し: 候補を写すとき、その候補の閉包を**呼ぶ関数がちょうど 1 か所で作っていて、何かを捕まえている**なら、その `make_closure` を `Bind` にする(`valuecalls.madeHere`)。`sg.resolveValueCalls` は、抽出器の候補を残したまま `CandidateBindings` だけ作る。

測り方は 0 節のとおり(Go だけ。Dart は、この環境で Dart の CLI が動かず、測っていない)。`scripts/benchcmp` の分類(行の数は変わらない)。

| 言語・フラグ | match | match_caveat | uncertain_miss | uncertain_false_positive | control_ok |
| --- | ---: | ---: | ---: | ---: | ---: |
| Go `default` 前 | 163 | 34 | 11 | 6 | 139 |
| Go `default` 後 | 163 | 37 | 8 | 8 | 137 |
| Go `numeric` 前 | 357 | 73 | 14 | 12 | 299 |
| Go `numeric` 後 | 357 | 79 | 8 | 16 | 295 |

動いた行は、これだけ(`silent_miss`・`false_positive` は 0 のまま、ほかの行は動かない)。

| fixture | 行 | 前 → 後 | 理由 |
| --- | --- | --- | --- |
| `forstmt--loopvar-closure`(B1) | `loopvar-first`(`-string`) | `uncertain_miss` → `match_caveat` | 閉包の束縛が付き、`fs[0]()` の先で source が届く(`dynamic_dispatch` つき) |
| `rangestmt--loopvar-closure`(B3) | `loopvar-capture`(`-string`) | `uncertain_miss` → `match_caveat` | 同上(`container_element_imprecision` も付く) |
| `sendstmt--func-value`(B4) | `func-captured`(`-string`) | `uncertain_miss` → `match_caveat` | 同上 |
| B1 | `ctrl-1`・`ctrl-2` | `control_ok` → `uncertain_false_positive` | 流れない行。スライスの要素を区別しないので、`fs[0]` が積んだ閉包の全部を呼ぶとみなす(`dynamic_dispatch`)。要素の区別(G18 の D)の仕事 |
| B3 | `ctrl-1`・`ctrl-2` | 同上(`container_element_imprecision` も付く) | 同上 |

`default` は文字列の行(`-string`、`ctrl-2`)だけなので、B1・B3・B4 は 3 行、B1・B3 の ctrl は 2 行。`numeric` は int と文字列の両方で 6 行と 4 行。B2・B5 は直らない(案 2)。

`scalecmp`(`closures`・`deepstruct`): `reanalyses`・`adds_total`・`summary_elems`・`summary_steps` は、前と後で同じ数(`closures` の `reanalyses` 50→100 で 1.76 など。ゲートを通る)。

## 8. `assumed_call` の二重を外す(PR 2)の後の数

`captured`(`calls_capture.go`)は、閉包の呼び出しが全部、作った場所の `make_closure` に束縛しているなら、作った場所の適用をしない(`coveredByCalls`、`callscovered.go`)。決め方は、プログラムの形だけ(実行の順に依らない):

- 閉包の使い方が、同じ関数で呼ぶ・φ/コピー・変数/フィールド/要素への格納・`chan.send`・`append` だけ(関数に渡す・返す・別の閉包に捕まえさせる・グローバルに書くものは、残す)。
- 関数値の呼び出しで、その閉包が候補になるものが 1 つ以上あり、全部が同じ `make_closure` に束縛している(`CandidateBindings`、または作った場所で直接呼ぶ `Bindings`)。1 つでも束縛が無い呼び出しがあれば、残す。

結果(Go、`default`・`numeric` とも):行の分類は、PR 1 の後から**動かない**(`silent_miss`・`false_positive`・`uncertain_miss` は増えない)。フィクスチャの位置の `assumed_call`(ハーネスと `flag.Visit` を除く)は `numeric` で 23 → 21(`forstmt--loopvar-closure` と `rangestmt--loopvar-closure` の `fixture()` の閉包)、`default` は 10 → 10。

B1・B3・B4 の閉包の `assumed_call` は**残る**: 関数値の候補は型で決まるので、同じ型(`func() int` など)の閉包は、ほかの関数の `fs[0]()` の候補にも入り、そちらの呼び出しには束縛が無いから(上の 2 つ目の条件)。これを外すには、閉包を入れた入れ物がその関数から出ないことを言う必要がある(入れ物の escape。案 2 の側で、候補の絞り込みと一緒に扱う)。

## 9. 案 2: 閉包の値に捕まえた値を運ばせる(PR 3〜5 の後の数)

`internal/taint/capcells.go`(作る側と呼ぶ側)、`internal/taint/capcovered.go`(`assumed_call` の外し方)。

### 9.1 作り

- **作る側**: `make_closure` で、閉包の値のセルの段 `cap:<閉包の ID のハッシュ>:<i>` に捕まえた値 `i` を置く。参照で捕まえた変数(Go の `Alloc` のセルのポインタ、Dart のセル)は、ポインタの指す先を、その段そのものに置く(`/*` を足さない: 1 段)。閉包そのものの印(`FUNC` の要素)を `cap:<ハッシュ>` の段に置く(捕まえた値が定数でも「運ばれている」と分かる)。ID はハッシュにする(ID は `/` を含み、道の段を割ってしまう)。
- **呼ぶ側**: 関数値の呼び出しで、候補が `make_closure` の閉包で束縛が無いとき(`CandidateBindings` も、作った場所で直接呼ぶ `Bindings` も無い)、`FreeVars[i]` を「呼ぶ値のセルの `cap:<ハッシュ>:<i>`」に結ぶ(見かけの値 `capBindings`)。`/cap` の段は閉包の ID を名に持つので、入れ物に別の閉包が混ざっていても、候補の分だけを結ぶ。
- **別名(確かめた)**: セルの段は、参照で捕まえた変数そのものを表す(`capAlias`。段の名で引く: 閉包の値は名前への `copy` や φ を通ってから渡るので、閉包の値の根で引くと見つからない。Dart のローカル関数がこの形)。呼ばれた先がその段に書いたもの(range-over-func の本体が書く `r`、Dart の `set()` が書く `x`)は、変数にも書く(`mirror`。`pointer_alias` の注が付く)。**書き込みは元のセルに届く**ので、「書き換えない捕まえた値だけをコピーで運ぶ」に縮めることはしていない。
- **値全体の読みは `/cap` を読まない**: 演算・sink・ライブラリの呼び出し・`append` など、値を丸ごと読むところ(`flatten`)は、`/cap` の段の下を読まない(閉包が捕まえたものは、閉包を呼んだときだけ読む)。summary の、引数全体の要素の適用は、`/cap` の段の下で見つけたものを、同じ段の下に置く(`capDsts`)。逆に、`/cap` の段より上のセルにある実際の要素(値全体の汚染。`fs.Var((*depKValue)(o))` のように構造体全体に付いたもの)は、捕まえた値として読まない(記号の要素だけは読む: 呼び出し側が決める)。これが無いと、閉包が入っていない値(`runQuery` の `o.afterRead`)の呼び出しが、型で決まった候補の閉包を、値全体の汚染で結んで、uncertainty の無い流れを作った(dogfood で 21 件。直して 0)。
- **深さ**: `/cap` の段は道の深さ(`-k`)に数えない(2 段まで、`maxCapSegs`)。数えると、閉包を捕まえる閉包(`runLevel` → `runParallel` の goroutine)で道が K=3 を超えて切られ、`Engine` 全体に広がって、`-dump-rounds` ではない欄から `os.WriteFile` への誤った流れが出た(dogfood で 5 件。直して 0)。
- **`capture_unbound`**: 呼び出しの値のセルに、閉包の印も捕まえた値も無いときだけ、関数の解析の終わりに言う(`unboundCaptures`。後の命令がセルを埋める場合を数えないため、決定的)。文言は「a call of it has no binding of them in the cell of the value it calls (the value came through a place that does not carry them: a dependency, a global, an interface, reflection)」。依存先の中の呼び出し・`calls:` の行の閉包・Rust(`HasEnv`)は、今の文言のまま。
- **`assumed_call`**: 閉包の使い方が、その場で呼ぶ・コピー・φ・**プロジェクトの関数への引数**(その関数の引数も、呼ぶか、プロジェクトの関数にさらに渡すだけ。深さ 8 まで、循環は外さない)だけで、その閉包を候補に持つ呼び出しが全部その中にある(か、作った場所に束縛している)ときは、作った場所で適用しない(`coveredByCarried`。プログラムの形だけで決まる)。返す閉包(B2)、入れ物・グローバル・依存先・ライブラリに渡る閉包は、今のまま `assumed_call` を残す(返した先の使い方を追うには、呼び出し側からの逃げの解析が要る)。Dart の `func_cells` で呼ばれる閉包は、呼び出しに候補(`ValueCands`)が無いので、今のまま残る。
- Rust(`HasEnv`)と依存先のコードは運ばない(Rust の閉包は環境の構造体で別に運ばれる)。

### 9.2 数(Go、Darwin/arm64、rivus-bench v0.5.0)

| 言語・フラグ | match | match_caveat | uncertain_miss | uncertain_false_positive | control_ok |
| --- | ---: | ---: | ---: | ---: | ---: |
| Go `default` 前 | 163 | 37 | 8 | 8 | 137 |
| Go `default` 後 | 164 | 38 | 6 | 8 | 137 |
| Go `numeric` 前 | 357 | 79 | 8 | 16 | 295 |
| Go `numeric` 後 | 359 | 81 | 4 | 16 | 295 |

動いた行は、これだけ(`silent_miss`・`false_positive`・`uncertain_false_positive` は動かない。対照の行も動かない)。

| fixture | 行 | 前 → 後 | 理由 |
| --- | --- | --- | --- |
| `funclit--returned`(B2) | `returned-capture`(`-string`) | `uncertain_miss` → `match` | 返した閉包の値が `n` を運び、`c()` が結ぶ |
| `rangestmt--func-iterator`(B5) | `iterator-yield`(`-string`) | `uncertain_miss` → `match_caveat` | 本体の閉包が `r` を別名で運び、`yield(n)` の先で書いた `r` が変数に届く(`dynamic_dispatch`、`pointer_alias`) |

これで Go の B1〜B5 の 10 行(`numeric`)は全部直った(残る `uncertain_miss` 4 行は `deferstmt--panic`・`deferstmt--recover-indirect` の `recover()`)。Dart の rivus-bench の行は動かない(閉包が外に出る行が無い: 1.3 節)。呼び出しの数(`scripts/bench/calls.sh`、Go と Dart)は前後で同じ。

Dart は 2.2 節のプローブの `sReturned`・`sArgApply`・`sLocalFnArg`(と `twice`)が検出に変わった(`testdata/dart/cases/capcell`)。

規模(`scalecmp`、Go の全部の形と Dart の形): ゲートの倍率はどれも上限の内。動いたのは `middleware`(`adds_total` 100→200 で 1.51 → 1.55、上限 1.90。`summary_elems` は +9)と `dart-closure`(`adds_total` が絶対数で約 3 割増、倍率は 1.99 で同じ、上限 2.30)だけ。`closures`・`deepstruct` は前と同じ数。

rivus 自身(dogfood): 流れは main と同じ(足されも失われもしない)、`capture_unbound` は 83 → 0(linux)、82 → 0(darwin)。

### 9.3 残る形

- 返した閉包の `assumed_call`(上)。
- 依存先・ライブラリ(本体を読まない)を通った閉包の値: `/cap` を運ばないので、呼び出しに候補があれば `capture_unbound`(セルに束縛が無い)が残る。Go では、そういう値の呼び出しは候補も見つからない(`unresolved_callee`)ことが多い。
- 同じ `make_closure` で作った複数の実体(ループの繰り返し)は 1 つに混ざる(過大近似)。
- `/cap` の段が 3 段以上重なる道は、3 段目から深さに数える(切られて、値全体に広がる)。
