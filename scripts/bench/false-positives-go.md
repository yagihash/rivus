# Go の構造的な誤検出 12 行: 原因ごとの一覧

`make bench-flow`(`-numeric-taint` 付き。`scripts/benchcmp/run.go` が付ける)で、rivus-bench 0b5b654(`scripts/bench/rivus-bench.version`)の Go の行のうち、流れない対照(`ctrl_1`)を uncertainty なしで検出する「誤検出」は 12 行ある。この文書は、その 12 行それぞれについて、rivus が報告する経路を見て、誤検出の原因になっているステップを確かめた結果である。同じ原因の行をまとめて直すタスクは、ここから立てる。

これは解析の精度の話である。解析のコード(`internal/`、`cmd/`)はこの変更では変えていない。

## 確かめ方

- 12 行は `rows.tsv` の `class = false_positive` の行と一致した(rivus 16309d10)。
- 行ごとに、`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint` を `fixtures/go/<名前>` にかけ(ルールは `scripts/benchcmp/rules.go.yaml.tmpl` と同じ `source()` と `sink()`)、`ctrl_1` の経路(`paths[].steps[]`)を読んだ。表の「原因のステップ」は、その経路の中で、流れない値を次へ運んでしまう命令(行:列)である。
- 既定のフラグ(`-numeric-taint` なし)では、フィクスチャの値は `int` なので、12 行とも検出されない(数値で止まる)。同じ原因が既定で出るかは、`int` を `string` に置き換えた同じ形のコードで確かめた(各行に書く)。`sliceexpr--array` だけは `string` 版を別に走らせていない(`keyvalueexpr--index` と同じ経路の形で、要素のインデックスが原因)。
- `scripts/benchcmp` が数える「uncertainty」は、結果の `uncertainties`(プログラム全体の一覧)のうち、フィクスチャの関数にあるものだけである(`result.go`、`compare.go`)。経路の各ステップについた注(`paths[].steps[].notes`、finding の `uncertainties`)は数えない。この違いは「全体に出ること」で説明する。

## 全体に出ること

12 行のうち 9 行(`container_element_imprecision` の行)は、誤検出の原因のステップに、すでに経路の注 `container_element_imprecision`(`internal/taint/state_notes.go` の `withContainerNote`)がついている。`sendstmt--buffered` には `concurrency` の注もある。この注は finding の `uncertainties` に出るだけで、プログラム全体の `uncertainties` には出ないので、benchcmp は「uncertainty なし」と数える。注のないのは `unaryexpr--amp`、`funclit--closure`、`selectorexpr--method-value` の 3 行である。

したがって、「確かめられない流れとして原因のステップで uncertainty を出す」直し方は、9 行ではすでに経路には出ていて、(a)全体の `uncertainties` にも出す、または(b)benchcmp が経路の注も数える、のどちらかになる。(b)は数え方の定義を変えるので、このタスクでは決めない(最後の「決めてほしいこと」)。

## 原因のまとまり

| まとまり | 原因 | 行 | 行数 |
| --- | --- | --- | ---: |
| A 上書きで消えない | メモリのセル(アドレスを取った変数、閉包が捕まえた変数)への書き込みが、前の値を消さない | unaryexpr--amp、funclit--closure | 2 |
| B コピーのあとの書き込みが見える | セルを読む・コピーする命令が、プログラムの順で後ろにある書き込みも見る | compositelit--array、selectorexpr--method-value、rangestmt--array | 3 |
| C 定数のインデックスを区別しない | 配列・スライスの要素が `[]` ひとつにまとまる | keyvalueexpr--index、sliceexpr--array、sliceexpr--two-index | 3 |
| D 要素の上書きで消えない | C に加えて、ループの中での要素の上書きが前の値を消さない | rangestmt--slice、rangestmt--array-pointer | 2 |
| E defer の順 | 後入れ先出しの実行順と、ループ変数のインデックス | deferstmt--loop | 1 |
| F チャネルの順 | 送った順に受け取ることを見ない | sendstmt--buffered | 1 |

計 12 行。planner の見立てとの違いは、各行の「見立てとの違い」に書く。A と B は、根が同じ(関数の中のセルに、プログラムの順がない)ので、別のまとまりにしてあるが、同じ土台で直せる。

### 土台の事実(A、B、D に共通)

関数の中のセルへの書き込み(`store`、`transfer.go` の `storeNoted` から `copyLocsAlias`)は、セルの要素の集合に足すだけで、消さない。読み(`loadInto`、`copyLocs`(`internal/taint/state_copy.go`))は、その時点の集合のうち、命令の順を見ずにセルのすべての書き込みを見る。SSA のレジスタ(アドレスを取らない局所変数)は順を見るが、セルは見ない。次の最小のコードで確かめた(`string`、既定のフラグ、いずれも誤検出):

