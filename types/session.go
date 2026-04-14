package types

type UserSession struct {
	Username string
	Roles    []string
	Perms    []string
}
