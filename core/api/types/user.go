package types

type CreateUserReq struct {
	Username string `json:"username"`
	Realname string `json:"realname"`
	Password string `json:"password"`
}

type UpdateUserReq struct {
	Realname *string `json:"realname"`
}
