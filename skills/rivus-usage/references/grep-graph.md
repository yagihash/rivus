# grep で場所を見つけて、graph で source と sink まで追い込む

コードのどこかが気になる(この関数は何から呼ばれるか、この呼び出しは危険な所に行くか)とき、全部を解析する前に、grep で場所を見つけ、`graph` で呼び出しの関係を辿り、必要なら `analyze` で値が流れるかを確かめる。

1. **grep で見つける**: `rg` や `grep` で、気になる関数名や呼び出しの行を探す。ここは rivus のコマンドではない。関数名(と、あれば `file:line`)を控える。
2. **`rivus index` で 1 回読む**: コードを 1 回読んで call graph を保存する。以後の `graph` はこれを引くだけで速い。コードを直したら、もう一度 `index` する(古ければ `snapshot.fresh` が false になり、標準エラーに警告が出る)。
3. **`graph` で辿る**: grep で見つけた関数を target にして、呼び出し元と呼び先を引く。
4. **値が流れるかは `analyze` で確かめる**: `graph` の答えは `"flows": "not_checked"`、つまり呼び出しの関係で、値の流れではない。道があっても値が届くとは限らず、道がなくても(関数値、リフレクション、フレームワークからの呼び出し)届かないとは限らない。

```sh example
rivus index ./cases/stdcalls
rivus graph callers -C . lib.Sink
rivus graph callers -C . --depth 2 lib.Sink
rivus graph path -C . --from cases/stdcalls.Fmt --to lib.Sink
```

- target は、grep で見つけた名前の終わりだけでよい(`lib.Sink`)。ほかに同じ終わりの関数があれば、答えが候補を並べる。`file:line:col` や `file:line`(grep の出力の位置)も target にできる。
- `callers --depth N` で呼び出し元を上へ辿り、`callees` で呼び先を下へ辿り、`path --from <a> --to <b>` で 2 点の間の道を出す。entry(source を持つ関数)から sink まで道があるかは `path` に聞く。
- 道が見つかったら、その道の上の関数を grep の結果と照らして、読むべき所を絞る。

## analyze に移る

道が見つかった、または道を引けなかったが気になる、というときに、値が流れるかを調べる。まず `sites` で source と sink の当たりを付け、`analyze` をカテゴリで絞る。

```sh example
rivus sites -rules rules.yaml -role sink ./cases/stdcalls
rivus analyze -rules rules.yaml -categories test -detail summary ./cases/stdcalls
```

- `sites` は解析をしないので速い。grep で見つけた場所が、sink か source のルールに当たっているかを見る。
- `analyze -categories <名前>` は、見たい種類の finding だけを出す(解析は同じ)。カテゴリの名前は、`sites` の `category` の値。
- finding が出なければ、「ない」と言う前に、`uncertainties` と `summary` を読む(`references/output.md`)。

## graph と analyze の食い違いに注意する

Go の std が、渡されたものに対して自分のコードで呼ぶもの(`fmt` が呼ぶ `String()`・`Error()`、`errors.Is` が呼ぶ `Is`・`Unwrap`、`sort.Sort` が呼ぶ `Less`、`sort.Slice` に渡した関数、など)は、呼び出しに書かれていない。`graph` と `analyze` は同じ表を読んで、どちらもこの呼び先を見る。