```go
x := source(); p := &x; x = "k"; sink(*p)            // 上書きで消えない(A)
x := "k"; p := &x; q := *p; x = source(); sink(q)     // 読んだあとの書き込みが見える(B)
var a struct{ f string }; a.f = source(); a.f = "k"; sink(a.f)   // 構造体のフィールドでも同じ(A)
```

## 行ごと

### unaryexpr--amp(A)

- フィクスチャ: `fixtures/go/unaryexpr--amp/fixture.go`、`ctrl_1`(source は 30:13、sink は 34)。`x := source(); p := &x; x = 20; r := *p; sink(r)`。
- 経路: 30:13 source → 30:2 store(`x`)→ 33:7 load(`r := *p`)→ 34:6 sink。
- 原因のステップ: 33:7 の `load`(`*p`)。`x` のセルには 30 行の source と 31 行の `x = 20`(消すはずの書き込み)が両方入っていて、後者が前者を消さない。
- 見立てとの違い: なし(「変数の上書きがエイリアスごしの読みで効かない」)。
- 直し方の候補: (1) 解析を直す: アドレスが関数の外に出ないセルで、パスが正確(`*` だけ、定数のフィールド)なら、同じセルへのより後ろの書き込みを強い更新(前の値を消す)にする。(2) uncertainty: 同じセルに 2 回以上書き込みがあり、その 1 つ以上がアドレスごしに読まれるとき、読みで「上書きを見ない」という uncertainty を出す。
- 既定のフラグ: 出る(`string` 版で誤検出、注なし)。
- 触りそうなファイル: `internal/taint/transfer.go`(`storeNoted`、`OpStore`/`OpLoad` の分岐)、`internal/taint/state.go`(`add`)、`internal/taint/ptrcells.go`、`internal/taint/locs.go`。

### funclit--closure(A)

- フィクスチャ: `fixtures/go/funclit--closure/fixture.go`、`ctrl_1`(source は 35:13、sink は 43)。`x := source(); f := func() int { return x }; x = 20; r := f(); sink(r)`。
- 経路: 35:13 source → 35:2 store(`x`)→ 42:8 call(`ctrl_1$1`)→ 37:10 load(`return x`)→ 37:3 return → 43:6 sink。
- 原因のステップ: 37:10 の `load`(閉包の中の `x` の読み)。閉包が捕まえた `x` はセルで、閉包を呼ぶ時点の値は 20 だが、セルには 35 行の source が残っている。
- 見立てとの違い: なし。
- 直し方の候補: unaryexpr--amp と同じ強い更新(捕まえた変数のセル。閉包の呼び出しの前に、捕まえた変数への書き込みが外にある)。uncertainty なら、捕まえた変数が閉包の作成のあとにも書かれているとき、閉包の中の読みで出す。
- 既定のフラグ: 出る(`string` 版で誤検出、注なし)。
- 触りそうなファイル: `internal/taint/summary_closure.go`、`internal/taint/calls_capture.go`(`captured`、`applyMade`)、`internal/taint/funccells.go`、`transfer.go`。

### compositelit--array(B)

- フィクスチャ: `fixtures/go/compositelit--array/fixture.go`、`ctrl_1`(source は 64:9)。`a := [2]int{10, 20}; b := a; a[0] = source(); r := b[0]; ...; sink(r)`。
- 経路: 64:15 source → 64:3 store(`a[0]`)→ 63:7 load(`b := a`)→ 63:2 store(`b`)→ 65:8 load(`b[0]`)→ 69:6 sink。
- 原因のステップ: 63:7 の `load`(`b := a`)。配列は値なので `b := a` はコピーで、そのあとの `a[0] = source()` は `b` に届かない。経路は、63 行の読みが 64 行の書き込み(プログラムの順で後ろ)を見ていることを示す。
- 見立てとの違い: なし。ただし、要素(`[]`)を区別しなくても、順を見れば消える。
- 直し方の候補: (1) 順を見る: 読みの命令が、ループの逆辺なしにある書き込みより前にあるなら(支配する)、その書き込みを見ない。(2) uncertainty: 配列・構造体の値のコピー(`load` の対象が値型の集合体)のあとに、同じセルへ書き込みがあるとき、コピーで出す。
- 既定のフラグ: 出る(`string` 版で誤検出、`container_element_imprecision` の注つき)。
- 触りそうなファイル: `internal/taint/transfer.go`(`OpLoad`)、`internal/taint/state_copy.go`(`copyLocs`)、`internal/taint/locs.go`、`internal/taint/state_notes.go`。

### selectorexpr--method-value(B)

