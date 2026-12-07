# std の呼び出しの表(`stdRules`)を `rivus analyze` がどう扱うか: 照合の一覧(G13)

- 測った rivus: `1ed3fe51`(main。作業ツリーは clean)。`go build ./cmd/rivus` の素のビルド(`make build` ではない。Dart の extractor は、このソースから `dart compile exe` で作ったものを `RIVUS_DART_EXTRACTOR` で渡した)。
- Go 1.27.4。
- フラグ: Go も Dart も、**既定のフラグと `-numeric-taint` の両方**で流した(`-no-builtin-sources-sinks -rules rules.yaml -detail summary` は両方に付けた。ほかは付けていない)。違いが出たのは Go の rune のコールバックの行(strings 7 項目と bytes 8 項目)と `errors.Is` の `numeric_stop` の注だけで、下の表に書く。Dart は 2 つで同じだった(文字列だけを流したので、数で止まるものが無い)。
- この文書は解析を直さない。コードも表も足さない。試したプログラムは文書に載せ、`testdata` には足さない(次のタスクで足す)。

## 結論

- `internal/frontend/goir/stdcalls.go` の `stdRules` は 54 項目(stdFmt 13、stdChain 3、stdMethods 3、stdFuncs 35)。graph(`rivus graph calls`)には、54 項目の全部に暗黙の辺(`implicit: true`)が出る。`rivus analyze` は `Callee.Implicit` を読まない(`json:"-"` で IR の外に出ず、読むのは `graphdb`・`graphq`・`irspill` だけ)。analyze は、別の仕組み(モデルの `calls` 行、`internal/taint/unmodeledcb.go` の代わりの行、`calls_capture.go` の閉包の適用、本体を読むこと)で関数値のコールバックを扱う。
- **stdFmt 13、stdChain 3、stdMethods 3 の計 19 項目は、analyze が暗黙の呼び先(`String`、`Error`、`Format`、`GoString`、`Is`、`As`、`Unwrap`、`Len`、`Less`、`Swap`)に値を届けない。**呼び先の本体にある sink は、直接呼ぶと出る finding が、`fmt.Println(x)` 経由では出ない。しかも 13 項目(`fmt` の `Print*`、`Sprint*`、`Fprint*`、`Errorf` の 10、`errors.Is`、`errors.As`、`sort.Sort`)では uncertainty も出ない(黙って切れる)。モデルが無い 6 項目(`fmt.Append*` の 3、`errors.Unwrap`、`sort.Stable`、`sort.IsSorted`)は `unmodeled_library_call` が出るが、それは暗黙の呼び出しのことではない。呼び先の戻り値が `fmt` の結果に届く向き(`String()` が source を返す)も、すべて黙って切れる。
- stdFuncs 35 項目は、34 項目で、コールバックの本体にある sink に値が届く(rune を渡す strings 7 項目と bytes 8 項目は、既定のフラグでは値が数で止まり、`-numeric-taint` で届く。これは数の決まりどおり)。届く理由は 3 通りで、モデルの行の有無で分かれる(下の表)。**`strings.TrimRightFunc` だけは、どちらのフラグでも届かない(黙って切れる)**: モデルに `flows` だけあって `calls` の行が無いので、渡された関数が呼ばれない。
- go-callbacks.yaml の `calls` にあって `stdRules` に無いのは 4 項目(`(*sync.Once).Do`、`os.Expand`、`(*regexp.Regexp).ReplaceAllStringFunc`、`(*regexp.Regexp).ReplaceAllFunc`)と、go-stdlib-more.yaml にある 1 項目(`path/filepath.Walk`)。5 項目とも graph に辺は無く、呼び出しに `unresolved: implicit_callee_unknown` の印が付く(黙ってはいない)。analyze は 5 項目とも流れる。
- Dart には `stdRules` の表が無い。G12 の暗黙の呼び出し(既定のコンストラクタ、補間の `toString`、パターンの `==` と `<`、リダイレクトのファクトリ、`call`)は、extractor が IR に普通の呼び出しとして出すので、graph と analyze は同じ呼び出しを見て、食い違わない。食い違うのは 2 つ: (1)(G13 で直した) 補間の `toString` の戻り値が文字列に流れない(Go の fmt と同じ向き)、(2)(G13 で直した) `Iterable.forEach` / `map` / `where` / `List.sort` などのコールバックは、analyze にはモデルの `calls` 行 40 行があって流れるが、graph には閉包への辺が無かった(呼び出しに `no_candidates` の印だけ)。直したあとは、モデルの行から graph の暗黙の辺を作る(第 3 節)。

## 確かめ方

プログラムは `$TMPDIR/try`(Go)と `$TMPDIR/trydart`(Dart)に置いた。リポジトリには入れていない。

```
# Go
rivus analyze -no-builtin-sources-sinks -rules rules.yaml -detail summary [-numeric-taint] .
rivus index -graph try.graph -o try.idx .   # そのあと rivus graph calls -graph try.graph
# Dart
RIVUS_DART_EXTRACTOR=<dart compile exe したもの> rivus analyze -lang dart -no-builtin-sources-sinks -rules rules.yaml -detail summary [-numeric-taint] .
```

(サンドボックスでは `dart` が `$HOME` に書こうとして失敗するので、`HOME=$TMPDIR/home` と `dart --disable-analytics` で動かした。)

source と sink は、中身の無い関数 2 つだけにした。

```go
// mark/mark.go
package mark

func Src() string      { return "" }
func SinkCmd(s string) {}
```

