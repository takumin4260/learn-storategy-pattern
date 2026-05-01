package usecase

import "strategy-pattern/domain"

type DocumentRepository interface {
	FindByID(id domain.DocumentID) (domain.Document, error)
	FindAll() ([]domain.Document, error)
	FindByDepartment(departmentID domain.DepartmentID, excludeConfidential bool) ([]domain.Document, error)
	FindByOwner(ownerID domain.UserID, excludeConfidential bool) ([]domain.Document, error)
}