- フィクスチャ: `fixtures/go/selectorexpr--method-value/fixture.go`、`ctrl_1`(source は 94:13)。`acc := flowAcc{base: 10}; f := acc.add; acc.base = source(); r := f(30); sink(r)`。`add` は値レシーバ。
- 経路: 94:19 source → 94:6 store(`acc.base`)→ 93:7 load(`f := acc.add`)→ 96:8 call(`flowAcc.add$bound`)→ 70:11 load(`a.base`)→ 70 operation、return → 97:6 sink。
- 原因のステップ: 93:7 の `load`。値レシーバのメソッド値は、評価した時点(93 行)で `acc` をコピーするので、94 行の書き込みは届かない。go/ssa は、そのコピーを MakeClosure の束縛(`add$bound` の自由変数 1 つ)の前の `load` にする。その `load` が 94 行の書き込みを見ている。
- 見立てとの違い: 見立てどおり値のコピーだが、原因のステップは `$bound` のくくりではなく、その前の通常の `load`。つまり compositelit--array と同じ原因である。
- 直し方の候補: compositelit--array と同じ(順を見る、または値のコピーの uncertainty)。
- 既定のフラグ: 出る(`string` 版で誤検出。経路に注なし)。
- 触りそうなファイル: `internal/taint/transfer.go`(`OpLoad`、`OpMakeClosure`)、`internal/taint/callrows.go`(`$bound`)、`internal/frontend/goir/goir.go`(`MakeClosure` の束縛)。

### rangestmt--array(B)

- フィクスチャ: `fixtures/go/rangestmt--array/fixture.go`、`ctrl_1`(source は 55:13)。`a := [2]int{10, 20}; c := source(); for i, v := range a { if i == 0 { a[1] = c }; r += v }; sink(r)`。配列の range はコピーを回るので、`v` は `a[1] = c` を見ない。
- 経路: 55:13 source → 59:5 store(`a[1] = c`)→ 57:20 load(`range a`)→ 57:20 read element → 61:3 operation(`r += v`)→ 63:6 sink。
- 原因のステップ: 57:20 の `load`(`range a`)。`iter.start` の命令(`locs.go` の定数 `symRangeStart` の呼び出しで、`transfer.go` の分岐が `state_copy.go` の `copyLocs` で読む)が、ループの中(59 行)にある書き込みを見ている。コピーを取る命令はループの前なので、順を見れば届かない。
- 見立てとの違い: なし。ただし、後ろの書き込みはループの本体にある(後ろへ戻る辺の先)ので、「ループの逆辺」の扱いが必要。コピーを取る命令は、ループの外にあってその書き込みより前に実行される。
- 直し方の候補: compositelit--array と同じ(支配する読みは後ろの書き込みを見ない)。uncertainty なら、値型の配列を `range` するとき、ループの中で同じ配列に書き込みがあれば出す。
- 既定のフラグ: 出る(`string` 版で誤検出、`container_element_imprecision` の注つき)。
- 触りそうなファイル: `internal/taint/locs.go`(定数 `symRangeStart`、`symRangeNext`)、`internal/taint/transfer.go`(その分岐)、`internal/taint/state_copy.go`(`copyLocs`)。

### keyvalueexpr--index(C)

- フィクスチャ: `fixtures/go/keyvalueexpr--index/fixture.go`、`ctrl_1`(source は 44:23)。`s := []int{2: 10, 0: source()}; r := s[2]; sink(r)`。source は `s[0]`、読みは `s[2]`。
- 経路: 44:29 source → 44:21 store → 45:8 load(`s[2]`)→ 46:6 sink。
- 原因のステップ: 44:21 の `store`(複合リテラルの要素)と 45:8 の `load`(`s[2]`)。要素のパスは `[]` ひとつで、定数のキーとインデックスを区別しない(`internal/taint/state_notes.go` の `hasElementSegment`)。
- 見立てとの違い: なし。
- 直し方の候補: (1) 解析を直す: 複合リテラルの定数キーと、定数のインデックスの `index_load` / `index_store` で、要素のパスを `[0]`、`[2]` のように分ける(分けられないインデックスは `[]` に戻す)。パスの深さの上限(`pathTrunc`)と、スライスの別名(書き込みが他の参照からも見えること)に注意。(2) uncertainty: 経路には `container_element_imprecision` がすでにある。全体の `uncertainties` にも出す。
- 既定のフラグ: 出る(`string` 版で誤検出、注つき)。
- 触りそうなファイル: `internal/taint/transfer.go`(`OpIndexLoad`、`OpIndexStore`、複合リテラルのストア)、`internal/taint/elem.go`(`pathJoin`、`pathTrunc`)、`internal/taint/state_notes.go`、`internal/frontend/goir/goir.go`。

### sliceexpr--array(C)

