# ルール: 独自の source と sink

rivus は、標準ライブラリと一部のライブラリのルールを組み込みで持つ。プロジェクト独自の入口(リクエストを包む関数)、独自の sink、使っているフレームワークのモデルは、プロジェクトが書く。

## 差し込み方

- `<解析するディレクトリ>/.rivus/rules/*.yaml`: フラグなしで読まれる(名前順。読んだ名前は標準エラーに出る。シンボリックリンクと通常でないファイルは断られる)。
- `-rules file.yaml`: 足す(繰り返せる)。
- `-rules builtin:名前`: rivus が同梱する pack(1 つのライブラリのモデル)を、プログラムが使っていなくても入れる(`builtin:go/gin` のように言語をつけると 1 つに絞れる)。`-rules-exclude builtin:名前`: 自動で入る pack を外す。
- `-no-project-rules`: `.rivus/rules/` を読まない。`-no-builtin-rules`: 組み込みを読まない(pack の自動も止まる。ただし `-rules builtin:名前` で明示した pack は入る)。`-no-builtin-sources-sinks`: 組み込みの source と sink だけを外す(自分の source と sink だけで試すとき。ほかの節は読まれる)。
- `-deterministic-only`: LLM が決めたルール(`origin: llm`)を使わない。
- 読んだルールの一覧は、出力の `rules`。1 ファイルは 1 つの YAML 文書で、知らない欄はエラーになる。

何が当たるかは、解析の前に `rivus sites -rules file.yaml ./...` で確かめる(速い)。

```sh example
rivus sites -rules rules.yaml ./cases/hello
```

## 同梱の pack

pack は、1 つのライブラリのモデル(source・sink・propagator など)を rules と同じ形で持つ。標準ライブラリと値をそのまま運ぶモデルは組み込みで、ライブラリ固有のものは pack になる。

足す基準: よく使われる汎用の Web フレームワークと DB のドライバなど、多くのプロジェクトが依存するライブラリ。実コードで試すたびに pack を増やさない。そのプロジェクトだけのライブラリや入口は、`.rivus/rules/` に書く。

使い方:

- 自動: 読んだプログラムがライブラリを使っていれば、その pack が入る。使うとは、プロジェクトのコードか、本体を読んだ依存のコードが、そのライブラリの関数を呼ぶ・型を持つ・(空白 import のドライバなら)関数がプログラムにあること。間接の依存(フレームワーク経由のテンプレートエンジンや SQL ドライバ)も、フレームワークの本体を読んでいれば入る。go.work や下の階層の go.mod も同じ。manifest(go.mod、pubspec.yaml、Cargo.toml)は見ない。宣言だけで使っていないライブラリの pack は入らない(入れても何にも当たらない)。依存の本体を読まない設定(`-no-deps`、`-dep-depth`、`-body-replaced`)では、読まなかった本体の中の呼び出しは見えないので、その先のライブラリの pack は入らない。版は go のビルド、pubspec.lock、Cargo.lock から(ネットワークには出ない)。フラグは要らない。
- 外す: `-rules-exclude builtin:名前`(繰り返せる)。全部の自動を止めるのは `-no-builtin-rules`。
- 明示で入れる: `-rules builtin:名前`。プログラムが使っていなくても入る。`-no-builtin-rules` と一緒でも入る。
- 読む場所: 出力の `summary.packs`(`references/output.md`)。`loaded` の `how` は `auto` か `explicit`。`outside_verified_versions` が `true` なら、使っている版が pack の確かめた範囲の外で、入ってはいるが rows が合うかは確かめられていない。`excluded` は外した pack。`not_loaded` は、プロジェクトが名前を挙げているライブラリの pack が入らなかった理由(`no_use_in_program`、`beyond_read_depth`、`excluded`)で、`beyond_read_depth` は読まなかった本体の先で使われているかもしれない印(`-no-deps` や `-dep-depth` を外すと確かめられる)。`loaded` の `used_in` は、使い手がプロジェクト(`project`)か依存(`dependency`)か。`deps_unread` は読めなかった、または無かった lock ファイルで、その言語のライブラリの版が分からない(pack は使用で入り、`range` が `unknown_version` になる)。

## 形

