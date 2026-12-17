# rivus

`rivus`(リーヴス)は、Go / Dart / Rust のコードについて、外から来た値が危険な処理に届く経路を、関数・ファイル・パッケージをまたいで組み立てるツールです(taint 解析)。
安全かどうかは判定しません。経路と、確かめられなかったことを、事実として出します。

## インストール

```sh
brew install yagihash/tap/rivus
```

```sh
gh skill install yagihash/rivus --all --pin "v<rivus の版>"
```

ソースからビルドするとき(Go 1.27 以降):

```sh
make build
```

## 使い方

```sh
rivus analyze ./...               # Go: カレントディレクトリのパッケージを解析する
rivus analyze -C path/to/project  # ディレクトリを指す。言語は go.mod、pubspec.yaml、Cargo.toml から判別する
```

結果は JSON で標準出力に出ます。`rivus help` でコマンドの一覧を見られます。

## Rust を読むとき

Rust は、どの OS の上でも `x86_64-unknown-linux-gnu` の cfg で読みます(`cargo check --target x86_64-unknown-linux-gnu`)。MIR が手元の OS に左右されないためです。そのため macOS の上でも `cfg(target_os = "linux")` 側のコードを読み、macOS 専用の依存を cfg なしで使う crate は check に通らないことがあります。以前の版から Rust の finding の数が変わりえます。macOS・Windows でしか使わないコードを読むときは、環境変数 `RIVUS_RUST_TARGET` に target(例: `aarch64-apple-darwin`)を渡します(空なら既定のまま。target の三つ組として使える文字だけを受け付け、そうでなければ理由を言って止まります)。その target の rust-std が要るので、先に `rustup target add <target> --toolchain <toolchain>`(`<toolchain>` は `rivus setup rust` が使う toolchain。`extractor/rust/rust-toolchain.toml` の channel) を実行します。sandbox の中の build には環境が渡らないので、`-isolation-env RIVUS_RUST_TARGET=<target>` で渡します。 sandbox が読ませる toolchain は 1 つだけ(`RIVUS_RUST_TOOLCHAIN_DIR` が指すもの。なければ rustup の既定の `~/.rustup`。Homebrew で入れた rivus は Homebrew の中の toolchain に固定されます)で、rust-std の追加はその toolchain に対して行います(Homebrew なら `RUSTUP_HOME=/opt/homebrew/var/rivus/rustup rustup target add <target> --toolchain <toolchain>`)。抽出器が結びついた toolchain と `RIVUS_RUST_TOOLCHAIN_DIR` が違うと抽出器は起動できないので、rivus は実行の前にそう言って止まります。依存の build script が C をコンパイルする(cc-rs が `x86_64-linux-gnu-gcc` を探して見つからない)ときも、コードの誤りではなく target の問題だと言うので、その案内どおり `RIVUS_RUST_TARGET=<手元の target>` を `-isolation-env` で渡します。

## ライセンス

[Apache-2.0](LICENSE)
