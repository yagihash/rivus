# 出力を読む

`rivus analyze` の出力は、1 つの JSON(`schema_version` は `rivus.result/N`)。上の階層の欄は次のとおり。

| 欄 | 中身 |
|---|---|
| `findings` | source から sink への経路。1 件ずつ下に書く |
| `uncertainties` | 全体の uncertainty の一覧(プロジェクトの関数の中の呼び出しごとの注と、まとめて 1 件の記録)。finding の数よりずっと多くなる |
| `summary` | 件数と内訳。まず読む所 |
| `stats` | 実行の中身(`references/stats.md`) |
| `sites` | `-sites` を付けたときだけ。source と sink の場所 |
| `rules`、`target`、`packages`、`expansions` | 使ったルール、解析した版(revision)、パッケージ、ルールの展開(`match:` の展開の数と上限) |

## finding

主な欄:

- `source`、`sink`: `symbol`、`func`(置かれた関数)、`position`(`file`、`line`、`column`)、`snippet`。`id` は場所の ID で、`rivus sites` と `query -site` の `id` と同じ。
- `paths[].steps[]`: 経路の 1 手ずつ。`func`、`position`、`snippet`、`desc`(「source: ...」「propagated by ...」「sink: ...」)、そして、その手で解けなかったことの `notes` と、判定に効かない `reference_notes`(下の「参考の情報」)。
- `path_steps`: 見せた経路(最短でなく、最初に見るのによいもの)の手の数。長いほど、その手のどれかが推測である見込みが上がる。事実であって、判定ではない。
- `labels`: source のラベル(`user_input` など)。sink の `accepts` が、届くラベルを絞る。
- `category`: sink の種類(ルールが付ける)。
- `other_sources`、`other_sources_count`: 同じ sink に同じラベルで届く、同じ種類の source(リクエストの型を受ける別の関数など)。finding は 1 件にまとめてある。
- `reachability`: `from_entry`(プログラムの入口から届く)、`from_framework_callback`(フレームワークが呼ぶメソッドから届く)、`not_from_entry`(入口から届かない)。`not_from_entry` は、コードが死んでいることではない。フレームワークに値として渡した関数(ルーターに登録したハンドラなど)は入口と数えないから。`reachability_note` が理由を言う。
- `confidence`: `no_uncertainty_on_path`(経路に解けなかったことがない)か `requires_review`(ある)。`uncertainties` だけで決まり、`reference_notes` は数えない。**安全の判定ではない**: 経路に何も注がないというだけで、経路の外で何を見落としたかは言わない。
- `uncertainties`: その経路で解けなかったことの一覧。まず読むのはここ。
- `reference_notes`: 参考の情報(下の「参考の情報」)。`confidence` には効かない。
- `dispatch_widened`、`dispatch_candidates`: interface や関数値の呼び出しで、複数の候補の全部に届くとして進んだ数と、最大の候補数。この数が 0 の finding から読み始めるとよい。
- `shared_state`: パッケージの変数を通る流れの根拠(その変数に書く関数の数)。
- `models`: 経路で何かを決めたモデル(source、sink、sanitizer、propagator)と、その `origin`(`human`、`llm` など)。`llm_influenced` は、LLM が決めたルールが 1 つでも入っているとき。
- `fingerprint`、`id`: 同じ finding を、コードが動いても追うためのもの(`rivus resolve`、`references/graph.md`)。

## 形を保たなかった要約(`-pass-stats` のときだけ)

関数の要約を呼び出し側に当てるとき、要約の出力が、読んだものの形(どのフィールドか)を保たないことがある。そのとき見つけたものは、呼び出し側のセルの、フィールドを分けない全体に入る(flat な手)。形を保つ出力は、同じフィールドに入る。これは診断で、何を見つけるかには効かない。`-pass-stats` を付けたときだけ、次の 3 つが出る(付けないと出ない)。

- `stats.flat_outputs`: 形を保たなかった、要約の結果と引数の出力の数を、原因ごとに数えた表(原因 → 数)。
- finding の `flat_causes`: 経路の手のうち、形を保たなかった要約を当てた手の原因。重複は 1 つにまとめ、並べ替えてある。
- 手(`paths[].steps[]`)の `flat`: その手が、形を保たなかった要約を当てたものであるときの、その原因。

原因の値(コードの表 `internal/taint/flatcause.go` と同じ並び):

| 値 | 言うこと |
|---|---|
| `not_param` | 要素が引数の一部でない(source が作ったものや、グローバル)。保つ呼び出し側の形がない |
| `no_why` | 要素に、理由の記録がない |
| `model` | モデルが決めた手を通った |
| `unmodeled_call` | モデルのない呼び出しを通った |
| `dynamic_call` | 動的な呼び出しを通った |
| `pointer_alias` | ポインタの別名の近似を通った |
| `closure` | クロージャを通った |
| `go_only_condition` | Go だけで成り立つ条件(型の変換、コンテナ要素の注)が、この言語では成り立たなかった |
| `other_note` | 上のどれでもない注が、手を単純な写しでなくした |
| `operation` | 値への演算(連結、算術、比較)が要素を作った。保つフィールドがない |
| `other_step` | 上のどれでもない手が、単純な写しでなくした |
| `path_long` | 経路が長い |

