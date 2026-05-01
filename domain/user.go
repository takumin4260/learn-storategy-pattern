package domain

type Role string

const (
	RoleAdmin   Role = "Admin"
	RoleManager Role = "Manager"
	RoleMember  Role = "Member"
)

type User struct {
	ID           UserID
	Role         Role
	DepartmentID DepartmentID
}
