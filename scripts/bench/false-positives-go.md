# Go の構造的な誤検出(`false_positive`)1 行: 原因

- 測った rivus: 7dbd460c(作業ツリーは clean)
- rivus-bench: v0.2.0(`5c4aa164`、`scripts/bench/rivus-bench.version`)
- 数: `BENCH_LANGS=go bash scripts/bench/flow.sh` の `rows.tsv` で、Go の `class = false_positive` は **1 行**(`commclause--nil-channel` の `ctrl_1`)。`scripts/bench/baseline.json` と同じ(Go: match 173、match_caveat 55、silent_miss 0、false_positive 1)。ほかに `uncertain_false_positive` が 6 行ある(下の「uncertainty つきの誤検出」)。

これは解析の精度の話である。解析のコード(`internal/`、`cmd/`)はこの文書では変えない。直し方は案として書く。

## 確かめ方

- `flow.sh` が通す `-numeric-taint` つきで測った(benchcmp は常に `-numeric-taint` を渡す)。
- 経路は、`rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint -detail snippet`(ルールは `scripts/benchcmp/rules.go.yaml.tmpl` と同じ `source()` と `sink()`)を `fixtures/go/commclause--nil-channel` にかけ、`ctrl_1` の finding の `paths[].steps[]` を読んだ。
- 既定のフラグ(`-numeric-taint` なし)では、フィクスチャの値が `int` なので、この行は検出されない(`numeric_stop` が 48 行目に出て、finding が 0 件)。同じ原因が既定のフラグで出るかは、`int` を `string` に置き換えた同じ形のコードで確かめた(下)。

## commclause--nil-channel / ctrl_1

フィクスチャ: `fixtures/go/commclause--nil-channel/fixture.go` の `ctrl_1`(source は 48:11、sink は 52:2。`rows.tsv` の位置)。

```go
func ctrl_1() {
	var none chan int          // 41: 一度も代入されない nil のチャネル
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:          // 47: nil のチャネルの受けは、決して準備ができない
		r = v + source()       // 48
	case v := <-ch:
		r = v
	}
	sink(r)                    // 52
}
```

正解は「流れない」。`none` は nil のチャネルで、その `case` は選ばれない。`source()` が動くのは選ばれない側の本体だけなので、`sink(r)` に届くのは `ch` から受けた 10 である。

- 経路(`-numeric-taint`): 48:17 `source()`(source)→ 48:9 `r = v + source()`(operation)→ 52:6 `sink(r)`(sink)。finding に uncertainty は付かない(だから `false_positive` で、`uncertain_false_positive` ではない)。
- **原因のステップ: 48:17**(選ばれない `case` の本体の `source()`)。rivus は `select` を「その通信が順に並んだもの。どれが起こるかは値ではない」として扱い(`internal/frontend/goir/goir.go` の `ssa.Select`)、`case` の本体はどれも実行されうるとする。`none` が nil で、その `case` が決して選ばれないことは見ていない。
- 対の行 `flow_nil_other`(正解は流れる)は、`ch` から受けた値が `sink` に届くので `match_caveat` になる(`concurrency` と `container_element_imprecision`、29:5 と 31:2)。`ctrl_1` の側には、その注も付かない: `source()` は `ch` を通らず、`r = v + source()` の中で値に直接入る。
- 既定のフラグ(`-numeric-taint` なし)で同じ原因が出るか: **出る**。`int` を `string` に置き換えた同じ形のコード(`var none chan string`、`r = v + source()`)を、既定のフラグで解析すると、48:17 に相当する行の `source()` から、`r = v + source()`、`sink(r)` までの同じ 3 ステップの経路が出て、uncertainty は付かない(`-numeric-taint` つきでも同じ)。つまり、この行が既定のフラグで検出されないのは、`int` が数値で止まるためで、原因が無いからではない。
- 直し方の案(今回は直さない): (1) `var none chan T` が一度も代入されず、ほかに書く命令がない(アドレスが外に出ない)ことを、`select` の `case` の受け・送りで見て、その `case` を選ばれないものとして扱う(nil のチャネルの定数伝播)。(2) 直さずに、nil かもしれないチャネルの `case` に uncertainty を出す(流れは止めない)。`select` の処理は `internal/frontend/goir/goir.go`(`ssa.Select`)と、チャネルのセルを扱う `internal/taint` の `channelNote`。

## uncertainty つきの誤検出(`uncertain_false_positive`)6 行

この文書の対象(`false_positive`)ではないが、同じ「流れない対照を検出する」行で、原因が違うので、数と名前を書いておく。6 行とも、finding 自身の注がある(`container_element_imprecision`、`concurrency` との組):

| 行(`ctrl_1`) | 付いた注 | 原因 |
| --- | --- | --- |
| deferstmt--loop | `container_element_imprecision` | 旧 E: ループの中の `defer` の実行順(後入れ先出し) |
| rangestmt--array-pointer | `container_element_imprecision` | 旧 D: ループが回している要素への書き込みが、前の値を消さない |
| rangestmt--slice | `container_element_imprecision` | 旧 D: 同上 |
| sendstmt--buffered | `concurrency`、`container_element_imprecision` | 旧 F: 同じチャネルへの 2 回の送りと、受ける順 |
| exprstmt--builtin | `container_element_imprecision` | v0.2.0 で入った行(`m := map[int]int{0: source(), 1: 20}; delete(m, 0); r := m[0] + m[1]`)。map の要素がキーごとに分かれず(`element-notes.md` の原因表の B)、`delete` がその要素を消さない |
| exprstmt--receive | `concurrency`、`container_element_imprecision` | v0.2.0 で入った行(`ch <- a; ch <- b; <-ch; r := <-ch`)。先に送った `a` を捨てる 1 回目の受けと、`b` を取る 2 回目の受けを区別しない(同じ原因表の D: チャネルの順) |