原因は、引数まで戻る道の最初の、単純な写しでない手のもの。flat な手は、読んだ手の原因を引き継ぐ。

```sh example
rivus analyze -rules rules.yaml -pass-stats ./cases/callbacks
```

出力の抜粋(finding の `flat_causes` と、手の `flat`):

```json
"stats": { "flat_outputs": { "model": 1, "operation": 2, "other_step": 1 } }
"flat_causes": ["operation"]
{ "desc": "call example.com/cases/cases/callbacks.Through$1", "flat": "operation" }
```

## uncertainty

どれも `kind`、`attributable_to`、`detail`、場所(`func`、`position`、`symbol`)を持つ。`attributable_to` は、解けなかった理由がだれのものか:

- `target`: 対象のコードの性質(リフレクション、設定から読む値、コードの外への呼び出し)。コードを読めば決まる。
- `rivus`: rivus の限界(モデルがない、上限、近似、extractor が読めなかった構文)。
- `mixed`: どちらもある(呼び出し先が実行時に決まる、など)。

種類の一覧(コードの表 `internal/taint/kinds.go` と同じ):

| kind | attributable_to | 言うこと |
|---|---|---|
| `config_read` | target | 値が設定から読まれていて、その元は読んだコードの外にある(条件分岐の判断に使われる値の由来を辿るときだけ出る注。sink の引数の由来には出ない) |
| `exported_api_param` | target | ライブラリの公開関数の引数で、値の元は呼び出し側にある |
| `global_var` | target | 値がパッケージの変数から来ていて、書き込み箇所を列挙してある |
| `reflection` | target | リフレクションで、実行時に何が起きるかが決まる |
| `ffi_boundary` | target | 呼び出しが、その言語の外に出る |
| `stored_data_boundary` | target | データストアへの出し入れで、読み戻した値の元は追わない |
| `missing_source` | target | 対象のコードの一部がない(生成コードが未生成、パッケージが読み込めない) |
| `closed_world_assumed` | target | クラスのメンバの呼び出しを直接の呼び出しにしたが、読めなかったコードがそれを継承しうる証拠がある(Dart) |
| `dynamic_dispatch` | mixed | 呼び出し先が実行時に決まる(候補が 0 件のときは rivus)。候補が 1 件で決まっているものは、finding と経路には出さない |
| `assumed_call` | mixed | 呼ばれる所の見えないクロージャを、作った所で呼ばれたものとして扱った |
| `unresolved_callee` | mixed | 関数値の呼び出し先が実行時に決まり、候補を絞れなかった |
| `concurrency` | mixed | 実行順序に依存する所(goroutine、channel、コールバック)で、順序は扱っていない。経路の手では `reference_notes` に出る。全体の `uncertainties` には、「この関数が作ったオブジェクトのセルを sink が読むが、そこにまだ何も入っておらず、後の呼び出し側が入れるものへ summary が sink を運べない」読みが出る(`detail` に `holds nothing yet`) |
| `unmodeled_library_call` | rivus | ライブラリの呼び出しにモデルがなく、汚染がどう通るか知らない |
| `dependency_body_unread` | rivus | モデルのある interface の候補に、本体を読んでいない依存の関数がある |
| `project_body_unread` | rivus | プロジェクトの関数の本体を extractor が読めなかった |
| `context_dependent_sanitizer` | target | エスケープの関数(`json.Marshal`、`html.EscapeString` など)を通った値。無害かどうかは出力先の文脈で決まる: HTML の本文では無害でも、属性の値や URL(`javascript:`)、script の中では危ないことがある。どの文脈で足りないかは `detail` に書く。finding の `uncertainties` に出るのは category が xss の finding だけ(ほかの category では、経路の step の `notes` にだけ残る) |
| `model_approximation` | rivus | 流れのモデルが、自分で近似だと宣言している |
| `numeric_stop` | rivus | source のデータが数値や bool になり、そこから先は追わない(既定) |
| `unsupported_construct` | rivus | extractor が下げられなかった構文 |
| `depth_limit` | rivus | 上限や時間で打ち切った(理由は `detail`) |
| `recursion_approximation` | rivus | 再帰のある関数群が固定点に届かず、近似で止めた |
| `container_element_imprecision` | rivus | コンテナの要素を区別していない |
| `access_path_truncated` | rivus | 経路が、深さの上限で切ったアクセスパスを通った |
| `pointer_alias` | rivus | ポインタ越しの書き込みや読み出しを、別名で近似した所を通る |
| `char_transform` | rivus | 文字列から読んだ 1 文字が、数や bool の場所に入った(`-char-taint`。Go だけを読むときは既定で on) |
| `func_value_into_dependency` | rivus | 自分のコードの関数値が、モデルのない依存の関数に渡された |
| `field_imprecision`、`field_unresolved`、`named_unresolved` | rivus | フィールドや名前つきの引数で指した sink の、指し方が合わなかった |
| `global_holds_nothing` | rivus | 何も保持しないとルールが宣言した変数に、汚染を書いた関数がある |

