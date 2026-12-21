# analyze: プロジェクトを解析する

`rivus analyze [flags] [packages]` は、source から sink への経路(finding)を探し、JSON を標準出力に出す。フラグは `rivus analyze -h`(診断と調整は `-help-all`)で確かめる。ここには、選び方だけを書く。

```sh example
rivus analyze -rules rules.yaml -detail summary ./cases/hello
```

## 何を解析するか

- `-C <dir>`: 解析するディレクトリ(既定は `.`)。`[packages]` は Go のパッケージの指定(`./...` など)。
- `-lang auto`(既定): `go.mod` / `go.work`、`pubspec.yaml`、`Cargo.toml` から言語を決める。`-lang go,dart` のように指す。Rust は、読むとビルドスクリプトが動くので、聞かれて yes と答えるか `-yes` か `-lang rust` のときだけ読む。sandbox のない所では読まない。読まなかった言語は `summary.unread.skipped_languages` に出る。Rust を読む準備は `rivus setup rust`、Dart の extractor の用意は `rivus setup dart`。
- Rust の target: Rust は、どの OS の上でも `x86_64-unknown-linux-gnu` の cfg で読む(macOS の上でも linux の cfg。macOS 専用の依存を cfg なしで使う crate は check に通らないことがあり、以前の版と finding の数が変わりうる)。macOS・Windows 向けのコードを読むときは、環境変数 `RIVUS_RUST_TARGET=<target>`(例 `aarch64-apple-darwin`)を渡し、先に `rustup target add <target> --toolchain <toolchain>`(`<toolchain>` は `rivus setup rust` が使う toolchain) を実行する。sandbox の build には `-isolation-env RIVUS_RUST_TARGET=<target>` で渡す。三つ組として使えない値は理由つきで止まる。sandbox が読ませる toolchain は 1 つだけ(`RIVUS_RUST_TOOLCHAIN_DIR` が指すもの。なければ rustup の既定の `~/.rustup`。Homebrew で入れた rivus は Homebrew の中の toolchain に固定される)で、rust-std の追加はその toolchain に対して行う(Homebrew なら `RUSTUP_HOME=/opt/homebrew/var/rivus/rustup rustup target add <target> --toolchain <toolchain>`)。抽出器が結びついた toolchain と `RIVUS_RUST_TOOLCHAIN_DIR` が違うと抽出器は起動できないので、rivus は実行の前にそう言って止まる。依存の build script が C をコンパイルする(cc-rs が `x86_64-linux-gnu-gcc` を探して見つからない)ときも、コードの誤りではなく target の問題だと言うので、その案内どおりに `RIVUS_RUST_TARGET=<手元の target>` を `-isolation-env` で渡す。
- `-tests`: テストなど、ビルドに入らないものも読む。既定では読まない(読まなかった分は `stats.tests_skipped`)。
- `-no-deps`: 依存のソースを読まない(軽いが、依存への呼び出しは全部が推測になる)。既定は標準ライブラリを除く依存を読む。Dart: コードが import する `package:` の依存を読まない。Rust: workspace のメンバーだけを読み、依存への呼び出しは `unmodeled_library_call` になる。Go: 読むのはパターンが挙げたパッケージだけで、同じモジュールでもパターンの外のパッケージは本体を読まない(型だけ export data から)。Go: 標準ライブラリの generic(slices.Clone など)も読まない。そこへの呼び出しは本体が無く、`unmodeled_library_call` が付いて推測になる。Go: モジュール全体を見るなら `./...` を渡すか `-no-deps` を外す。
- `-dep-depth N`(Go): プロジェクトから import で N 段以上離れた依存の本体を読まず、モデルに任せる(`-body-replaced` と同じ扱い。呼び先はモデルの行、無ければ `unmodeled_library_call`)。大きな依存の木を数秒で読めるが、N 段より先へ進む経路は辿らない。既定(0)は全部読む。標準ライブラリは常に読まない。外した分は `summary.body_replaced_packages` に出る。
- `-dep-dir <dir>`(Go)、`-allow-deps-under <dir>`(Dart): どこまでをプロジェクトとし、どこまで依存として読むか。

## 何を出すか

- `-detail snippet`(既定)と `summary`: `summary` は、コードの断片を省く。まず `summary` で全体を見て、気になる finding を `snippet` で読むのが軽い。
- `-categories a,b` と `-skip-categories a,b`: finding の `category` で絞る。解析は同じで、除いた数は `summary.categories_excluded`。
- `-sites`: sink と source の場所の一覧も出す(`-detail summary` とは一緒に使えない)。場所だけなら `rivus sites` が速い。
- `-graph`: 同じ読みから、call graph のファイルも書く(`rivus index -graph` と同じ。`references/graph.md`)。

## 時間とメモリ

- `-timeout 10m`: 時間で止める。止まると、そこまでの結果を書いて終了コード 4 で終わる。`summary.incomplete` と `summary.incomplete_reasons` が理由で、結果は**部分**として読む(`references/output.md`)。
- `-max-memory`: メモリの soft limit。`-workers N`: 同時に解析する関数の数(結果は変わらない)。
- 大きいプロジェクトを何度も引くなら、1 回 `rivus index -flow -db FILE` で保存して、`query -db FILE` で引く(`references/graph.md`)。JSON の index(`index -taint`、`query -index`)も今は使えるが、DB の方を使う。

## 追う値の範囲

- 既定では、数と bool の値は追わない(インジェクションを運べないため)。`-numeric-taint` で追う。追わずに止めた数は `summary.numeric_stops`。
- `-char-taint`: 文字列から読んだ 1 文字(byte、rune)を通って、文字列に戻る流れも追う。**既定で on になるのは Go だけを読むとき**(`-lang go`、または auto で Go だけと判定されたとき。それまでは off)。Go と Dart・Rust が混ざるとき(auto で `go,dart` など)と `-ir` では、Go の部分も既定で off なので、追いたいときは `-char-taint` を明示する。切るのは `-char-taint=false`(そのときは 1 文字の読みで流れが止まり、`numeric_stop` の uncertainty になる)。1 文字を数・添字・長さ・比較に使う流れは、on でも追わない。`-numeric-taint` と一緒のときは何もしない。on にしたぶん finding が増えうる(手書きのエスケープやエンコードで、文字列を 1 文字ずつ読んで組み直す形)。その finding は、文字列を分けて組み直しただけで出ている(実際より多い)かもしれず、経路に `char_transform` が付く。Dart・Rust には同じフラグの効きは無い。

## ルールの指定

- 組み込みのルールのほかに、`<dir>/.rivus/rules/*.yaml` を、フラグなしで読む(読んだ名前は標準エラーに出る)。`-rules file.yaml` で足す(繰り返せる)。
- `-no-builtin-rules`、`-no-project-rules`、`-no-builtin-sources-sinks`: 外す。
- 書き方は `references/rules.md`。
