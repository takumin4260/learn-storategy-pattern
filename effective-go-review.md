# Effective Go Review

このメモは、今回の Strategy パターン実装で使われている Go の書き方を、Effective Go の観点で振り返るためのものです。

参考: https://go.dev/doc/effective_go

Effective Go は古い文書ですが、命名、制御構文、interface、error handling などの基本方針は現在でも有効です。

## 1. guard clause で正常系を下に流す

guard clause とは、関数の冒頭や処理の途中で「これ以上処理できない条件」を先に判定して、早めに `return` する書き方です。

日本語では「ガード節」と呼ばれることがあります。エラーや不正な入力を先に弾くことで、正常系の処理を深いネストに入れず、上から下へ読みやすくします。

今回使った書き方:

実コード: [document_usecase.go](usecase/document_usecase.go) の `CheckAccess`

```go
func (uc *DocumentUseCase) CheckAccess(user domain.User, documentID domain.DocumentID) error {
    document, err := uc.repository.FindByID(documentID)
    if err != nil {
        return err
    }

    strategy, err := newAccessStrategy(user.Role)
    if err != nil {
        return err
    }

    if !strategy.CanAccess(user, document) {
        return ErrAccessDenied
    }

    return nil
}
```

よくないバージョン:

```go
func (uc *DocumentUseCase) CheckAccess(user domain.User, documentID domain.DocumentID) error {
    document, err := uc.repository.FindByID(documentID)
    if err == nil {
        strategy, err := newAccessStrategy(user.Role)
        if err == nil {
            if strategy.CanAccess(user, document) {
                return nil
            } else {
                return ErrAccessDenied
            }
        } else {
            return err
        }
    } else {
        return err
    }
}
```

なぜよくないか:

- 正常系がネストの奥に入り、読み手が追いにくい
- `else` が増えて、どの条件で何が返るのか見通しが悪い
- Go では error を早く返し、正常系を下に流す書き方が読みやすい

今回使った方がいい書き方:

```go
if err != nil {
    return err
}
```

エラー条件を先に取り除き、関数の主目的であるアクセス判定をまっすぐ読めるようにする。

## 2. bool を返す関数はそのまま return する

bool は `true` / `false` の2値を表す型です。

比較式や論理式も bool を返すため、`if` で `true` / `false` に変換し直さず、そのまま `return` できます。

今回使った書き方:

実コード: [access_strategy.go](domain/access_strategy.go) の `ManagerAccessStrategy.CanAccess`

```go
func (s ManagerAccessStrategy) CanAccess(user User, document Document) bool {
    if document.IsConfidential {
        return false
    }

    return user.DepartmentID == document.DepartmentID
}
```

よくないバージョン:

```go
func (s ManagerAccessStrategy) CanAccess(user User, document Document) bool {
    if document.IsConfidential {
        return false
    }

    if user.DepartmentID == document.DepartmentID {
        return true
    }

    return false
}
```

なぜよくないか:

- `if condition { return true } return false` は冗長
- 条件式そのものが bool なので、そのまま返せる
- 判定条件が増えるほど、冗長な `if` は読みづらくなる

今回使った方がいい書き方:

```go
return user.DepartmentID == document.DepartmentID
```

bool 式は bool としてそのまま返す。

## 3. interface は使う側に置く

interface は「この型がどんなメソッドを持っていればよいか」を表す契約です。

Go の interface は実装側が明示的に `implements` と書く必要がありません。そのため、提供側ではなく「使う側が本当に必要としているメソッド」だけを interface として定義しやすいです。

今回使った書き方:

実コード: [document_repository.go](usecase/document_repository.go) の `DocumentRepository`

```go
package usecase

type DocumentRepository interface {
    FindByID(id domain.DocumentID) (domain.Document, error)
    FindAll() ([]domain.Document, error)
    FindByDepartment(departmentID domain.DepartmentID, excludeConfidential bool) ([]domain.Document, error)
    FindByOwner(ownerID domain.UserID, excludeConfidential bool) ([]domain.Document, error)
}
```

よくないバージョン:

```go
package infrastructure

type DocumentRepository interface {
    FindByID(id domain.DocumentID) (domain.Document, error)
    FindAll() ([]domain.Document, error)
    FindByDepartment(departmentID domain.DepartmentID, excludeConfidential bool) ([]domain.Document, error)
    FindByOwner(ownerID domain.UserID, excludeConfidential bool) ([]domain.Document, error)
}
```