`access_path_truncated`、`container_element_imprecision`、`pointer_alias`、`global_var`、`char_transform` は、経路の手にだけ付き、全体の `uncertainties` には出ない。`concurrency` は、経路の手では `reference_notes` に出て、全体の `uncertainties` には、未充填の読み(上の表)の分だけ出る。

## 参考の情報(`reference_notes`)

判定に効く注(`uncertainties`、手の `notes`)とは別に、finding と経路の手に `reference_notes` が付くことがある。流れがあるかどうかを決めない注で、`confidence` には数えない。今は `concurrency`(実行順序で結果が変わりうる)だけが入る。流れの有無は変えないが、順序で変わりうるという情報は、読むときの助けになることがある。`reference_notes` だけがある finding は `no_uncertainty_on_path` で、`uncertainties` は空。`summary` の数(`on_findings` など)にも入らない。

候補が 1 件の `dynamic_dispatch`(呼び先が 1 つに決まっている)は、finding にも経路にも出ない。候補を絞った(`narrowed_from`)ものと、`closed_world_assumed`(読めなかったコードに別の候補がありうる)は、これまでどおり出る。

## uncertainty つきの finding と、finding のないことの扱い

失敗には重さの順がある。重い方から:

1. **サイレントな見逃し**: 流れがあるのに、finding も uncertainty もない。出力からは見つけられない。だから「finding がない」を「安全」と言わない。
2. **uncertainty つきの見逃し**: 流れがあるのに finding がなく、近くに uncertainty がある。見つけられる。
3. **uncertainty のない誤検出**、そして **uncertainty つきの誤検出**。

ここから、読み方はこうなる:

- finding がないとき、「ない」と言う前に、`summary.incomplete`、`summary.unread`、`summary.program` と `by_kind`、source と sink の周りの `uncertainties` を読む。流れを失わせる種類(`unmodeled_library_call`、`unresolved_callee`、`dynamic_dispatch` で候補が 0、`depth_limit`、`project_body_unread`、`dependency_body_unread`、`unsupported_construct`、`numeric_stop`、`missing_source`)が source と sink の間にあれば、「見つからなかった。ここが解けていない」と言う。
- `requires_review` の finding は、捨てず、確かめもせずに伝える。`uncertainties` と、経路の手の `notes` を読み、種類で扱いを分ける。流れを**足しすぎる**種類(`pointer_alias`、`container_element_imprecision`、`access_path_truncated`、`char_transform`、`dispatch_widened` が 1 以上)は、実際にはない流れかもしれない。流れを**失う**種類は、その finding とは別に、ほかの見逃しがありうる。
- `no_uncertainty_on_path` の finding でも、sanitizer を通っているか、値が実際に危険か、は rivus が判定していない。経路を読んで言う。
- `summary.incomplete` が `true`(終了コード 4)のときは、finding の一覧は部分。`incomplete_reasons` を伝える。読めなかったパッケージ(型エラーなど)や、`dart pub get` をしていない Dart のプロジェクト(`.dart_tool/package_config.json` が無い)があるときも `true` で、理由は `unread_package:<パッケージ>:<type_error|dependency_error|not_read|package_config_missing>`(11 個目以降は `unread_package:<N>-more`)。

## summary