- フィクスチャ: `fixtures/go/sliceexpr--array/fixture.go`、`ctrl_1`(source は 43:18)。`a := [2]int{10, source()}; t := a[:]; if rt.D() { t[0] = 30 }; r := a[0]; sink(r)`。source は `a[1]`、読みは `a[0]`。
- 経路: 43:24 source → 43:18 store → 43:13 load → 43:2 store(`a`)→ 49:8 load(`a[0]`)→ 50:6 sink。
- 原因のステップ: 43:18 の `store`(要素)と 49:8 の `load`(`a[0]`)。keyvalueexpr--index と同じ、要素を区別しないこと。部分スライス `t := a[:]` ごしの書き込み `t[0] = 30` は、この行では誤検出に関わらない(書き込みを見ても `a[0]` の読みは 10 のまま)。
- 見立てとの違い: planner は「部分スライスごしの上書き」を原因にしたが、経路にそれは出ない。原因は要素の区別だけである。
- 直し方の候補・既定のフラグ・ファイル: keyvalueexpr--index と同じ。`string` 版は別に走らせていない。
- 触りそうなファイル: keyvalueexpr--index と同じ。

### sliceexpr--two-index(C)

- フィクスチャ: `fixtures/go/sliceexpr--two-index/fixture.go`、`ctrl_1`(source は 44:13)。`s := []int{source(), 20}; t := s[1:]; if rt.D() { t[0] = 30 }; r := s[1]; sink(r)`。source は `s[0]`、読みは `s[1]`。
- 経路: 44:19 source → 44:13 store → 50:8 load(`s[1]`)→ 51:6 sink。
- 原因のステップ: 44:13 の `store`(要素)と 50:8 の `load`(`s[1]`)。sliceexpr--array と同じ理由。
- 見立てとの違い: sliceexpr--array と同じ(部分スライスは経路に出ない)。
- 直し方の候補: keyvalueexpr--index と同じ。ただし、`t := s[1:]` の `t[0]` は `s[1]`(開始位置の分だけずれる)なので、スライス式をまたいで定数のインデックスを追うには、開始位置の足し算が要る。要素を分けるだけなら、`s[0]` と `s[1]` は分かれて、この行は消える。
- 既定のフラグ: 出る(`string` 版で誤検出、注つき)。
- 触りそうなファイル: keyvalueexpr--index と同じ。

### rangestmt--slice(D)

- フィクスチャ: `fixtures/go/rangestmt--slice/fixture.go`、`ctrl_1`(source は 54:17)。`s := []int{10, source()}; c := 30; for i, v := range s { if i == 0 { s[1] = c }; r += v }; sink(r)`。反復 0 で `s[1]` を 30 に上書きしてから、反復 1 が読むので、source は届かない。
- 経路: 54:23 source → 54:17 store → (位置なし)load(`range s`)→ 61:3 operation(`r += v`)→ 63:6 sink。
- 原因のステップ: 54:17 の `store`(要素)から `range s` の読みまでのステップ。`s[1] = c`(59 行の上書き)は経路にも出ない: 上書きが source を消さないので、source の要素が残ったままループで読まれる。
- 見立てとの違い: planner は「要素のインデックスを区別しない」としたが、区別しても消えない(source も上書きも `s[1]`)。原因は、要素への書き込みが前の値を消さないこと(A の要素版)と、ループの反復の順を見ないことである。
- 直し方の候補: 解析で直すのは難しい(ループを反復ごとに見るか、要素の強い更新と順が要る)。uncertainty: ループの中で、`range` している同じコンテナに書き込みがあるとき、`range` の読みで出す。
- 既定のフラグ: 出る(`string` 版で誤検出、注つき)。
- 触りそうなファイル: `internal/taint/locs.go`(定数 `symRangeStart`、`symRangeNext`)、`internal/taint/transfer.go`(その分岐)、`internal/taint/state_notes.go`。

### rangestmt--array-pointer(D)

- フィクスチャ: `fixtures/go/rangestmt--array-pointer/fixture.go`、`ctrl_1`(source は 56:18)。`a := [2]int{10, source()}; p := &a; for i, v := range p { if i == 0 { a[1] = c }; r += v }; sink(r)`。配列へのポインタの range は、コピーではなく元の配列を回るので、反復 0 の上書きが反復 1 に見える。
- 経路: 56:24 source → 56:18 store → 56:13 load → 56:2 store(`a`)→ (位置なし)load(`range p`)→ 64:3 operation → 66:6 sink。
- 原因のステップ: `range p` の読み(位置なしの `load`。`locs.go` の定数 `symRangeNext` を `transfer.go` が扱う `range value`)。rangestmt--slice と同じ。
- 見立てとの違い: planner は「要素のインデックスを区別しない」としたが、rangestmt--slice と同じく、区別しても消えない。
- 直し方の候補・触りそうなファイル: rangestmt--slice と同じ。
- 既定のフラグ: 出る(`string` 版は、`range` を配列のポインタにした形は別に走らせていない。rangestmt--slice の形では出る)。