```yaml example
ruleset: example/myproject@1

sources:
  # 関数の戻り値が source
  - symbol: example.com/app/req.Param
    labels: [user_input]
  # フレームワークが渡す引数が source(0 から。receiver は含めない。recv: true で receiver も)
  - kind: param
    symbol: example.com/app/web.Handle
    params: [1]
    labels: [user_input]
  # この型の値を受け取る関数の引数は、どれも source
  - kind: param_type
    type: "*net/http.Request"
    labels: [user_input]
  # siblings: true は、その型を取る関数の String 引数も source にする(dart_frog の onRequest(RequestContext, String id) の path 引数)。
  # siblings_func で、足す関数をシンボルの pattern(* は任意の文字列)で絞る。kind: param_type だけが取る
  - kind: param_type
    type: "package:dart_frog/src/_internal.dart#RequestContext"
    siblings: true
    siblings_func: "*/routes/*#onRequest"
    labels: [user_input]
  # この型のフィールドは、どれも source
  - kind: field
    field: example.com/app/models.Comment.*
    labels: [stored]

sinks:
  - symbol: example.com/app/db.Exec
    args: [0]
    category: sql
  # args がなければ、全部の引数。accepts がなければ、どのラベルにも反応する
  - symbol: os/exec.Command
    category: command
    accepts: [user_input]

sanitizers:
  - symbol: example.com/app/clean.Path
    drops: [user_input]

propagators:
  # a 呼び出しの引数 0 が、戻り値に届く(モデルのない関数は、これがないと流れが途切れる)
  - symbol: example.com/app/strs.Join
    flows: [{from: arg0, to: result}]
```

- 節: `sources`、`sinks`、`sanitizers`、`propagators`(関数が値をどう運ぶか。`flows` の `from` / `to` は `recv`、`arg0`、`args`、`result`、`results`)。そのほか、`globals`(`holds: nothing` など)、`config_reads`(設定を読む関数。条件分岐の判断に使われる値の由来を辿るとき、その呼び出しで止まって `config_read` の注を出す。`config_reads` の行だけでは呼び出しのモデルにならない(結果の流れは `propagators` の行で書く。組み込みは、環境変数とフラグは `pure: true`、ファイルを読むパス引数の行は `flows` で引数から結果へ流す)。sink の引数の由来には `config_read` は出ない。`origin` と `rationale` は他の節と同じに書ける)、`runs`(`runs: receiver`: ライブラリ関数が、レシーバである Dart の `sync*` / `async*` の本体をその呼び出しで走らせる。`toList`、`forEach` など。呼び出しのモデルにはならない)、`body_replaced_packages`(依存の本体を読まず、モデルで置き換える)、`verified_versions`(モデルを確かめた版)。
- `symbol` の形は、Go は `import/path.Func`、`(*import/path.T).Method`。Dart と Rust の名前も同じ欄に書く(出力の `symbol` や `rivus sites` の出力をそのまま写す)。
- Rust の rule は、crate が見せる公開のパス(`pub use` の別名を含む。`axum::extract::Query`)で書いてよい。出力の名前(finding の経路の関数と型)は定義の場所の名前(`axum::extract::query::Query`)で、抽出器が公開のパスとの別名を出し、rivus が rule の名前を読み替える。`extern crate`、`extern crate as`、Cargo の `package =` による名前の変更は、どれも crate 本来の名前(`lib1::Req`)になる。出力の名前を写して rule に書くときも、そのまま使える。
- Dart の rule も、library が `export` で見せる名前(`package:lib1/lib1.dart#Req`)で書いてよい。`hide`・`show` で出ない名前は公開の名前にならず、その rule は `summary.unmatched_rules` に出る。出力の名前(定義の library の名前)で書いてもよい。
- `match: implementations` で、interface のメソッドを、実装の全部に広げる(上限は `max_implementations`。展開した数は出力の `expansions`)。
- sink が値の一部だけを指すとき: `field: A.B`(`[]` は要素)か `parts`。名前つきの引数(Dart)は `named`。
- sink を、引数の map の定数の項目で外すとき(Dart): `unless_arg_entry`。map の引数(`named: headers` か `arg: N`)に、`key` の項目があり、その値が定数で `values` のどれかなら、その呼びは sink にならない。`ignore_case: true` でキーの大文字小文字を、`media_type: true` で値の `; charset=...` と大文字小文字を見ない(`values` は小文字で書く。`*+json` は後ろが同じ値)。読むのは、呼びの引数に書いた map リテラルと、代入し直さないトップレベルの map リテラルだけ。引数や関数の戻り値から来る map、キーや値が定数でないものは、sink のまま。例(組み込みの shelf の `Response` の xss):