```yaml
# rules.yaml
ruleset: try@1
sources:
  - symbol: try/mark.Src
    labels: [user_input]
sinks:
  - symbol: try/mark.SinkCmd
    args: [0]
    category: command_injection
```

1 項目ごとに 1 つの関数 `c_<名前>` を書いて、finding の `source.func` で、どの関数の結果かを読んだ。**finding が出るか**(sink が暗黙の呼び先の本体の中にある。呼び元の finding の `sink.func` がその本体)と、**uncertainty が付くか**(`uncertainties` の、その関数の行)を読む。対照として、同じ sink を直接呼ぶ関数(`c_ctl_String` など)も置いた。対照は 3 つとも finding が出た(`(try.tA).String`、`(try.byStr).Less`、`(*try.eIs).Is`)ので、呼び先の本体は解析されていて、届かないのは呼び元から呼び先への流れだけである。

### 試したプログラム

stdFmt(A: sink が `String()` の中にあり、受け手のフィールドを読む。B: `String()` が source を返し、`fmt` の結果が sink に行く。13 項目に同じ形で書いた):

```go
type tA struct{ v string }
func (t tA) String() string { mark.SinkCmd(t.v); return "" }
type tB struct{}
func (tB) String() string { return mark.Src() }

func c_fmtA_Println()  { fmt.Println(tA{mark.Src()}) }
func c_fmtA_Sprintf()  { _ = fmt.Sprintf("%v", tA{mark.Src()}) }
func c_fmtA_Fprintf()  { var b bytes.Buffer; fmt.Fprintf(&b, "%v", tA{mark.Src()}) }
func c_fmtA_Appendf()  { _ = fmt.Appendf(nil, "%v", tA{mark.Src()}) }
func c_fmtA_Errorf()   { _ = fmt.Errorf("%v", tA{mark.Src()}) }
// Print、Printf、Sprint、Sprintln、Fprint、Fprintln、Append、Appendln も同じ形

func c_fmtB_Sprintf()  { mark.SinkCmd(fmt.Sprintf("%v", tB{})) }
func c_fmtB_Fprintf()  { var b bytes.Buffer; fmt.Fprintf(&b, "%v", tB{}); mark.SinkCmd(b.String()) }
func c_fmtB_Appendf()  { mark.SinkCmd(string(fmt.Appendf(nil, "%v", tB{}))) }
func c_fmtB_Errorf()   { mark.SinkCmd(fmt.Errorf("%v", tB{}).Error()) }
// Sprint、Sprintln、Fprint、Fprintln、Append、Appendln も同じ形。Print* は結果が無いので B は無い

// operand のメソッドが Error / Format / GoString のとき(Println と Printf("%#v"))
type tE struct{ v string }
func (t tE) Error() string { mark.SinkCmd(t.v); return "" }
type tF struct{ v string }
func (t tF) Format(f fmt.State, verb rune) { mark.SinkCmd(t.v) }
type tG struct{ v string }
func (t tG) GoString() string { mark.SinkCmd(t.v); return "" }
func c_fmtM_Error()    { fmt.Println(tE{mark.Src()}) }
func c_fmtM_Format()   { fmt.Println(tF{mark.Src()}) }
func c_fmtM_GoString() { fmt.Printf("%#v", tG{mark.Src()}) }

// 対照: operand が source そのもの(メソッドを通らない)
func c_fmtV_Sprintf()  { mark.SinkCmd(fmt.Sprintf("%v", mark.Src())) }
func c_fmtV_Appendf()  { mark.SinkCmd(string(fmt.Appendf(nil, "%v", mark.Src()))) }
// 対照: 直接呼ぶ
func c_ctl_String() { _ = tA{mark.Src()}.String() }
```

stdChain / stdMethods:

```go
type eIs struct{ msg string }
func (e *eIs) Error() string   { return "" }
func (e *eIs) Is(t error) bool { mark.SinkCmd(e.msg); return false }
type eAs struct{ msg string }
func (e *eAs) Error() string   { return "" }
func (e *eAs) As(t any) bool   { mark.SinkCmd(e.msg); return false }
type eUnw struct{ msg string }
func (e *eUnw) Error() string  { return "" }
func (e *eUnw) Unwrap() error  { mark.SinkCmd(e.msg); return nil }
type eUnwSrc struct{}
func (*eUnwSrc) Error() string { return "" }
func (*eUnwSrc) Unwrap() error { return errors.New(mark.Src()) }

func c_errIs_Is()         { errors.Is(&eIs{mark.Src()}, io.EOF) }
func c_errIs_Unwrap()     { errors.Is(&eUnw{mark.Src()}, io.EOF) }
func c_errAs_As()         { var p *eIs; errors.As(&eAs{mark.Src()}, &p) }
func c_errAs_Unwrap()     { var p *eIs; errors.As(&eUnw{mark.Src()}, &p) }
func c_errUnwrap_Unwrap() { _ = errors.Unwrap(&eUnw{mark.Src()}) }
func c_errUnwrap_result() { mark.SinkCmd(errors.Unwrap(&eUnwSrc{}).Error()) }

type byStr struct{ items []string }
func (s byStr) Len() int           { return len(s.items) }
func (s byStr) Less(i, j int) bool { mark.SinkCmd(s.items[i]); return false }
func (s byStr) Swap(i, j int)      {}
// byStrSwap は Swap に、byStrLen は Len に sink を置いたもの
func c_sortSort_Less()     { sort.Sort(byStr{[]string{mark.Src()}}) }
func c_sortSort_Swap()     { sort.Sort(byStrSwap{[]string{mark.Src()}}) }
func c_sortSort_Len()      { sort.Sort(byStrLen{[]string{mark.Src()}}) }
func c_sortStable_Less()   { sort.Stable(byStr{[]string{mark.Src()}}) }
func c_sortIsSorted_Less() { _ = sort.IsSorted(byStr{[]string{mark.Src()}}) }
```