### deferstmt--loop(E)

- フィクスチャ: `fixtures/go/deferstmt--loop/fixture.go`、`ctrl_1`(source は 46:7)。`flowLoop(&x, [2]int{a, b})` は `for i := 0; i < 2; i++ { defer flowStore(p, xs[i]) }`。defer は後入れ先出しなので、`xs[0]`(`a`、10)が最後に書かれ、`x` は 10 になる。source は `b`(`xs[1]`)。
- 経路: 46:13 source → 47:25 store(`[2]int{a, b}`)→ 47:21 load → 47:10 call(`flowLoop`)→ 31:28 load(`xs[i]`)→ 31:7 call(`flowStore`)→ 26:2 store(`*p = v`)→ 48:7 load → 48:6 sink。
- 原因のステップ: 31:28 の `load`(`defer flowStore(p, xs[i])` の `xs[i]`)。`i` はループ変数で、`xs[i]` は 2 つの要素のどちらにもなる。そのうえ、`*p = v` は 2 回書かれ、最後に書かれた値だけが残る(後の書き込みが前を消す)。
- 見立てとの違い: planner は要素の区別だけを挙げたが、定数のインデックスを分けても消えない(`i` は定数でない)。消すには、defer の実行順(後入れ先出し)と、`*p` の強い更新(A)の両方が要る。
- 直し方の候補: 解析で直すのは難しい。uncertainty: ループの中の `defer` の引数に、ループ変数のインデックスのある読みがあるとき、そこで出す。
- 既定のフラグ: 出る(`string` 版で誤検出、`container_element_imprecision` と `pointer_alias` の注つき)。
- 触りそうなファイル: `internal/taint/transfer.go`(`symRunDefers`)、`internal/frontend/goir/goir.go`(`Defer`、`RunDefers`)、`internal/taint/state_notes.go`。

### sendstmt--buffered(F)

- フィクスチャ: `fixtures/go/sendstmt--buffered/fixture.go`、`ctrl_1`(source は 36:7)。`ch := make(chan int, 2); ch <- a; ch <- b; r := <-ch; sink(r)`。バッファつきチャネルは先に送った値(`a`)を先に出すので、`r` は `a`。
- 経路: 36:13 source → 38:5 store(`ch <- b`)→ 39:7 receive(`<-ch`)→ 40:6 sink。
- 原因のステップ: 39:7 の `receive`(`transfer.go` の `symChanRecv`)。チャネルの要素は `[]` ひとつで、送った順(FIFO)を見ない。注 `concurrency`(「ゴルーチンの間の順は扱わない」)と `container_element_imprecision` は経路にある。
- 見立てとの違い: なし。
- 直し方の候補: (1) 解析を直す: 同じ関数の中だけで使われるチャネルで、送りと受けが直線の順にあるなら、先入れ先出しの順で受け取りを数える。ゴルーチンが絡むと意味が変わるので、範囲は狭い。(2) uncertainty: 経路の注 `concurrency` を、全体の `uncertainties` にも出す(バッファつきのチャネルに 2 回以上送る場合など)。
- 既定のフラグ: 出る(`string` 版で誤検出、注つき)。
- 触りそうなファイル: `internal/taint/transfer.go`(`symChanSend`、`symChanRecv`、`channelNote`)。

## 直したもの

### C 定数のインデックス(3 行: keyvalueexpr--index、sliceexpr--array、sliceexpr--two-index)

直した。`make bench-flow` の Go の誤検出は 12 から 9 になった(`scripts/bench/baseline.json`)。サイレントな見逃しは 0、正しく検出は 119 のまま。

- Go の抽出器(`internal/frontend/goir/elem.go`)が、配列・スライスの定数のインデックス(0 以上 8 未満、長さ 8 以下の配列)の `index_load` / `index_store` に、`ir.Instr.Index`(k+1)を付ける。解析(`internal/taint/elemidx.go`)は、そのセルを `[k]` にする。それ以外(定数でない、範囲の外、長さが 9 以上の配列の複合リテラル、ポインタの要素、map、文字列)は今までどおり `[]` である。
- `[]` は「どの要素」なので、`[k]` と同じ場所とみなす。`[]` への書き込みは `[k]` の読みに見え、`[]` の読みは全部の `[k]` を見る(`collect`)。
- 開始位置がずれるかもしれないスライス(`t := s[1:]`)は、`s` のセルを共有するが、`t[0]` は `s[1]` である。そのロケーションに印(`[~]`)を付け、その下の読み書きは `[]` に戻す。コピーしても要素の位置は持ち出さない。`s[:n]`、`s[0:]` は位置が変わらないので、分けたままにする。
- 要素の位置が変わりうる呼び出しも `[]` に戻す: `append` の第 2 引数、`pure` のモデル(`sort.Slice` など)、解析しない関数に渡したメモリの読み。
- 既定のフラグ(`-numeric-taint` なし)でも効く。`testdata/go/cases/constidx` は `string` で、`internal/taint/constidx_test.go` が既定のオプションで流れる行と流れない対照の行の両方を確かめる。