なぜよくないか:

- usecase が infrastructure を import する原因になりやすい
- Clean Architecture の依存方向が逆になる
- interface は「提供側の都合」ではなく「使う側が必要とする振る舞い」として定義した方が小さく保ちやすい

今回使った方がいい書き方:

```txt
usecase:
    DocumentRepository interface を定義する

infrastructure:
    MemoryDocumentRepository が interface を満たす
```

Go では明示的な `implements` 宣言がないため、実装側は自然に interface を満たせる。

## 4. 1メソッド interface の名前は慎重にする

1メソッド interface とは、メソッドを1つだけ持つ interface のことです。

Go では `io.Reader` や `fmt.Stringer` のように、小さな interface を組み合わせる設計がよく使われます。小さい interface は便利ですが、名前が曖昧だと責務も曖昧になります。

今回使った書き方:

実コード: [access_strategy.go](domain/access_strategy.go) の `AccessStrategy`

```go
type AccessStrategy interface {
    CanAccess(user User, document Document) bool
}
```

Effective Go では、1メソッド interface は `Reader` や `Writer` のように、メソッド名に `-er` を付けた名前がよく使われます。

別案:

```go
type AccessChecker interface {
    CanAccess(user User, document Document) bool
}
```

ただし今回の題材では Strategy パターンの学習が目的なので、`AccessStrategy` という名前でも問題ありません。設計パターンを学んでいることが明確になるからです。

よくないバージョン:

```go
type IAccessStrategy interface {
    CanAccess(user User, document Document) bool
}
```

なぜよくないか:

- Go では interface に `I` prefix を付ける文化は薄い
- `IAccessStrategy` より `AccessStrategy` の方が短く、自然に読める
- package 名と型名を合わせて読んだ時に分かりやすい名前を選ぶ方が Go らしい

今回使った方がいい書き方:

```go
type AccessStrategy interface {
    CanAccess(user User, document Document) bool
}
```

Strategy パターンの学習目的を優先するなら、この命名は妥当。

## 5. role は string の直書きではなく独自型と const にする

独自型とは、既存の型をベースにしながら、ドメイン上の意味を持たせた別の型です。

今回の `Role` は実体としては `string` ですが、`type Role string` と定義することで、単なる文字列ではなく「権限を表す値」として扱えます。

今回使った書き方:

実コード: [user.go](domain/user.go) の `Role`, [document_usecase.go](usecase/document_usecase.go) の `newAccessStrategy`

```go
type Role string

const (
    RoleAdmin   Role = "Admin"
    RoleManager Role = "Manager"
    RoleMember  Role = "Member"
)
```

よくないバージョン:

```go
switch user.Role {
case "Admin":
    return AdminAccessStrategy{}, nil
case "Manager":
    return ManagerAccessStrategy{}, nil
case "Member":
    return MemberAccessStrategy{}, nil
default:
    return nil, ErrUnknownRole
}
```

なぜよくないか:

- 文字列の typo に弱い
- `"Admin"` が複数箇所に散らばる
- Role と単なる string の区別が弱くなる

今回使った方がいい書き方:

```go
switch role {
case domain.RoleAdmin:
    return domain.AdminAccessStrategy{}, nil
case domain.RoleManager:
    return domain.ManagerAccessStrategy{}, nil
case domain.RoleMember:
    return domain.MemberAccessStrategy{}, nil
default:
    return nil, ErrUnknownRole
}
```

独自型と const にしておくと、コード上で「これは権限を表す値だ」と明確になる。

## 6. switch は if-else の連鎖より読みやすい

`switch` は、1つの値や条件に応じて処理を分岐させる制御構文です。

Go の `switch` は C や JavaScript と違い、通常は次の `case` に自動で落ちません。そのため、権限や状態のような列挙的な値の分岐を安全に書きやすいです。

今回使った書き方:

実コード: [document_usecase.go](usecase/document_usecase.go) の `newAccessStrategy`

