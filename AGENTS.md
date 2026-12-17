# AI Arena Agent Instructions

## Documentation Language Policy

- Internal documents under `docs/*` such as plans, issues, specs, and ADRs should be written in Japanese.
- This policy applies only to internal repository documentation.

## Language Boundaries

- Comments in implementation code should be written in English.
- Commit messages should be written in English.
- PR titles and PR descriptions should be written in English.
- The language of product-generated UI and messages is not affected by the `docs/*` language policy.

## Notes

- Do not treat this file as the final authority for public UI, public API, or external documentation language policy.
- See `docs/design-decisions/adr.md` for the background and decision history behind the internal documentation policy.
- When editing GitHub Actions workflows or composite actions, use `pinact` to pin or update `uses:` references rather than hand-editing version tags.
- Postgres schema / migration / query stack の repo-local contributor workflow は
  `docs/development/platform-service-postgres.md` を参照する。
- online service の provider bootstrap / deploy inventory は
  `docs/development/platform-service-online-deploy.md` を参照する。

## Spec Writing Discipline

- In `docs/specs/*` and spec-oriented exec plans, write the contract in terms of responsibilities, boundaries, inputs/outputs, and observable behavior before introducing implementation symbols.
- Keep concrete package, type, interface, function, or method names out of spec prose unless the name itself is a stable abstract concept or a transport/schema contract that readers must share.
- When a concrete symbol name is unavoidable, explain the contract role it fixes in the same paragraph instead of assuming the current code structure is self-explanatory.
- Start communication-contract lookup from `docs/specs/index.md`.
- API wire contracts must live in the repo-owned TypeSpec project under `typespec/`; `docs/specs/` should keep only observable behavior, topology, and references to the emitted contract artifacts.
- Do not duplicate request/response field inventories in `docs/specs/` when the same wire contract is already owned by TypeSpec. Point at the TypeSpec source or emitted artifact instead.
- For process/server/frontend/CLI communication specs, do not treat Markdown files in `docs/specs/` as the field-level source of truth. Read TypeSpec for HTTP contracts and the typed code targets indexed from `docs/specs/index.md` for AI Arena JSON-RPC contracts.

## Observation Discipline

- For `arena-runner` artifacts, default reading order is `result-summary.json` -> `exported-snapshot.json` / `snapshot.json` -> `structured-log.ndjson` / `record.json` / `history.json`.
- Treat `record.json.event_log` and `history.json` as source-of-truth / replay inputs, not the default first artifact for ordinary result inspection.
- When quoting or summarizing dungeon runs for implementation work, prefer compact artifacts first and avoid pasting long per-turn logs unless causal tracing is required.

## Rust Quality Gates

- Janken の Rust-WASM フィクスチャの Rust ソース、Cargo manifest、build script、または取り込み入力を変更した場合、引き渡し前に `make rust-clippy-local` を実行する。lib / bin に加えて test、example、bench、条件付きコードを変更した場合は `CLIPPY_ALL_TARGETS=1` を指定する。
- 共有入力や toolchain の変更ではフィクスチャへの影響を確認する。影響範囲を限定できない場合は、ローカルと CI で確認した範囲を記録する。Rust に影響しない変更ではこの lint を省略してよい。
- Cargo を直接実行するときは、必要な非デフォルト feature を明示する。引き渡しにはフィクスチャ、`wasm32-wasip1`、該当 feature、結果を記録する。
- `make rust-clippy` は CI 用の全ターゲット lint である。`make test-wasm-rust` と同じ `CARGO_TARGET_DIR` を使う場合は、両コマンドを直列に実行する。

## Deterministic Golden Discipline

- When an ai-arena PR updates a deterministic regression golden, use the ai-arena local `.github/PULL_REQUEST_TEMPLATE.md` section for that update, check the golden-update box, and explain why the update is allowed.
- The same PR must also make that update reason explicit in the relevant spec and/or exec-plan, rather than leaving the rationale only in the PR body.

## Workflow Artifact Retention

- 通常の検索対象は active な `docs/exec-plan/todo/` と未解決の `docs/issues/` に限定する。
- 実行完了後は matching plan と解決済みの linked local issue を実装 PR で削除する。完了記録は plan PR、実装 PR、Git 履歴から参照する。
- 長期に残す判断・契約・運用上の知見は task tracker の複写ではなく、仕様、ADR、コード、または適切な開発文書に記録する。
