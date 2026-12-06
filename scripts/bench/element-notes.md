# match_caveat に残る container_element_imprecision の一覧

#801 で benchcmp が finding 自身の `uncertainties`(経路の注を含む)を数えるようになり、Go 58 行・Dart 12 行が `match` から `match_caveat` に移った。
ここは、その行に付いた注が正しいか(本当に要素を区別していないか)を、原因ごとに書いた文書。注を付けるのは
`internal/taint/state_notes.go` の `withContainerNote`(`copyLoc` / `put` の 1 手ごと)と、`internal/taint/provenance.go` の
`stop(KindContainerImprecision, ...)`(数値の来歴をたどるときだけ)。そのほかに `seqnotes.go`(00058 の D・E・F)がある。

行の名前は `フィクスチャ / id`(rivus-bench の `0b5b654`)。数字は `make bench-flow` の値。

## 原因と直し

| # | 原因 | 注が付く位置 | 注は正しいか | 行 |
|---|---|---|---|---|
| A | 定数のインデックス(`s[0]`、`[]int{x, 20}` の位置、`t := s` の後の `t[0]`、可変長引数 `a[0]`)で、同じ要素のセルを書いて読むだけの経路 | `withContainerNote`(`hasElementSegment` が `[0]` も要素と数えていた) | 誤り: `[k]` のセルは要素ごとに別。**この PR で外した** | 23 行(下の「外した行」) |
| B | 定数キーの map(`m["a"]`、`map[string]int{"a": x}`) | `withContainerNote`(map の要素は `[]` 1 つ) | 正しい: map は定数キーごとのセルを持たない。キーごとのセルを足すのは別の作業 | compositelit--map(map-first, map-second, map-shared)、keyvalueexpr--map map-value、indexexpr--map map-elem、incdecstmt--map step-elem、assignstmt--comma-ok comma-ok-value |
| C | `range` の要素・イテレータ・`yield`(要素を順に取り出す) | `withContainerNote`(`range` は「どの要素か」を持たない `[]` を読む)と `seqnotes.go` | 正しい: 動的なインデックス相当 | rangestmt--array(array-first, array-second)、rangestmt--array-pointer(pointer-first, pointer-written)、rangestmt--slice(slice-first, slice-written)、rangestmt--map(map-key, map-value) |
| D | チャネルの要素(送って受ける、`select`、`go` の引数、`<-ch`) | `withContainerNote`(チャネルは要素 1 つに畳む)+ concurrency | 正しい: 複数の送信の順を区別しない | rangestmt--chan chan-recv、selectstmt(select-default, select-recv)、sendstmt(buffered-first, handoff-recv)、unaryexpr--lt-minus(recv-first, recv-second)、gostmt(go-args-at-statement, go-call, go-capture) |
| E | 部分スライス `s[1:]`(別の添字で同じセルを見る)・要素の別名を通る書き込み | `withContainerNote`(`viewSeg` の後ろは `[]`) | 正しい: 要素 k が元の要素 k+low になるので、定数インデックスを保てない | sliceexpr--two-index two-shared |
| F | 並べ替え(`sort.*`、`slices.SortFunc`): 要素の位置が変わる | `mixElems`(`[k]` を `[]` に混ぜる) | 正しい | sort-sort sort-moved、sort-slice slice-moved、slices-sortfunc sortfunc-moved |
| G | 文字列の要素(`s[0]`、`s[0:1]`、`strings.Map`) | `withContainerNote`(文字列は 1 つの値として汚染されるので、バイトの位置を区別しない) | 正しい: 文字列の一部だけが汚染された、は表せない | indexexpr--string string-byte、sliceexpr--string string-substring、strings-map map-callback |
| H | `append`・`copy` の組み込み(`[]` に詰める) | `withContainerNote` | 正しい: `append` は常に `[]` に書く。要素の位置を数えれば絞れるが、この PR の範囲を超える | callexpr--builtin builtin-append |
| I | ループの中の `defer`(00058 の D) | `seqnotes.go` の `noteDeferInLoop` | 正しい: 後ろから実行される順を追わない | deferstmt--loop defer-lifo |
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

## Dart(12 行、変わらない)

Dart の IR には定数のインデックスのセル(`[k]`)がなく(`elemidx.go`: Go のみ)、要素は常に `[]`。12 行は次のとおりで、注はどれも正しい:

| 原因 | 行 |
|---|---|
| ジェネレータの `yield` / `yield*` / `async*`(値の順) | blockfunctionbody--async-star、blockfunctionbody--sync-star、yieldstatement--yield、yieldstatement--yield-star |
| `for` / `await for` の要素 | foreachpartswithdeclaration await-for-elem、foreachpartswithpattern foreachpat-second |
| コレクションの `if` / `...` | ifelement--if(ifel-skip, ifel-then)、spreadelement(spread-all, spread-aware) |
| パターンの位置・キー | listpattern listpat-second、mappattern mappat-key |

listpattern と mappattern は定数の位置・キーを区別できる余地があるが、Dart のフロントエンド(`extractor/dart`)でインデックスを IR に出す変更が要るので、この PR では残す。