```go
func newAccessStrategy(role domain.Role) (domain.AccessStrategy, error) {
    switch role {
    case domain.RoleAdmin:
        return domain.AdminAccessStrategy{}, nil
    case domain.RoleManager:
        return domain.ManagerAccessStrategy{}, nil
    case domain.RoleMember:
        return domain.MemberAccessStrategy{}, nil
    default:
        return nil, ErrUnknownRole
    }
}
```

よくないバージョン:

```go
func newAccessStrategy(role domain.Role) (domain.AccessStrategy, error) {
    if role == domain.RoleAdmin {
        return domain.AdminAccessStrategy{}, nil
    } else if role == domain.RoleManager {
        return domain.ManagerAccessStrategy{}, nil
    } else if role == domain.RoleMember {
        return domain.MemberAccessStrategy{}, nil
    } else {
        return nil, ErrUnknownRole
    }
}
```

なぜよくないか:

- 同じ変数 `role` の値で分岐しているだけなので、`switch` の方が意図が明確
- `else if` が増えると横にも縦にも読みづらくなる
- Go の `switch` は自動で fallthrough しないため、権限分岐のような用途に向いている

今回使った方がいい書き方:

```go
switch role {
case domain.RoleAdmin:
    return domain.AdminAccessStrategy{}, nil
case domain.RoleManager:
    return domain.ManagerAccessStrategy{}, nil
case domain.RoleMember:
    return domain.MemberAccessStrategy{}, nil
default:
    return nil, ErrUnknownRole
}
```

## 7. sentinel error は var で定義する

sentinel error とは、特定の状態を表すためにあらかじめ定義しておく代表的な error 値です。

例えば `ErrAccessDenied` は「アクセス拒否」を表す固定の error です。呼び出し側はこの値と比較することで、エラーの種類に応じた処理を書けます。

今回使った書き方:

実コード: [document_usecase.go](usecase/document_usecase.go) の `ErrUnknownRole` / `ErrAccessDenied`

```go
var (
    ErrUnknownRole  = errors.New("unknown role")
    ErrAccessDenied = errors.New("access denied")
)
```

よくないバージョン:

```go
func (uc *DocumentUseCase) CheckAccess(user domain.User, documentID domain.DocumentID) error {
    // ...
    if !strategy.CanAccess(user, document) {
        return errors.New("access denied")
    }

    return nil
}
```

なぜよくないか:

- 呼び出し側が `errors.Is(err, ErrAccessDenied)` のように判定できない
- 同じ意味の error が複数箇所で別インスタンスとして作られる
- エラーの意味が package の API として見えにくい

今回使った方がいい書き方:

```go
if !strategy.CanAccess(user, document) {
    return ErrAccessDenied
}
```

固定的なエラーは package-level の `var` として定義すると、呼び出し側が扱いやすい。

## 8. error message は小文字で簡潔にする

error message は、`errors.New` や `fmt.Errorf` で作るエラー文言です。

Go では error が上位の処理で包まれたり、ログ文の一部として表示されたりするため、単体で文章として完成させすぎず、小文字で簡潔に書くことが多いです。

今回使った書き方:

実コード: [document_usecase.go](usecase/document_usecase.go) の error 定義, [memory_document_repository.go](infrastructure/memory_document_repository.go) の `ErrDocumentNotFound`

```go
errors.New("unknown role")
errors.New("access denied")
```

よくないバージョン:

```go
errors.New("Unknown Role")
errors.New("Access Denied.")
```

なぜよくないか:

- Go の error は上位で文脈を足して表示されることが多い
- 大文字始まりや句点つきだと、文脈を足した時に不自然になりやすい
- Effective Go でも、error 文字列は原因や出所が分かる簡潔な文字列にする方針が示されている

今回使った方がいい書き方:

```go
var ErrAccessDenied = errors.New("access denied")
```

必要なら上位で次のように文脈を足す。

```go
return fmt.Errorf("check document access: %w", ErrAccessDenied)
```

## 9. slice の返却では内部 slice をそのまま返さない

slice は、配列そのものではなく、配列の一部を参照する軽量なデータ構造です。

slice を返すと、呼び出し側と Repository 内部が同じ backing array を共有する場合があります。その場合、呼び出し側の変更が内部状態に影響する可能性があります。

今回使った書き方:

実コード: [memory_document_repository.go](infrastructure/memory_document_repository.go) の `FindAll`