stdFuncs(source を入れた slice や文字列を渡し、コールバックの中に sink を置いた。1 項目 1 関数。形は 3 つ):

```go
// sort: slice を閉包が捕らえる(コールバックの引数は添字)
func c_sortSlice() { xs := []string{mark.Src()}; sort.Slice(xs, func(i, j int) bool { mark.SinkCmd(xs[i]); return false }) }
func c_sortSearch() { xs := []string{mark.Src()}; _ = sort.Search(len(xs), func(i int) bool { mark.SinkCmd(xs[i]); return false }) }
// slices、maps: 要素がコールバックの引数に来る
func c_slDeleteFunc() { _ = slices.DeleteFunc([]string{mark.Src()}, func(a string) bool { mark.SinkCmd(a); return false }) }
func c_slSortFunc()   { slices.SortFunc([]string{mark.Src()}, func(a, b string) int { mark.SinkCmd(a); return 0 }) }
func c_mapDeleteFunc() { maps.DeleteFunc(map[string]string{"k": mark.Src()}, func(k, v string) bool { mark.SinkCmd(v); return false }) }
// strings、bytes: rune は数なので、sink には string に戻して渡す
func c_stFieldsFunc() { _ = strings.FieldsFunc(mark.Src(), func(r rune) bool { mark.SinkCmd(string(r)); return false }) }
func c_stMap()        { _ = strings.Map(func(r rune) rune { mark.SinkCmd(string(r)); return r }, mark.Src()) }
func c_byTrimFunc()   { _ = bytes.TrimFunc([]byte(mark.Src()), func(r rune) bool { mark.SinkCmd(string(r)); return false }) }
```

(`slices`: BinarySearchFunc、CompactFunc、ContainsFunc、DeleteFunc、EqualFunc、IndexFunc、IsSortedFunc、MaxFunc、MinFunc、SortFunc、SortStableFunc、CompareFunc。`sort`: Slice、SliceStable、SliceIsSorted、Search、Find。`maps`: DeleteFunc、EqualFunc。`strings` と `bytes`: ContainsFunc、FieldsFunc、IndexFunc、LastIndexFunc、Map、TrimFunc、TrimLeftFunc、TrimRightFunc。どれも同じ形で、呼ぶ関数と引数の位置だけが違う。)

逆向きの 5 項目:

```go
func c_rvOnceDo()  { s := mark.Src(); var o sync.Once; o.Do(func() { mark.SinkCmd(s) }) }
func c_rvOsExpand() { _ = os.Expand(mark.Src(), func(k string) string { mark.SinkCmd(k); return "" }) }
func c_rvReplaceAllStringFunc() {
	re := regexp.MustCompile("a")
	_ = re.ReplaceAllStringFunc(mark.Src(), func(m string) string { mark.SinkCmd(m); return m })
}
func c_rvReplaceAllFunc() { /* 同じ形。[]byte */ }
func c_rvWalk() {
	_ = filepath.Walk(mark.Src(), func(p string, i os.FileInfo, err error) error { mark.SinkCmd(p); return nil })
}
```

## 1. `stdRules` の 54 項目

欄の言葉:

- **graph**: `rivus graph calls` の、その呼び出しの行に `implicit: true` の辺があるか。54 項目とも、試した型で辺があった(stdFmt は `(try.tA).String`、stdChain は `Is` / `As` / `Unwrap`、stdMethods は `Len` / `Less` / `Swap`、stdFuncs は閉包)。
- **analyze の扱い**: 上の「試したプログラム」の、暗黙の呼び先の中の sink に届くか。
  - **流れる**: finding が出る。付いた uncertainty を `[ ]` に書く。
  - **uncertainty**: finding が出ず、その関数に uncertainty が付く。
  - **黙って切れる**: finding も uncertainty も出ない。
  - **モデルが無い**: `models` に行が無い(下の根拠の欄に書く)。それで何が起きたかを続けて書く。
- 根拠の `go-stdlib.yaml:97` は `internal/model/builtin/go-stdlib.yaml` の行。

### stdFmt(13)

呼び先は operand の `String` / `Error` / `Format` / `GoString`。A は呼び先の本体の sink、B は呼び先の戻り値が `fmt` の結果に行く向き。**どのフラグでも同じ**。

