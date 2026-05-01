# ドキュメント管理システムのアクセス判定（Strategyパターン適用）

## 1. Strategy パターンを使う理由
* 各権限（Admin, Manager, Member）で異なる「ドキュメントへのアクセス判定ロジック（ビジネスルール）」をカプセル化し、呼び出し側から透過的に扱うため。
* 将来、新しい権限が追加された際にも既存のコードへの影響を最小限に抑える（Open-Closed Principle）ため。

## 2. interface の設計
ドメイン層には純粋な判定ロジックのみを配置し、データベースアクセス（クエリなど）の責務は持たせません。

```go
type RoleStrategy interface {
    IsAvailable(user User, doc Doc) bool
}
```

## 3. Admin / Manager / Member それぞれの判定ロジック

```go
// AdminRole: すべてのドキュメントにアクセス可能
type AdminRole struct{}
func (r *AdminRole) IsAvailable(user User, doc Doc) bool {
    return true
}

// ManagerRole: 自分の部署のドキュメントのみ（機密は不可）
type ManagerRole struct{}
func (r *ManagerRole) IsAvailable(user User, doc Doc) bool {
    if user.DepartmentID == doc.DepartmentID && !doc.IsConfidential {
        return true
    }
    return false
}

// MemberRole: 自分が所有者であるドキュメントのみ（機密は不可）
type MemberRole struct{}
func (r *MemberRole) IsAvailable(user User, doc Doc) bool {
    if user.ID == doc.OwnerID && !doc.IsConfidential {
        return true
    }
    return false
}
```

## 4. Usecase からどのように呼び出すか
ユースケース層では、「単一ドキュメントの判定」にはStrategyを使用し、「一覧取得」には権限に応じてRepositoryのメソッドを直接呼び出すようオーケストレーションします。

```go
type DocumentUseCase struct {
    repo DocumentRepository
}

// 【詳細・編集・削除時のアクセス判定】
func (uc *DocumentUseCase) CheckAccess(user User, doc Doc) error {
    var strategy RoleStrategy

    switch user.Role {
    case "Admin":
        strategy = &AdminRole{}
    case "Manager":
        strategy = &ManagerRole{}
    case "Member":
        strategy = &MemberRole{}
    default:
        return errors.New("不正な権限です")
    }

    if !strategy.IsAvailable(user, doc) {
        return errors.New("アクセス権限がありません")
    }
    return nil
}

// 【一覧取得】（ドメインにDBの知識を持ち込まないためのアプローチ）
func (uc *DocumentUseCase) GetDocs(user User) []Doc {
    switch user.Role {
    case "Admin":
        return uc.repo.FindAll()
    case "Manager":
        return uc.repo.FindByDepartment(user.DepartmentID, true) // 機密を除外して検索
    case "Member":
        return uc.repo.FindByOwner(user.ID, true) // 機密を除外して検索
    default:
        return nil
    }
}
```

## 5. 新しい権限が追加された場合、どこを変更すればよいか
新しい権限（例: `Demo`）が追加された場合の変更箇所は以下の通りです。

1. **ドメイン層への追加:** `RoleStrategy` インターフェースを満たす `DemoRole` 構造体と `IsAvailable` メソッドを新しく作成する。（既存のRoleクラスの変更は不要）
2. **ユースケース層の変更:** `CheckAccess` および `GetDocs` 内の `switch user.Role` に `case "Demo":` の分岐を追加する。

## 6. レビュー補足: 一覧取得ではなぜ Strategy を直接使わないのか

`CheckAccess` と `GetDocs` は似ていますが、扱っている責務が異なります。

`CheckAccess` は、すでに対象ドキュメントが1件に決まっている状態でアクセス可能かを判定します。

```go
strategy.IsAvailable(user, doc)
```

このように `user` と `doc` が手元にそろっているため、Strategy パターンに向いています。

一方で `GetDocs` は、「ユーザーが見られるドキュメント一覧を取得する」処理です。この時点では、まだ判定対象となる `doc` が手元にありません。

Strategy を使うだけで実装するなら、次のように全件取得してからアプリケーション側で絞り込むことになります。

```go
func (uc *DocumentUseCase) GetDocs(user User) []Doc {
    docs := uc.repo.FindAll()

    strategy := newRoleStrategy(user.Role)
    accessibleDocs := make([]Doc, 0)

    for _, doc := range docs {
        if strategy.IsAvailable(user, doc) {
            accessibleDocs = append(accessibleDocs, doc)
        }
    }

    return accessibleDocs
}
```

この実装は、アクセス判定ルールが Strategy に集約されるため分かりやすいです。しかし、ドキュメント数が多い場合、DB から全件取得して Go 側で絞り込むことになり、実務では効率が悪くなります。

そのため一覧取得では、Strategy の判定条件を Repository の検索条件に変換して、DB 側で絞り込む設計にしています。

```go
case "Manager":
    return uc.repo.FindByDepartment(user.DepartmentID, true)

case "Member":
    return uc.repo.FindByOwner(user.ID, true)
```

これは次のような対応関係です。

```txt
ManagerRole:
    doc.IsConfidential == false
    user.DepartmentID == doc.DepartmentID

Repository query:
    department_id = user.DepartmentID
    is_confidential = false
```

```txt
MemberRole:
    doc.IsConfidential == false
    user.ID == doc.OwnerID

Repository query:
    owner_id = user.ID
    is_confidential = false
```

この設計にはトレードオフがあります。

```txt
Strategy で全件取得後に絞る:
    メリット: アクセス判定ルールを Strategy に集約できる
    デメリット: 大量データに弱い

Repository で条件検索する:
    メリット: DB 側で絞り込めるため実務的
    デメリット: Strategy の判定条件と Repository の検索条件が二重管理になる
```

今回の設計では、単一ドキュメントのアクセス判定には Strategy を使い、一覧取得では Repository の検索条件として表現する方針にしています。

つまり、Strategy パターンは「すでに手元にある対象に対して、どのアルゴリズムで判定するか」を切り替える場面に向いています。一覧取得のように対象がまだ手元にない処理では、Strategy を直接回すより、権限ごとの検索条件に変換して Repository へ渡す方が現実的です。
