package types

type LoginReq struct {
	Username string
	Password string
}

type LoginResp struct {
	Username    string
	AccessToken string
}

type LogoutResp struct {
	HasLogout bool
}

type UserInfoResp struct {
	Username string
	Realname string

	Roles []string
	Perms []string
}