| 項目 | モデル(根拠) | A: 呼び先の中の sink に | B: 呼び先の戻り値が結果に | 確かめ方 |
| --- | --- | --- | --- | --- |
| `fmt.Print` | `pure`(go-stdlib-more.yaml:19) | 黙って切れる | 結果なし | `c_fmtA_Print` |
| `fmt.Println` | `pure`(go-stdlib-more.yaml:15) | 黙って切れる | 結果なし | `c_fmtA_Println`(A の `Error` / `Format`: `c_fmtM_Error`、`c_fmtM_Format` も黙って切れる) |
| `fmt.Printf` | `pure`(go-stdlib-more.yaml:17) | 黙って切れる | 結果なし | `c_fmtA_Printf`(`%#v` の `GoString`: `c_fmtM_GoString` も黙って切れる) |
| `fmt.Sprint` | `flows: args → result`(go-stdlib.yaml:100) | 黙って切れる | 直した(流れる) | `c_fmtA_Sprint`、`c_fmtB_Sprint` |
| `fmt.Sprintln` | `flows: args → result`(go-stdlib.yaml:103) | 黙って切れる | 直した(流れる) | `c_fmtA_Sprintln`、`c_fmtB_Sprintln` |
| `fmt.Sprintf` | `flows: args → result`(go-stdlib.yaml:97) | 黙って切れる | 直した(流れる) | `c_fmtA_Sprintf`、`c_fmtB_Sprintf` |
| `fmt.Fprint` | `flows: args → arg0.content`(go-stdlib.yaml:113)。sink の行は go-net-http.yaml:101 | 黙って切れる | 直した(流れる) | `c_fmtA_Fprint`、`c_fmtB_Fprint` |
| `fmt.Fprintln` | 同(go-stdlib.yaml:116、go-net-http.yaml:106) | 黙って切れる | 直した(流れる) | `c_fmtA_Fprintln`、`c_fmtB_Fprintln` |
| `fmt.Fprintf` | 同(go-stdlib.yaml:110、go-net-http.yaml:111) | 黙って切れる | 直した(流れる) | `c_fmtA_Fprintf`、`c_fmtB_Fprintf` |
| `fmt.Append` | モデルが無い。`unmodeled_library_call`(operand が source そのものなら、引数が結果へ行く推測の finding は出る: `c_fmtV_Append`) | uncertainty(`unmodeled_library_call`。暗黙の呼び先のことではない。finding は出ない) | 同(finding は出ない) | `c_fmtA_Append`、`c_fmtB_Append` |
| `fmt.Appendln` | モデルが無い。同上 | uncertainty(同上) | 同上 | `c_fmtA_Appendln`、`c_fmtB_Appendln` |
| `fmt.Appendf` | モデルが無い。同上 | uncertainty(同上) | 同上 | `c_fmtA_Appendf`、`c_fmtB_Appendf`、`c_fmtV_Appendf` |
| `fmt.Errorf` | `flows: args → result`(go-stdlib.yaml:105) | 黙って切れる | 直した(流れる)(注) | `c_fmtA_Errorf`、`c_fmtB_Errorf` |

注: `c_fmtB_Errorf` と `c_fmtV_Errorf` には `dynamic_dispatch` が付くが、これは sink に渡す式の `.Error()`(結果の interface のメソッド)に付くもので、`fmt.Errorf` の暗黙の呼び出しではない。

operand が `String()` などを持たない普通の値のときは、モデルどおりに流れる(`c_fmtV_Sprintf`、`c_fmtV_Fprintf`、`c_fmtV_Errorf`: finding、uncertainty なし。`c_fmtV_Append`、`c_fmtV_Appendf`: finding、`unmodeled_library_call`)。

### stdChain(3)と stdMethods(3)

| 項目 | 種類 | モデル(根拠) | 呼び先 | analyze の扱い | 確かめ方 |
| --- | --- | --- | --- | --- | --- |
| `errors.Is` | stdChain | `pure`(go-pure.yaml:92) | `Is`、`Unwrap` の本体の sink | 黙って切れる(両方)。`-numeric-taint` では、呼び元に `numeric_stop`(結果が bool なので)。切れていることを言うものではない | `c_errIs_Is`、`c_errIs_Unwrap` |
| `errors.As` | stdChain | `flows: arg0 → arg1`(go-stdlib-more.yaml:297) | `As`、`Unwrap` の本体の sink | 黙って切れる(両方) | `c_errAs_As`、`c_errAs_Unwrap` |
| `errors.Unwrap` | stdChain | モデルが無い | `Unwrap` の本体の sink、`Unwrap` の戻り値(source)が結果へ | uncertainty(`unmodeled_library_call`)。本体の sink には finding が出ない。戻り値が結果へ行く向きは直した(finding が出る)。戻り値の側は、sink の式の `.Error()` の `dynamic_dispatch` も付く | `c_errUnwrap_Unwrap`、`c_errUnwrap_result` |
| `sort.Sort` | stdMethods | `pure`(go-stdlib-more.yaml:216) | `Len`、`Less`、`Swap` の本体の sink | 黙って切れる(3 つとも) | `c_sortSort_Less`、`c_sortSort_Swap`、`c_sortSort_Len` |
| `sort.Stable` | stdMethods | モデルが無い | `Less` の本体の sink | uncertainty(`unmodeled_library_call`)。finding は出ない | `c_sortStable_Less` |
| `sort.IsSorted` | stdMethods | モデルが無い | `Less` の本体の sink | uncertainty(`unmodeled_library_call`)。finding は出ない | `c_sortIsSorted_Less` |

### stdFuncs(35)

呼び先は関数値の引数(閉包)。理由が行ごとに違うので、「どこで流れるか」の欄で分ける。

「どこで流れるか」の欄:

- **行**: go-callbacks.yaml の `calls` の行(`internal/taint/callrows.go`)。
- **本体**: モデルが無く、標準ライブラリの本体を読む(`slices`、`maps` は generic で、本体がプログラムにある)。uncertainty は付かない。
- **代わり**: モデルも本体も無い関数に、渡された関数値を呼ぶ行を作る(`internal/taint/unmodeledcb.go`)。finding に `assumed_call` が付き、呼び元に `unmodeled_library_call` と `assumed_call` が付く。
- **（切れる）**: 何もしない。

`-numeric-taint` の違いは rune のコールバック(strings、bytes)だけで、`d` = 既定のフラグ、`n` = `-numeric-taint`。slice の要素(`sort`、`slices`、`maps`、`bytes`)の finding には `container_element_imprecision` が付く(コールバックとは別の理由)。

