package domain

type AccessStrategy interface {
	CanAccess(user User, document Document) bool
}

type AdminAccessStrategy struct{}

func (s AdminAccessStrategy) CanAccess(user User, document Document) bool {
	return true
}

type ManagerAccessStrategy struct{}

func (s ManagerAccessStrategy) CanAccess(user User, document Document) bool {
	if document.IsConfidential {
		return false
	}

	return user.DepartmentID == document.DepartmentID
}

type MemberAccessStrategy struct{}

func (s MemberAccessStrategy) CanAccess(user User, document Document) bool {
	if document.IsConfidential {
		return false
	}

	return user.ID == document.OwnerID
}
