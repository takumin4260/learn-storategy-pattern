package infrastructure

import (
	"errors"

	"strategy-pattern/domain"
)

var ErrDocumentNotFound = errors.New("document not found")

type MemoryDocumentRepository struct {
	documents []domain.Document
}

func NewMemoryDocumentRepository(documents []domain.Document) *MemoryDocumentRepository {
	return &MemoryDocumentRepository{
		documents: documents,
	}
}

func (r *MemoryDocumentRepository) FindByID(id domain.DocumentID) (domain.Document, error) {
	for _, document := range r.documents {
		if document.ID == id {
			return document, nil
		}
	}

	return domain.Document{}, ErrDocumentNotFound
}

func (r *MemoryDocumentRepository) FindAll() ([]domain.Document, error) {
	return append([]domain.Document(nil), r.documents...), nil
}

func (r *MemoryDocumentRepository) FindByDepartment(departmentID domain.DepartmentID, excludeConfidential bool) ([]domain.Document, error) {
	var documents []domain.Document

	for _, document := range r.documents {
		if document.DepartmentID != departmentID {
			continue
		}
		if excludeConfidential && document.IsConfidential {
			continue
		}

		documents = append(documents, document)
	}

	return documents, nil
}

func (r *MemoryDocumentRepository) FindByOwner(ownerID domain.UserID, excludeConfidential bool) ([]domain.Document, error) {
	var documents []domain.Document

	for _, document := range r.documents {
		if document.OwnerID != ownerID {
			continue
		}
		if excludeConfidential && document.IsConfidential {
			continue
		}

		documents = append(documents, document)
	}

	return documents, nil
}