| 項目 | モデル(根拠) | どこで流れるか | 結果(d / n) | 確かめ方 |
| --- | --- | --- | --- | --- |
| `sort.Slice` | `pure` + `calls: arg1`(go-callbacks.yaml:15) | 行 | 流れる / 流れる | `c_sortSlice` |
| `sort.SliceStable` | 同(go-callbacks.yaml:18) | 行 | 流れる / 流れる | `c_sortSliceStable` |
| `sort.SliceIsSorted` | モデルが無い | 代わり | 流れる(`assumed_call`、`unmodeled_library_call`)/ 同 | `c_sortSliceIsSorted` |
| `sort.Search` | `pure` + `calls: arg1`(go-callbacks.yaml:21) | 行 | 流れる / 流れる | `c_sortSearch` |
| `sort.Find` | モデルが無い | 代わり | 流れる(`assumed_call`、`unmodeled_library_call`)/ 同 | `c_sortFind` |
| `slices.BinarySearchFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slBinarySearchFunc` |
| `slices.CompactFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slCompactFunc` |
| `slices.ContainsFunc` | `pure` + `calls: arg1, with: [arg0]`(go-callbacks.yaml:33) | 行 | 流れる / 流れる | `c_slContainsFunc` |
| `slices.DeleteFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slDeleteFunc` |
| `slices.EqualFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slEqualFunc` |
| `slices.IndexFunc` | `pure` + `calls: arg1, with: [arg0]`(go-callbacks.yaml:30) | 行 | 流れる / 流れる | `c_slIndexFunc` |
| `slices.IsSortedFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slIsSortedFunc` |
| `slices.MaxFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slMaxFunc` |
| `slices.MinFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slMinFunc` |
| `slices.SortFunc` | `pure` + `calls: arg1, with: [arg0, arg0]`(go-callbacks.yaml:24) | 行 | 流れる / 流れる | `c_slSortFunc` |
| `slices.SortStableFunc` | 同(go-callbacks.yaml:27) | 行 | 流れる / 流れる | `c_slSortStableFunc` |
| `slices.CompareFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_slCompareFunc` |
| `maps.DeleteFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_mapDeleteFunc` |
| `maps.EqualFunc` | モデルが無い | 本体 | 流れる / 流れる | `c_mapEqualFunc` |
| `strings.ContainsFunc` | モデルが無い | 代わり | 数で止まる(`assumed_call`、`unmodeled_library_call`)/ 流れる(`assumed_call`) | `c_stContainsFunc` |
| `strings.FieldsFunc` | `flows: arg0 → result0` + `calls: arg1, with: [arg0]`(go-callbacks.yaml:47) | 行 | 数で止まる / 流れる | `c_stFieldsFunc` |
| `strings.IndexFunc` | `pure` + `calls: arg1, with: [arg0]`(go-callbacks.yaml:36) | 行 | 数で止まる / 流れる | `c_stIndexFunc` |
| `strings.LastIndexFunc` | モデルが無い | 代わり | 数で止まる(`assumed_call`、`unmodeled_library_call`)/ 流れる(`assumed_call`) | `c_stLastIndexFunc` |
| `strings.Map` | `calls: arg0, with: [arg1], ret: result0`(go-callbacks.yaml:42) | 行 | 数で止まる(`numeric_stop`)/ 流れる | `c_stMap` |
| `strings.TrimFunc` | `flows: arg0 → result0` + `calls: arg1, with: [arg0]`(go-callbacks.yaml:44) | 行 | 数で止まる / 流れる | `c_stTrimFunc` |
| `strings.TrimLeftFunc` | モデルが無い | 代わり | 数で止まる(`assumed_call`、`unmodeled_library_call`)/ 流れる(`assumed_call`) | `c_stTrimLeftFunc` |
| `strings.TrimRightFunc` | `flows: arg0 → result`(go-pure.yaml:221)。`calls` の行が無い | （切れる） | **黙って切れる / 黙って切れる** | `c_stTrimRightFunc` |
| `bytes.ContainsFunc` | モデルが無い | 代わり | 数で止まる(`assumed_call`、`unmodeled_library_call`)/ 流れる(`assumed_call`、`container_element_imprecision`) | `c_byContainsFunc` |
| `bytes.FieldsFunc` | モデルが無い | 代わり | 同 | `c_byFieldsFunc` |
| `bytes.IndexFunc` | モデルが無い | 代わり | 同(d は `numeric_stop` の注も) | `c_byIndexFunc` |
| `bytes.LastIndexFunc` | モデルが無い | 代わり | 同 | `c_byLastIndexFunc` |
| `bytes.Map` | モデルが無い | 代わり | 同(d は `numeric_stop` の注も) | `c_byMap` |
| `bytes.TrimFunc` | モデルが無い | 代わり | 同 | `c_byTrimFunc` |
| `bytes.TrimLeftFunc` | モデルが無い | 代わり | 同 | `c_byTrimLeftFunc` |
| `bytes.TrimRightFunc` | モデルが無い | 代わり | 同 | `c_byTrimRightFunc` |

分かったこと:

- rune を渡すコールバック(strings 7、bytes 8。`strings.TrimRightFunc` は下に書くとおり別)は、既定のフラグでは値が数で止まって finding が出ない(`-numeric-taint` で出る)。止まったことを言う注が付くのは `strings.Map`、`bytes.IndexFunc`、`bytes.Map`(`numeric_stop`)だけで、`strings.FieldsFunc` などの行は、既定のフラグでは何も付かない。数で止めるのは決まりどおりだが、止まったかどうかの注が行によって違う。
- stdFuncs の 35 のうち、`calls` の行があるのは 11(go-callbacks.yaml)。ほかの 24 のうち、`slices` 8 と `maps` 2 は本体を読んで流れ、`sort` 2、`strings` 3(`ContainsFunc`、`LastIndexFunc`、`TrimLeftFunc`)、`bytes` 8 は「代わり」の行で流れる(どれも `assumed_call` と `unmodeled_library_call` が付く)。`strings.TrimRightFunc` だけが、行を持たないモデル(`flows` だけ)があるために、「代わり」の行が作られず、本体も読まれず、切れる。
- 行の `with` が空の `sort.Slice` などは、コールバックの引数が添字なので、届くのは閉包が捕らえた値だけで、実際の流れと合う。

## 2. 逆向き: モデルの `calls` にあって `stdRules` に無い 5 項目

go-callbacks.yaml の `calls` を持つ行は 15 行。`stdRules` にもあるのは 11 行(`sort.Slice`、`sort.SliceStable`、`sort.Search`、`slices.SortFunc`、`slices.SortStableFunc`、`slices.IndexFunc`、`slices.ContainsFunc`、`strings.IndexFunc`、`strings.Map`、`strings.TrimFunc`、`strings.FieldsFunc`)。無いのは下の 4 行。go-stdlib-more.yaml に、`calls` を持つ行がもう 1 つある(`path/filepath.Walk`)。ほかの `go-*.yaml` に `calls` の行は無い(`grep` で確かめた)。

| 項目 | モデル(根拠) | graph | analyze | 確かめ方 |
| --- | --- | --- | --- | --- |
| `(*sync.Once).Do` | `pure` + `calls: arg0, params: 0`(go-callbacks.yaml:12) | 辺なし。呼び出しに `unresolved: implicit_callee_unknown` | 流れる(閉包が捕らえた値。uncertainty なし) | `c_rvOnceDo` |
| `os.Expand` | `flows: arg0 → result0` + `calls: arg1, with: [arg0], ret: result0`(go-callbacks.yaml:39) | 同 | 流れる(uncertainty なし) | `c_rvOsExpand` |
| `(*regexp.Regexp).ReplaceAllStringFunc` | `flows` + `calls`(go-callbacks.yaml:51) | 同 | 流れる(uncertainty なし) | `c_rvReplaceAllStringFunc` |
| `(*regexp.Regexp).ReplaceAllFunc` | `flows` + `calls`(go-callbacks.yaml:54) | 同 | 流れる(`container_element_imprecision`) | `c_rvReplaceAllFunc` |
| `path/filepath.Walk` | `pure` + `calls: arg1, with: [arg0, arg0, arg0]`(go-stdlib-more.yaml:606) | 同 | 流れる(uncertainty なし) | `c_rvWalk` |

`stdRules` に無い、`calls` の行を持たない std の関数(`filepath.WalkDir`、`strings.NewReplacer`、`http.HandleFunc` など)は、この文書では調べていない。graph に辺の無い、analyze の「代わり」の行が作られる関数は、これらも含めて、`stdRules` を広げるときに洗い出す仕事になる。

## 3. Dart の暗黙の呼び出し(G12 の #896、#900)

`stdRules` のような表は無い。Dart の暗黙の呼び出しは、extractor が **IR に普通の呼び出しとして出す**(`extractor/dart/lib/exprs.dart` の `_implicitToString`、`program.dart` の `implicitSuperCtors` など)。graph と analyze は同じ IR を読むので、辺があれば analyze もその呼び出しを解析する。食い違いは、「呼び出しは IR にあるが、解析の側がその呼び出しの結果や呼び先の扱いを持たない」ところに出る。

試したプログラム(`trydart/lib/main.dart`。source と sink は `lib/mark.dart` の `src()` と `sink(String)`)の 1 関数ずつ。graph の行は `rivus index -lang dart -graph` のあとの `rivus graph calls`。