### B コピーのあとの書き込み(3 行: compositelit--array、selectorexpr--method-value、rangestmt--array)

直した。`make bench-flow` の Go の誤検出は 9 から 6 になった(`scripts/bench/baseline.json`)。サイレントな見逃しは 0、正しく検出は 119 のまま。

- 関数の中のセルのうち、アドレスが関数の外に出ないもの(alloc で、使われ方が load、store、フィールドとインデックスの読み書き、`addr_of` だけ)について、セルへの書き込みを、書いた命令といっしょに記録する(`internal/taint/cellorder.go`。要素がすでにセルにあっても、書き込みとして記録する)。`OpLoad` は、セルへのどの書き込みも、その load より前に実行されえないとき(書き込みが、load のブロックに届かないブロックにある、または同じブロックで load の後ろにあり、ループで戻ってこない)、そのセルの要素を見ない。届くかどうかは、関数の制御の流れのグラフ(`Block.Succs`)だけで決まる。
- 見る、今までどおりの場合: 呼び出しに渡す、保存する、返す、クロージャが捕まえる、ゴルーチンに渡す(アドレスが外に出る)セル。書き込みが命令に結びつかないとき、または 64 命令を超えるとき。例外辺や defer の辺がある関数(Dart)、クロージャの環境がある言語(Rust)、ブロックが 4096 を超える関数は、すべて今までどおり。
- 既定のフラグ(`-numeric-taint` なし)でも効く。`testdata/go/cases/cellorder` は `string` で、`internal/taint/cellorder_test.go` が既定のオプションで確かめる。
- A(上書き)の土台: 書き込みの記録と「届くか」の判断はここにある。強い更新は、アドレスが外に出ないセルで、store の命令が、読みの命令を支配し(`Block.Dominates`)、間に別の書き込みがなく、パスが正確なとき、前の書き込みの要素を、その読みに見せない、という形で足せる。

### A 上書き(1 行目: unaryexpr--amp)

`make bench-flow` の Go の誤検出は 6 から 5 になった(`scripts/bench/baseline.json`)。サイレントな見逃しは 0、正しく検出は 119 のまま。

- B の土台(`cellorder.go`)の上に、強い更新を足した(`internal/taint/strong.go`)。セルの要素ごとに、それを書いた命令を記録する(`noteWrite`。新しい書き手は、読みをやり直させるために変化として数える)。読み(`load`、`field_load`)は、要素の書き手のどれもが、(a)その読みより前に実行されえない、または(b)読みまでのすべての道で、同じ場所(または上)への強い書き込みを通る、ときに、その要素を見ない。(b)は、関数の制御の流れのグラフだけで決める(分岐の両方で上書きする形も効く)。
- 強い書き込み: アドレスがそのセルの 1 つの場所に決まる `store` と `field_store`(ほかのセルや、ポインタを読んで得たアドレス = `ptrAlias` の候補がない)で、パスが `*` とフィールドだけ(`[]`、`[k]` のインデックスと、深さの上限で切れるパスは除く)のもの。解析の前に命令だけから決めるので、パスごと・実行ごとに同じ答えになる。
- 弱いまま(今までどおり見る): アドレスが関数の外に出るセル(呼び出しに渡す、閉包が捕まえる、ゴルーチン)、分岐の片方だけの上書き、上書きが読みのあと、ループの中の上書きが 0 回の道がある形、フィールドの一部だけの上書き。例外辺・defer の辺がある関数(Dart)と、閉包の環境がある言語(Rust)は、B と同じく全体を今までどおりにする。
- 既定のフラグ(`-numeric-taint` なし)でも効く。`testdata/go/cases/overwrite` は `string` で、`internal/taint/overwrite_test.go` が既定のオプションで確かめる。
- funclit--closure は次の節で直した。

### A 上書き(2 行目: funclit--closure)

直した。`make bench-flow` の Go の誤検出は 5 から 4 になった(`ctrl_1` は検出なし = `control_ok`)。サイレントな見逃しは 0、正しく検出は 119 のまま。Dart は、この環境では測れなかった(CI が測る。Dart は例外辺があるので、順を見ない関数は今までどおり全体を見る)。

