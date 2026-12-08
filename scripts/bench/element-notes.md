# match_caveat に残る container_element_imprecision の一覧

#801 で benchcmp が finding 自身の `uncertainties`(経路の注を含む)を数えるようになり、Go 58 行・Dart 12 行が `match` から `match_caveat` に移った(0b5b654 のときの数。rivus-bench v0.2.0 では Go が 45 行、Dart が 34 行: 下の表と「Dart(34 行)」)。
ここは、その行に付いた注が正しいか(本当に要素を区別していないか)を、原因ごとに書いた文書。注を付けるのは
`internal/taint/state_notes.go` の `withContainerNote`(`copyLoc` / `put` の 1 手ごと)と、`internal/taint/provenance.go` の
`stop(KindContainerImprecision, ...)`(数値の来歴をたどるときだけ)。D・E・F は、全体の一覧には出さず、経路の注だけにしている(旧 `seqnotes.go`)。

行の名前は `フィクスチャ / id`(rivus-bench v0.2.0、`5c4aa164`)。数字は rivus 7dbd460c の `BENCH_LANGS=go` / `BENCH_LANGS=dart` の `flow.sh` の値(`-numeric-taint` つき)。
0b5b654 のときの記録は、そうと書いた所(「外した行」「順の注」の調べなど)にだけ残してある。

## 原因と直し

| # | 原因 | 注が付く位置 | 注は正しいか | 行 |
|---|---|---|---|---|
| A | 定数のインデックス(`s[0]`、`[]int{x, 20}` の位置、`t := s` の後の `t[0]`、可変長引数 `a[0]`)で、同じ要素のセルを書いて読むだけの経路 | `withContainerNote`(`hasElementSegment` が `[0]` も要素と数えていた) | 誤り: `[k]` のセルは要素ごとに別。**この PR で外した** | 23 行(下の「外した行」) |
| B | 定数キーの map(`m["a"]`、`map[string]int{"a": x}`) | `withContainerNote`(map の要素は `[]` 1 つ) | 正しい: map は定数キーごとのセルを持たない。キーごとのセルを足すのは別の作業。**G18 1 で、Go の定数の整数のキーにセルを足した**(`internal/frontend/goir/mapelem.go`、`scripts/benchcmp/README.md` の「既定のフラグの Go の uncertainty つきの行と `match_caveat`」の E1): map-first、map-second、map-shared、map-value、map-elem、comma-ok-value は `match` になった。delete-rest(`delete`)と step-elem(`m[0]++` がリテラルの値を必ず上書きする)は、セルが値を取り去れないので注が残る。文字列のキー(`m["a"]`)は今も分けない | compositelit--map(map-first, map-second, map-shared)、keyvalueexpr--map map-value、indexexpr--map map-elem、incdecstmt--map step-elem、assignstmt--comma-ok comma-ok-value、exprstmt--builtin delete-rest |
| C | `range` の要素・イテレータ・`yield`(要素を順に取り出す) | `withContainerNote`(`range` は「どの要素か」を持たない `[]` を読む) | 正しい: 動的なインデックス相当 | rangestmt--array(array-first, array-second)、rangestmt--array-pointer(pointer-first, pointer-written)、rangestmt--slice(slice-first, slice-written)、rangestmt--map(map-key, map-value) |
| D | チャネルの要素(送って受ける、`select`、`go` の引数、`<-ch`) | `withContainerNote`(チャネルは要素 1 つに畳む)+ concurrency | 正しい: 複数の送信の順を区別しない | rangestmt--chan chan-recv、selectstmt(select-default, select-recv)、sendstmt(buffered-first, handoff-recv)、unaryexpr--lt-minus(recv-first, recv-second)、gostmt(go-args-at-statement, go-call, go-capture)、**v0.2.0 で増えた 9 行**: commclause(default-first default-ready、nil-channel nil-other、recv-assign、recv-ok recv-ok-value、recv-value、send send-full・send-ready、send-handoff handoff)、exprstmt--receive receive-next |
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

v0.2.0 の Go の `match_caveat` は 55 行(`baseline.json`)で、要素の注 45 行 + `dynamic_dispatch` 9 行 + `unmodeled_library_call` 1 行。
要素の注の 45 行は上の B〜J(B 8、C 8、D 19、E 1、F 3、G 3、H 1、I 1、J 1)に全部入る。0b5b654 のときは 35 行(Go の `match` を 61 → 84 にして残った 39 行のうちの 35 行)で、増えた 10 行は、
commclause の 8 行(D)、exprstmt--builtin delete-rest(B)、exprstmt--receive receive-next(D)。新しい原因は要らなかった。
B・G は「要素を区別する土台」が rivus にない(map の定数キー、文字列のバイト位置)、
C・D・E・F・I は要素を区別してはいけない形(動的なインデックス・チャネル・並べ替え)、H・J は区別できるが範囲が大きい(組み込み `append`/`copy` の位置、IR の変更)。
dynamic_dispatch / unmodeled_library_call の行は、この文書の対象(container_element_imprecision)ではない。

## Dart(34 行)

(G15 のあと: Dart の抽出器も定数のインデックスに `[k]` を出す。下の「G15: Dart の `[k]`」。次の表と「行ごとに」の節は、その前の v0.2.0 の記録のまま。)
(G18 1 の今の数: rivus 5e198c3c・rivus-bench v0.7.0 では、Dart の要素の注は既定のフラグで 26 行(`-numeric-taint` 付きで 52 行)。A は `yield-star-value` だけ、C は 0 行で、残りを F1・F2・K1〜K4・E1・L・M に分け直した表と直し方の案は `caveats-dart.md` の「今の数」。)
この記録を取ったときの Dart の IR には定数のインデックスのセル(`[k]`)がなく、要素は常に `[]`。rivus-bench v0.2.0 の Dart の `match_caveat` 38 行のうち、要素の注(`container_element_imprecision`)は **34 行**
(0b5b654 のときは 12 行。残る 4 行は `dynamic_dispatch` 2、`unresolved_callee` 1、`global_var` 1 で、この文書の対象ではない: `caveats-dart.md`)。
34 行を、原因ごとに分けると次のとおり。Go の原因表(A〜J)に入るものは、その記号を書く。入らないものは、Dart の原因として K・L・M を足した。
行ごとの注の位置は `caveats-dart.md`、行ごとの理由は下の「Dart の要素の注 34 行を、行ごとに」にある。

