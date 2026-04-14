package types

type CreateRoleReq struct {
	RoleName string `json:"roleName"`
	RoleKey  string `json:"roleKey"`
}

type UpdateRoleReq struct {
	RoleName string  `json:"roleName"`
	RoleKey  *string `json:"roleKey"`
}
