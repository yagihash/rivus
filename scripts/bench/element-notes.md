# match_caveat に残る container_element_imprecision の一覧

#801 で benchcmp が finding 自身の `uncertainties`(経路の注を含む)を数えるようになり、Go 58 行・Dart 12 行が `match` から `match_caveat` に移った。
ここは、その行に付いた注が正しいか(本当に要素を区別していないか)を、原因ごとに書いた文書。注を付けるのは
`internal/taint/state_notes.go` の `withContainerNote`(`copyLoc` / `put` の 1 手ごと)と、`internal/taint/provenance.go` の
`stop(KindContainerImprecision, ...)`(数値の来歴をたどるときだけ)。D・E・F は、全体の一覧には出さず、経路の注だけにしている(旧 `seqnotes.go`)。

行の名前は `フィクスチャ / id`(rivus-bench の `0b5b654`)。数字は `make bench-flow` の値。

## 原因と直し

| # | 原因 | 注が付く位置 | 注は正しいか | 行 |
|---|---|---|---|---|
| A | 定数のインデックス(`s[0]`、`[]int{x, 20}` の位置、`t := s` の後の `t[0]`、可変長引数 `a[0]`)で、同じ要素のセルを書いて読むだけの経路 | `withContainerNote`(`hasElementSegment` が `[0]` も要素と数えていた) | 誤り: `[k]` のセルは要素ごとに別。**この PR で外した** | 23 行(下の「外した行」) |
| B | 定数キーの map(`m["a"]`、`map[string]int{"a": x}`) | `withContainerNote`(map の要素は `[]` 1 つ) | 正しい: map は定数キーごとのセルを持たない。キーごとのセルを足すのは別の作業 | compositelit--map(map-first, map-second, map-shared)、keyvalueexpr--map map-value、indexexpr--map map-elem、incdecstmt--map step-elem、assignstmt--comma-ok comma-ok-value |
| C | `range` の要素・イテレータ・`yield`(要素を順に取り出す) | `withContainerNote`(`range` は「どの要素か」を持たない `[]` を読む) | 正しい: 動的なインデックス相当 | rangestmt--array(array-first, array-second)、rangestmt--array-pointer(pointer-first, pointer-written)、rangestmt--slice(slice-first, slice-written)、rangestmt--map(map-key, map-value) |
| D | チャネルの要素(送って受ける、`select`、`go` の引数、`<-ch`) | `withContainerNote`(チャネルは要素 1 つに畳む)+ concurrency | 正しい: 複数の送信の順を区別しない | rangestmt--chan chan-recv、selectstmt(select-default, select-recv)、sendstmt(buffered-first, handoff-recv)、unaryexpr--lt-minus(recv-first, recv-second)、gostmt(go-args-at-statement, go-call, go-capture) |
| E | 部分スライス `s[1:]`(別の添字で同じセルを見る)・要素の別名を通る書き込み | `withContainerNote`(`viewSeg` の後ろは `[]`) | 正しい: 要素 k が元の要素 k+low になるので、定数インデックスを保てない | sliceexpr--two-index two-shared |
| F | 並べ替え(`sort.*`、`slices.SortFunc`): 要素の位置が変わる | `mixElems`(`[k]` を `[]` に混ぜる) | 正しい | sort-sort sort-moved、sort-slice slice-moved、slices-sortfunc sortfunc-moved |
| G | 文字列の要素(`s[0]`、`s[0:1]`、`strings.Map`) | `withContainerNote`(文字列は 1 つの値として汚染されるので、バイトの位置を区別しない) | 正しい: 文字列の一部だけが汚染された、は表せない | indexexpr--string string-byte、sliceexpr--string string-substring、strings-map map-callback |
| H | `append`・`copy` の組み込み(`[]` に詰める) | `withContainerNote` | 正しい: `append` は常に `[]` に書く。要素の位置を数えれば絞れるが、この PR の範囲を超える | callexpr--builtin builtin-append |
| I | ループの中の `defer`(00058 の D) | 経路の注だけ(全体の一覧には出さない) | 正しい: 後ろから実行される順を追わない | deferstmt--loop defer-lifo |
| J | `s[0].x` の畳んだパス(`addr_of` の `StepIndex`) | `withContainerNote` | 注は誤り(定数インデックスなのに)。ただし IR の `ir.Step` はインデックスを持たない(`internal/ir/ir.go`: 「The index value is not recorded」)ので、直すには IR とフロントエンドを変える。この PR の範囲外 | compositelit--elided elided-field |

