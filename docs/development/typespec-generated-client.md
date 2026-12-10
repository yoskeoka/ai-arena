# TypeSpec generated client の運用

TypeSpec HTTP contract の source of truth は `typespec/` である。OpenAPI と operator UI client は
その build artifact であり、generated client を直接編集してはならない。

## 生成

`pnpm --dir typespec run build` は `main.tsp` をコンパイルし、emitter が出力した OpenAPI と
クライアントを Prettier で整形する。`@typespec/http-client-js` 0.16.4 以降では、operation を持たない
クライアントに未使用の private context を生成しない。

共通モデル用の `Shared` 名前空間はサービスの外に置く。これにより、OpenAPI の `Shared.*` スキーマ名を
保ちながら、操作を持たない子クライアントの生成を避ける。

## Verification と release gate

`make verify-typespec-generated-client` は次を同一の順序で実行する。

1. TypeSpec workspace の frozen install と build
2. OpenAPI と generated client の tracked/untracked drift check
3. operator UI の frozen install と strict build

TypeSpec source、generated artifact、TypeSpec/runtime dependency、またはこの verifier/gate を
変える PR は dedicated CI gate の対象である。staging release も同じ変更集合では target SHA の successful
`typespec-generated-client` push run を確認してから Pages build を開始する。比較または run lookup ができない、
missing、pending、failure のいずれも deploy を開始しない。workflow dispatch はこの prerequisite を bypass しない。
