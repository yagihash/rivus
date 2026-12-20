# index、graph、resolve: 呼び出しの関係と、見た場所の追跡

`graph` が答えるのは**呼び出しの関係**(だれがだれを呼ぶか)で、**値の流れではない**。値が届くかは `analyze` と `query`(`references/analyze.md`)。`graph` の答えは `"flows": "not_checked"` を持つ。

## index: call graph を保存する

```sh example
rivus index ./cases/hello
```

- `rivus index [flags] [packages]`: コードを 1 回読んで、call graph のファイルを、ユーザーのキャッシュに(`-C` の絶対パスごとに)書く。解析したディレクトリの中には書かない。置き場は `-graph <file>` で変える。
- `-db FILE`: `-graph` と同じ(書くファイルを指す)。DB と graph のファイルは同じもの。
- `-flow`: 解析(遅い)も走らせ、finding と uncertainty を DB に書く。`-flow` なしの DB は構造だけ(関数、呼び出し、辺、場所)で、流れの問いには答えない(`query -db`・`resolve -db` は終了コード 5)。JSON の index は `-taint` か `-o` のときだけ書く。
- 流れも引く DB を作って引く例(`-db` に書くファイルが要るので、ここでは走らせない):

```text
rivus index -flow -db g.db ./...
rivus query -db g.db -sink example.com/cases/lib.Sink
rivus graph callers -graph g.db lib.Sink
```

- `analyze -db FILE` でも同じ DB ができる(その回の finding が入る)。コードを読み直さずに何度も引くなら、この DB を使う。
- `-taint`(JSON の index)と `rivus query -index <index.json>`、`rivus models coverage -index <index.json>` は今も使えるが、DB の方を使う。

## graph: 引く

```sh example
rivus graph info -C .
rivus graph callers -C . lib.Sink
rivus graph callees -C . --depth 2 cases/hello.Direct
rivus graph path -C . --from cases/hello.Direct --to lib.Sink
```

- ファイルは `-graph <file>` か、`-C` のキャッシュから読む(解析するディレクトリの中のファイルは読まない)。読むたびに、ファイルを作った入力(ソース、フラグ、ルール、rivus と IR と層の版)を今のものと比べる。比べる先は `-C`、無ければファイルが記録した dir(`-ir` で作ったファイルは記録した IR)。違えば答えず、差の一覧を標準エラーに出して終了コード 6 で終わる。古い答えでよければ `-stale` を付ける: 答えの `snapshot` に `stale: true` と `stale_reasons` が付く(答えは古い入力のもの)。疑わしいとき(dir が読めない、など)も古いとして扱う。`info` は断らず、`-C` を付けると `snapshot.fresh` で報告する。
- `query -db FILE`・`resolve -db FILE`(`-bookmarks` と一緒に)は、`index -flow -db` か `analyze -db` で作った DB から、コードを読み直さずに答える。同じ確かめをする。断るのは終了コード 6、`-stale` を付けると、結果に `stale: true` と `stale_reasons` が付く。
- `info`: ファイルの中身、いつ、何から作ったか。
- `callers <target>`、`callees <target>`: 呼ぶ側、呼ばれる側。`--depth N`、`--limit K`。`--refs` は、関数を値として持つ・渡す関係(`ref` の辺)も足す。組み込み(`len`、`append`)の呼び出しは省かれ、数が `omitted` に出る(`--include-builtin` で入れる)。
- `path --from <target> | --from-entry --to <target>`: 最短から K 本。静的な呼び出しだけ、なければ動的、それもなければ候補が 20 を超える呼び出し(hub)、それもなければ参照を通る。参照を通る経路は `"relation": "calls+refs"`、`"certainty": "reference"` で、呼び出しではない。`searched` が、どこまで探したかを言う。
- `impls <interface method>`: interface のメソッドの呼び出しが届きうる関数。`dispatchers <implementation>`: ある実装を候補に持つ、interface や関数値の呼び出し。
- `calls`: 全部の呼び出しの辺を JSON Lines で(`rivus.calls/1`)。`--include-deps` で依存も。`"implicit": true` の行は、呼び出しに書かれていない呼び先: 本体のない関数(標準ライブラリ)が、渡されたものに対して自分のコードで呼ぶもの(`fmt.Println` が呼ぶ `String`、`sort.Slice` が呼ぶ関数)。ほかにも呼びうる(型や関数値が分からない)ときは、その呼び出しに `"unresolved": "implicit_callee_unknown"`(`callee` なし)の行が 1 つ付く。辺のない関数値の呼び出し(`kind: "value"`、`candidates: 0`)も、「追っていない」この印を付ける(`no_candidates` は「追ったが、呼び先の関数が 1 つも分からない」の意味で、関数値の呼びには付かない。同じ呼び出しに 2 行出ることもない)。その場で作って呼ぶ閉包(`go func(){…}()`、`defer func(){…}()`)は `kind: "static"`。Dart で、フィールドやリストから読んだ関数値を呼ぶ呼び出し(`r.h(ev)`)にも付く: `analyze` が呼び元の渡した関数を追った呼び先は、`"context": true` の行(辺の種類 `context`)で出る(`taint` つきの index、または `analyze -graph` のとき。`references/grep-graph.md`)。Dart の `Stream.listen` は callback を登録するだけで呼ばないので、`calls` に callback の行は出ず、`ref` の辺(`--refs`)で出る。`StreamController(sync: true)` の `add` は、`context` の行で listener を出す。流れの層がない graph では `add` に `implicit_callee_unknown` が付く。
- 絞り込み: `--avoid <symbol>`(通らない)、`--avoid-call <file:line:col>`(その 1 つの呼び出しを通らない)、`--via <symbol>`、`--only-impl <type>`。答えの `filters` に、付けたものが出る。

