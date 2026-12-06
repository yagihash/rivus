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

## ライセンス

[Apache-2.0](LICENSE)