- 閉包が捕まえた変数(`x`)を、アドレスが外に出ないセルとして扱う条件を足した(`internal/taint/cellclosure.go`、`cellorder.go` の `addressStays`)。(1) 閉包は `x` を読むだけ(`load`、`field_load`、`index_load`、そこから導いたアドレス。書く、呼び出しに渡す、保存する、返す、もう一度捕まえる、のどれかがあれば今までどおり)。(2) 閉包の値の使い方が、ここでの呼び出し(ゴルーチンでない)だけ。外に渡す、保存する、`go f()` なら、今までどおり。`defer` は辺があるので関数ごと今までどおり。どちらも閉包の命令から決めるので、パスごと・実行ごとに同じ答えになる。
- 閉包を呼ぶ命令を、そのセルの「読み」とみなす。サマリの適用(`applySummary`)が、束縛(捕まえた変数)を持つ呼び出しのとき、そのサマリの自由変数の要素を展開する(`expandParam`)ところで、その呼び出しを読みの位置として、`load` と同じ規則(`unseenAtRead`)で、上書きされた書き込みと、呼び出しより後ろの書き込みを見ない。強い更新(`strong.go`)は、`x = 20` のような外側の `store` に今までどおり効く。
- 既定のフラグ(`-numeric-taint` なし)でも効く。`testdata/go/cases/overwrite` の `Closure*` が `string` で、`internal/taint/overwrite_test.go` が既定のオプションで確かめる。
- 弱いまま: 閉包が書く、閉包が外に出る、ゴルーチン、分岐の片方だけの上書き。

### D 要素の上書き、E defer の順、F チャネルの順(4 行: rangestmt--slice、rangestmt--array-pointer、deferstmt--loop、sendstmt--buffered)

解析では直さず、原因の命令の uncertainty として、プログラム全体の `uncertainties`(フィクスチャの関数の位置つき)に出すようにした(`internal/taint/seqnotes.go`)。流れそのものは変わらない(見つける流れも、見つけない流れも、同じ)。経路の注 `container_element_imprecision` と `concurrency` は今までどおり finding にもある。

この 4 行は、`c26cdb5e`(benchcmp が、検出した行の uncertainty を finding 自身の uncertainties から数える)のあとは、もともと「uncertainty つきの誤検出」に数えられていて、`make bench-flow` の誤検出(uncertainty なし)は 0 のままである。このタスクで benchcmp の行の分類は動かない(下の「前後」)。足したものは、全体の一覧に出る原因の記録である。

出す条件は、構造だけから、解析の前に決める(実行ごとに同じ答え)。探索の仕事の量には、関数ごとに歩数の上限(`seqWorkLimit`、数で決まる。時計に依らない)がある。上限に届いた関数(ブロックが 4096 を超える関数を含む)は、決めきれなかった読み・呼び出し・受けに注を出す側に倒し、注の `detail` に「探索を上限で切った」と書く。Go の関数だけ(`.go` のファイル)、依存の関数は除く。

- D(`container_element_imprecision`、読みの命令): go/ssa は、スライス・配列・配列のポインタの `range` を、インデックスのループにするので、要素の読みは「ループの φ をインデックスにした `index_load`」である。その読みのあるループ(読みのブロックから戻ってこられるブロック)の中に、同じコンテナ(`locs` の root が重なる。別名を含む)への `index_store` があり、そのインデックスが読みのインデックスと同じ値でないとき、出す。`s[i] = f(s[i])` のように、毎回、読む要素を書く形は出さない。別のコンテナへの書き込み、ループの外の書き込み(前でも後でも)、書き込みのないループも出さない。読みの命令には位置がないので、位置は、畳んだアドレスの位置、なければ書き込みの位置にする。`for i := 0; i < n; i++ { ... s[i] ... s[j] = ... }` も同じ形なので出る(どちらも、順を見ていない)。`store` と `field_store`(構造体の要素のフィールド)への書き込みは見ない。
- E(`container_element_imprecision`、呼び出しの命令): ループの中の `defer` の呼び出しで、引数のどれかが、ループの φ(またはそれから計算した値)をインデックスにした `index_load` で読んだ値(コピー・変換・フィールド・load をはさんでもよい)のとき、出す。ループの外の `defer`、ループの中でも引数がループに変わらないもの(`defer f(&x, v)`)は出さない。要望の「同じセルへの書き込み」の条件は、書き込みが呼び先の中にあるので、ここでは見ない(引数の読みで足りる形だけを見る)。そのため `defer mu.Unlock()` のような受け手だけの defer は出ない。`sg.InstrInfo` に `Defer` を足した(`ir.Instr.Defer` を持ち越す)。
- F(`concurrency`、受けの命令): 同じ関数の中で、受けるのと同じチャネル(`locs` の root が重なる)へ 2 回以上送るとき(ループの中の送りは 2 回とする)、受けで出す。**(その後絞った: 受けより前に届く送りだけを数える。送りが受けと同じブロックで前にある、または送りのブロックから受けのブロックへ制御の流れが届く。受けより後ろの送り(`ch <- a; <-ch; ch <- b`)と、受けに続かない別の分岐の送りは数えない。受けの前に複数の送りが届く形(`ch <- a; ch <- b; <-ch`、別々の分岐の送りが合流して受ける形、ループの中の送り)では注が残る。)**送りが 1 回だけ、別のチャネルへの送りだけ、は出さない。先入れ先出しの数え方で直す案は取らなかった(バッファの大きさ、`select`、ゴルーチンをまたぐ受け、で意味が変わるので、広い範囲で正しくするには別のモデルが要る)。

