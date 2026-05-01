package domain

type DocumentID string
type UserID string
type DepartmentID string

type Document struct {
	ID             DocumentID
	OwnerID        UserID
	DepartmentID   DepartmentID
	IsConfidential bool
}
