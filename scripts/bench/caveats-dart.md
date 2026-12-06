# Dart の「正しく検出(注意つき)」19 行: 原因ごとの一覧

`make bench-flow`(`BENCH_LANGS=dart`)で、rivus-bench 0b5b654(`scripts/bench/rivus-bench.version`)の Dart の行のうち `class = match_caveat` は 19 行ある(rivus f994a661。ほかは match 114、control_ok 100、implicit_not_reported 25、implicit_reported 2)。この文書は、その 19 行それぞれに付いている uncertainty の種類と位置を確かめ、原因で分けた結果である。次に直すタスクは、ここから立てる。

解析のコード、`scripts/benchcmp`、基準のファイルはこの変更では変えていない。

## 確かめ方

- 19 行は `rows.tsv` の `class = match_caveat` の行と一致した。
- 行ごとに `rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint -detail snippet -rules scripts/benchcmp/rules.dart.yaml -lang dart -allow-deps-under <bench>/harness -C <bench>/fixtures/dart/<fixture>` を実行し、結果の `uncertainties` のうち、位置が `fixture.dart` で、`func` が行の関数(`flow_...`)のものを読んだ。benchcmp は Dart では呼び出しの先をたどらず(`Source` が無い)、その関数にある uncertainty だけを数える。
- 同じ fixture(`enum-method-arg`)が `blockenumbody`、`enumconstantarguments`、`enumconstantdeclaration` の 3 行になっている。表の行数はこの 19 行のままで数える。
- 注意: `rivus-dart` は PATH のものを使った(`flow.sh` と同じ)。この rivus のビルドには extractor のハッシュが無いので、extractor が同じソースからのものかは確かめていない。ただし 19 行という数は一致した。

## 結論

19 行すべてが、フィクスチャの中のクラス(メソッド・ゲッター・セッター・演算子・コンストラクタ)の**呼び先の解決**が原因である。

- (a) 呼び先を解けない: 19 行
- (b) std の関数が値を運ぶことを知らない(モデルが無い): 0 行。付いている uncertainty の symbol に std の関数は無い(`dart:core` などは出ない)。
- (c) そのほか: 0 行。

uncertainty の内訳(重なる行は両方に数える):

| 種類 | symbol の例 | 行数 |
| --- | --- | ---: |
| `dynamic_dispatch`「call through an interface or function value」(候補 1 つ) | `Box.v`、`Box.+`、`Level.bump`、`A.pass` | 15 |
| `dynamic_dispatch`「no implementation is known」(候補 0) | `Shape.n` | 1 |
| `unmodeled_library_call`「the function has no body and no model」 | `AB.new`、`Meters.new`、`Q.new`、`R.make` | 9 |
| `unresolved_callee`「the arguments do not match the parameters」 | `P.new` | 1 |

`unmodeled_library_call` の 9 行のうち、この文書の G3 と G4 から分かる行は次の 8 行である。`.new` の呼び出しが本体を持たない行(G3 の 6 行: classtypealias、mixinonclause、withclause、mixindeclaration、superexpression、extensiontypedeclaration(`Meters.new`))と、primary constructor の `Q.new`、`R.make` の行(G4 の primaryconstructor* の 3 行のうちの 2 行。残りの 1 行 `P.new` は `unresolved_callee`)。残りの 1 行は、この文書を書いたときの出力を取り直せなかったので、どの行か確かめられていない(確かめるには、rivus f994a661 の出力で、`unmodeled_library_call` を持つ行を数える)。

## 原因のまとまり

| まとまり | 原因 | 行 | 行数 |
| --- | --- | --- | ---: |
| G1 インスタンスメンバの呼び出しは、候補が 1 つでも dynamic_dispatch | Dart の extractor が、インスタンスのメンバ(メソッド、ゲッター、セッター、演算子、`[]`)の呼び出しをすべて `kind: dynamic` で出し、taint 側が `dynamic` の呼び出しすべてに `dynamic_dispatch` の注を付ける | assignmentexpression--compound(`flow_operator_arg`、`flow_operator_self`)、blockenumbody、classtypealias、constructordeclaration--const、enumconstantarguments、enumconstantdeclaration、extensiontypedeclaration、indexexpression、mixindeclaration、mixinonclause、propertyaccess--setter、superexpression、thisexpression、withclause | 15 |
| G2 抽象ゲッターに実装の候補が無い | 抽象クラスの `int get n;` の実装が、サブクラスの `final int n;`(暗黙のゲッター)で、メソッドの実装として数えられない | constructordeclaration--factory | 1 |
| G3 本体の無いコンストラクタ | 宣言の無い(暗黙の)コンストラクタ、何もしないコンストラクタは出力されず(`ctorsOut`)、呼び出しが「本体もモデルも無い」になる | classtypealias、mixinonclause、withclause、mixindeclaration、superexpression、extensiontypedeclaration(`Meters.new`) | 6 |
| G4 primary constructor | Dart 3.x の primary constructor(`class Q(final int x)`、`class R.make(...)`、`this : ... {}`)を extractor が読んでいない。`Q.new`、`R.make` は本体が無く、`P.new` は仮引数が見えず引数が合わない | primaryconstructorbody、primaryconstructordeclaration、primaryconstructorname | 3 |