## 外した行(原因 A、Go 23 行)

注を外す条件: 経路の「読む場所」「見つけたセル」「書く場所」のどれにも、要素を区別しないセグメント(`/[]`、map のキー、`/[k]`)がないこと。
定数のインデックス `[0]` だけなら、書いたセルと読むセルが同じ要素だと分かる。`[]`(動的なインデックス、`range`)で読んで `[0]` のセルを見つけたときは、
読む場所に `[]` があるので注を残す。

次の 23 行:

callexpr--variadic(variadic-first, variadic-second, variadic-spread)、compositelit--array(array-first, array-second)、
compositelit--slice(slice-first, slice-second, slice-shared)、fmt-error / fmt-format / fmt-gostring / fmt-string の各 method、
incdecstmt--once step-once、indexexpr--array(array-first, array-pointer, array-second)、indexexpr--slice slice-elem、
keyvalueexpr--index index-key、rangestmt--string string-rune(文字列の全体を読むだけで、要素のセルを通らない)、sliceexpr--array(array-keep, array-shared)、sliceexpr--three-index three-keep、sliceexpr--two-index two-keep。

## 目標に届かない理由

目標は Go の `match` 119 以上(Go は 61 → 84)。残る 39 行は上の B〜J で、B・G は「要素を区別する土台」が rivus にない(map の定数キー、文字列のバイト位置)、
C・D・E・F・I は要素を区別してはいけない形(動的なインデックス・チャネル・並べ替え)、H・J は区別できるが範囲が大きい(組み込み `append`/`copy` の位置、IR の変更)。
dynamic_dispatch / unmodeled_library_call の行は、この文書の対象(container_element_imprecision)ではない。

## Dart(12 行)

Dart の IR には定数のインデックスのセル(`[k]`)がなく(`elemidx.go`: Go のみ)、要素は常に `[]`。12 行の注を、下の「1'. Dart」の分類(N の形か、`[k]` で直るか)に合わせて分けると、「注はどれも正しい」とは言えない:

