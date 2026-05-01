package usecase

import (
	"errors"

	"strategy-pattern/domain"
)

var (
	ErrUnknownRole  = errors.New("unknown role")
	ErrAccessDenied = errors.New("access denied")
)

type DocumentUseCase struct {
	repository DocumentRepository
}

func NewDocumentUseCase(repository DocumentRepository) *DocumentUseCase {
	return &DocumentUseCase{
		repository: repository,
	}
}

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

func (uc *DocumentUseCase) GetDocuments(user domain.User) ([]domain.Document, error) {
	switch user.Role {
	case domain.RoleAdmin:
		return uc.repository.FindAll()
	case domain.RoleManager:
		return uc.repository.FindByDepartment(user.DepartmentID, true)
	case domain.RoleMember:
		return uc.repository.FindByOwner(user.ID, true)
	default:
		return nil, ErrUnknownRole
	}
}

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