G1 + G2 + G4 で 19 行になる。G3 の 6 行は、すべて G1 とも重なる(`.new` と、その先のメソッド呼び出しの両方に付いている)。G4 の原因は、extractor に `primary` の扱いが無いことから見たもので、AST のどこで落ちるかまでは確かめていない。

## 直す順の提案

1. **G1**(15 行のうち G1 だけの 9 行が、これだけで match になる: assignmentexpression--compound ×2、blockenumbody、constructordeclaration--const、enumconstantarguments、enumconstantdeclaration、indexexpression、propertyaccess--setter、thisexpression)。残り 6 行は G3 も要る。
   - 直し方の候補: (i) `extractor/dart/lib/exprs.dart` の `_call`(`isMethod && !isSuper` の分岐)で、`f.prog.candidates(...)` が 1 つで、そのメソッドがレシーバーの型のものなら `static`(`recv: true`)で出す。(ii) `internal/taint/calls.go`(`invoke := ci.Callee.Kind == ir.CalleeDynamic`、311 行目あたり)で、候補が 1 つ(`len(fns) == 1`)で本体があるなら、dispatch の注を付けない。
   - 決めてほしいこと: 候補が 1 つ = 「ほかのサブクラスはここに無い」という閉じた世界の前提を置くことになる(読んでいないコードにあるサブクラスのオーバーライドは見えない)。Go の `ValuePartial` や、Rust の `closed_world_entry` のように、前提を注に残すか、残さないかを決める必要がある。(ii)は Go と Rust にも効くので、`ci.IR` で言語を絞るか、全体に入れるか。推奨: (i)(Dart だけ、extractor で、候補が 1 つのとき)。基準ファイルは変わる。
   - 触りそうなファイル: `extractor/dart/lib/exprs.dart`、`extractor/dart/lib/program.dart`(`candidates`)、`extractor/dart/test/`、`scripts/bench/baseline.json`。
2. **G3**(G1 と合わせて、残りの 6 行。`extensiontypedeclaration` も含む)。
   - 直し方の候補: 宣言の無い(暗黙の)コンストラクタ、何もしないコンストラクタも、呼ばれるものは本体(空の本体)を出力する(`prog.ctorsOut` に入れる条件を、「呼ばれる」にも広げる)。または、本体が無く、フィールドの初期化も無いコンストラクタの呼び出しを、`unmodeled_library_call` にしない(インスタンスを作るだけの呼び出しとして扱う)。
   - 触りそうなファイル: `extractor/dart/lib/extract.dart`(517 行、811 行あたり、`_noteCtor`、`ctorsOut`)、`extractor/dart/lib/program.dart`。
3. **G4**(3 行)。primary constructor の宣言を、通常のコンストラクタと同じに読む(`this { }` の本体と初期化リスト、仮引数からのフィールド)。analyzer の AST(`PrimaryConstructorDeclaration`)を確かめるところから。
   - 触りそうなファイル: `extractor/dart/lib/extract.dart`(`visitConstructorDeclaration`)、`extractor/dart/lib/program.dart`。
4. **G2**(1 行)。暗黙のゲッター(`final int n;` のフィールド)を、メソッドの実装として `methods` に入れる(`candidates` が拾えるように)。Box.v のようなゲッターは本体があって候補が 1 つあるので、そのまま G1 で解ける。
   - 触りそうなファイル: `extractor/dart/lib/extract.dart`(452 行あたり、`prog.methods` を作るところ)、`extractor/dart/lib/program.dart`。

## (b) と (c) について

(b) std の関数にモデルが無いために付く注は、この 19 行には無い。`num.toInt`(00046)で、そのぶんは解けている。(c) そのほかも無い。したがって「値を運ぶモデル」の追加は、この 19 行を減らさない。呼び先の解決を先に進める、という G5 の決めに合っている。

## 影響を見るときの注意

G1 を直すと、`implicit_not_reported` や `control_ok` の行が変わることがある(注が減るだけで、流れは変わらないはずだが、`uncertain_miss` が `silent_miss` に変わる行が出る)。直すタスクでは、`make bench-flow` の全体を比べ、`scripts/bench/baseline.json` を更新すること。
