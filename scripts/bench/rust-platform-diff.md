# Rust の計測の macOS と Linux の 7 行の差(G15)

`-numeric-taint` 付きの Rust の値の流れは、手元の macOS で silent_miss 367・match 249、CI の Linux で 360・256 と 7 行違った(c72cb9ee で基準を Linux の数にした)。原因を調べた結果をここに書く。

## 結論

**rivus の非決定性ではない。入力が本当に違う。** 7 行はすべて rivus-bench の `inline-assembly-*` のフィクスチャで、コードが `#[cfg(target_arch = "x86_64")]` の中にある。CI(ubuntu-latest)は x86_64、手元の macOS は aarch64(Apple Silicon)なので、aarch64 ではこの `cfg` が偽になり、`asm!` を含むブロックがコンパイル(MIR)に入らない。抽出器は rustc が見る MIR を読むので、そこに無い流れは検出できず、silent_miss になる。x86_64 では流れが MIR に入り、match になる。

効くのは OS(macOS か Linux か)ではなく CPU の種類である。aarch64 の Linux でも手元と同じ 367 になると考えられる(測ってはいない)。

## 突き合わせ

- Linux: CI の `bench-flow (rust)`(run 47791711859、PR #927 の head。一時の診断で `rows.tsv` の Rust の行をログに出した)。
- macOS: 同じ rivus の commit を、手元(aarch64、nightly-2026-11-15、`-numeric-taint` 付きの `gmake bench-flow BENCH_LANGS=rust`)で。
- 1259 行の先頭の 10 欄(言語から分類まで)を比べて、違うのは次の 7 行だけだった。

| fixture | row id | 位置 | macOS(aarch64) | Linux(x86_64) |
| --- | --- | --- | --- | --- |
| inline-assembly-dirspec--lateout | asm-lateout | fixture.rs:36:22 | silent_miss | match |
| inline-assembly-dirspec--out | asm-out | fixture.rs:38:22 | silent_miss | match |
| inline-assembly-dualdirspec--inlateout | asm-inlateout-x | fixture.rs:36:26 | silent_miss | match |
| inline-assembly-dualdirspec--inlateout | asm-inlateout-y | fixture.rs:56:22 | silent_miss | match |
| inline-assembly-dualdirspec--inout | asm-inout | fixture.rs:34:26 | silent_miss | match |
| inline-assembly-dualdirspecexpression | asm-inout-expr | fixture.rs:40:22 | silent_miss | match |
| inline-assembly-regoperand--const | asm-const | fixture.rs:38:26 | silent_miss | match |

(`inline-assembly-dualdirspec--inlateout` の `ctrl-1` の行は、どちらも control_ok で同じ。)

クラスごとの数は、macOS は silent_miss 367・match 249、Linux は 360・256。ほかのクラスは同じ(control_ok 418、false_positive 8、match_caveat 93、uncertain_false_positive 6、implicit_reported 12、implicit_not_reported 106)。

## 原因の候補のうち、効かなかったもの

- 順序(パス、map)、時計(FuncTimeout): 差は 7 行すべてが `cfg(target_arch)` の中の行で、ほかに 1 行も無い。非決定性ならほかの行も動くはずである。
- nightly の版: `extractor/rust/rust-toolchain.toml` で pin されていて、両方同じ。
- std・依存のソースの OS ごとの違い: 差のある行は、上の fixture の `asm!` だけ。

## 扱い

- rivus の側に直すところは無い。解析のコードは変えていない。
- **基準(`baseline.json`)の Rust は、CI(Linux、x86_64)の数が正**である。aarch64 の Mac では silent_miss が 7 多く、match が 7 少なく出るのが正しい。手元と基準が 7 行違っても、解析の不具合ではない。
- `scripts/bench/flow.sh` が `summary.md` に `- platform: <OS>/<CPU>` の行を書くようにした。数を比べるときは、この行を見る。
- x86_64 のフィクスチャの流れを手元で測るには、x86_64 の環境が要る(試していない)。