target の書き方: 関数(`os/exec.Command`、`(*pkg.T).Method`。前を省ける: ほかに同じ終わりがなければ。複数あれば、答えが候補を並べる)、`file:line:col`(その位置の呼び出し)、`file:line`、`site:<id>`(`rivus sites` の場所)。

動的な呼び出し(interface、関数値)と implicit の辺は `kind` と `candidates`(届きうる関数の数)を持つ。`kind: "implicit"` の辺(path の step や callers/callees に出る)を通る path の `certainty` は `certain` ではなく `uncertain`(候補が多ければ `hub`): 呼び出しが書いていない呼び先だから。path は、道が見つからないとき `not_exhaustive_because.unresolved_calls` に、追っていない呼び出しを(`not followed` つきで)挙げる。`callees` の `frontier` は止まった呼び出しごとに `reason` を持つ: `too_many_candidates`(候補が 3 個より多い)、`not_followed`(追っていない。ほかにも呼びうる)、`no_callee`(追ったが、呼び先が分からない。候補 0 の `kind: interface` もここに出る: 「呼び先が無い」と「あるが分からない」は、この `reason` では分けられない)。`callers` は、追っていない呼び出しがあれば、それ経由の呼び元は答えにないと hint で言う。

## resolve: 前に見た場所を、今のコードで探す

`rivus resolve -bookmarks <file>`(標準入力は `-`)は、前に rivus が出した site や finding(そのまま写したもの)が、今のコードのどこにあるかを探す。コードが動いた後で、前の結果を引き継ぐときに使う。bookmark は、`fingerprint` を持つので、出力のまま渡す(`analyze` の出力そのもの、`sites` の出力そのもの、またはその配列。`id` と `fingerprint` を欠くとエラー)。site の ID(`s2:`)は、関数・symbol・category・式の内容から決まり、行の位置や、ほかの site の数には依らない。関数の名前を変えると、関数が別になるので `unresolved`(`not_found`)になる。

- 出力の `schema_version` は `rivus.resolve/2`(status の意味が `/1` から変わった: 構造が同じで式が変わった呼びは `rematched` でなく `changed`、body だけの変化は `changed` でなく `unchanged`)。`findings` も `sites` も空の `analyze` の出力は、bookmark 0 件として読む。
- 各 bookmark の `status`: `unchanged`(同じ呼び。行が動いても `current` の position が新しい行を言う)、`changed`(同じ場所の呼びで、式が変わった。2 つの snippet を比べる)、`rematched`(同じ式の呼びが複数あり、別の 1 つになった)、`ambiguous`(候補が複数)、`unresolved`(理由は `not_found` か `not_analyzed`)。
- finding の bookmark は、流れが今もあるかも言う: `present`、`absent_now`、`not_evaluated`。
- `-index <file>`: 保存した index に対して答える。

`resolve` の例は、bookmark のファイルが要るので、ここでは走らせない(テストの対象外)。