| 分類 | 行数 | 行 | 注は |
|---|---:|---|---|
| N の形(順番が結果に効かない) | 6 | blockfunctionbody--async-star、blockfunctionbody--sync-star、yieldstatement--yield、yieldstatement--yield-star、foreachpartswithdeclaration await-for-elem、foreachpartswithpattern foreachpat-second | 要らない(`yield` / `for` は全部の要素を見るだけ。順の注を絞る案の対象。上の「1'. Dart」) |
| `[k]` で直る | 1 | listpattern listpat-second | 定数の位置(`l[1]`)を区別できれば外せる。Dart の IR に `[k]` を出す変更が要る(`extractor/dart`) |
| `[k]` だけでは直らない | 5 | ifelement--if(ifel-skip, ifel-then)、spreadelement(spread-all, spread-aware)、mappattern mappat-key | 正しい: コレクションの `if` / `...` は要素の位置が動き、map のキーは `[k]` のセルを持たない(Go の B と同じ) |

listpattern の 1 行は、Dart のフロントエンド(`extractor/dart`)でインデックスを IR に出す変更が要るので、残している。

## 順の注(range・チャネル)が、順番の効かない形にも付いている行(調べただけ。直さない)

#817 の「気づいたこと」の件。`range` やチャネルを通る流れには、`container_element_imprecision` と `concurrency` の経路の注が一律に付く。
その中に、順番が結果に効かない形(`testdata/go/cases/seqorder` の N の形)の行がある。e19eac67(要素を分けて追えている経路に注を付けない)と同じ種類で、
確かめられている所に注を付けて、実際より不確かに見せている。ここは、その行を数えて、注を「順番が結果に効く形」(U の形)に絞れるかを検討した記録。解析も benchcmp も変えていない。

### 測った条件

`bash scripts/bench/flow.sh`(`BENCH_LANGS=go`、Dart は `BENCH_LANGS=dart`)で `rows.tsv` を作った。rivus は 8ecfd8c8、rivus-bench は `0b5b654`。`flow.sh` が呼ぶ benchcmp は
`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint -detail summary -rules <benchcmp の規則>` を渡す: **以下の数と位置はすべて `-numeric-taint` 付き**。
注が付いた命令は、同じフラグで、フィクスチャごとに `rivus analyze` を走らせ、finding の `uncertainties[].position` を読んだ(行:桁)。既定のフラグ(`-numeric-taint` なし)では、
フィクスチャの値が `int` なので流れそのものが出ず、測れない。U と N の形の確認(`seqorder`)は `string` で既定のフラグで走る(`internal/taint/seqnotes_test.go`)。
Dart は `RIVUS_DART_EXTRACTOR=/opt/homebrew/bin/rivus-dart` で測った(この環境では `HOME` を書ける場所にして `PUB_CACHE` を読み専用のキャッシュに向けた)。
`0:0` は、注の位置が入っていないこと(下の「気づいたこと」)。

### 1. 数える: 注意つきの 39 行(`match_caveat`)のうち

39 行 = `container_element_imprecision` の 35 行 + `dynamic_dispatch` 3 行 + `unmodeled_library_call` 1 行(後ろの 4 行はこの件の対象外)。35 行のうち、`range` / チャネル / `go` / `select` / `defer` を通る行が **19 行**で、
残りの 16 行(map の定数キー、`append`、`s[0].x`、文字列、部分スライス、並べ替え)は順番の話ではない(上の B・E・F・G・H・J)。

19 行を、順番が結果に効くか、で分けると:

| 分け方 | 行数 | 行 |
|---|---:|---|
| 効く(U の形): 注は正しい | 8 | rangestmt--array-pointer(pointer-first, pointer-written)、rangestmt--slice(slice-first, slice-written)、deferstmt--loop defer-lifo、sendstmt--buffered buffered-first、unaryexpr--lt-minus(recv-first, recv-second) |
| 効かない(N の形): 注は要らない | 9 | 下の表の「N」 |
| range の注は要らないが、行には別の原因(B: map の要素)の注が残る | 2 | rangestmt--map(map-key, map-value) |

(`uncertain_false_positive` の D〜F 4 行 = rangestmt--slice ctrl-1、rangestmt--array-pointer ctrl-1、deferstmt--loop ctrl-1、sendstmt--buffered ctrl-1 は、この 39 行に入らない。U の形で、注は正しい。)

| フィクスチャ / id | 注の種類 | 注が付いた命令(行:桁) | 順番が結果に効くか | 理由 |
|---|---|---|---|---|
| rangestmt--array / array-first | container | `range a`(31:20) | 効かない(N) | `a` は配列の値で、`range` は配列を**コピーしてから**回す。ループの中の `a[1] = c` は、読む側に見えない。順番に関係なく `a[0]` の要素が `v` に来る |
| rangestmt--array / array-second | container | `range a`(44:20) | 効かない(N) | 同上(コピー) |
| rangestmt--array-pointer / pointer-first | container | `range p` の読み(0:0) | 効く(U の形) | ポインタ越しなのでループの中の `a[1] = c` を後の周回が読む。ただしこの finding の流れは `a[0]` で、書かれる `[1]` と別のセル(定数のインデックスで分かる)。形としては U |
| rangestmt--array-pointer / pointer-written | container | 同上(0:0) | 効く(U) | 流れそのものが `a[1] = c` を `i == 1` が読むこと |
| rangestmt--slice / slice-first | container | `range s` の読み(0:0) | 効く(U の形) | pointer-first と同じ(書かれる `[1]` と流れの `[0]` は別のセル) |
| rangestmt--slice / slice-written | container | 同上(0:0) | 効く(U) | 流れそのものが `s[1] = c` を `i == 1` が読むこと |
| rangestmt--map / map-value | container ×2 | 複合リテラル `map[int]int{20: source()}`(36:21)と `range m` の読み(0:0) | range 側は効かない(N)。リテラル側は B | 1 要素の map を回して `rk, rv = k, v` と**スカラーを上書き**するだけ(ほかのコンテナに書かない)。map の定数キーの注(B)は残るので、行は注意つきのまま |
| rangestmt--map / map-key | container ×2 | 51:27 と 0:0 | 同上 | 同上 |
| rangestmt--chan / chan-recv | concurrency + container | 送り `ch <- a`(34:5)、`for v := range ch`(37:2) | 効かない(N) | 送りは 1 回(`close` だけで、ほかに書く命令はない)。`range` は届いた値を全部見る |
| selectstmt--default / select-default | concurrency + container | 送り(30:6)、`select`(33:2) | 効かない(N) | 送りは 1 回。分岐は `select` の両方の腕を見る。値の順は無関係 |
| selectstmt--one-ready / select-recv | concurrency + container | 送り(32:5)、`select`(34:2) | 効かない(N) | 送りは 1 回(もう一方のチャネルには送らない) |
| gostmt--args / go-args-at-statement | concurrency + container | `go`(35:2)、送り(29:5、`flowSend` の中)、受け `<-ch`(37:7) | 効かない(N) | 送りは 1 回。引数は `go` の時点の値で、後ろの `a = 20` は見えない(順番ではなく値の評価の時点の話。解析は合っている) |
| gostmt--basic / go-call | concurrency + container | `go`(32:2)、送り(24:5)、受け(33:7) | 効かない(N) | 送りは 1 回 |
| gostmt--closure / go-capture | concurrency + container | `go`(30:2)、送り(31:6、無名関数の中)、受け(33:7) | 効かない(N) | 送りは 1 回。無名関数が捕まえた `a` を、ほかで書く命令はない |
| sendstmt--handoff / handoff-recv | concurrency + container | `go`(48:2)、送り(49:6)、受け(51:7) | 効かない(N) | 送りは 1 回 |
| sendstmt--buffered / buffered-first | concurrency + container | 送り(27:5)、受け(29:7) | 効く(U) | 同じチャネルに 2 回送り、1 回受ける(`ChanTwoU`)。受けが先に出した方が値になる |
| unaryexpr--lt-minus / recv-first, recv-second | concurrency + container | 送り(28:5、49:5)、受け(30:7、50:5) | 効く(U の形) | 同じチャネルに 2 回送る。ただし 2 つの受けの値(`v` と `w`)を分岐で `r` に合わせているので、結果は順番によらない(これは命令の形だけでは言えない) |
| deferstmt--loop / defer-lifo | container | `defer flowStore(p, xs[i])` の引数 `xs[i]`(31:28) | 効く(U) | ループの中の `defer` は後ろから実行され、後の呼び出しが前の書き込みを上書きする(`DeferLoopU`) |

N の 9 行(array-first, array-second, chan-recv, select-default, select-recv, go-args-at-statement, go-call, go-capture, handoff-recv)は、注が付いた命令(`range`・送り・受け・`go`)が、
どれも「全部の要素・全部の値を見る」だけで、順番を使わない。U の 8 行は、`seqorder` の U の形か、その形に流れが乗っている。

### 1'. Dart

Dart の 12 行(上の「Dart」の表)のうち、`range` に当たるもの(ジェネレータの `yield`、`for` / `await for`)は **6 行**で、6 行とも順番が結果に効かない(N の形):
blockfunctionbody--async-star、blockfunctionbody--sync-star、yieldstatement--yield、yieldstatement--yield-star、foreachpartswithdeclaration await-for-elem、foreachpartswithpattern foreachpat-second。

| フィクスチャ / id | 注が付いた命令(行:桁) | 効くか | 理由 |
|---|---|---|---|
| async-star(`giveflow_async_star_yield`) | `yield v`(30:3)、`await for` の読み(0:0) | 効かない | `yield` は 1 回、ループは `r = x` とスカラーを上書きするだけ |
| sync-star | `yield v`(32:3)、`for` の読み(0:0) | 効かない | 同上 |
| yield / yield-star | `yield v`(43:5)・`yield* inner(v)`(53:5、57:5)、`for` の読み(0:0) | 効かない | `yield` は 1 回(`yield*` は 1 つの内側のジェネレータに渡すだけ) |
| await-for-elem | `await for`(22:3)、読み(0:0) | 効かない | 要素は 1 つ |
| foreachpat-second | パターン(19:14)、`for` の読み(0:0) | 効かない | 1 要素のリストを回して、本体はシンクに渡すだけ |

残りの 6 行(ifelement 2、spreadelement 2、listpattern、mappattern)は、`l.last`、`l[0] + l[1]`、パターンの位置・キーを使う行で、位置・キーの区別の話。順番ではない(上の Dart の表のとおり。この件の対象外)。
Dart にはチャネルがない(`concurrency` の注はない)。

### 2. 注を「順番が結果に効く形」に絞れるか(案)

**絞れる。** 考え方は 1 つ: `range` は全部の要素を、受けは全部の送られた値を、それぞれ**全部**見る。要素・値を和集合(`[]`、チャネルの 1 つのセル)で読むのは、
それだけなら正確で、不正確になるのは、(a) ループの中の書き込みが後の周回の読みに効く(上書き、`defer` の LIFO)、(b) 送りが 2 つ以上あって、どちらが先に届くかで受けの値が変わる、ときだけ。
この 2 つが U の形で、`seqorder` の U の定義と同じ。ほかの原因(map の要素、文字列、並べ替え、`append`: 上の B・G・F・H)は、このままにする。

案:

1. **注を作る所は変えず、注に「原因」の印を付ける。** `range` の値の読み(`transfer.go` の `loadInto` ... `"range value"`)、チャネルの送り・受け・`select`(`channelNote`)、`go`(`calls.go` の `ci.IR.Go`)、
   `defer` の引数の読み、が作る注に、順の注(`seqNote`)という印と、読む・書くコンテナ(または チャネル)のルート(`Root`)と命令を持たせる。印のない注(map のキー、文字列、並べ替えなど)は、今までどおり。
2. **印のある注を、固定点のあと、finding を作るとき(`provenance.go`)に、残すか外すか決める。** 固定点の途中の集合は増えるので、作るときに決めると、あとで U になっても外れたままになる(単調でない)。
   決めるのは、固定点が終わった時点の集合と、関数の命令の形だけ(順序・実行時間・ハッシュの順に依らない。歩数の上限で打ち切る: `seqnotes.go` の `seqWorkLimit` と同じ作り。打ち切りは U 側、つまり注を残す側)。
3. **U の判定(命令だけから、注を残す側に倒す):**
   - `range`: ループの命令(ループの中のブロック)に、ふつうの書き込み(`index_store`、`store`、`field_store`)で、`range` するコンテナと同じルートに別のインデックスで書くものがある、またはそのコンテナを呼び出しの引数・`go` に渡す(別名で書かれうる)。**配列の値の `range` は、コピーを回すので、ループの中の書き込みは U にしない**(array-first / array-second。型で決まる)。
   - `defer`: ループの中にあって、引数かレシーバがループのインデックスで変わる(旧 `seqnotes.go` の `variesByLoopIndex`)。
   - チャネル: 受けに届く(その受けより前に実行されうる)**送りが 2 つ以上**、またはループの中の送り、受けがループの中でその後ろに送りがある(旧 `noteChanRecv`: `ChanTwoU` / `ChanLoopU` / `ChanRecvLoopU` / `ChanBranchU`)。数えるのは**チャネルのセル**に書く命令。同じ関数で作って他へ渡さないチャネルは、命令だけで数えられる(chan-recv、select-default、select-recv の 3 行)。
     `go` の関数や無名関数に渡すチャネル(go-args、go-call、go-capture、handoff の 4 行)は、別の関数の送りを数える必要がある。固定点が終わったあとのチャネルのセルへの書き込みの命令の集合(`cellorder.go` が非エスケープの alloc について作る書き込みの記録の、エスケープするセル版)を数えることになる。ここは足す部分が大きい。
   - 上のどれも判定できない(ブロックが多い、例外辺がある、歩数の上限、`interface` 越し)ときは U。
4. **段階:** (1) 同じ関数で閉じる範囲(chan-recv、select-default、select-recv、array-first、array-second の **5 行**)だけを外す案、(2) 送りの数を関数をまたいで数えて、go の 4 行も外す(**合わせて 9 行**)。Dart は、`yield`・`for` の IR にループの辺と書き込みの命令の形が Go と違い(`cellorder.go` が Dart は全部読みに倒す: 例外辺)、`seqnotes` の形をそのまま使えない。Dart の 6 行を外すには、Dart の IR の側で「`yield` が 1 回、`for` の本体がそのコンテナに書かない」を言えるようにする必要がある。
5. **効果(見込み):** Go の `match_caveat` 39 → 34(段階 1)または 30(段階 2)、`match` 84 → 89 または 93。Dart は最大で `match_caveat` 31 → 25、`match` 102 → 108。ほかの行の分類は動かさない。
   rangestmt--map の 2 行は、B の注が残るので `match_caveat` のまま(B は別の作業)。

### 3. 保証(外してはいけないものを外さない)

- **D〜F の 4 行(`uncertain_false_positive`)が注を失わない:** 4 行はどれも U の形(rangestmt--slice ctrl-1 と rangestmt--array-pointer ctrl-1: ループが回している要素に書く / deferstmt--loop ctrl-1: ループの中の `defer` / sendstmt--buffered ctrl-1: 同じチャネルへの送り 2 つ)。判定は、上の U の定義が**偽の否定**(U なのに N と言う)を出さないこと。守り方は 3 つ:
  (a) `testdata/go/cases/seqorder` の U のケースが、注を持つことを `seqnotes_test.go` が確かめる(今ある `want`)。N のケースは、注が**ない**ことを確かめる側に変える(今は「N でも要素や チャネルを読めば注がある」と書いてあるのを、逆にする)。D〜F の 4 行と同じ形(bench の `ctrl_1`)を `seqorder` に足して、U として pin する。
  (b) `make bench-flow` の `rows.tsv` を前後で比べる。許す変化は「上の N の 9 行(Dart は 6 行)が `match_caveat` → `match`」だけ。D〜F の 4 行が `false_positive` になれば、`baseline.json` の `false_positive`(今は Go・Dart とも 0)を超えるので、`benchcmp ratchet` が落ちる(`uncertain_false_positive` の数は baseline にはないので、行の比較も要る)。
  (c) 判定できないものは全部 U(注を残す)。外すのは、N と**言い切れた**ときだけ。
- **サイレントな見逃しが増えない:** 外すのは finding の経路の注だけ。流れ・finding の id・全体の `uncertainties` は変えない(`uncertain_miss` の行が持つのは全体の uncertainty で、動かない)ので、`silent_miss` は 0 のまま、`uncertain_miss` → `silent_miss` もない。
  前後で `rivus analyze` の finding の id の集合が同じことを、`seqorder` と bench の `rows.tsv` と、実際のコード(#810 の memos と同じ `rivus analyze -detail summary ./...`)で確かめる。
- **注の文言の「別の参照からの書き込みは追わない」:** 今の注(`withContainerNote`)の文言は、順番に加えて、別名越しの書き込みを追っていないことも言っている。N で外すと、この文言も消える。別名で書かれうるのは、(1) のコンテナが呼び出しに渡される、保存される、返される、閉包に捕まれる場合なので、
  3 の「`range` の対象を呼び出しに渡すなら U」は、これも兼ねる(エスケープするなら残す)。チャネルは `go` に渡すのが普通なので、段階 2 では別名越しの送りも数えに入る。
- **決定的:** 命令の形と、固定点が終わった集合だけから決める。歩数(時間でない)で打ち切り、打ち切ったら注を残す。パスごと・実行ごとに同じ答え。
- **同じ種類の注が 1 つの経路に 1 つだけ(`hasKind` で重複を落とす)ことに注意:** 外す注が先に付いて、残す注(B の map)を押し出さないように、印のある注は種類ではなく(種類, 原因)で重複を見る。

### 気づいたこと(直していない)

- `range` が slice・array-pointer・map を読む hop の注に位置が入っていない(`position` が `0:0`: rangestmt--slice、rangestmt--array-pointer、rangestmt--map の finding と、Dart の `for` の読み)。注を `range` の命令に結びつけるには、位置が要る。案の 1 の印と一緒に直すのが自然。
- `seqorder` の `RangeArrayPtrU` は、配列の値の `range`(コピー)は U にならない、という 1 行を持っていない。案の 3 で足す(array-first / array-second の形)。

## Dart の要素の注 12 行を、行ごとに(調べただけ。直さない)

Dart の `match_caveat` 13 行のうち、`container_element_imprecision` の 12 行(残る 1 行は constructordeclaration--factory の `dynamic_dispatch`: `scripts/bench/caveats-dart.md`)に、
定数のインデックス以外の理由のものがあるか、Go の #820(1f0c6a55: 順番や要素が結果に効かない形にも注が付いている)と同じか、を調べた記録。解析も benchcmp も変えていない。

### 測った条件

rivus-bench `0b5b654`、rivus は `d7a64f2f`。`BENCH_LANGS=dart bash scripts/bench/flow.sh` で `rows.tsv` を作った(Dart の extractor はこのソースからコンパイルして `RIVUS_DART_EXTRACTOR` で渡した)。
`match_caveat` は 13 行(12 行が要素の注、1 行が `dynamic_dispatch`)で、`caveats-dart.md` と同じ。flow.sh が呼ぶ benchcmp は `-no-builtin-sources-sinks -no-project-rules -numeric-taint -detail summary -rules scripts/benchcmp/rules.dart.yaml` を渡す。
**以下の行と位置はすべて `-numeric-taint` 付き**。位置は、同じフラグでフィクスチャごとに `rivus analyze` を走らせ、finding の `uncertainties` の `container_element_imprecision` の `position`(行:桁)を読んだ(既定のフラグでは値が `int` なので流れが出ず、測れない)。
`0:0` は、注に位置が入っていないこと(Go の `range` と同じ)。1 つのフィクスチャに複数の関数があるので(ifelement、spreadelement、listpattern、mappattern)、位置の一覧には隣の関数の注も混ざる。下の表には、その行の関数に当たるものだけを書いた。

### 12 行

「IR に `[k]` が無いためか」の列: Dart の IR は要素を常に `[]` 1 つにまとめる(`elemidx.go` は Go のみ)ので、どの行も、いまの IR では要素のセルを分けられない。
この列は、**IR に `[k]` を足せば注が正しく外れるか**を書く。

| # | フィクスチャ / id | 注が付いた命令(行:桁) | 注が付く理由 | IR に `[k]` を足せば直るか |
|---|---|---|---|---|
| 1 | blockfunctionbody--async-star / async-star-yield | `yield v`(30:3)、`await for` の読み(0:0) | `yield` が値を `[]` に詰め、`await for` が `[]` を読む。定数インデックスは出てこない | 直らない。分け方は N(下) |
| 2 | blockfunctionbody--sync-star / sync-star-yield | `yield v`(32:3)、`for` の読み(0:0) | 同上 | 直らない。N |
| 3 | yieldstatement--yield / yield-value | `yield`(43:5)、`for` の読み(0:0) | 同上 | 直らない。N |
| 4 | yieldstatement--yield-star / yield-star-value | `yield*`(53:5、57:5)、`for` の読み(0:0) | 同上(内側のジェネレータに渡すだけ) | 直らない。N |
| 5 | foreachpartswithdeclaration / await-for-elem | `await for`(22:3)、読み(0:0) | `for` / `await for` が `[]` を読む | 直らない。N |
| 6 | foreachpartswithpattern / foreachpat-second | パターン(19:14)、`for` の読み(0:0) | 同上 | 直らない。N |
| 7 | listpattern / listpat-second | リストの要素 `source()`(22:18)、パターン `[_, var x]`(24:18) | `[_, var x]` は位置 1 の要素を読む。**定数の位置** | 直る(位置 1 の書き込みと読みが同じセル) |
| 8 | mappattern / mappat-key | map の要素(22:21)、パターン `{2: var v}`(24:15) | 定数のキー `2` | **直らない**: map のキーごとのセルは、Go でも持たない(上の B)。`[k]` の IR 変更とは別の作業 |
| 9 | spreadelement / spread-all | `[source()]`(47:14)、`...a` と `...?b`(50:14)、読み `l[0]`(51:8)・`l[1]`(51:13) | `l[0]`・`l[1]` は定数のインデックスだが、`[...a, ...?b]` の中で `b` の要素が何番目になるかは `a` の長さで決まる | `[k]` だけでは**直らない**: spread で並べるときに、元のリストの長さで位置をずらす必要がある(`?` の null の場合も) |
| 10 | spreadelement / spread-aware | `[source()]`(57:14)、`...?b`(59:20)、読み(60:8、60:13) | 同上 | 同上 |
| 11 | ifelement--if / ifel-then | 要素 `source()`(58:37) | `[10, if (c >= 0 && d()) source()]` の `l.last` を読む。`if` が成り立つかで、`source()` が位置 1 か、要素の外かが変わる。**位置が実行時に決まる** | **直らない**: 定数の `[k]` ではなく、条件で位置が動く |
| 12 | ifelement--if / ifel-skip | 要素 `source()`(66:14) | `[source(), if (...) 20]` の `l.last`。`if` が成り立たなければ最後は `source()` | **直らない**: 同上 |

### 分類

| 分け方 | 行数 | 行 |
|---|---:|---|
| N の形(順番・要素が結果に効かない): Go の #820 と同じ | 6 | 1〜6(`yield`・`for`・`await for`) |
| 定数の位置で、`[k]` を IR に足せば直る | 1 | 7(listpat-second) |
| 定数のインデックスに見えるが、`[k]` だけでは直らない | 5 | 8(map の定数キー)、9・10(spread で位置がずれる)、11・12(`if` の要素で位置が条件で決まる) |

**定数のインデックス以外の理由で付いている行は、ある**(12 行のうち 11 行)。「12 行 = 定数のインデックスが IR に無い」という古い書き方(以前の「Dart(12 行、変わらない)」の見出しと `caveats-dart.md` にあった。どちらも直した)は、7 だけに当たる。ほかの 11 行は、`[k]` が IR にあっても注が残るか、そもそも注が要らない形。

### 1〜6 は Go の #820 と同じか

同じ。6 行とも、注が付いた命令(`yield`、`for` / `await for` の読み)は「全部の要素を和集合で見る」だけで、順番を使わない(上の「1'. Dart」: `yield` は 1 回、ループは `r = x` のようにスカラーを上書きするだけ、`for` の本体はコンテナに書かない)。
Go の N の 9 行(array-first、chan-recv など)と同じ形で、「`range` は全部の要素を、`yield` は 1 回で、それを全部読む」。不確かに見せているだけで、注は要らない。

Go の絞り方の案(「注に原因の印を付け、固定点のあとの finding を作るときに、順番が結果に効く形(U)でなければ外す」)を Dart にも使えるか: **考え方は使える。そのまま使うには足りないものがある。**

- 使える点: U の判定の中身(ループの中でそのコンテナに書くか、`yield` が 2 回以上か、ループの中のコンテナを呼び出しに渡すか)は、命令の形で言える。Dart の IR は `for` / `yield` に `range` に当たる命令を持つので、印を付ける場所も作れる。
- 足りない点: (a) `cellorder.go` は Dart を全部「読み」に倒している(例外辺があるため)。ループの中の書き込みを見て「書かない」と言い切るには、Dart のループと例外辺の形を、Go と同じに判定できるようにする必要がある。(b) `yield*` は別のジェネレータに渡すので、その中の `yield` の数を数える(関数をまたぐ)必要がある(#4)。(c) 注の位置が `0:0` のものがある(`for` の読み: #1〜6)ので、`range` の命令に注を結びつけるには、位置を入れる必要がある(Go の「気づいたこと」と同じ)。
- 効果の見込み: Dart の `match_caveat` 13 → 7、`match` 120 → 126(段階 2 の 6 行)。判定の「外す」側は、Go と同じく、N と言い切れたときだけ。

### 7〜12 は、`[k]` の IR の変更(G6 のあとの候補)で直るか

- **7(listpat-second)だけが、`[k]` を IR に足せば直る**。Dart のフロントエンド(`extractor/dart`)がリストのリテラルとパターンの定数の位置を `[k]` で出して、IR と `elemidx.go` が Dart も扱えるようにする変更。G6 のあとの候補として、ここに書くだけにする。
- 8(mappat-key)は、Go の B と同じ「map の定数キーのセルを持たない」で、`[k]`(配列・スライスの位置)の変更では直らない。map のキーごとのセルは別の作業。
- 9・10(spread)は、`[k]` に加えて、spread した要素の位置を、元のリストの長さからずらす必要がある。長さが分からない(`...?b` の null、動的な長さのリスト)ときは位置を決められず、注を残す側に倒すしかない。
- 11・12(ifelement)は、`if` の条件で要素が入るかどうかが変わるので、定数の位置が決まらない。`l.last`(最後の要素)を読む形。位置を条件ごとに持つか、`last` を別に扱う必要があり、`[k]` だけでは足りない。この 2 行は、注が正しい(位置は不確か)。

### まとめ

- 12 行のうち、定数のインデックスの欠如だけが理由なのは **1 行**(#7)。6 行は Go の #820 と同じ形(順番・要素が結果に効かない)で、注が要らない。5 行は、定数の位置・キーに見えるが、`[k]` の IR の変更だけでは直らない(map の定数キー、spread の位置のずれ、`if` の要素)。
- 解析は変えていない。`rows.tsv` は `caveats-dart.md` のとおり(120/13)。