| 暗黙の呼び出し | 試した関数 | graph | analyze | 食い違い |
| --- | --- | --- | --- | --- |
| 補間の `toString`(A: `toString` の本体の sink) | `c_interpA`: `'x ${TA(src())}'`、`TA.toString` が `sink(v)` | 辺(`TA.toString`、interface、候補 1) | 流れる(finding) | なし |
| 補間の `toString`(B: `toString` が source を返し、補間の文字列が sink へ) | `c_interpB`: `sink('x ${TB()}')`、`TB.toString` は `src()` を返す | 辺(`TB.toString`) | 直した(流れる。finding が出る) | なし(直した)。呼び先の戻り値は補間の文字列に入る(`testdata/dart/cases/interpb`) |
| パターンの `==`(定数パターン)と `<`(関係パターン) | `c_patConst`、`c_patRel` | 辺(`N.==`、`N.<`) | 流れる(finding) | なし |
| 既定のコンストラクタ → 親のコンストラクタ、親のフィールドの初期化 | `c_superInit`: `class SubInit extends WithInit {}` | 辺(`SubInit.new`) | 流れる(finding) | なし |
| リダイレクトのファクトリ | `c_redirect`: `factory D(String v) = D._;` | 辺(`D._`) | 流れる(finding) | なし |
| `call` | `c_callRes`、`c_callSink`: 型が分かる `c(src())` | 辺(`Callable.call`) | 流れる(finding) | なし |
| `call`(型が分からない) | `c_callDyn(Function f)`: `f(src())` | `unresolved: no_candidates` | uncertainty(`unresolved_callee`)。finding なし | なし(どちらも「分からない」と言う) |
| `sync*` の `for-in` | `c_syncStar`: `for (final x in genSync()) sink(x)` | `Iterable.iterator` に `no_candidates`(辺なし)、`iter.next` / `iter.start` は builtin | 流れる(finding) | graph に辺は無い(印だけ)。値は `internal/taint/seqdart.go` が流す |
| `sync*` の `yield*` | `c_yieldStar` | 同 | 流れる(`container_element_imprecision`) | 同上 |
| `sync*` の `.iterator.current` | `c_syncStarIter` | `Iterable.iterator`、`Iterator.current` に `no_candidates` | 流れる(`dynamic_dispatch`) | 同上 |
| `async*` の `await for` | `c_asyncStar` | `iter.start` / `iter.next` の builtin だけ(印も無い) | 流れる(finding) | graph に辺も印も無い。値は流れる |
| 遅延初期化(トップレベル変数、`static`、`late`) | `c_lazyTop`、`c_lazyStatic`、`c_lazyLate` | 読みの位置に `lazyTop$init` の `no_candidates`(辺なし) | 流れる(`global_var`、`dynamic_dispatch`。`late` は finding のみ) | graph に辺は無い(印だけ)。値は流れる |
| コアライブラリのコールバック | `c_forEach`、`c_mapList`、`c_where`、`c_sortCb`、`c_tearoff`(`forEach(sink)`)、`c_ctorRef`(`map(Ctor.new)`) | **直した(G13)**: 閉包・tear-off・コンストラクタへの暗黙の辺(`implicit: true`)が出る。関数値が決まらない(引数など)ときは `implicit_callee_unknown`。`testdata/dart/cases/stdcallbacks` で固定(`TestDartGraphCallsCoreCallbacks`) | 流れる(`container_element_imprecision`)。`dart-core.yaml` などの `calls` の行による(変わらない) | なし。表は built-in のモデルの `calls` の行の 1 か所で、graph(`internal/graphdb/dartcalls.go`)と analyze が同じ行を読む |

Dart で `calls` の行を持つモデルは 40 行(dart-core.yaml 24、dart-async.yaml 8、dart-collection.yaml 5、dart-dio.yaml 2、dart-packages.yaml 1)。Go の逆向きの 5 項目と同じ形の食い違いだった(graph の側に表が無かった)。(2)は G13 で直した: graph の暗黙の辺を、この 40 行から作る(`internal/graphdb/dartcalls.go`)。

Dart で直すとすれば、候補は (1) 補間の `toString` の戻り値を文字列に流す(extractor と解析の仕事)、(2) コアライブラリのコールバックの辺を graph に出す(`calls` の行から作る。Go の stdFuncs と同じ)の 2 つ。(2)は直した(G13)。(1)も直した(00168)。

## 4. 「1 か所に置く表の形」の提案

### 分かっていること

1. analyze(`internal/taint`)は `go/types` を持たない。持つのは IR の値と、その型の文字列だけ。stdFmt の `%v` と `%#v` の動詞の読み方、型のメソッド集合、署名の確かめ(`stdcalls.go` の `fmtCall`、`method`、`askedSignature`、`dynTypes`)は `go/types` の仕事で、IR を作る `goir` でしかできない。その結果が `Callee.Implicit` / `ImplicitUnknown` で、これは IR の JSON に出ない(`json:"-"`。メモリの中だけ)。analyze はこれを読んでいない。
2. stdFuncs 35 の表(`callsFuncs(i)`)は、「どの引数の関数値を呼ぶか」だけを持つ。これはモデルの `calls` の `fn: argN` と同じ情報で、モデルは `with`、`ret`、`params` も持つ(analyze が要るのはそちら)。
3. stdFmt・stdChain・stdMethods の 19 項目は、動詞・型・`Unwrap` の連鎖で呼び先が決まる。yaml の行(symbol と固定の引数の位置)では書けない。

### 提案

**表は 1 か所にせず、種類で分けて、置き場が 2 つになるようにする。ただし「同じことを 2 か所に書く」ことは無くす。**

1. **stdFuncs 35 と、逆向きの 5 項目: モデルの yaml の `calls` の行を唯一の表にする。**
   - go-callbacks.yaml に、行が無い 24 項目(`sort` 2、`slices` 8、`maps` 2、`strings` 4(`TrimRightFunc` を含む)、`bytes` 8)の `calls` の行を足す。`params` と `with` を付ける(`TestCallbackParamsKnown` が署名と合わせる。`TestZooCallbacksGo` が、実際に呼んで `with` と `ret` が正しいかを見る)。`strings.TrimRightFunc` は go-pure.yaml の行に `calls` を足して切れを直す。
   - `goir` の `callsFuncs` の表を無くし、`Callee.Implicit` の stdFuncs の分を、built-in のモデルの `calls` の行(symbol → `fn` の位置)から作る。`goir` は built-in のモデルを読むだけにする(ユーザーの rule ファイルは IR を作るときには読まない)。こうすると、逆向きの 5 項目の graph の辺が、表を足さずに出る。以後、yaml に足した行は graph にも出る。
   - 注意: モデルの行を足すと、本体を読んでいる関数(`slices`、`maps` の 10 項目)は、本体でなく行が使われる。finding の数や uncertainty が変わりうるので、足すときに `gmake bench-flow` の両方のフラグで見る。