```yaml example
ruleset: example/shelf-xss@1
sinks:
  - symbol: package:shelf/src/response.dart#Response.ok
    args: [0]
    category: xss
    unless_arg_entry:
      named: headers
      key: content-type
      ignore_case: true
      media_type: true
      values: [application/json, "*+json", text/plain]
```
- sink を、同じ関数で先に Set した定数のヘッダで外すとき(Go): `unless_header_set`。`recv: true`(か `arg: N`)が応答のオブジェクトで、`via` がそのオブジェクトから header の map を取るメソッド、`set` がその map に `(key, value)` を書くメソッド、`key` と `values`(`ignore_case`、`media_type` は `unless_arg_entry` と同じ)が外す値。`key` を定数の `values` のどれかに Set する呼びが、sink の呼びより前に必ず通り(支配する)、その間とその前に、オブジェクトか header を渡す別の呼び(別の関数)が無いときだけ、その呼びは sink にならない。`seal`(任意。組み込みでは `WriteHeader`)を書くと、その呼びが Set の後(Set が先に必ず通る経路)にあるときは間に入る呼びに数えない(その時点のヘッダが送られて固まり、Content-Type は変わらない)。Set より前、または Set が先でない経路の `seal` の呼びは、今までどおり sink を残す。別の関数での Set、条件つきの Set、定数でない値、sink と同じ条件を持つ書き込み以外の呼びが間に入る形は、sink のまま。例(組み込みの `net/http` の `Write` の xss):

```yaml example
ruleset: example/net-http-xss@1
sinks:
  - symbol: (net/http.ResponseWriter).Write
    args: [0]
    category: xss
    unless_header_set:
      recv: true
      via: (net/http.ResponseWriter).Header
      set: (net/http.Header).Set
      key: content-type
      ignore_case: true
      media_type: true
      values: [application/json, "*+json", text/plain]
```
- sink を、Content-Type を引数で渡す API の定数で外すとき(Go): `unless_arg_value`。`arg: N` の引数が定数で `values` のどれかなら sink にしない(`media_type` は同じ)。定数でない値は sink のまま。例(組み込みの gin の `Context.Data`):

```yaml example
ruleset: example/gin-data@1
sinks:
  - symbol: (*github.com/gin-gonic/gin.Context).Data
    args: [2]
    category: xss
    unless_arg_value:
      arg: 1
      media_type: true
      values: [application/json, text/plain]
```
- Content-Type で xss の sink を外す条件(`unless_header_set`、`unless_arg_value`、`unless_arg_entry`)の前提: `text/plain`、`text/csv`、`application/octet-stream`、`application/json`(と `*+json`)などは、今のブラウザが HTML として解釈しない型とみなす。古いブラウザの sniffing は見ていない。`X-Content-Type-Options: nosniff` が付いているかも見ていない(付いていなくても外す)。外した呼びの数は `summary.sinks_suppressed_by_condition`(`references/output.md`)に出るので、この前提を伝えたうえで、その数を読む。
- ルールは `origin`(`human` など)と `rationale` を持てる。出力の `models[].origin` に出る。

例は、リポジトリの `testdata/examples/rules/`(データベースから読んだ値を source にする `go-database-sql.yaml` など)と、`testdata/go/rules.yaml`(テスト用の小さなルール)。

## 外から差し込む

別のツールや LLM が作ったルールも、同じ形で `-rules` に渡す。そのファイルの `origin` は、決めた側を言う(`llm` は `-deterministic-only` で外せる)。`origin: builtin` は、rivus 自身のものだけが言える(外のファイルは断られる)。差し込む前に、`rivus sites -rules` で当たる場所を確かめ、`rivus models coverage`(`references/models.md`)で、モデルのない関数を調べる。

sanitizer は、その関数を通った値の汚染を外す。ルールに書いた時点で、finding が消えうるので、sanitizer は確かめて書く(プロジェクトのルールは、解析するコードのそばにあるので、読むときもその内容を見る)。