| 欄 | 中身 |
|---|---|
| `findings` | finding の数 |
| `incomplete`、`incomplete_reasons` | 解析が終わらなかったか、なぜか |
| `program` | 全体の uncertainty の数(`total`、`by_kind`、`by_attribution`) |
| `on_findings` | finding の経路にある uncertainty の kind ごとの数 |
| `rivus_share`、`depth_limit_share` | 全体の uncertainty のうち、rivus のものと `depth_limit` の割合 |
| `functions_cut` | Functions that a limit stopped (the work limit `budget`, `-func-timeout`, `-timeout`): their summaries may miss flows (also `incomplete_reasons`). `{functions, project, dependencies, top}`; `top` is up to ten `{func, package, dependency, limit, avoid_with}`, the project's first. For a function of a dependency, `avoid_with` is `-body-replaced <package>`: re-run with it to leave that package's bodies unread and use its models instead (this changes what is analysed: say so). A function of the project has no `avoid_with` (its body is always read). Also one note on stderr. Absent when no function was stopped |
| `numeric_stops` | 数や bool で止まった数(`char_reads` は 1 文字ずつ読む関数の分) |
| `unread` | 読まなかったもの(言語、パッケージなど)。`skipped_languages` に理由が付く |
| `categories_excluded` | `-categories` などで除いた finding の数 |
| `dispatch_candidates`、`value_candidates`、`dispatch_candidates_applied` | interface や関数値の呼び出しの候補の数の分布 |
| `go_version`、`dart_version` | 対象の言語の版と、rivus が確かめた版(`match`) |
| `sinks_suppressed_by_condition` | ルールの条件(`unless_header_set`、`unless_arg_value`、`unless_arg_entry`)で sink から外した呼びの数。`{lang, category, reason, count}` の一覧で、`reason` は `header_set`(同じ関数で先に Set した定数のヘッダ)、`arg_value`(定数の引数)、`arg_entry`(定数の map の項目)。外した呼びは finding にも uncertainty にも残らないので、「xss の finding がない」と言う前に、この数が 0 でないかを見て、外した前提(`references/rules.md`)を伝える。呼びの一覧(ファイルと行)は出さない。外した呼びがないときは出ない |
| `unmatched_rules` | `-rules` で渡したルールと、プロジェクトのルールのうち、解析したコードの何にも当たらなかった source・sink・sanitizer の行。`{role, kind, symbol, type, file}` の一覧(`kind` は source だけ、`type` は `param_type` の source だけ)。当たらない = そのコードの関数・呼び出し・引数や変数の型に、その名前がない。ルールが効いていない印なので、「finding がない」と言う前に見る。ライブラリが公開する名前(Rust の `pub use`、Dart の `export`)で書いたルールは、抽出器が別名を出すときだけ定義の場所の名前に読み替えられて当たる(出ないなら、定義の場所の名前で書く)。組み込みのルールと、field・marker・`extends` などの名前を持たない行、`match: implementations` の行は数えない(`/v*` は任意の major として読む: `/v2` 以上で、major の無いモジュールには当たらない)。stderr にも 1 行(先頭の 10 件まで)出る。終了コードと finding は変わらない。当たらないルールがないときは出ない |
| `packs` | rivus が同梱する pack(1 つのライブラリのモデル。読んだプログラムが使っているときだけ入る)のうち、この実行で入ったもの。`loaded` は `{pack, how, used_in, example_caller, dependencies, verified_versions, outside_verified_versions}` の一覧(`pack` は `言語/名前`、`how` は `auto`(プログラムが使っていて入った)か `explicit`(`-rules builtin:名前` で入れた)、`used_in` は使っているのがプロジェクトのコードなら `project`、読んだ依存のコードだけなら `dependency`(`-rules builtin:` で入れて何も使っていなければ出ない)、`example_caller` はその使い手の unit を 1 つ、`dependencies` は依存の名前・版・`range`(`in_range`、`outside_range`、`unknown_version`))。`outside_verified_versions` が `true` なら、使っている版が pack の確かめた範囲の外で、入れたが rows が合うかは確かめられていない。`excluded` は `-rules-exclude` で外した pack、`deps_unread` は読めなかった lock ファイル(`{lang, file, reason}`。その言語のライブラリの版が分からない。「lock ファイルが無い」の注は、その言語の pack が入ったときだけ出る)。`not_loaded` は、プロジェクトが名前を挙げているライブラリの pack なのに入らなかったもの(使用で選ぶ前の manifest の選び方なら入ったもの。全部の pack は出さない)で、`{pack, library, reason, candidate}`。`reason` は `no_use_in_program`(読んだ範囲に使用が無い)、`beyond_read_depth`(読まなかった本体の先にあるかもしれない。`-no-deps`・`-dep-depth`・置き換えの宣言があるときだけ。Go は import グラフにあるもの、Dart・Rust は manifest・lock に名前があるだけで `candidate` が `true`)、`excluded`(`-rules-exclude`)。`excluded` 以外は stderr にも 1 行出る。`reading` は使用を数えたときの読み方(`no_deps`、`dep_depth`、`body_replaced_declarations`)で、`beyond_read_depth` を読むときの前提になる。使っているライブラリは読んだプログラムから決め(manifest は見ない)、版だけを go のビルドと lock ファイルから取る。ネットワークには出ない。言うことがないときは出ない |
| `memory_*`、`gc_cpu_fraction` | メモリの使われ方。`memory_limit_exceeded` が `true` なら、上限を超えた |

ここにない欄(`closed_world`、`extractor`、`body_replaced_ignored` など)は、言うことがあるときだけ出る。欄は版で増える(`schema_version` が変わる)ので、全部は出力そのものを見る。`unread`、`categories_excluded`、`dart_version` も、言うことがないときは出ない。
