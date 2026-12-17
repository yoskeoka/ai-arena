# Rust Quality Gates

## Janken Rust-WASM Fixture

Rust-WASM fixture `testdata/ai/janken/janken-rust-wasm-ai` に影響する変更は、引き渡し前に同じ `wasm32-wasip1` target 向けの Clippy で確認する。

- fixture の Rust source、Cargo manifest、build script、または取り込み入力を変更した場合は `make rust-clippy-local` を実行する
- lib / bin に加えて test、example、bench、または対応する条件付きコードを変更した場合は `CLIPPY_ALL_TARGETS=1` を指定する
- 共有入力や toolchain の変更でも fixture への影響を確認する。影響範囲を限定できない場合は、ローカルと CI で確認した範囲を作業記録に残す
- Rust に影響しない変更ではこの lint を省略する
- Cargo を直接実行するときは、必要な非デフォルト feature を明示する
- 引き渡しには対象 fixture、`wasm32-wasip1`、該当 feature、検証結果を記録する

ローカル lint は既定で lib / bin を検査し、全ターゲットの確認が必要な場合は次を使う。

```sh
make rust-clippy-local
make CLIPPY_ALL_TARGETS=1 rust-clippy-local
```

ビルド job 数の既定値は 2 で、呼び出し側から上書きできる。

```sh
make CARGO_BUILD_JOBS=4 rust-clippy-local
```

CI は `make rust-clippy` を使い、常に全ターゲットを lint する。Clippy と Rust-WASM E2E は同じ Cargo build directory を共有するため、同時に実行しない。CI では Clippy を既存の Rust-WASM 検証より先に実行する。