| Dart の分け方(`caveats-dart.md`) | Go の原因表との対応 | 行数 | 行 | 注は |
|---|---|---:|---|---|
| A: N の形(順番が結果に効かない) | 「順の注」の N の形(下の「1. 数える」と「1'. Dart」) | 7 | blockfunctionbody--async-star、blockfunctionbody--sync-star、yieldstatement--yield、yieldstatement--yield-star、foreachpartswithdeclaration await-for-elem、foreachpartswithpattern foreachpat-second、declaredidentifier declared-element | 要らない(`yield` / `for` は全部の要素を見るだけ。順の注を絞る案の対象) |
| B: U の形(上書きと `break` で、どの要素が残るかが順番で決まる) | 「順の注」の U の形(Go の C と D に当たる) | 6 | foreachpartswithidentifier(foreachid-first, foreachid-second)、forstatement--for-in(forin-first, forin-second)、forstatement--await-for(awaitfor-first, awaitfor-second) | 正しい |
| C: 定数の位置で、`[k]` を足せば外れる | A(Go は外した) | 4 | listpattern listpat-second、listliteral(list-first, list-second)、assignedvariablepattern assignvar-swap | 誤り: 外せる。Dart の IR に `[k]` を出す変更が要る(`extractor/dart`) |
| D: **K**(新規)要素の位置が、条件・個数・長さで動く | 該当なし(Go に、コレクションの `if` / `for` / `...` が無い) | 10 | ifelement--if(ifel-skip, ifel-then)、spreadelement(spread-all, spread-aware)、forelement--for-3(for-3-body, for-3-body-second)、forelement--for-in for-in-elem、forelement--await-for await-for-elem、nullawareelement null-aware-elem、restpatternelement rest-take | 正しい: `[k]` だけでは直らない。位置を条件ごとに持つか、`last` や spread 後のずれを別に扱う必要がある |
| E: map の定数キー・動的なキー | B | 4 | mappattern mappat-key、mappatternentry mapentry-value、mapliteralentry entry-value、setormapliteral--map map-value | 正しい: map はキーごとのセルを持たない |
| F: **L**(新規)動的なインデックスでの書き込み(`l[k & 1] = a`) | 該当なし(Go は、動的なインデックスを `range` の C としてしか持たない) | 1 | assignmentexpression--index index-store | 正しい: 書く要素が分からないので、`l[0]` と同じとは言えない |
| G: **M**(新規)`Set` の `first` / `last` | 該当なし(Go に集合が無い) | 2 | setormapliteral--set(set-first, set-last) | 正しい: 集合は位置のセルを持たない |

34 = 7 + 6 + 4 + 10 + 4 + 1 + 2。注が要らないのは A の 7 行、`[k]` を足せば外れるのは C の 4 行。
そのほか(B・D・E・F・G の 23 行)は、`[k]` の IR の変更だけでは外れず、注は正しい。

## 順の注(range・チャネル)が、順番の効かない形にも付いている行(調べただけ。直さない)

#817 の「気づいたこと」の件。`range` やチャネルを通る流れには、`container_element_imprecision` と `concurrency` の経路の注が一律に付く。
その中に、順番が結果に効かない形(`testdata/go/cases/seqorder` の N の形)の行がある。e19eac67(要素を分けて追えている経路に注を付けない)と同じ種類で、
確かめられている所に注を付けて、実際より不確かに見せている。ここは、その行を数えて、注を「順番が結果に効く形」(U の形)に絞れるかを検討した記録。解析も benchcmp も変えていない。

### 測った条件

`bash scripts/bench/flow.sh`(`BENCH_LANGS=go`、Dart は `BENCH_LANGS=dart`)で `rows.tsv` を作った。rivus は 7dbd460c、rivus-bench は v0.2.0(`5c4aa164`)。`flow.sh` が呼ぶ benchcmp は
`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint -detail summary -rules <benchcmp の規則>` を渡す: **以下の数と位置はすべて `-numeric-taint` 付き**。
注が付いた命令は、同じフラグで、フィクスチャごとに `rivus analyze` を走らせ、finding の `uncertainties[].position` を読んだ(行:桁)。既定のフラグ(`-numeric-taint` なし)では、
フィクスチャの値が `int` なので流れそのものが出ず、測れない。U と N の形の確認(`seqorder`)は `string` で既定のフラグで走る(`internal/taint/seqnotes_test.go`)。
Dart の測り方と、v0.2.0 の数は、下の「Dart の要素の注 34 行を、行ごとに」の「測った条件」にある(この節の Dart の言及は、そこに合わせて書き直した)。
`0:0` は、注の位置が入っていないこと(下の「気づいたこと」)。

### 1. 数える: 注意つきの 55 行(`match_caveat`)のうち

55 行 = `container_element_imprecision` の 45 行 + `dynamic_dispatch` 9 行 + `unmodeled_library_call` 1 行(後ろの 10 行はこの件の対象外)。45 行のうち、`range` / チャネル / `go` / `select` / `defer` を通る行が **28 行**で、
残りの 17 行(map の定数キーと `delete`、`append`、`s[0].x`、文字列、部分スライス、並べ替え)は順番の話ではない(上の B・E・F・G・H・J)。
(0b5b654 のときは 39 行のうち 19 行と 16 行だった。増えた 9 行は下の表に足してある。)

28 行を、順番が結果に効くか、で分けると:

| 分け方 | 行数 | 行 |
|---|---:|---|
| 効く(U の形): 注は正しい | 11 | rangestmt--array-pointer(pointer-first, pointer-written)、rangestmt--slice(slice-first, slice-written)、deferstmt--loop defer-lifo、sendstmt--buffered buffered-first、unaryexpr--lt-minus(recv-first, recv-second)、commclause--send(send-full, send-ready)、exprstmt--receive receive-next |
| 効かない(N の形): 注は要らない | 15 | 下の表の「N」 |
| range の注は要らないが、行には別の原因(B: map の要素)の注が残る | 2 | rangestmt--map(map-key, map-value) |

(`uncertain_false_positive` の 6 行 = rangestmt--slice ctrl-1、rangestmt--array-pointer ctrl-1、deferstmt--loop ctrl-1、sendstmt--buffered ctrl-1、exprstmt--receive ctrl-1、exprstmt--builtin ctrl-1 は、この 55 行に入らない。前の 5 行は U の形(exprstmt--receive ctrl-1 は、同じチャネルへの送り 2 つ)で、注は正しい。exprstmt--builtin ctrl-1 は map の `delete` の話(B)で、順番ではない。)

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
| commclause--default-first / default-ready | concurrency + container | 送り `ch <- a`(30:6、`if rt.D()` の中)、`select`(33:2) | 効かない(N) | 送りは 1 回(条件つき)。`default` と受けの両方の腕を見る |
| commclause--nil-channel / nil-other | concurrency + container | 送り(29:5)、`select`(31:2) | 効かない(N) | 送りは 1 回。nil のチャネルの腕は選ばれないが、順番の話ではない(流れない対照 `ctrl_1` の誤検出は `false-positives-go.md`) |
| commclause--recv-assign / recv-assign | concurrency + container | 送り(27:5)、`case v = <-ch`(29:11) | 効かない(N) | 送りは 1 回 |
| commclause--recv-ok / recv-ok-value | concurrency + container | 送り(34:6、条件つき)、`case v, ok := <-ch`(39:16) | 効かない(N) | 送りは 1 回(`close` のあとで受ける)。`ok` の分岐の両方を見る |
| commclause--recv-value / recv-value | concurrency + container | 送り(26:5)、`case v := <-ch`(29:12) | 効かない(N) | 送りは 1 回 |
| commclause--send / send-ready | concurrency + container | `select`(32:2)、受け `r := <-ch`(36:7) | 効く(U) | 同じチャネルに `ch <- b`(条件つき)と `select` の `ch <- a` の 2 回送り、1 回受ける。どちらが先に届くかで受けの値が変わる |
| commclause--send / send-full | concurrency + container | 送り `ch <- b`(47:6)、受け(53:7) | 効く(U) | 同上(`ch <- b` が先に入っていれば `select` の送りは `default` に行く) |
| commclause--send-handoff / handoff | concurrency + container | `case ch <- a`(41:10)、`go`(39:2)、受け(29:7)、送り `done <- v`(30:7)、受け(43:7) | 効かない(N) | 送りは各チャネルに 1 回。別の関数(`flowRecv`)の中の受けと送りを通る |
| exprstmt--receive / receive-next | concurrency + container | 送り `ch <- b`(27:5)、受け `r := <-ch`(29:7) | 効く(U) | 同じチャネルに `a` と `b` の 2 回送り、1 回目の受けを捨て、2 回目で `b` を取る(`ChanTwoU` の形)。送った順に受け取ることを見ない |

N の 15 行(array-first, array-second, chan-recv, select-default, select-recv, go-args-at-statement, go-call, go-capture, handoff-recv と、増えた default-ready, nil-other, recv-assign, recv-ok-value, recv-value, commclause--send-handoff の handoff)は、注が付いた命令(`range`・送り・受け・`go`)が、
どれも「全部の要素・全部の値を見る」だけで、順番を使わない。U の 11 行は、`seqorder` の U の形か、その形に流れが乗っている。

### 1'. Dart

Dart の 34 行(上の「Dart(34 行)」の表)のうち、`range` に当たるもの(ジェネレータの `yield`、`for` / `await for`)は **13 行**で、そのうち 7 行(A)は順番が結果に効かない(N の形)、6 行(B)は効く(U の形)。
A の 7 行: blockfunctionbody--async-star、blockfunctionbody--sync-star、yieldstatement--yield、yieldstatement--yield-star、foreachpartswithdeclaration await-for-elem、foreachpartswithpattern foreachpat-second、declaredidentifier declared-element。
B の 6 行: foreachpartswithidentifier(foreachid-first, foreachid-second)、forstatement--for-in(forin-first, forin-second)、forstatement--await-for(awaitfor-first, awaitfor-second)。

| フィクスチャ / id | 注が付いた命令(行:桁) | 効くか | 理由 |
|---|---|---|---|
| async-star(`flow_async_star_yield`) | `yield v`(30:3)、`await for` の読み(0:0) | 効かない | `yield` は 1 回、ループは `r = x` とスカラーを上書きするだけ |
| sync-star | `yield v`(32:3)、`for` の読み(0:0) | 効かない | 同上 |
| yield / yield-star | `yield v`(43:5)・`yield* inner(v)`(53:5、57:5)、`for` の読み(0:0) | 効かない | `yield` は 1 回(`yield*` は 1 つの内側のジェネレータに渡すだけ) |
| await-for-elem(foreachpartswithdeclaration) | `yield v`(22:3)、読み(0:0) | 効かない | 要素は 1 つ |
| foreachpat-second | パターン(19:14)、`for` の読み(0:0) | 効かない | 1 要素のリストを回して、本体はシンクに渡すだけ |
| declared-element | `for (final x in [a])`(30:20)、読み(0:0) | 効かない | 1 要素のリストを回して `r = x` と上書きするだけ |
| foreachid-first / foreachid-second | `for (e in [source(), 20])`(23:14)、`for (e in [10, source()])`(35:18)、読み(0:0) | 効く(U) | `e` に直接書き、`d()` で `break` しうる。何周目で止まるかで `e` に残る要素が決まる |
| forin-first / forin-second | 22:20、36:24、読み(0:0) | 効く(U) | `x = e` と上書きし、`break` しうる。同上 |
| awaitfor-first / awaitfor-second | `yield a`(24:3)・`yield b`(46:3)、読み(0:0) | 効く(U) | 2 回 `yield` し、受ける側が `x = e` と上書きして `break` しうる |

残りの 21 行(C 4、D 10、E 4、F 1、G 2)は、位置・キーを使う行で、位置・キーの区別の話。順番ではない(上の Dart の表のとおり。この件の対象外)。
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
     `go` の関数や無名関数に渡すチャネル(go-args、go-call、go-capture、handoff の 4 行と、commclause--send-handoff の handoff の 1 行)は、別の関数の送りを数える必要がある。固定点が終わったあとのチャネルのセルへの書き込みの命令の集合(`cellorder.go` が非エスケープの alloc について作る書き込みの記録の、エスケープするセル版)を数えることになる。ここは足す部分が大きい。
   - 上のどれも判定できない(ブロックが多い、例外辺がある、歩数の上限、`interface` 越し)ときは U。
4. **段階:** (1) 同じ関数で閉じる範囲(chan-recv、select-default、select-recv、array-first、array-second と、増えた default-ready、nil-other、recv-assign、recv-ok-value、recv-value の **10 行**)だけを外す案、(2) 送りの数を関数をまたいで数えて、go の 4 行と commclause--send-handoff の handoff も外す(**合わせて 15 行**)。Dart は、`yield`・`for` の IR にループの辺と書き込みの命令の形が Go と違い(`cellorder.go` が Dart は全部読みに倒す: 例外辺)、`seqnotes` の形をそのまま使えない。Dart の 7 行(A)を外すには、Dart の IR の側で「`yield` が 1 回、`for` の本体がそのコンテナに書かない」を言えるようにする必要がある。
5. **効果(見込み):** Go の `match_caveat` 55 → 45(段階 1)または 40(段階 2)、`match` 173 → 183 または 188(v0.2.0)。Dart は最大で `match_caveat` 38 → 31、`match` 271 → 278(v0.2.0)。ほかの行の分類は動かさない。
   rangestmt--map の 2 行は、B の注が残るので `match_caveat` のまま(B は別の作業)。

### 2'. 段階 1 の実装(手順 1 の PR 2/2)

案の 1〜4 の段階 1(同じ関数で閉じる 10 行)を入れた。`internal/taint/seqdrop.go`: finding を作るとき(`buildFinding`)に、印のある注を残すか外すかを決める。決めるのは命令の形だけ(固定点のあとの集合には依らない)で、決められないものは残す。

- 外す: (a) 配列の**値**の `range`(コピーを回す。array-first、array-second)。(b) 同じ関数で作り(`make(chan)`)、送り・受け・`close`・`len`・`cap` にしか使わない(呼び出し・`go`・閉包・保存・返しに渡さない)チャネルで、送りが **1 つ**で、その送りがループの中にないもの(chan-recv、select-default、select-recv、default-ready、nil-other、recv-assign、recv-ok-value、recv-value)。
- 残す: slice・配列ポインタ・map の `range`、関数の外に出るチャネル、送りが 2 つ以上のチャネル(「別の分岐の送り」「受けのあとの送り」も、ここでは 2 つ目の送りと同じに数えて残す)、`defer`、印のない注、例外辺のある関数。

測った結果(`-numeric-taint` 付き。`flow.sh` と同じ `benchcmp`、rivus-bench v0.2.0、Go のみ): `rows.tsv` の差は上の 10 行の `match_caveat` → `match` だけ。`uncertain_false_positive` の 6 行は、注の種類まで同じ。
`match_caveat` 55 → 45、`match` 173 → 183(`baseline.json` を更新)。`testdata/go/cases` の finding の id の集合(337 件)と全体の `uncertainties` は前後で同じ。
### 2''. 段階 2 の実装(手順 2 の PR 2/2)

チャネルが `go`・呼び出し・閉包の捕捉で別の関数に渡る 5 行(go-args-at-statement、go-call、go-capture、handoff-recv、commclause--send-handoff の handoff)の注を外した。

- 送りの集め方(`internal/taint/seqchan.go` の `chanSendSets`): 固定点のセルではなく、命令の形だけから数える(呼び出しごとにセルの根は要約で写されて変わるため)。注の根(チャネル、パラメータ、閉包が捕まえた変数)から静的な呼び出しをさかのぼって `make` を全部見つけ、それぞれを前向きにたどって、行き先の関数の送りを集める。関数には 1 回しか入らず、入る呼び出し・閉包の呼び出しはループの中にないものだけ。
- 外す: どの `make` も、送りが全部で **1 つ**で、ループの中にないとき。`go` の注(「呼び出し先は別の goroutine」)も、渡すものがチャネルと読むだけの値だけで、チャネルがその条件を満たすときに外す(`goMark`)。
- 残す(判定できない): 保存・返し・interface 越し・値としての参照・本体のない呼び出し先・再帰・同じ関数に 2 回入る・エクスポートされた関数(外から呼ばれうる)・例外辺・歩数の上限(`maxChanSteps`)。送りが 2 つ(別の goroutine の 2 つ目を含む)・ループの中の送り・ループの中の `go` も残す。

測った結果(`-numeric-taint` 付き。`BENCH_LANGS=go` の `make bench-flow`、rivus-bench v0.2.0): `rows.tsv` の差は上の 5 行の `match_caveat` → `match` だけ。2 回走らせて同じ。`match_caveat` 45 → 40、`match` 183 → 188(`baseline.json` を更新)。
`testdata/go/cases` の finding の id の集合(既定のフラグで 341 件、`-numeric-taint` で 351 件)と全体の `uncertainties`(136 件)は前後で同じ。
既定のフラグ(`-numeric-taint` なし)では、bench のフィクスチャは `int` で流れそのものが出ないので測れない。同じ形を `string` にした `testdata/go/cases/seqorder` の N の形(`ChanGoArgsN`、`ChanGoCaptureN`、`ChanHandoffN` ほか)は、既定のフラグで注がなく、U の形(送りが 2 つ、ループの中の送り、別の goroutine の 2 つ目の送り、ループの中の `go`、2 回呼ばれる閉包、返されるチャネル、再帰)は注が残ることを `seqnotes_test.go` が確かめる。

### 2'''. Dart の A の実装(手順 3)

Dart の A の 7 行のうち 6 行の注を外した。**考え方は Go と同じ(命令の形だけで決め、決められなければ残す)で、Dart の形は「要素が 1 つのコレクション」に絞った。**

- 印と位置(PR 1/2): `index_store`(`yield` を含む。Dart のみ)、ジェネレータの `return`、`iter.next`(`for` / `await for` の読み)の注に `seqMark` を付けた。`for` の `iter.start` / `iter.next` に `for` の位置を、ジェネレータの暗黙の `return` に本体の位置を、extractor が出す(これまでの `0:0` をなくす)。ジェネレータの結果の alloc は `InstrInfo.Generated` で見分ける。
- 外す判定(PR 2/2、`internal/taint/seqdart.go`): `keep` が Dart の関数なら `keepDart` に任せる(`hasExceptionEdge` では決めない。この判定は例外辺に依らない)。
  - 外す: コレクションの要素が **1 つ** と言える形。(a) その関数で作ったリスト・セット(`alloc`)で、要素を書く `index_store` が 1 つ・ループの中にない・使い道が「コピー」「読み」「`for` の開始」だけ(呼び出し・閉包・`return`・phi に渡さない)。(b) ジェネレータ(`sync*`、`async*`)の呼び出しの結果で、そのジェネレータの `yield` が 1 つ・ループの中にない・`yield*` でない(`genYields`)、同じ使い方だけ、呼び出し側で書かない。ジェネレータの `yield` と `return` の注も、`yield` が 1 つなら外す。
  - 残す: 書き込みが 2 つ以上、ループの中の書き込み、`add` や関数への受け渡し、`yield*`、map(`Keyed`)、呼び出し先が分からない呼び出し、歩数の上限(`maxDartWalk`)。B の 6 行(上書きと `break`、`yield` が 2 回)は、この形でないので残る。
  - 「ループの本体がそのコンテナに書かない」を命令の形で言うために、書く手段(書き込み・呼び出し・閉包)がそのコンテナに触れないことを、使い道の一覧で言う形にした。ループの本体の命令を見るのではなく、**コンテナが 1 要素で、他に書く手段がない**ことを言う。複数の要素を全部読むだけのループ(本体が書かない)は、この PR では外さない(残す側)。
- 外せなかった行: **yieldstatement--yield-star の yield-star-value(#4)**。`yield* inner(v)` は渡す先のジェネレータの `yield` を数える必要がある(足りない点 (c))。難しいので、このタスクでは残す側に倒した(`yield*` を見たら `genYields` は -1)。外すなら、`yield*` の渡す先の `yield` の数を足す(再帰の上限つき)作業になる。
- 測った結果(`-numeric-taint` 付き、rivus-bench v0.2.0、`make bench-flow`): Dart の `rows.tsv` の差は、6 行の `match_caveat` → `match` だけ。2 回走らせて同じ。Go の `rows.tsv` は前後で同じ。`silent_miss`、`false_positive`、`uncertain_miss` は増えない。全 377 フィクスチャ(Dart と Go)で、finding の id の集合と全体の `uncertainties` は前後で同じ。Dart の `match_caveat` 40 → 34、`match` 275 → 281(v0.2.0。rivus-bench v0.3.0 に上げたあとは、同じ判定で `match_caveat` 80 → 68、`match` 506 → 518、`baseline.json` を更新。この文書の別の所の 38・271 は、その後に増えた行の前の数)。
- 既定のフラグ(`-numeric-taint` なし): bench のフィクスチャは `int` なので、既定では流れそのものが出ず、測れない。同じ形を `String` にした `testdata/dart/cases/seqorder` で、既定のフラグと `-numeric-taint` の両方について、N の形は注がなく、U の形(2 つの `yield`、ループの中の `yield`、`yield*`、2 要素のリスト、`add`、関数への受け渡し、ループの中の書き込み)は注が残ることを `cmd/rivus/dart_seqorder_test.go` が確かめる(`RIVUS_DART` が要る。CI で走る)。Dart の extractor なしで走る `internal/taint/seqdart_test.go` が、`yield` の数と 1 要素の判定を IR の手書きで確かめる。

### 3. 保証(外してはいけないものを外さない)

- **D〜F の 4 行(`uncertain_false_positive`)が注を失わない:** 4 行はどれも U の形(rangestmt--slice ctrl-1 と rangestmt--array-pointer ctrl-1: ループが回している要素に書く / deferstmt--loop ctrl-1: ループの中の `defer` / sendstmt--buffered ctrl-1: 同じチャネルへの送り 2 つ)。v0.2.0 で増えた exprstmt--receive ctrl-1(同じチャネルへの送り 2 つ)も、同じ U の形である。判定は、上の U の定義が**偽の否定**(U なのに N と言う)を出さないこと。守り方は 3 つ:
  (a) `testdata/go/cases/seqorder` の U のケースが、注を持つことを `seqnotes_test.go` が確かめる(今ある `want`)。N のケースは、注が**ない**ことを確かめる側に変える(今は「N でも要素や チャネルを読めば注がある」と書いてあるのを、逆にする)。D〜F の 4 行と同じ形(bench の `ctrl_1`)を `seqorder` に足して、U として pin する。
  (b) `make bench-flow` の `rows.tsv` を前後で比べる。許す変化は「上の N の 15 行(Dart は A の 7 行)が `match_caveat` → `match`」だけ。D〜F の 4 行(と exprstmt--receive ctrl-1)が `false_positive` になれば、`baseline.json` の `false_positive`(今は Go 1、Dart 0。Go の 1 行は commclause--nil-channel ctrl-1: `false-positives-go.md`)を超えるので、`benchcmp ratchet` が落ちる(`uncertain_false_positive` の数は baseline にはないので、行の比較も要る)。
  (c) 判定できないものは全部 U(注を残す)。外すのは、N と**言い切れた**ときだけ。
- **サイレントな見逃しが増えない:** 外すのは finding の経路の注だけ。流れ・finding の id・全体の `uncertainties` は変えない(`uncertain_miss` の行が持つのは全体の uncertainty で、動かない)ので、`silent_miss` は 0 のまま、`uncertain_miss` → `silent_miss` もない。
  前後で `rivus analyze` の finding の id の集合が同じことを、`seqorder` と bench の `rows.tsv` と、実際のコード(#810 の memos と同じ `rivus analyze -detail summary ./...`)で確かめる。
- **注の文言の「別の参照からの書き込みは追わない」:** 今の注(`withContainerNote`)の文言は、順番に加えて、別名越しの書き込みを追っていないことも言っている。N で外すと、この文言も消える。別名で書かれうるのは、(1) のコンテナが呼び出しに渡される、保存される、返される、閉包に捕まれる場合なので、
  3 の「`range` の対象を呼び出しに渡すなら U」は、これも兼ねる(エスケープするなら残す)。チャネルは `go` に渡すのが普通なので、段階 2 では別名越しの送りも数えに入る。
- **決定的:** 命令の形と、固定点が終わった集合だけから決める。歩数(時間でない)で打ち切り、打ち切ったら注を残す。パスごと・実行ごとに同じ答え。
- **同じ種類の注が 1 つの経路に 1 つだけ(`hasKind` で重複を落とす)ことに注意:** 外す注が先に付いて、残す注(B の map)を押し出さないように、印のある注は種類ではなく(種類, 原因)で重複を見る。

### 気づいたこと(直していない)

- `range` が slice・array-pointer・map を読む hop の注に位置が入っていない(`position` が `0:0`: rangestmt--slice、rangestmt--array-pointer、rangestmt--map の finding と、Dart の `for` の読み)。注を `range` の命令に結びつけるには、位置が要る。案の 1 の印と一緒に直すのが自然。
- ~~`seqorder` の `RangeArrayPtrU` は、配列の値の `range`(コピー)は U にならない、という 1 行を持っていない。~~ 段階 1 で `RangeArrayValueN` を足した(上の 2')。

## Dart の要素の注 34 行を、行ごとに(調べただけ。直さない)

Dart の `match_caveat` 38 行のうち、`container_element_imprecision` の 34 行(残る 4 行は `dynamic_dispatch` 2、`unresolved_callee` 1、`global_var` 1: `scripts/bench/caveats-dart.md`)に、
定数のインデックス以外の理由のものがあるか、Go の #820(1f0c6a55: 順番や要素が結果に効かない形にも注が付いている)と同じか、を調べた記録。解析も benchcmp も変えていない。

### 測った条件

rivus-bench v0.2.0(`5c4aa164`、`scripts/bench/rivus-bench.version`)、rivus は `7dbd460c`(作業ツリーは clean)。`BENCH_LANGS=dart bash scripts/bench/flow.sh` で `rows.tsv` を作った
(Dart の extractor はこのソースからコンパイルして `RIVUS_DART_EXTRACTOR` で渡した。PATH の古い `rivus-dart` は使わない)。`match_caveat` は 38 行で、`caveats-dart.md` と `baseline.json` と同じ。
flow.sh が呼ぶ benchcmp は `-no-builtin-sources-sinks -no-project-rules -numeric-taint -detail summary -rules scripts/benchcmp/rules.dart.yaml` を渡す。
**以下の行と位置はすべて `-numeric-taint` 付き**。位置は、同じフラグでフィクスチャごとに `rivus analyze` を走らせ、finding の `uncertainties` の `container_element_imprecision` の `position`(行:桁)を読んだ
(既定のフラグでは値が `int` なので流れが出ず、測れない)。`0:0` は、注に位置が入っていないこと(Go の `range` と同じ)。1 つのフィクスチャに複数の関数があるので、位置の一覧には隣の関数の注も混ざる。
位置の一覧は `caveats-dart.md` にあり、ここには、行ごとの理由と、「IR に `[k]` を足せば直るか」を書く。

「IR に `[k]` を足せば直るか」の列: Dart の IR は要素を常に `[]` 1 つにまとめる(`elemidx.go` は Go のみ)ので、どの行も、いまの IR では要素のセルを分けられない。この列は、**IR に `[k]` を足せば注が正しく外れるか**を書く。

### 34 行

前からある 12 行(#1〜#12)は、0b5b654 の記録と同じ位置・同じ理由。増えた 22 行(#13〜#34)は、v0.2.0 で入ったフィクスチャ。

| # | フィクスチャ / id | 注が付く理由 | 分け方 | IR に `[k]` を足せば直るか |
|---|---|---|---|---|
| 1 | blockfunctionbody--async-star / async-star-yield | `yield` が値を `[]` に詰め、`await for` が `[]` を読む。定数インデックスは出てこない | A(N) | 直らない(注が要らない) |
| 2 | blockfunctionbody--sync-star / sync-star-yield | 同上 | A | 同上 |
| 3 | yieldstatement--yield / yield-value | 同上 | A | 同上 |
| 4 | yieldstatement--yield-star / yield-star-value | 同上(内側のジェネレータに渡すだけ) | A | 同上 |
| 5 | foreachpartswithdeclaration / await-for-elem | `for` / `await for` が `[]` を読む | A | 同上 |
| 6 | foreachpartswithpattern / foreachpat-second | 同上 | A | 同上 |
| 7 | listpattern / listpat-second | `[_, var x]` は位置 1 の要素を読む。**定数の位置** | C | 直る(位置 1 の書き込みと読みが同じセル) |
| 8 | mappattern / mappat-key | 定数のキー `2` | E | **直らない**: map のキーごとのセルは、Go でも持たない(上の B)。`[k]` の IR 変更とは別の作業 |
| 9 | spreadelement / spread-all | `l[0]`・`l[1]` は定数のインデックスだが、`[...a, ...?b]` の中で `b` の要素が何番目になるかは `a` の長さで決まる | D(K) | **直らない**: spread で並べるときに、元のリストの長さで位置をずらす必要がある(`?` の null の場合も) |
| 10 | spreadelement / spread-aware | 同上 | D | 同上 |
| 11 | ifelement--if / ifel-then | `[10, if (c >= 0 && d()) source()]` の `l.last`。`if` が成り立つかで、`source()` が位置 1 か、要素の外かが変わる。**位置が実行時に決まる** | D | **直らない**: 定数の `[k]` ではなく、条件で位置が動く |
| 12 | ifelement--if / ifel-skip | `[source(), if (...) 20]` の `l.last`。`if` が成り立たなければ最後は `source()` | D | 同上 |
| 13 | assignedvariablepattern / assignvar-swap | `[a, b] = [b, a]`: 位置 0・1 の定数の位置を、リテラルとパターンで入れ替える | C | 直る(位置ごとのセルがあれば、`b` が位置 0 に入ると分かる) |
| 14 | assignmentexpression--index / index-store | `l[k & 1] = a` の添字が定数でない(`k & 1`)ので、書く要素が分からない。`l[0]` を読んでも同じとは言えない | F(L) | 直らない: 動的なインデックスなので、`[]` のまま。注は正しい |
| 15 | declaredidentifier / declared-element | `for (final x in [a])` が `[]` を読む。1 要素で `r = x` と上書きするだけ | A | 直らない(注が要らない) |
| 16 | foreachpartswithidentifier / foreachid-first | `for (e in [source(), 20])` が `[]` を読み、`e` に直接書く。`d()` で `break` しうる | B(U) | 直らない: どの周回で止まるかで残る要素が変わる。注は正しい |
| 17 | foreachpartswithidentifier / foreachid-second | `for (e in [10, source()])`。同上 | B | 同上 |
| 18 | forelement--await-for / await-for-elem | `[await for (final x in gen(a)) x]` の `l[0]`。`yield` は 1 回(A の形)だが、コレクションの `for` が作る要素の位置が個数で決まる | D | **直らない**: 個数で位置が動く |
| 19 | forelement--for-3 / for-3-body | `[0, for (var i = 0; i < 1; i++) a + b]` の `l.last`。`for` が何回回るかで最後の位置が決まる | D | **直らない**: 同上 |
| 20 | forelement--for-3 / for-3-body-second | 同上 | D | 同上 |
| 21 | forelement--for-in / for-in-elem | `[0, for (final x in src) x]` の `l.last`。`src` は `c >= 0 && d() ? [a] : <int>[]` なので、個数が条件で変わる | D | **直らない**: 同上 |
| 22 | forstatement--await-for / awaitfor-first | `yield a; yield b` の 2 回を受け、`x = e` と上書きして `break` しうる | B | 直らない: 注は正しい |
| 23 | forstatement--await-for / awaitfor-second | 同上 | B | 同上 |
| 24 | forstatement--for-in / forin-first | `for (final e in [source(), 20])` が `x = e` と上書きして `break` しうる | B | 直らない: 注は正しい |
| 25 | forstatement--for-in / forin-second | 同上 | B | 同上 |
| 26 | listliteral / list-first | `[a, b]` の `l[0] * 2 + l[1]`。定数の位置 | C | 直る(位置 0 が `a`、位置 1 が `b`) |
| 27 | listliteral / list-second | 同上 | C | 同上 |
| 28 | mapliteralentry / entry-value | `{0: a, 1: 1}` の `m[k & 1]`。動的なキー | E | 直らない: map はキーごとのセルを持たず、キーも動的 |
| 29 | mappatternentry / mapentry-value | `{2: var v}` が map の定数キー 2 を読む | E | 直らない: #8 と同じ |
| 30 | nullawareelement / null-aware-elem | `[0, ?n]` の `l.last`。`n` が null かで、要素が入るか(位置 1 か)が変わる | D | **直らない**: #11 と同じ形(実行時の値で位置が動く) |
| 31 | restpatternelement / rest-take | `[_, ...var rest]` の `rest[0]`。`rest` は元のリストの位置 1 から始まる部分リストで、`rest[0]` は元の `l[1]`(Go の E の `s[1:]` と同じ形) | D | **直らない**: `[k]` に加えて、`rest` の位置を元の位置からずらす必要がある |
| 32 | setormapliteral--map / map-value | `{k & 1: a, 2: 5}` の `m[0]`。リテラルのキーが動的 | E | 直らない: #28 と同じ |
| 33 | setormapliteral--set / set-first | `<int>{a, b}` の `s.first * 2 + s.last`。集合は位置のセルを持たない | G(M) | 直らない: インデックスではなく挿入順の位置 |
| 34 | setormapliteral--set / set-last | 同上 | G | 同上 |

### 分類

| 分け方 | 行数 | 行 |
|---|---:|---|
| A: N の形(順番・要素が結果に効かない): Go の #820 と同じ | 7 | #1〜#6、#15(`yield`・`for`・`await for`・1 要素のリスト) |
| B: U の形(上書きと `break`)。注は正しい | 6 | #16、#17、#22〜#25 |
| C: 定数の位置で、`[k]` を IR に足せば直る | 4 | #7、#13、#26、#27 |
| D: 位置が条件・個数・長さで動く。`[k]` だけでは直らない | 10 | #9〜#12、#18〜#21、#30、#31 |
| E: map の定数キー・動的なキー。`[k]` では直らない | 4 | #8、#28、#29、#32 |
| F: 動的なインデックスでの書き込み | 1 | #14 |
| G: `Set` の `first` / `last` | 2 | #33、#34 |

**定数のインデックス以外の理由で付いている行は、ある**(34 行のうち、`[k]` の欠如だけが理由なのは C の 4 行)。「Dart の要素の注 = 定数のインデックスが IR に無い」という書き方は、C の 4 行にしか当たらない。
ほかの 30 行は、`[k]` が IR にあっても注が残るか、そもそも注が要らない形。

### A は Go の #820 と同じか

同じ。7 行とも、注が付いた命令(`yield`、`for` / `await for` の読み)は「全部の要素を和集合で見る」だけで、順番を使わない(上の「1'. Dart」: `yield` は 1 回、ループは `r = x` のようにスカラーを上書きするだけ、`for` の本体はコンテナに書かない)。
Go の N の 15 行(array-first、chan-recv など)と同じ形で、「`range` は全部の要素を、`yield` は 1 回で、それを全部読む」。不確かに見せているだけで、注は要らない。

Go の絞り方の案(「注に原因の印を付け、固定点のあとの finding を作るときに、順番が結果に効く形(U)でなければ外す」)を Dart にも使えるか: **考え方は使える。そのまま使うには足りないものがある。**

- 使える点: U の判定の中身(ループの中でそのコンテナに書くか、`yield` が 2 回以上か、ループの中のコンテナを呼び出しに渡すか)は、命令の形で言える。Dart の IR は `for` / `yield` に `range` に当たる命令を持つので、印を付ける場所も作れる。B の 6 行は、この判定で U と言える(上書きと `break`、または `yield` が 2 回)。
- 足りない点: (a) `cellorder.go` は Dart を全部「読み」に倒している(例外辺があるため)。ループの中の書き込みを見て「書かない」と言い切るには、Dart のループと例外辺の形を、Go と同じに判定できるようにする必要がある。(b) `yield*` は別のジェネレータに渡すので、その中の `yield` の数を数える(関数をまたぐ)必要がある(#4)。(c) 注の位置が `0:0` のものがある(`for` の読み: A と B の全部)ので、`range` の命令に注を結びつけるには、位置を入れる必要がある(Go の「気づいたこと」と同じ)。
- 効果の見込み: Dart の `match_caveat` 38 → 31、`match` 271 → 278(A の 7 行)。判定の「外す」側は、Go と同じく、N と言い切れたときだけ。(結果は「2'''. Dart の A の実装」: 6 行。)

### C・D・E・F・G は、`[k]` の IR の変更(G6 のあとの候補)で直るか

- **C の 4 行(#7、#13、#26、#27)だけが、`[k]` を IR に足せば直る**。Dart のフロントエンド(`extractor/dart`)がリストのリテラルとパターンの定数の位置を `[k]` で出して、IR と `elemidx.go` が Dart も扱えるようにする変更。G6 のあとの候補として、ここに書くだけにする。
- E(#8、#28、#29、#32)は、Go の B と同じ「map の定数キーのセルを持たない」で、`[k]`(配列・スライスの位置)の変更では直らない。map のキーごとのセルは別の作業。
- D のうち spread と `...rest`(#9、#10、#31)は、`[k]` に加えて、spread した要素の位置を、元のリストの長さからずらす必要がある。長さが分からない(`...?b` の null、動的な長さのリスト)ときは位置を決められず、注を残す側に倒すしかない。
- D のうち `if` / `for` / `?x`(#11、#12、#18〜#21、#30)は、条件・個数・null かどうかで要素が入るかが変わるので、定数の位置が決まらない。`l.last`(最後の要素)を読む形。位置を条件ごとに持つか、`last` を別に扱う必要があり、`[k]` だけでは足りない。この行の注は、正しい(位置は不確か)。
- F(#14)は、添字が実行時の値なので、位置を決められない。注は正しい。
- G(#33、#34)は、集合に位置のセルがない。注は正しい。

### まとめ

- 34 行のうち、定数のインデックスの欠如だけが理由なのは **4 行**(C)。7 行は Go の #820 と同じ形(順番・要素が結果に効かない)で、注が要らない。23 行は、`[k]` の IR の変更だけでは直らず、注は正しい(U の形、map のキー、spread・`if`・`for` による位置のずれ、動的なインデックス、集合)。
- 解析は変えていない。`rows.tsv` は `caveats-dart.md` のとおり(match 271、match_caveat 38)。

## G15: Dart の `[k]`(定数のインデックスの要素を分けて追う)

Dart の抽出器が、`List`(と、`List` を継ぐ型)への、整数リテラル k < 8 のインデックスの `index_load` / `index_store` と、リストのリテラル(要素が全部ふつうの式で、8 個以下)の要素の書き込み、`[a, b]` のリストパターンの `index_load`(`...rest` より前だけ)に、Go と同じ決まり(`index` = k+1、それ以外は 0)で `ir.Instr.Index` を付ける
(`extractor/dart/lib/elemidx.dart`)。map(`keyed`)、`Set`、spread・`if`・`for`・`?x` を含むリテラル、9 個以上のリテラル、`rest` の後の要素、動的なインデックスは付けない(上の D・E・F・G の理由のまま)。

- `...rest` は、元のリストの位置 1 以降の部分リストなので、元のリストの別名ではなく、`view` の `copy`(Go の `s[1:]` と同じ。要素は「どの要素か」を持たない `[]`)にした。別名のままだと `rest[0]` が元の `l[0]` を読み、rest-take が**サイレントな見逃し**になった(`[k]` を付けた直後の測定で出たので、直した)。
- 要素の位置を動かす呼び出し(`List.insert`、`removeAt`、`sort`)は、モデルに `reorders: true`(新しい行の項目。Go の `pure` の行にある `mixElems` と同じ働き。`internal/taint/elemidx.go`)を付けて、`[k]` の taint を `[]` にも置く。付けないと `l.insert(0, x)` のあとの `l[1]` が、元の `l[0]` の taint を落とす(`testdata/dart/cases/elemidx` の `insertF`・`removeAtF`・`sortF`)。`removeWhere` などの `pure` の行は、もとから `mixElems` を呼ぶ。
- 数(rivus-bench `df1134f7`、`-numeric-taint` 付き): Dart の `match_caveat` 68 → 60、`match` 518 → 526(C の 4 行 × int と string = 8 行: listpattern listpat-second、listliteral の list-first・list-second、assignedvariablepattern assignvar-swap)。`silent_miss` と `false_positive` は 0 のまま。既定のフラグ(string の行だけ)は `match_caveat` 34 → 30、`match` 235 → 239。呼び出しの数は変わらない。
- 残る Dart の要素の注は、C 以外の 30 行(上の「分類」)。objectpattern objpat-getter(`implicit_reported`)は、`List.last` の注が付かなくなったが、行の種類は変わらない。

## G18 D: map のキーと値(memos の zip のエントリ名の誤検出。保留)

memos(`usememos/memos` a05e7cc30)の `path_traversal` の 63 件(と、前からある同じ形の 14 件)は、`core/memoexport/reader.go` の
`archive.entries[file.Name] = file` から、値の `*zip.File` の中身(JSON の `entry.Filename`)を通って添付の保存・削除に届く。
はじめは「map のキーの taint が値に移っている」と見たが、そうではなかった。

- **map のキーと値は、もう分かれて追われている。** `index_store`(`keyed`)はキーを `[k]`、値を `[]` のセルに書く(`internal/taint/transfer.go`)。`range` のキーは `[k]` を、
  `m[k]` と `range` の値は `[]` を読む。キーに書いた taint は値を読む側に届かない。`testdata/go/cases/mapkv` で固定した(`IndexValue`・`IndexRangeValue` は検出しない、
  `IndexRangeKey`・`KeyAsPath` は検出する)。
- **誤検出の原因は、深さの上限で切られる field source のセル。** `file.Name` を読むと、`fieldSources` がラベルを「`zr.File` の要素が指す `*zip.File` の `Name`」のセル
  `/File/*/[]/*/Name`(5 段)に書く。これが K=3 で `/File/*/[]` に切られ、ラベルが `*zip.File` まるごと(map に入れる値そのもの)を表すことになる。その値から
  `(*zip.File).Open` で読んだ中身も汚れる(経路に `access_path_truncated`)。キーを定数にして、`file.Name` を `strings.HasSuffix` で読むだけにしても同じ検出が出る。
  一時的に K=8 にしたビルドでは消え、`range` のキーの検出だけが残った(調べただけ。上限は変えていない)。`mapkv` の `ArchiveValue` は、この検出を残ったまま期待として固定している。
- **採らなかった案(A)と、それで失うもの**: field source が書くセルが上限で切られるときは、そのセルに書かず、読んだ結果にだけラベルを付ける。これで memos の形は消えるが、
  深い所でフィールドを読んだ入れ物を丸ごと sink(や、未モデルの関数)に渡す流れを、注もなく黙って失う(切られない深さなら見えている流れが、深さだけで見えなくなる)。
  「多めに出し、少なくはしない」に反するので、保留にした(ユーザー、2026-12-08)。直すなら、範囲の要素のポインタの指す先に根を持たせるなど、切らずに済む作りを別の作業で考える。
- Dart の `Map` も同じ作り: Dart の抽出器は `m[k] = v` を `keyed` の `index_store` で出し(`extractor/dart`)、上の `transfer.go` の同じ所を通るので、キーは `[k]`、値は `[]` に入る。
- 解析は変えていない。数は動かない。