- `graph` の辺に `"kind": "implicit"` と `candidates` が付く。この辺を通る path の `certainty` は `uncertain`(候補が多ければ `hub`)で、`certain` にはならない。上の例の `Fmt` から `lib.Sink` への path が、そうである(`fmt.Println` が `String()` を呼ぶ)。
- `rivus graph calls` では、その行に `"implicit": true` が付く。型や関数値が分からず、ほかにも呼びうるときは、その呼び出しに `"unresolved": "implicit_callee_unknown"`(`callee` なし)の行が付く。道が見つからない `path` は、これを `not_exhaustive_because.unresolved_calls` に出す。道がないと言う前に `calls` でも見る。
- `analyze` では、この呼び先の中にある sink に値が届き、finding が出る。解けなかった所は uncertainty(`implicit_callee_unknown`、`dynamic_dispatch` など。`references/output.md`)で言う。
- Dart のコアライブラリのコールバック(`forEach`、`map`、`where`、`List.sort` など)は、`graph` に閉包・tear-off・コンストラクタへの辺が出る。辺は `"kind": "implicit"`、`calls` の行は `"implicit": true` で、Go の `fmt` などと同じ印である。辺は、組み込みモデルの `calls` の行(`analyze` が読む表と同じもの)から作る。渡された関数の値が 1 つに決められないとき(引数、フィールド、複数の候補)は、辺を黙って落とさず、その呼び出しに `"unresolved": "implicit_callee_unknown"` の行が付く。
- Dart で、関数が自分に渡されたオブジェクトのフィールドやリストから読んだ関数値を呼ぶ形(`saved()`、`r.h(ev)`、`next(ev)`)は、`analyze` が、呼び元が渡した関数を持って呼ばれた関数を解析し直し、その関数の中まで値を追う。この呼び先は、呼び元が渡したときだけの呼び先なので、`context` という種類の辺(`calls` の行は `"context": true`)で出る(`rivus index -taint` で作った graph、または `analyze -graph`)。`callers` や `path` はこの辺も辿り、不確かな辺として扱う(どの呼び元でも呼ぶとは限らない)。その呼び出しには `"unresolved": "implicit_callee_unknown"`(`callee` なし)の行も付く(ほかにも呼びうる)。読み方: **`context` の辺は、呼び元が渡した関数のときの呼び先で、その呼び出しのすべての場合ではない。構造だけの index(流れの層がない graph。`graph info` の `layers` に `flow` がない)には `context` の辺がなく、その呼び出しは「追っていない」と言う**。道がないとは読まず、`rivus index -taint` で作り直す。
- Dart の `Stream.listen`: callback を渡すのは「登録」で、その場で呼ぶ呼び出しではない。`calls` の行に callback の辺は出ず、`ref` の辺(`ref_kind: arg`、`via_callee: dart:async#Stream.listen`。`callees --refs`、`path --refs`)で出る。`StreamController(sync: true)` では、`analyze` が controller を値の流れで追って同じと分かると、`add` の呼びに listener への `context` の辺を足す。流れの層のない graph(`index` だけ)では、`add` の呼びは追っていないので `"unresolved": "implicit_callee_unknown"` が付く(「呼び先なし」ではない)。同じ controller かが分からない `add` は、流れの層があっても辺を持たない。
- 呼ばれる側の戻り値は、`analyze` で呼んだ側の結果に流れる。Go では、`fmt` が呼ぶ `String()`・`Error()`・`GoString()` の戻り値が、`Sprint*`・`Errorf`・`Append*` の結果、`Fprint*` の書き出し先、`errors.Unwrap` の結果に入る(source を返す `String()` の結果が sink に届けば finding が出る)。Dart では、補間 `'x ${t}'` が呼ぶ `t.toString()` の戻り値が、補間の文字列に入る。戻り値が結果に入らないもの(`errors.Is`・`errors.As` は bool とポインタ、`sort.*`、結果のない `fmt.Print*`)は、戻り値を使わない。

```sh example
rivus analyze -rules rules.yaml -categories test -detail summary ./cases/stdcallsret
```

- 残る食い違い: `graph` は辺があるだけで値の流れは言わない(`"flows": "not_checked"`)。呼び先が決められない所は、`graph` では `implicit_callee_unknown`、`analyze` では uncertainty(`implicit_callee_unknown`、`dynamic_dispatch`)で言い、どちらも道や finding が無いことを「届かない」とは読まない。`graph` の辺があっても `analyze` の finding が出ないことはある(値が呼び先に届かない、型が決められない、など)。そのときは `analyze` の `uncertainties` を読む。