旧 D・E・F の 4 行は、0b5b654 のときの `false_positive` 12 行のうちの 4 行で、下の履歴のとおり、解析では直さず、経路の注で扱うと決めたもの。exprstmt--builtin と exprstmt--receive の 2 行は、フィクスチャの形と付いた注から原因を書いた。経路は読み直していない(経路の注が付いているので、`false_positive` ではない)。

## 履歴: 0b5b654 の 12 行は、どう直ったか

rivus-bench 0b5b654 のときの Go の `false_positive` は 12 行だった(rivus 16309d10)。それぞれ、rivus が報告する経路を見て、誤検出の原因のステップを確かめ、原因ごとに A〜F の 6 つに分けた。12 行のうち 8 行は解析で直り(`control_ok`)、4 行は流れを止めずに経路の注で扱う(`uncertain_false_positive`)。v0.2.0 の 1 行(`commclause--nil-channel`)は、その後に入った行で、この 12 行には無い。

| まとまり | 原因 | 行 | 行き先(どう直ったか) |
| --- | --- | --- | --- |
| A 上書きで消えない | メモリのセル(アドレスを取った変数、閉包が捕まえた変数)への書き込みが、前の値を消さない | unaryexpr--amp、funclit--closure | 解析で直した。強い更新: アドレスが関数の外に出ないセルで、store が読みを支配し、間に別の書き込みがなく、パスが正確なとき、前の書き込みを読みに見せない(`internal/taint/strong.go`)。閉包は、捕まえた変数を読むだけで、ここでの呼び出しだけなら、呼び出しを読みとみなす(`cellclosure.go`)。`control_ok` |
| B コピーのあとの書き込みが見える | セルを読む・コピーする命令が、プログラムの順で後ろにある書き込みも見る | compositelit--array、selectorexpr--method-value、rangestmt--array | 解析で直した。セルへの書き込みを命令といっしょに記録し、その load より前に実行されえない書き込みを見ない(`internal/taint/cellorder.go`)。`control_ok` |
| C 定数のインデックスを区別しない | 配列・スライスの要素が `[]` ひとつにまとまる | keyvalueexpr--index、sliceexpr--array、sliceexpr--two-index | 解析で直した。定数のインデックスのセル `[k]` を足した(`internal/frontend/goir/elem.go` が `ir.Instr.Index` を付け、`internal/taint/elemidx.go` が `[k]` にする)。`control_ok` |
| D 要素の上書きで消えない | C に加えて、ループの中での要素の上書きが前の値を消さない | rangestmt--slice、rangestmt--array-pointer | 経路の注(`container_element_imprecision`)。解析では直さない。`uncertain_false_positive` |
| E defer の順 | 後入れ先出しの実行順と、ループ変数のインデックス | deferstmt--loop | 同上 |
| F チャネルの順 | 送った順に受け取ることを見ない | sendstmt--buffered | 経路の注(`concurrency`)。同上 |

要点:

- 数の推移(`baseline.json`): Go の `false_positive` は 12 → 9(C)→ 6(B)→ 5(A の 1 行目 unaryexpr--amp)→ 4(A の 2 行目 funclit--closure)。D・E・F の 4 行は、全体の `uncertainties` に注を出す案(#810、#814)を一度入れ、やめた(ユーザーの決定、2026-12-06): c26cdb5e のあと、benchcmp は finding 自身の `uncertainties` を数えるので、全体に足してもベンチの分類は変わらず、実際のコードでは全体の数が膨らむだけだったため。operator が測った前後(#810、`rivus analyze -detail summary ./...`)は 6286 → 6287 で、増えた 1 件はどの finding にも関わらなかった。D〜F の 4 行は、解析では直していない。
- その後、benchcmp が finding 自身の注を数えるようになり(c26cdb5e、#801)、D〜F の 4 行は `false_positive` から `uncertain_false_positive` に移って、`baseline.json` の Go の `false_positive` は 0 になった。rivus-bench v0.2.0 の `commclause--nil-channel` が入って、1 になった(32a64065)。
- A〜C は、既定のフラグ(`-numeric-taint` なし)でも効く(`testdata/go/cases/` の `overwrite`、`cellorder`、`constidx` が `string` で、`internal/taint/` のテストが既定のオプションで確かめる)。
- 土台の事実: 関数の中のセルへの書き込みは、セルの要素の集合に足すだけで消さず、読みは、命令の順を見ずにセルのすべての書き込みを見る。SSA のレジスタ(アドレスを取らない局所変数)は順を見るが、セルは見ない。A・B・D はこの同じ根から出た。
- 0b5b654 の 12 行ごとの経路と原因のステップ(行:列)、触るファイルの記録は、この文書の以前の版(git の履歴の `scripts/bench/false-positives-go.md`)にある。

## ほかの文書との関係

- `uncertain_false_positive` の D〜F の 4 行の注の分け方は、`element-notes.md`(Go の原因表の C・D・E・I と、「順の注」の U の形)にある。
- `uncertain_miss`(Go 7 行)は `uncertain-miss.md`。
