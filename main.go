package main

import (
	"fmt"

	"strategy-pattern/domain"
	"strategy-pattern/infrastructure"
	"strategy-pattern/usecase"
)

func main() {
	documents := []domain.Document{
		{
			ID:             "doc-1",
			OwnerID:        "user-1",
			DepartmentID:   "dept-sales",
			IsConfidential: false,
		},
		{
			ID:             "doc-2",
			OwnerID:        "user-2",
			DepartmentID:   "dept-sales",
			IsConfidential: true,
		},
	}

	user := domain.User{
		ID:           "user-1",
		Role:         domain.RoleMember,
		DepartmentID: "dept-sales",
	}

	repository := infrastructure.NewMemoryDocumentRepository(documents)
	documentUseCase := usecase.NewDocumentUseCase(repository)

	if err := documentUseCase.CheckAccess(user, "doc-1"); err != nil {
		fmt.Println("access denied:", err)
		return
	}

	fmt.Println("access granted")
}
