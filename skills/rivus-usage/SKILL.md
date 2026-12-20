---
name: rivus-usage
description: rivus(Go / Dart / Rust の taint 解析ツール)の使い方。外から来た値が危険な処理に届く経路を調べるとき、finding や uncertainty を読むとき、独自の source と sink のルールを書くとき、呼び出しの関係(call graph)を引くときに使う。
---

# rivus の使い方

rivus は、Go / Dart / Rust のコードについて、**外から来た値(source)が危険な処理(sink)に届く経路**を、関数・ファイル・パッケージをまたいで組み立てる taint 解析の道具です。結果は JSON で標準出力に出ます。

- できること: 経路(finding)を出す。ある sink にどの source が届くか、ある source がどの sink に届くかを引く。呼び出しの関係を引く(値の流れではない)。
- 安全かどうかは判定しません。finding がないことは、安全の証明ではありません。解けなかった所は **uncertainty** として言います(`rivus analyze` の出力の `uncertainties` と、finding ごとの `uncertainties`)。uncertainty を読まずに「問題なし」と答えないこと。
- Rust は、既定では読みません。Rust のプロジェクトを読むと、そのプロジェクトのビルドスクリプトと proc macro が動くからです。端末で聞かれて yes と答えるか、`-yes` か `-lang rust` を付けたときだけ読みます。読まなかった言語は `summary.unread.skipped_languages` に理由つきで出ます。Rust のプロジェクトしかないディレクトリで、聞かれて no と答えると、終了コード 3 で終わります。
- `-lang` を付けなければ、ディレクトリの `go.mod` / `go.work`、`pubspec.yaml`、`Cargo.toml` から言語を決めます。

## 作業の前に

作業を始める前に、この `SKILL.md` に対して、必ず次を実行します(skill と rivus の版の組み合わせを確かめる)。パスは、この `SKILL.md` の場所です。

```sh example exit=11
rivus skill check ../../skills/rivus-usage/SKILL.md
```

上の例は rivus のリポジトリの中の `SKILL.md` に対するもので、`metadata.github-ref` がないので 11 を返します。`gh skill install` で入れた skill では、`0` か `10` が返ります。

| 終了コード | 意味 | すること |
|---|---|---|
| 0 | skill と rivus の major と minor が同じ | 作業を続ける |
| 11 | 確かめられない(skill が Release から入れたものでない、rivus が Release のビルドでない) | ユーザーに伝えて、作業を続ける |
| 10、1、そのほか | 版がずれている、`SKILL.md` を読めない、など | 作業をせずに、出力の 1 行をユーザーに伝える |

## コマンド

フラグは `rivus <command> -h` で確かめます(診断と調整のフラグは `-help-all`)。ここには並べません。

| コマンド | 何をするか |
|---|---|
| `sites` | source と sink のルールが当たる場所の一覧(速い。解析はしない) |
| `analyze` | source から sink への経路(finding)を、関数をまたいで探す |
| `query` | sink か source を 1 つ決めて、届く相手を引く(`-sink`、`-source`、`-site`) |
| `index` | コードを 1 回読んで call graph を保存する(`-flow` で解析の結果も DB に保存する。`-db FILE` は書く先) |
| `graph` | `index` が保存した call graph を引く: 呼び出しの関係(`callers`、`callees`、`path` など)。値の流れではない |
| `resolve` | 前に見た場所(しおり)が、今のコードのどこにあるかを探す |
| `models` | 関数のモデルを見る(`models coverage`、`models versions`) |
| `setup` | 言語を読むのに要るものを用意する(`setup rust`、`setup dart`) |
| `cache` | rivus が取ってきた Rust の依存の置き場を、一覧して消す |

フラグはパターン(パッケージ)より前に書く。パターンの後ろの `-rules` などはパッケージとして読まれるので、使い方の誤り(exit 2)になる。

例(rivus のテスト用のコードに対して。自分のプロジェクトでは `-rules` を外し、`./...` や `-C <dir>` を使う):

```sh example
rivus sites -rules rules.yaml ./cases/hello
rivus analyze -rules rules.yaml -detail summary ./cases/hello
rivus query -rules rules.yaml -sink example.com/cases/lib.Sink ./cases/hello
```

```sh example
rivus index ./cases/hello
rivus graph callers -C . lib.Sink
```

## 場面ごとに読むもの

| 場面 | 読む |
|---|---|
| プロジェクトを解析する、フラグを選ぶ、時間やメモリを抑える | `references/analyze.md` |
| 出力を読む: finding、経路、uncertainty、`summary` | `references/output.md` |
| 呼び出しの関係を引く(`index`、`graph`、`resolve`) | `references/graph.md` |
| grep で見つけた所から、呼び出し元・source・sink まで追い込む | `references/grep-graph.md` |
| 独自の source と sink、ルールを足す、外から差し込む | `references/rules.md` |
| モデルのない関数を調べる(`models coverage` など) | `references/models.md` |
| 出力の `stats` の欄を読む | `references/stats.md` |

## 終了コード

| コード | 意味 |
|---|---|
| 0 | 成功。finding があっても 0 です(finding はエラーではない) |
| 1 | エラー |
| 2 | 使い方の間違い(フラグ、引数) |
| 3 | Rust のプロジェクトしかないディレクトリで、読むかの確かめに no と答えた(何も読んでいない) |
| 4 | 解析が終わらなかった(`-timeout` か上限に届いた)、または読めなかったパッケージがある(型エラーなど。`incomplete_reasons` の `unread_package:<パッケージ>:<種類>`)。結果は書かれていて、`summary.incomplete` と `summary.incomplete_reasons` が理由を言う。部分の結果として読む |
| 5 | `query -db`・`resolve -db` を、流れの層が無い DB(`rivus index -db` だけで作ったもの)にした。「finding が無い」ではなく、答えられない。標準エラーの案内のとおり `rivus index -flow -db` で作り直す |
| 6 | `graph`・`query -db`・`resolve -db` を、今の入力と違う入力から作った DB にした(古い DB)。答えない。標準エラーの差の一覧を見て、`rivus index -db`(`-flow` つきなら同じ)で作り直す。古い答えでよければ `-stale` を付けると、`stale: true` と `stale_reasons` を付けて答える |
| 10 | skill と rivus の版が合わない(`skill check`) |
| 11 | 確かめられない(`skill check`) |
| 130 | 中断された |
