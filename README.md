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

## Analyzing code you do not trust

- Go and Dart code is read outside a sandbox, with your rights. Rust is read by building the project, which `rivus analyze` does in a sandbox on macOS and not at all on another system unless you pass `-unsafe-host-exec` (see [the Rust extractor](extractor/rust/README.md)).
- For Go, pass `-untrusted`. It stops what reading would otherwise do on behalf of the code: the go commands run with `CGO_ENABLED=0` (no C compiler or `pkg-config`), `GOTOOLCHAIN=local` (no other toolchain is downloaded or run), `GOFLAGS=-mod=readonly`, or `-mod=vendor` for a module with `vendor/`, which is then what is read (in place of your `GOFLAGS`; `go.mod` is not rewritten), `GOWORK=off`, `GOVCS=*:off` (no version control program fetches a module), `GOPACKAGESDRIVER=off`, and your `GOPROXY` without `direct` (`off` if nothing else is left). It also does not load the project's rules. The files that use cgo are then not read: they are listed in `load_errors` as unread, and the exit code is 4. It does not change how Dart or Rust is read.
- The rules in `<dir>/.rivus/rules` are written by whoever wrote the code, and can remove findings. They are read by default; `-no-project-rules` (or `-untrusted`) leaves them out.
- In CI, limit the time and the memory of the run (`-timeout`, `-stop-memory`, and the limits of the CI job itself).

## Reading Rust

Rust is read with the cfg of `x86_64-unknown-linux-gnu` on every OS (`cargo check --target x86_64-unknown-linux-gnu`), so that the MIR does not depend on the local OS. So even on macOS the code under `cfg(target_os = "linux")` is read, and a crate that uses a macOS-only dependency without a cfg may fail the check. The number of Rust findings may differ from earlier versions. To read code that is used only on macOS or Windows, pass the target in the environment variable `RIVUS_RUST_TARGET` (for example `aarch64-apple-darwin`; if empty, the default stays. Only characters that can be part of a target triple are accepted; anything else stops with the reason). That target needs its rust-std, so first run `rustup target add <target> --toolchain <toolchain>` (`<toolchain>` is the toolchain that `rivus setup rust` uses: the channel of `extractor/rust/rust-toolchain.toml`). The environment is not passed to a build inside the sandbox, so pass it with `-isolation-env RIVUS_RUST_TARGET=<target>`. The sandbox exposes only one toolchain (the one `RIVUS_RUST_TOOLCHAIN_DIR` points at; if unset, the rustup default `~/.rustup`; a rivus installed with Homebrew is fixed to the toolchain inside Homebrew), and rust-std must be added to that toolchain (with Homebrew: `RUSTUP_HOME=/opt/homebrew/var/rivus/rustup rustup target add <target> --toolchain <toolchain>`). If the toolchain the extractor is bound to differs from `RIVUS_RUST_TOOLCHAIN_DIR`, the extractor cannot start, so rivus says so and stops before the run. When a dependency's build script compiles C (cc-rs looks for `x86_64-linux-gnu-gcc` and does not find it), rivus also says it is a problem of the target and not of the code; follow that hint and pass `RIVUS_RUST_TARGET=<your local target>` with `-isolation-env`.

## License

[Apache-2.0](LICENSE)