既定のフラグ(`-numeric-taint` なし)でも効く。`testdata/go/cases/seqorder` は `string` で、`internal/taint/seqnotes_test.go` が既定のオプションで、出す形(名前が `U`)と出してはいけない対照(名前が `N`)の両方を確かめる。

前後(`make bench-flow`、Go、`rows.tsv` は 1 行も変わらない): 正しく検出 61、正しく検出(注意つき)62、サイレントな見逃し 0、uncertainty つきの見逃し 5、誤検出 0、uncertainty つきの誤検出 4、検出なし(正常)91。Dart は、この環境では測れなかった(Go だけの変更で、`.go` のファイルの関数にしか出さない)。

## 直す順の提案

行の数と難しさで並べる。難しさは、解析で直す場合の見積もりである(uncertainty で出すだけなら、どれも小さい)。

1. **C 定数のインデックス(3 行、中)**: 複合リテラルの定数キーと定数のインデックスで要素のパスを分ける。行が 3 つで、他のまとまりに依存せず、`internal/taint` の中だけで直る。`sliceexpr--two-index` は開始位置の足し算が要るが、要素を分けるだけで消える(経路は `t` を通らない)。
2. **B コピーのあとの書き込み(3 行、中〜難)**: 読みが、順で後ろにある書き込みを見ないようにする(支配と逆辺の扱い)。3 行が同じ原因で、`string` 版でも出る。A の土台にもなる。
3. **A 上書き(2 行、中。2 行とも直した)**: B の順の土台に、強い更新(同じ関数の中で、アドレスが外に出ないセル)を足す。行は 2 つだが、構造体のフィールドにも効くので、実コードの誤検出も減るはず(確かめていない)。
4. **F チャネル(1 行、中)**: 範囲が狭い。uncertainty で出す案が小さい。
5. **D 要素の上書き(2 行、難)**: ループの反復の順が要るので、解析で直すより uncertainty が現実的。
6. **E defer の順(1 行、難)**: 後入れ先出しの順と強い更新の両方が要る。uncertainty が現実的。

uncertainty で出すだけの案なら、経路の注がすでにある 9 行(C、D、E、F の 7 行と、B の compositelit--array、rangestmt--array)は、全体の `uncertainties` への昇格(または benchcmp の数え方)が先で、上の順は関係ない。

## 決めてほしいこと

- benchcmp が、経路の注(`container_element_imprecision`、`concurrency`)を、フィクスチャの関数の uncertainty として数えるか。数えると 9 行が「uncertainty つきの誤検出」になる(誤検出としては減るが、原因は直らない)。このタスクは数え方を変えていない。G4 の「uncertainty を出す」が、全体の `uncertainties` への昇格を指すのか、数え方の変更を指すのかを決めてから、まとまりごとのタスクを立てる。

## G4 の 12 行の行き先

| まとまり | 行 | 行き先 |
| --- | --- | --- |
| A | unaryexpr--amp、funclit--closure | 解析で直した(強い更新)。`control_ok` |
| B | compositelit--array、selectorexpr--method-value、rangestmt--array | 解析で直した(読みが後ろの書き込みを見ない)。`control_ok` |
| C | keyvalueexpr--index、sliceexpr--array、sliceexpr--two-index | 解析で直した(定数のインデックスを分ける)。`control_ok` |
| D | rangestmt--slice、rangestmt--array-pointer | uncertainty(原因の読みで `container_element_imprecision`)。誤検出は残る(uncertainty つき) |
| E | deferstmt--loop | uncertainty(原因の呼び出しで `container_element_imprecision`)。同上 |
| F | sendstmt--buffered | uncertainty(原因の受けで `concurrency`)。同上 |

12 行のうち 8 行は解析で直り、4 行は流れを止めずに uncertainty で出す。
