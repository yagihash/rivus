# rivus

`rivus` (pronounced "reevs") is a taint analysis tool for Go, Dart and Rust code. It builds the paths along which a value from outside reaches a dangerous operation, across functions, files and packages.
It does not judge whether code is safe; it reports the paths, and what it could not confirm, as facts.

## Install

```sh
brew install yagihash/tap/rivus
```

```sh
gh skill install yagihash/rivus --all --pin "v<rivus version>"
```

To build from source (Go 1.27 or later):

```sh
make build
```

## Usage

```sh
rivus analyze ./...               # Go: analyze the packages of the current directory
rivus analyze -C path/to/project  # point at a directory; the language is detected from go.mod, pubspec.yaml or Cargo.toml
```

The result goes to standard output as JSON. `rivus help` lists the commands.

## Reading Rust

Rust is read with the cfg of `x86_64-unknown-linux-gnu` on every OS (`cargo check --target x86_64-unknown-linux-gnu`), so that the MIR does not depend on the local OS. So even on macOS the code under `cfg(target_os = "linux")` is read, and a crate that uses a macOS-only dependency without a cfg may fail the check. The number of Rust findings may differ from earlier versions. To read code that is used only on macOS or Windows, pass the target in the environment variable `RIVUS_RUST_TARGET` (for example `aarch64-apple-darwin`; if empty, the default stays. Only characters that can be part of a target triple are accepted; anything else stops with the reason). That target needs its rust-std, so first run `rustup target add <target> --toolchain <toolchain>` (`<toolchain>` is the toolchain that `rivus setup rust` uses: the channel of `extractor/rust/rust-toolchain.toml`). The environment is not passed to a build inside the sandbox, so pass it with `-isolation-env RIVUS_RUST_TARGET=<target>`. The sandbox exposes only one toolchain (the one `RIVUS_RUST_TOOLCHAIN_DIR` points at; if unset, the rustup default `~/.rustup`; a rivus installed with Homebrew is fixed to the toolchain inside Homebrew), and rust-std must be added to that toolchain (with Homebrew: `RUSTUP_HOME=/opt/homebrew/var/rivus/rustup rustup target add <target> --toolchain <toolchain>`). If the toolchain the extractor is bound to differs from `RIVUS_RUST_TOOLCHAIN_DIR`, the extractor cannot start, so rivus says so and stops before the run. When a dependency's build script compiles C (cc-rs looks for `x86_64-linux-gnu-gcc` and does not find it), rivus also says it is a problem of the target and not of the code; follow that hint and pass `RIVUS_RUST_TARGET=<your local target>` with `-isolation-env`.

## License

[Apache-2.0](LICENSE)
