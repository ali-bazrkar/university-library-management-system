package domain

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type User struct {
	ID           int64
	Name         string
	Username     string
	PasswordHash string
	Role         Role
}

func (u User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u User) IsMember() bool {
	return u.Role == RoleMember
}