```go
func (r *MemoryDocumentRepository) FindAll() ([]domain.Document, error) {
    return append([]domain.Document(nil), r.documents...), nil
}
```

よくないバージョン:

```go
func (r *MemoryDocumentRepository) FindAll() ([]domain.Document, error) {
    return r.documents, nil
}
```

なぜよくないか:

- 呼び出し側が返却された slice を変更すると、Repository 内部の slice に影響する可能性がある
- インメモリ実装でも、内部状態を不用意に外へ渡す癖は避けた方がよい

今回使った方がいい書き方:

```go
return append([]domain.Document(nil), r.documents...), nil
```

学習用コードでも、外部に渡す slice はコピーしておくと安全。

## 10. レシーバ名は短く、型名を繰り返さない

レシーバとは、メソッドがどの型に属するかを表す引数のようなものです。

Go にはクラス構文がないため、`func (r *MemoryDocumentRepository) FindByID(...)` の `(r *MemoryDocumentRepository)` が「このメソッドは `MemoryDocumentRepository` のメソッドである」ことを表します。

今回使った書き方:

実コード: [memory_document_repository.go](infrastructure/memory_document_repository.go) の `FindByID`

```go
func (r *MemoryDocumentRepository) FindByID(id domain.DocumentID) (domain.Document, error) {
    // ...
}
```

よくないバージョン:

```go
func (memoryDocumentRepository *MemoryDocumentRepository) FindByID(id domain.DocumentID) (domain.Document, error) {
    // ...
}
```

なぜよくないか:

- レシーバ名が長く、関数本体のノイズになる
- Go では短いレシーバ名がよく使われる
- `this` や `self` のような固定名も基本的には使わない

今回使った方がいい書き方:

```go
func (r *MemoryDocumentRepository) FindByID(id domain.DocumentID) (domain.Document, error)
```

短くても、Repository の `r` だと文脈が分かる。

## 11. constructor は `NewXxx` にする

constructor は、値や構造体を初期化して返すための関数です。

Go には Java や C++ のような constructor 構文はありません。その代わり、`NewXxx` という関数を用意して、初期化済みの値を返す書き方がよく使われます。

今回使った書き方:

実コード: [document_usecase.go](usecase/document_usecase.go) の `NewDocumentUseCase`, [memory_document_repository.go](infrastructure/memory_document_repository.go) の `NewMemoryDocumentRepository`

```go
func NewDocumentUseCase(repository DocumentRepository) *DocumentUseCase {
    return &DocumentUseCase{
        repository: repository,
    }
}
```

よくないバージョン:

```go
func CreateDocumentUseCase(repository DocumentRepository) *DocumentUseCase {
    return &DocumentUseCase{
        repository: repository,
    }
}
```

なぜよくないか:

- Go では constructor 相当の関数に `NewXxx` がよく使われる
- package 利用側から `usecase.NewDocumentUseCase(...)` と読める
- `Create` / `Build` / `Make` を場当たり的に使い分けるより一貫する

今回使った方がいい書き方:

```go
uc := usecase.NewDocumentUseCase(repository)
```

ただし package 内で型名が明確なら、`New` だけで十分な場合もある。

## 12. gofmt に任せる

`gofmt` は Go 標準のコードフォーマッタです。

インデント、空白、改行などの整形を機械的にそろえます。Go ではフォーマットを人間が細かく議論するのではなく、`gofmt` に任せる文化があります。

今回行ったこと:

```sh
gofmt -w domain usecase infrastructure
```

よくないバージョン:

```go
type User struct {
 ID domain.UserID
        Role domain.Role
 DepartmentID domain.DepartmentID
}
```

なぜよくないか:

- 手作業の整形ルールはぶれやすい
- レビューで本質ではない差分が増える
- Go では `gofmt` に任せる前提でコードを書く

今回使った方がいい書き方:

```sh
gofmt -w .
```

Go の整形は議論せず、機械に任せる。

## 今回のコードで特に覚えること

1. error は早く返して、正常系を下に流す
2. bool 式はそのまま `return` する
3. interface は使う側の package に置く
4. string の直書きではなく、独自型と const を使う
5. 同じ値に対する分岐は `switch` が読みやすい
6. 固定的な error は package-level の `var` にする
7. 返却 slice は必要に応じてコピーする
8. gofmt に任せる
