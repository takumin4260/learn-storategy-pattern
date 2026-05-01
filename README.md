# Strategy Pattern Sample

`answer.md` の設計を Go + Clean Architecture 風に具体化した学習用サンプルです。

## 構成

- `domain`
  - `User` / `Document` などのエンティティ
  - `AccessStrategy` interface
  - `AdminAccessStrategy` / `ManagerAccessStrategy` / `MemberAccessStrategy`
- `usecase`
  - `DocumentUseCase`
  - `DocumentRepository` interface
  - 権限に応じた Strategy の選択
  - 一覧取得時の Repository 呼び分け
- `infrastructure`
  - 学習用の `MemoryDocumentRepository`

## Strategy パターンのポイント

権限ごとのアクセス判定を `AccessStrategy` として分離しています。

Usecase は「どの Strategy を使うか」だけを判断し、具体的な判定ルールは各 Strategy に委譲します。

新しい権限を追加する場合は、主に次の変更を行います。

1. `domain` に新しい `Role` と `AccessStrategy` 実装を追加する
2. `usecase.newAccessStrategy` に分岐を追加する
3. 一覧取得の条件が異なる場合は `DocumentUseCase.GetDocuments` に分岐を追加する