2. **stdFmt・stdChain・stdMethods の 19 項目: 表は `goir/stdcalls.go` に置いたままにして、analyze は表でなく、`goir` の答え(`Callee.Implicit`)を読む。**
   - `Callee.Implicit` を、「呼び先の FuncID」だけでなく、「その呼び先を呼ぶときの受け手になる operand(`fmt` なら variadic の何番目の値)」も持つ形にする。メモリの中だけの値なので、IR のスキーマ(`rivus.ir/2`。当時の版で、下の「形(版)が変わるか」の注を見る)は変わらない。変わるのは `irspill` の符号化(`codec.go` の `Implicit` の読み書き)だけ。
   - analyze は、`Implicit` の各項目を、その呼び出しの位置の普通の呼び出しとして適用する(受け手 = operand、引数なし)。まず戻り値は使わない(Dart の補間の `toString` と同じ。値の流れの数が動かないようにする)。`fmt` の結果へ戻り値が流れる向き(B)は、別に決める。
   - `ImplicitUnknown`(operand の型が分からない、interface)は、呼び出しに uncertainty を出す(新しい種類は作らず、既存の `dynamic_dispatch` か `unresolved_callee`)。いまの黙って切れる 13 項目が、uncertainty か流れる(finding)になる。
3. **新しい共有パッケージは作らない。**共有するのは「記述」でなく「型の解決」で、それは `go/types` を持つ `goir` にしか置けない。データだけを共有パッケージに出しても、解決は `goir` に残るので、間接が 1 つ増えるだけ。
4. **全部を yaml に寄せない。**動詞・メソッド集合・署名・`ImplicitUnknown` は、データでなくコードである。yaml に `kind: fmt` などを書いても、解釈のコードは `goir` に残る。

### 形(版)が変わるか

- IR(`rivus.ir/2`): 変わらない(`Implicit` は `json:"-"` のまま)。Dart と Rust の extractor も触らない。(版はこの文書を書いた時点のもの。IR はそのあと #965 で `rivus.ir/3` に上がった。今の版は `internal/ir/ir.go` の `SchemaVersion` を見る。)
- 出力(`rivus.result/8`): 形は変わらない。finding と uncertainty が増える(これまで黙っていたところ)。新しい種類の uncertainty も作らない。`docs/adr/001.md` では、後方互換を壊す変更ではないので `minor` のラベルは付けない。`skills/rivus-usage/` も直さない。
- モデル: go-callbacks.yaml は `ruleset: rivus/go/callbacks@1` に行を足す。`@1` の数を上げるかは、モデルの版の決まり(`internal/model` のテスト `TestBuiltin...`)を、次のタスクで見て決める(この文書では確かめていない)。
- `irspill` の符号化: `Implicit` を変えるので、キャッシュの版が上がる(`codec.go` の版の定数。次のタスクで確かめる)。

### 次のタスクの順(この提案に従うなら)

1. go-callbacks.yaml に行を足す(24 項目)。`TrimRightFunc` を直す。`TestZooCallbacksGo` の対象に入れる。`gmake bench-flow` の両方のフラグで、数が動かないか、動くなら理由を書く。
2. `goir` が stdFuncs の辺を built-in のモデルから作るようにして、`callsFuncs` の表を無くす(逆向きの 5 項目の辺が出る)。
3. `Callee.Implicit` に受け手の operand を持たせ、analyze が適用する(stdFmt、stdChain、stdMethods の 19 項目、A の向き)。`testdata` に、この文書のプログラムを足して固定する。
4. 戻り値の向き(B)を決める(別の PR)。
5. Dart の 2 つの食い違い(3 節)を、ユーザーの決めに従って直す。

### 次のタスクの順: 済んだものと残るもの(G13 の照合のあと)

照合の記録は `scripts/benchcmp/README.md` の「G13 のあとの main の数字」。main 104d487f の CI は success で、値の流れ・呼び出しの数字は基準より悪くなっていない。

済んだもの:

1. go-callbacks.yaml に行を足し、`TrimRightFunc` を直す(#912)。
2. `goir` が stdFuncs の辺を built-in のモデルの `calls` の行から作り、`callsFuncs` の表を無くす。逆向きの 5 項目の graph の辺が出る(#912)。
3. `Callee.Implicit` に受け手の operand(`ImplicitOperand`)を持たせ、analyze が stdFmt・stdChain・stdMethods の 19 項目を適用する。`testdata/go/cases/stdcalls` の 4 つが `TestCaseStdCalls` で固定している(#913)。

残るもの: 無い。手順 4(Go の B の向き)は 00168(#919)、手順 5 の Dart の 2 つ((1) 補間の `toString`、(2) コアライブラリのコールバックの辺)は 00168 と 00169(#918)で直した。照合は `scripts/benchcmp/README.md` の「B と D のあとの main の数字」。

## B の向きを直した(G13)

- Go: `internal/taint/implicitcalls.go` が、暗黙の呼び先の戻り値を、`fmt.Sprint*`・`Errorf`・`Append*` の結果、`fmt.Fprint*` の書き出し先(`arg0.content`)、`errors.Unwrap` の結果へ流す。`Print*` は結果が無い。stdChain の `errors.Is`(bool)・`errors.As`(ポインタに書く)と stdMethods(`sort.*`)は戻り値が結果に入らないので対象外。`testdata/go/cases/stdcallsret`。
- Dart: extractor が補間の `toString` の戻り値を補間の文字列の部品に足す(値そのものも残す)。IR の版は上げない。`testdata/dart/cases/interpb`。
